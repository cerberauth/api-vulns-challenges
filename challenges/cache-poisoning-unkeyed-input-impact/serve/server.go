package serve

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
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

// cache simulates a shared edge cache fronting the origin.
type cache struct {
	mu    sync.Mutex
	store map[string]*entry
}

func (c *cache) get(key string) (*entry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.store[key]
	if !ok || time.Now().After(e.expires) {
		delete(c.store, key)
		return nil, false
	}
	return e, true
}

func (c *cache) put(key string, e *entry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[key] = e
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// origin renders three pages that each embed a client-controlled, unkeyed
// input:
//
//   - /page         <script src> built from X-Host
//   - /go           redirect to the host given by X-Forwarded-Server
//   - /api/context  JSON echoing X-Original-URL and the lang cookie
//
// fixed: the origin never reads the headers, and the language is part of the
// cache key (see keyFor).
func origin(vulnerable bool) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/page", func(w http.ResponseWriter, r *http.Request) {
		host := "static.example.com"
		if vulnerable {
			host = firstNonEmpty(r.Header.Get("X-Host"), host)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<html><head><script src="https://%s/app.js"></script></head><body>page</body></html>`, host)
	})

	mux.HandleFunc("/go", func(w http.ResponseWriter, r *http.Request) {
		host := "www.example.com"
		if vulnerable {
			host = firstNonEmpty(r.Header.Get("X-Forwarded-Server"), host)
		}
		http.Redirect(w, r, "https://"+host+"/landing", http.StatusFound)
	})

	mux.HandleFunc("/api/context", func(w http.ResponseWriter, r *http.Request) {
		source := r.URL.Path
		if vulnerable {
			source = firstNonEmpty(r.Header.Get("X-Original-URL"), source)
		}
		lang := "en"
		if c, err := r.Cookie("lang"); err == nil && c.Value != "" {
			lang = c.Value
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"source": source, "lang": lang})
	})

	return mux
}

// keyFor returns the cache key. The path and query are always keyed. In
// vulnerable mode nothing else is, so X-Host, X-Forwarded-Server,
// X-Original-URL and the lang cookie are unkeyed inputs. In fixed mode the
// language and X-Original-URL are keyed.
func keyFor(r *http.Request, vulnerable bool) string {
	key := r.Method + " " + r.URL.RequestURI()
	if !vulnerable {
		lang := ""
		if c, err := r.Cookie("lang"); err == nil {
			lang = c.Value
		}
		key += " lang=" + lang + " orig=" + r.Header.Get("X-Original-URL")
	}
	return key
}

// RunServer serves a shared cache in front of an origin that reflects unkeyed
// inputs into script URLs, redirects and JSON.
//
// vulnerable: the origin reflects X-Host, X-Forwarded-Server, X-Original-URL
// and the lang cookie, none of which is part of the cache key, so the first
// request to a URL decides what everybody gets.
//
// fixed: the origin ignores the X-* headers and the cookie is keyed.
func RunServer(port string, vulnerable bool) {
	c := &cache{store: map[string]*entry{}}
	o := origin(vulnerable)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			if e, ok := c.get(keyFor(r, vulnerable)); ok {
				for k, v := range e.header {
					w.Header()[k] = v
				}
				w.Header().Set("X-Cache", "HIT")
				w.Header().Set("Age", fmt.Sprint(int(time.Since(e.stored).Seconds())))
				w.WriteHeader(e.status)
				w.Write(e.body)
				return
			}
		}

		rec := httptest.NewRecorder()
		o.ServeHTTP(rec, r)
		res := rec.Result()

		w.Header().Set("Cache-Control", "public, max-age=60")
		for k, v := range res.Header {
			w.Header()[k] = v
		}
		w.Header().Set("Cache-Control", "public, max-age=60")
		w.Header().Set("X-Cache", "MISS")
		if r.Method == http.MethodGet && (res.StatusCode == http.StatusOK || res.StatusCode == http.StatusFound) {
			h := res.Header.Clone()
			h.Set("Cache-Control", "public, max-age=60")
			c.put(keyFor(r, vulnerable), &entry{status: res.StatusCode, header: h, body: rec.Body.Bytes(), stored: time.Now(), expires: time.Now().Add(ttl)})
		}
		w.WriteHeader(res.StatusCode)
		w.Write(rec.Body.Bytes())
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
