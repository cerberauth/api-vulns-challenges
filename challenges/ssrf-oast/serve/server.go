package serve

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

var allowedHosts = map[string]bool{
	"images.example.com": true,
	"cdn.example.com":    true,
}

var client = &http.Client{
	Timeout: 5 * time.Second,
	// never follow redirects: an allow-listed host must not bounce elsewhere
	CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
}

// fetch performs the server-side request and discards the response: nothing
// is reflected back, so the SSRF is blind and can only be confirmed through
// an out-of-band callback.
func fetch(target string) {
	resp, err := client.Get(target)
	if err != nil {
		log.Println("fetch failed:", err)
		return
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	log.Println("fetched", target, resp.Status)
}

// RunServer serves an image import API: GET /import?url= (or POST /import with
// {"url": ...}) downloads the remote image server side and answers 202
// whatever happens.
//
// vulnerable: any URL is fetched, there is no allow-list.
//
// fixed: only http(s) URLs on an allow-listed host are fetched.
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	mux.HandleFunc("/import", func(w http.ResponseWriter, r *http.Request) {
		target := r.URL.Query().Get("url")
		if r.Method == http.MethodPost {
			var body struct {
				URL string `json:"url"`
			}
			raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			if json.Unmarshal(raw, &body) == nil && body.URL != "" {
				target = body.URL
			}
		}

		w.Header().Set("Content-Type", "application/json")
		if target == "" {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"missing url"}`))
			return
		}

		u, err := url.Parse(target)
		if !vulnerable && (err != nil || (u.Scheme != "http" && u.Scheme != "https") || !allowedHosts[u.Hostname()]) {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"url not allowed"}`))
			return
		}
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"invalid url"}`))
			return
		}

		// the request is made synchronously but its result is never returned
		fetch(target)
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"status":"import queued"}`))
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
