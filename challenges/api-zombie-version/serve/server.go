package serve

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

var spec = map[string]any{
	"openapi": "3.0.3",
	"info":    map[string]any{"title": "Users API", "version": "2.0.0"},
	"servers": []map[string]string{{"url": "/"}},
	"paths": map[string]any{
		"/v2/users": map[string]any{
			"get": map[string]any{
				"summary":   "List users",
				"responses": map[string]any{"200": map[string]any{"description": "The users"}},
			},
		},
		"/v2/users/{id}": map[string]any{
			"get": map[string]any{
				"summary": "Get a user",
				"parameters": []map[string]any{
					{"name": "id", "in": "path", "required": true, "schema": map[string]string{"type": "integer"}},
				},
				"responses": map[string]any{"200": map[string]any{"description": "The user"}},
			},
		},
	},
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// RunServer serves a users API whose OpenAPI document only declares /v2.
//
// vulnerable: the retired /v1, the /beta preview and the /internal API still
// answer (older versions return more fields and skip authorization), and
// debug and staging endpoints are reachable.
//
// fixed: versions and debug endpoints that are not declared in the spec
// return 404.
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	mux.HandleFunc("/openapi.json", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, spec) })

	mux.HandleFunc("/v2/users", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, []map[string]any{{"id": 1, "name": "John Doe"}, {"id": 2, "name": "Jane Roe"}})
	})
	mux.HandleFunc("/v2/users/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"id": 1, "name": "John Doe"})
	})

	// the zombie surface: everything below is absent from the spec
	if vulnerable {
		legacy := func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, []map[string]any{
				{"id": 1, "name": "John Doe", "email": "john@example.com", "password_hash": "$2a$10$challengefakehashchallengefakehashchallengefakehashchal", "role": "admin"},
			})
		}
		for _, prefix := range []string{"/v1", "/beta", "/internal"} {
			mux.HandleFunc(prefix+"/users", legacy)
			mux.HandleFunc(prefix+"/users/", legacy)
		}
		mux.HandleFunc("/debug", func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, map[string]any{"env": "production", "debug": true, "build": "2.0.0-rc1+dirty"})
		})
		mux.HandleFunc("/debug/vars", func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, map[string]any{"cmdline": []string{"/usr/bin/users-api", "--db=postgres://app:challenge-fake-db-password@10.0.3.12/users"}})
		})
		mux.HandleFunc("/staging/users", legacy)
		mux.HandleFunc("/test/users", legacy)
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || strings.HasPrefix(r.URL.Path, "/v2") {
			writeJSON(w, map[string]string{"status": "ok"})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}` + "\n"))
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
