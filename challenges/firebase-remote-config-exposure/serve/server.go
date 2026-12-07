package serve

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, status, message string) {
	writeJSON(w, code, map[string]any{"error": map[string]any{"code": code, "message": message, "status": status}})
}

// vulnerableTemplate is a Remote Config template that ships a payment secret
// and an internal admin endpoint to every client, with no condition.
var vulnerableTemplate = map[string]string{
	"welcome_message":       "Welcome!",
	"payments_secret_key":   "challenge-fake-payments-secret",
	"admin_api_url":         "https://admin:Adm1nPassw0rd@internal.example.com/api",
	"beta_features_enabled": "true",
}

// fixedTemplate only holds client-safe values.
var fixedTemplate = map[string]string{
	"welcome_message":       "Welcome!",
	"beta_features_enabled": "false",
}

// RunServer serves the Remote Config client fetch endpoint:
// POST /v1/projects/{project}/namespaces/firebase:fetch?key={apiKey}
//
// vulnerable: App Check is not enforced and the template exposes secrets to
// any caller. fixed: App Check is enforced and the template holds no secret.
func RunServer(port string, vulnerable bool) {
	http.HandleFunc("/v1/projects/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/namespaces/firebase:fetch") {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "Requested entity was not found.")
			return
		}
		if r.URL.Query().Get("key") == "" {
			writeError(w, http.StatusForbidden, "PERMISSION_DENIED", "Method doesn't allow unregistered callers (callers without established identity). Please use API Key or other form of API consumer identity to call this API.")
			return
		}
		var body struct {
			AppID         string `json:"appId"`
			AppInstanceID string `json:"appInstanceId"`
		}
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if json.Unmarshal(raw, &body) != nil || body.AppID == "" || body.AppInstanceID == "" {
			writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Request contains an invalid argument.")
			return
		}

		if !vulnerable && r.Header.Get("X-Firebase-AppCheck") == "" {
			writeError(w, http.StatusForbidden, "PERMISSION_DENIED", "Firebase App Check token is invalid or missing.")
			return
		}

		entries := fixedTemplate
		if vulnerable {
			entries = vulnerableTemplate
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"entries":         entries,
			"state":           "UPDATE",
			"templateVersion": "12",
		})
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
