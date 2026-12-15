package serve

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

// scenario describes one endpoint: which header it gets wrong in the
// vulnerable mode. Every other header carries its strict value so that an
// endpoint only reports the flaw it is named after.
type scenario struct {
	// authenticated endpoints require an Authorization header
	authenticated bool
	// flaw overrides the strict headers in the vulnerable mode; an empty value
	// removes the header
	flaw map[string]string
}

const (
	strictCSP = "default-src 'none'; frame-ancestors 'none'; base-uri 'none'"
	// inline scripts in the HTML variant are the reason of the CSP flaw
	weakCSP = "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'"
)

var scenarios = map[string]scenario{
	"/csp-unsafe-inline": {flaw: map[string]string{"Content-Security-Policy": weakCSP}},
	// six months is 15768000 seconds
	"/hsts-short-max-age":         {flaw: map[string]string{"Strict-Transport-Security": "max-age=300"}},
	"/permissions-policy-missing": {flaw: map[string]string{"Permissions-Policy": ""}},
	"/referrer-policy-unsafe-url": {flaw: map[string]string{"Referrer-Policy": "unsafe-url"}},
	// the last valid token wins in browsers, so this list is no-referrer-when-downgrade
	"/referrer-policy-list": {flaw: map[string]string{"Referrer-Policy": "no-referrer, no-referrer-when-downgrade"}},
	"/cache-control-public": {
		authenticated: true,
		flaw:          map[string]string{"Cache-Control": "public, max-age=3600"},
	},
	"/cache-control-missing": {
		authenticated: true,
		flaw:          map[string]string{"Cache-Control": ""},
	},
}

func strictHeaders(authenticated bool) map[string]string {
	h := map[string]string{
		"Content-Security-Policy":   strictCSP,
		"Strict-Transport-Security": "max-age=63072000; includeSubDomains",
		"Permissions-Policy":        "geolocation=(), microphone=(), camera=()",
		"Referrer-Policy":           "no-referrer",
		"X-Content-Type-Options":    "nosniff",
	}
	if authenticated {
		h["Cache-Control"] = "no-store"
	}
	return h
}

// wantsHTML picks the HTML variant from a .html suffix, or from the Accept
// header on the bare path. JSON is the default.
func wantsHTML(r *http.Request, hasSuffix string) bool {
	switch hasSuffix {
	case ".html":
		return true
	case ".json":
		return false
	}
	return strings.Contains(r.Header.Get("Accept"), "text/html")
}

// RunServer serves, for each scenario, an HTML and a JSON variant of the same
// response: /<scenario>.html, /<scenario>.json and /<scenario> (negotiated
// with the Accept header).
//
// vulnerable: /csp-unsafe-inline sends a CSP with unsafe-inline,
// /hsts-short-max-age an HSTS max-age below six months,
// /permissions-policy-missing no Permissions-Policy,
// /referrer-policy-unsafe-url Referrer-Policy: unsafe-url,
// /referrer-policy-list a comma-separated list ending with
// no-referrer-when-downgrade, /cache-control-public an authenticated response
// with Cache-Control: public and /cache-control-missing an authenticated
// response without Cache-Control (these two need an Authorization header).
//
// fixed: every header carries its strict value.
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	for path, sc := range scenarios {
		handler := func(suffix string) http.HandlerFunc {
			return func(w http.ResponseWriter, r *http.Request) {
				if sc.authenticated && r.Header.Get("Authorization") == "" {
					w.Header().Set("WWW-Authenticate", "Bearer")
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusUnauthorized)
					fmt.Fprint(w, `{"error":"missing credentials"}`)
					return
				}

				headers := strictHeaders(sc.authenticated)
				if vulnerable {
					for name, value := range sc.flaw {
						if value == "" {
							delete(headers, name)
						} else {
							headers[name] = value
						}
					}
				}
				for name, value := range headers {
					w.Header().Set(name, value)
				}

				if wantsHTML(r, suffix) {
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					fmt.Fprint(w, "<!doctype html><html><head><title>Account</title></head><body><h1>Account</h1><p>user@example.com</p></body></html>")
					return
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]string{"email": "user@example.com", "plan": "premium"})
			}
		}
		mux.HandleFunc(path, handler(""))
		mux.HandleFunc(path+".html", handler(".html"))
		mux.HandleFunc(path+".json", handler(".json"))
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok"}`)
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
