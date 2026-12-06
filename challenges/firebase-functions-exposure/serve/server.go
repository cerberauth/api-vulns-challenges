package serve

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
)

const (
	trustedOrigin = "https://app.example.com"
	// databaseURL stands in for a connection string held in the function's
	// environment.
	databaseURL = "postgres://functions:Sup3rS3cretPassw0rd@10.0.0.12:5432/app"
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// settings is the object the vulnerable "api" function deep-merges request
// bodies into. Merging "__proto__" keys lets a caller plant properties every
// later response inherits, like a polluted JavaScript prototype.
type settings struct {
	mu        sync.Mutex
	inherited map[string]any
}

func (s *settings) merge(body map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, key := range []string{"__proto__", "constructor"} {
		v, ok := body[key].(map[string]any)
		if key == "constructor" {
			v, ok = v["prototype"].(map[string]any)
		}
		if !ok {
			continue
		}
		for k, val := range v {
			s.inherited[k] = val
		}
	}
}

func (s *settings) with(out map[string]any) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range s.inherited {
		if _, ok := out[k]; !ok {
			out[k] = v
		}
	}
	return out
}

func authorized(r *http.Request) bool {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return ok && len(strings.Split(token, ".")) == 3
}

func cors(vulnerable bool, w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	switch {
	case vulnerable && origin != "":
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	case origin == trustedOrigin:
		w.Header().Set("Access-Control-Allow-Origin", trustedOrigin)
		w.Header().Set("Vary", "Origin")
	}
}

// api is an HTTP (onRequest) function.
//
// vulnerable: it never checks the caller's ID token, reflects any Origin with
// credentials, deep-merges request bodies (prototype pollution), builds a
// Firestore query from raw input and returns raw errors with its environment.
//
// fixed: it requires a Firebase ID token, allows only the app's origin,
// validates input and returns generic errors.
func api(vulnerable bool, s *settings) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cors(vulnerable, w, r)
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if !vulnerable && !authorized(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
			return
		}

		if r.Method == http.MethodGet {
			writeJSON(w, http.StatusOK, s.with(map[string]any{"users": []string{"alice", "bob"}}))
			return
		}

		raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			if vulnerable {
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = io.WriteString(w, "SyntaxError: Unexpected end of JSON input\n"+
					"    at JSON.parse (<anonymous>)\n"+
					"    at /workspace/index.js:42:23\n"+
					"    while handling request with config {\"DATABASE_URL\":\""+databaseURL+"\"}\n")
				return
			}
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Bad Request"})
			return
		}

		if vulnerable {
			s.merge(body)
			if q, ok := body["q"].(string); ok && strings.ContainsAny(q, `'"*`) {
				writeJSON(w, http.StatusInternalServerError, map[string]string{
					"error": "FirebaseError: [code=invalid-argument]: Function Query.where() called with invalid data: " + q,
				})
				return
			}
		} else if q, ok := body["q"]; ok {
			if s, isString := q.(string); !isString || strings.ContainsAny(s, `'"*{}$`) {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Bad Request"})
				return
			}
		}
		writeJSON(w, http.StatusOK, s.with(map[string]any{"ok": true}))
	}
}

// createUser is a callable (onCall) function.
//
// vulnerable: it never checks context.auth. fixed: it rejects unauthenticated
// calls.
func createUser(vulnerable bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cors(vulnerable, w, r)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"status": "INVALID_ARGUMENT", "message": "Bad Request"}})
			return
		}
		var body struct {
			Data json.RawMessage `json:"data"`
		}
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if json.Unmarshal(raw, &body) != nil || body.Data == nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"status": "INVALID_ARGUMENT", "message": "Bad Request"}})
			return
		}
		if !vulnerable && !authorized(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": map[string]string{"status": "UNAUTHENTICATED", "message": "The function must be called while authenticated."}})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"result": map[string]string{"uid": "new-user", "role": "member"}})
	}
}

// RunServer serves the project's Cloud Functions under /functions/{name}, as
// the Functions emulator or a Hosting rewrite would.
func RunServer(port string, vulnerable bool) {
	s := &settings{inherited: map[string]any{}}
	http.HandleFunc("/functions/api", api(vulnerable, s))
	http.HandleFunc("/functions/createUser", createUser(vulnerable))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, "<html><body><h1>Page not found</h1></body></html>")
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
