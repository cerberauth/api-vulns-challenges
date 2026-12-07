package serve

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
)

// RunServer serves a small API on top of which two method-handling flaws can
// be probed:
//
//   - TRACE / TRACK echo the request back, including the headers (cross-site
//     tracing).
//   - /resource honours X-HTTP-Method-Override, which lets a client reach a
//     method the front end would otherwise refuse.
//
// vulnerable: both behaviours are on. fixed: TRACE / TRACK answer 405 and the
// override header is ignored, so every request gets the same answer whatever
// override header it carries.
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	mux.HandleFunc("/resource", func(w http.ResponseWriter, r *http.Request) {
		method := r.Method
		if vulnerable {
			if override := r.Header.Get("X-HTTP-Method-Override"); override != "" {
				method = override
			}
		}

		switch method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"id":1,"name":"resource"}`)
		case http.MethodDelete:
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"deleted":true}`)
		default:
			w.Header().Set("Allow", "GET")
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "TRACE" || r.Method == "TRACK" {
			if !vulnerable {
				w.Header().Set("Allow", "GET, HEAD, OPTIONS")
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			dump, err := httputil.DumpRequest(r, true)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "message/http")
			w.Write(dump)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok"}`)
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
