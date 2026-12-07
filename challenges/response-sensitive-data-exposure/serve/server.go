package serve

import (
	"encoding/json"
	"log"
	"net/http"
)

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// All the secrets below are well-known documentation or test values, none of
// them is a real credential.
var vulnerableProfile = map[string]any{
	"id":    1,
	"name":  "John Doe",
	"email": "john.doe@example.com",
	// PII
	"phone":       "+1 202-555-0143",
	"ssn":         "078-05-1120",
	"credit_card": "4111111111111111",
	"birth_date":  "1980-04-12",
	// secrets
	"aws_access_key_id":     "AKIAIOSFODNN7EXAMPLE",
	"aws_secret_access_key": "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
	"api_key":               "challenge-fake-0123456789abcdef0123456789abcdef",
	"api_token":             "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c",
	// private addresses and internal hostnames
	"database_host": "10.0.3.12",
	"cache_host":    "192.168.1.20",
	"origin_server": "172.16.4.8",
	"internal_api":  "https://billing.corp.internal/api",
	"replica":       "db01.prod.internal",
	// plaintext third-party URLs
	"avatar_url":  "http://cdn.thirdparty-images.com/avatars/1.png",
	"tracker_url": "http://analytics.thirdparty-tracking.net/collect?uid=1",
}

var fixedProfile = map[string]any{
	"id":    1,
	"name":  "John Doe",
	"email": "j***@example.com",
	// third-party resources use https
	"avatar_url": "https://cdn.thirdparty-images.com/avatars/1.png",
}

// RunServer serves a user profile API.
//
// vulnerable: GET /users/{id} and GET /config return PII (SSN, credit card,
// phone), secrets (cloud keys, API tokens), private IP addresses, internal
// hostnames and plaintext http:// third-party URLs.
//
// fixed: the responses are clean.
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		if vulnerable {
			writeJSON(w, vulnerableProfile)
			return
		}
		writeJSON(w, fixedProfile)
	})

	mux.HandleFunc("/config", func(w http.ResponseWriter, r *http.Request) {
		if vulnerable {
			writeJSON(w, map[string]any{
				"environment": "production",
				"database":    "postgres://app:challenge-fake-db-password@10.0.3.12:5432/app",
				"redis":       "redis://192.168.1.20:6379",
				"sentry_dsn":  "http://0123456789abcdef0123456789abcdef@sentry.thirdparty-errors.io/42",
				"signing_key": "-----BEGIN PRIVATE KEY-----\nMIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQC7challengefake\n-----END PRIVATE KEY-----",
			})
			return
		}
		writeJSON(w, map[string]any{"environment": "production"})
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
