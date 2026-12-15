package serve

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strings"
)

// TrustedOrigin is the only origin the fixed server accepts.
const TrustedOrigin = "https://app.example.com"

// originHostname returns the hostname (no port) of an Origin header value.
func originHostname(origin string) string {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return ""
	}
	return u.Hostname()
}

// requestHostname returns the hostname (no port) the client reached the server
// with. The weak checks below treat it as the trusted domain.
func requestHostname(r *http.Request) string {
	host := r.Host
	if i := strings.LastIndex(host, ":"); i != -1 && !strings.Contains(host[i:], "]") {
		host = host[:i]
	}
	return strings.Trim(host, "[]")
}

// policy returns the Access-Control-Allow-Origin value and whether credentials
// are allowed for a request, or an empty origin when CORS is not granted.
type policy func(r *http.Request, origin string) (allowOrigin string, credentials bool)

// Vulnerable policies, one per endpoint.
var vulnerablePolicies = map[string]policy{
	// wildcard, without credentials
	"/cors/wildcard": func(r *http.Request, origin string) (string, bool) {
		return "*", false
	},
	// any Origin is reflected, without credentials
	"/cors/reflection": func(r *http.Request, origin string) (string, bool) {
		return origin, false
	},
	// the "null" origin (sandboxed iframe, file://, data: URL) is accepted
	"/cors/null-origin": func(r *http.Request, origin string) (string, bool) {
		if origin == "null" {
			return origin, true
		}
		return "", false
	},
	// the origin is accepted when its host ends with the trusted host:
	// evil-<host> passes
	"/cors/suffix-match": func(r *http.Request, origin string) (string, bool) {
		if h := originHostname(origin); h != "" && strings.HasSuffix(h, requestHostname(r)) {
			return origin, true
		}
		return "", false
	},
	// the origin is accepted when its host starts with the trusted host:
	// <host>.evil.example passes
	"/cors/prefix-match": func(r *http.Request, origin string) (string, bool) {
		if h := originHostname(origin); h != "" && strings.HasPrefix(h, requestHostname(r)) {
			return origin, true
		}
		return "", false
	},
	// wildcard combined with Access-Control-Allow-Credentials: true
	"/cors/wildcard-credentials": func(r *http.Request, origin string) (string, bool) {
		return "*", true
	},
}

// strict is the fixed policy shared by every endpoint: an exact allow-list.
func strict(r *http.Request, origin string) (string, bool) {
	if origin == TrustedOrigin {
		return origin, true
	}
	return "", false
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// RunServer serves one endpoint per CORS policy, each returning the same
// account data.
//
// vulnerable: /cors/wildcard (Access-Control-Allow-Origin: *),
// /cors/reflection (any Origin reflected), /cors/null-origin (null accepted),
// /cors/suffix-match (evil-<host> accepted), /cors/prefix-match
// (<host>.evil.example accepted) and /cors/wildcard-credentials (* with
// Access-Control-Allow-Credentials: true). The null, suffix and prefix
// endpoints also send Access-Control-Allow-Credentials: true.
//
// fixed: every endpoint only accepts the exact allow-listed origin and sets
// Vary: Origin.
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	for path := range vulnerablePolicies {
		p := strict
		if vulnerable {
			p = vulnerablePolicies[path]
		}
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			w.Header().Add("Vary", "Origin")

			if origin != "" {
				if allow, credentials := p(r, origin); allow != "" {
					w.Header().Set("Access-Control-Allow-Origin", allow)
					if credentials {
						w.Header().Set("Access-Control-Allow-Credentials", "true")
					}
				}
			}

			if r.Method == http.MethodOptions {
				w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
				w.Header().Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"email": "user@example.com", "plan": "premium"})
		})
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
