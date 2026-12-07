package serve

import (
	"fmt"
	"html"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"
)

const ttl = 60 * time.Second

type entry struct {
	status  int
	header  http.Header
	body    []byte
	expires time.Time
	stored  time.Time
}

// origin serves two pages and reflects the (decoded) path of unknown pages in
// its 404 body, which is the attacker-controlled content to be cached.
func origin() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/home", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<html><body><h1>Home</h1></body></html>")
	})
	mux.HandleFunc("/static/app.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")
		fmt.Fprint(w, "console.log('app');")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		// r.URL.Path is the path the origin routed on, decoded once
		fmt.Fprintf(w, "<html><body><h1>Page not found: %s</h1></body></html>", html.EscapeString(r.URL.Path))
	})
	return mux
}

// vulnerableKey is how the cache parses the request target. It differs from
// the origin on purpose:
//
//   - the absolute-form request target (GET http://host/path) is reduced to its path
//   - backslashes are treated as slashes and the path is cleaned
//   - percent-encoding is decoded before the path is cut at the first "?" or
//     "#", so %3f and %23 end the path
//
// The origin routes on net/http's parsing, where %3f, %23 and \ stay part of
// the path, so an attacker picks the key an origin response is stored under.
func vulnerableKey(r *http.Request) string {
	target := r.RequestURI
	if i := strings.Index(target, "://"); i >= 0 && !strings.HasPrefix(target, "/") {
		rest := target[i+3:]
		if j := strings.Index(rest, "/"); j >= 0 {
			target = rest[j:]
		}
	}
	target = strings.ReplaceAll(target, `\`, "/")

	rawPath, rawQuery, _ := strings.Cut(target, "?")
	decoded, err := url.PathUnescape(rawPath)
	if err != nil {
		decoded = rawPath
	}
	decoded = strings.ReplaceAll(decoded, `\`, "/")
	decoded, _, _ = strings.Cut(decoded, "#")
	decoded, _, _ = strings.Cut(decoded, "?")
	key := path.Clean("/" + decoded)
	if rawQuery != "" {
		key += "?" + rawQuery
	}
	return key
}

// fixedKey uses the very parse the origin routes on.
func fixedKey(r *http.Request) string {
	return r.URL.EscapedPath() + "?" + r.URL.RawQuery
}

// RunServer serves a shared cache in front of an origin.
//
// vulnerable: the cache and the origin parse the request target differently
// (encoded "?" and "#", backslash, absolute-form), so GET /home%23x is stored
// under the key /home while the origin answers it as the unknown page
// "/home#x"; every visitor of /home then gets that attacker-chosen page.
//
// fixed: both sides use the same parsed URL and a request target that is not
// canonical (backslash) is rejected.
func RunServer(port string, vulnerable bool) {
	var (
		mu    sync.Mutex
		store = map[string]*entry{}
	)
	o := origin()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !vulnerable && strings.Contains(r.RequestURI, `\`) {
			http.Error(w, "invalid request target", http.StatusBadRequest)
			return
		}

		key := fixedKey(r)
		if vulnerable {
			key = vulnerableKey(r)
		}

		mu.Lock()
		e, hit := store[key]
		if hit && time.Now().After(e.expires) {
			delete(store, key)
			hit = false
		}
		mu.Unlock()

		if r.Method == http.MethodGet && hit {
			for k, v := range e.header {
				w.Header()[k] = v
			}
			w.Header().Set("X-Cache", "HIT")
			w.Header().Set("Age", fmt.Sprint(int(time.Since(e.stored).Seconds())))
			w.WriteHeader(e.status)
			w.Write(e.body)
			return
		}

		rec := httptest.NewRecorder()
		o.ServeHTTP(rec, r)
		res := rec.Result()
		h := res.Header.Clone()
		h.Set("Cache-Control", "public, max-age=60")

		if r.Method == http.MethodGet {
			mu.Lock()
			store[key] = &entry{status: res.StatusCode, header: h, body: rec.Body.Bytes(), stored: time.Now(), expires: time.Now().Add(ttl)}
			mu.Unlock()
		}
		for k, v := range h {
			w.Header()[k] = v
		}
		w.Header().Set("X-Cache", "MISS")
		w.WriteHeader(res.StatusCode)
		w.Write(rec.Body.Bytes())
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
