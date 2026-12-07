package serve

import (
	"log"
	"net/http"
	"net/url"
	"strings"
)

var allowedHosts = map[string]bool{
	"app.example.com": true,
}

// isSafeTarget accepts relative paths and absolute URLs on an allow-listed
// host only. Protocol-relative ("//host") and backslash tricks are refused.
func isSafeTarget(target string) bool {
	if target == "" {
		return false
	}
	if strings.HasPrefix(target, "/") && !strings.HasPrefix(target, "//") && !strings.HasPrefix(target, "/\\") {
		return !strings.ContainsAny(target, "\r\n")
	}
	u, err := url.Parse(target)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return false
	}
	return allowedHosts[u.Hostname()] && !strings.Contains(target, "\\")
}

// RunServer serves a sign-in flow that redirects after an action:
//
//   - GET /login?redirect_uri=  redirects once signed in
//   - GET /logout?next=         redirects once signed out
//
// vulnerable: both parameters redirect to any host.
//
// fixed: only relative paths or an allow-listed host are redirected to,
// anything else falls back to /.
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	redirect := func(param string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			target := r.URL.Query().Get(param)
			if target == "" || (!vulnerable && !isSafeTarget(target)) {
				target = "/"
			}
			http.Redirect(w, r, target, http.StatusFound)
		}
	}
	mux.HandleFunc("/login", redirect("redirect_uri"))
	mux.HandleFunc("/logout", redirect("next"))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("home\n"))
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
