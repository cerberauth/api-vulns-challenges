package serve

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
)

const (
	trustedOrigin = "https://app.example.com"
	apiKey        = "AIzaSyChallengeChallengeChallenge0000000"
)

// webConfig is the public Firebase web config every app ships; it is not a
// secret.
var webConfig = map[string]string{
	"apiKey":            apiKey,
	"authDomain":        "demo-project.firebaseapp.com",
	"projectId":         "demo-project",
	"storageBucket":     "demo-project.appspot.com",
	"messagingSenderId": "123456789012",
	"appId":             "1:123456789012:web:0123456789abcdef",
}

// serviceAccount is a (fake) service-account key that must never leave the
// server.
const serviceAccount = `{
  "type": "service_account",
  "project_id": "demo-project",
  "private_key_id": "0000000000000000000000000000000000000000",
  "private_key": "-----BEGIN PRIVATE KEY-----\nNOT-A-REAL-KEY\n-----END PRIVATE KEY-----\n",
  "client_email": "firebase-adminsdk-abcde@demo-project.iam.gserviceaccount.com",
  "client_id": "000000000000000000000"
}`

func page(vulnerable bool) string {
	cfg, _ := json.Marshal(webConfig)
	script := "const firebaseConfig = " + string(cfg) + ";\n"
	if vulnerable {
		// Server credentials bundled into the client by mistake.
		script += "const adminCredentials = " + serviceAccount + ";\n"
	}
	return "<!doctype html><html><head><title>Demo</title></head><body><div id=\"root\"></div><script>\n" + script + "</script></body></html>"
}

func securityHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// RunServer serves a Firebase Hosting site, and the Identity Toolkit endpoint
// its API key is checked against.
//
// vulnerable: no security headers, a catch-all rewrite serving every path
// (admin pages included) to anyone, a service-account key deployed with the
// site and bundled into the client, and an API key without restrictions.
//
// fixed: security headers, explicit routes only, no server credentials in the
// public directory, and an API key restricted to the app's origin.
func RunServer(port string, vulnerable bool) {
	http.HandleFunc("/__/firebase/init.json", func(w http.ResponseWriter, r *http.Request) {
		if !vulnerable {
			securityHeaders(w)
		}
		writeJSON(w, http.StatusOK, webConfig)
	})

	// The Identity Toolkit endpoint the API key is used on.
	http.HandleFunc("/v1/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != apiKey {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]any{"code": 400, "message": "API key not valid. Please pass a valid API key."}})
			return
		}
		if !vulnerable {
			referer, _ := url.Parse(r.Header.Get("Referer"))
			if referer == nil || referer.Scheme+"://"+referer.Host != trustedOrigin {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": map[string]any{"code": 403, "message": "Requests from referer " + r.Header.Get("Referer") + " are blocked.", "status": "PERMISSION_DENIED", "details": []map[string]string{{"@type": "type.googleapis.com/google.rpc.ErrorInfo", "reason": "API_KEY_HTTP_REFERRER_BLOCKED", "domain": "googleapis.com"}}}})
				return
			}
		}
		_, _ = io.Copy(io.Discard, r.Body)
		writeJSON(w, http.StatusOK, map[string]any{"kind": "identitytoolkit#CreateAuthUriResponse", "registered": false, "sessionId": "challenge"})
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !vulnerable {
			securityHeaders(w)
		}
		switch {
		case vulnerable && r.URL.Path == "/service-account.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, serviceAccount)
			return
		case r.URL.Path == "/" || r.URL.Path == "/index.html":
		case vulnerable && !strings.Contains(r.URL.Path, "."):
			// Catch-all SPA rewrite: every route, /admin included, is served.
		case !vulnerable && r.URL.Path == "/login":
		default:
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, "<!doctype html><html><body><h1>Page Not Found</h1></body></html>")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, page(vulnerable))
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
