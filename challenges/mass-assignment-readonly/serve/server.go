package serve

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// readOnlyProperties are declared readOnly in the spec: a client must never
// be able to set them.
var readOnlyProperties = map[string]bool{"id": true, "role": true, "created_at": true, "verified": true}

// writableProperties are the only ones a client may send.
var writableProperties = map[string]bool{"name": true, "email": true}

var userSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []string{"name", "email"},
	"properties": map[string]any{
		"id":         map[string]any{"type": "integer", "readOnly": true},
		"name":       map[string]any{"type": "string"},
		"email":      map[string]any{"type": "string", "format": "email"},
		"role":       map[string]any{"type": "string", "enum": []string{"user", "admin"}, "readOnly": true},
		"verified":   map[string]any{"type": "boolean", "readOnly": true},
		"created_at": map[string]any{"type": "string", "format": "date-time", "readOnly": true},
	},
}

var spec = map[string]any{
	"openapi": "3.0.3",
	"info":    map[string]any{"title": "Users API", "version": "1.0.0"},
	"servers": []map[string]string{{"url": "http://localhost:8080"}},
	"components": map[string]any{
		"securitySchemes": map[string]any{"bearerAuth": map[string]string{"type": "http", "scheme": "bearer"}},
		"schemas":         map[string]any{"User": userSchema},
	},
	"security": []map[string]any{{"bearerAuth": []string{}}},
	"paths": map[string]any{
		"/users": map[string]any{
			"post": map[string]any{
				"summary":     "Create a user",
				"requestBody": map[string]any{"required": true, "content": map[string]any{"application/json": map[string]any{"schema": map[string]string{"$ref": "#/components/schemas/User"}}}},
				"responses":   map[string]any{"201": map[string]any{"description": "The user", "content": map[string]any{"application/json": map[string]any{"schema": map[string]string{"$ref": "#/components/schemas/User"}}}}},
			},
		},
		"/users/{id}": map[string]any{
			"parameters": []map[string]any{{"name": "id", "in": "path", "required": true, "schema": map[string]string{"type": "integer", "example": "1"}}},
			"get":        map[string]any{"summary": "Get a user", "responses": map[string]any{"200": map[string]any{"description": "The user", "content": map[string]any{"application/json": map[string]any{"schema": map[string]string{"$ref": "#/components/schemas/User"}}}}}},
			"patch": map[string]any{
				"summary":     "Update a user",
				"requestBody": map[string]any{"required": true, "content": map[string]any{"application/json": map[string]any{"schema": map[string]string{"$ref": "#/components/schemas/User"}}}},
				"responses":   map[string]any{"200": map[string]any{"description": "The user", "content": map[string]any{"application/json": map[string]any{"schema": map[string]string{"$ref": "#/components/schemas/User"}}}}},
			},
		},
	},
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// RunServer serves a users API. Any bearer token is accepted: the challenge is
// about what is persisted, not who calls.
//
// vulnerable: properties declared readOnly (id, role, verified, created_at) and
// properties unknown to the schema are persisted when sent on write, in spite
// of additionalProperties: false.
//
// fixed: readOnly properties are ignored and unknown properties rejected
// with 400.
func RunServer(port string, vulnerable bool) {
	var (
		mu     sync.Mutex
		nextID = 3
		users  = map[int]map[string]any{
			1: {"id": 1, "name": "John Doe", "email": "john@example.com", "role": "admin", "verified": true, "created_at": "2026-01-01T00:00:00Z"},
			2: {"id": 2, "name": "Jane Roe", "email": "jane@example.com", "role": "user", "verified": true, "created_at": "2026-01-02T00:00:00Z"},
		}
	)

	// apply copies the sent properties into user, honouring the mode.
	apply := func(w http.ResponseWriter, user, sent map[string]any) bool {
		for k, v := range sent {
			switch {
			case writableProperties[k]:
				user[k] = v
			case vulnerable:
				user[k] = v
			case readOnlyProperties[k]:
				// fixed: readOnly properties are ignored
			default:
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown property: " + k})
				return false
			}
		}
		return true
	}

	decode := func(w http.ResponseWriter, r *http.Request) (map[string]any, bool) {
		var sent map[string]any
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if json.Unmarshal(raw, &sent) != nil || sent == nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return nil, false
		}
		return sent, true
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/openapi.json", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, http.StatusOK, spec) })

	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		sent, ok := decode(w, r)
		if !ok {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		user := map[string]any{"id": nextID, "role": "user", "verified": false, "created_at": "2026-12-07T00:00:00Z"}
		if !apply(w, user, sent) {
			return
		}
		id, _ := user["id"].(float64)
		if vulnerable && id != 0 {
			// a client-chosen id wins, as with a naive ORM bind
			users[int(id)] = user
		} else {
			users[nextID] = user
		}
		nextID++
		writeJSON(w, http.StatusCreated, user)
	})

	mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/users/"))
		mu.Lock()
		defer mu.Unlock()
		user, found := users[id]
		if err != nil || !found {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
			return
		}
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, user)
		case http.MethodPatch, http.MethodPut:
			sent, ok := decode(w, r)
			if !ok {
				return
			}
			if !apply(w, user, sent) {
				return
			}
			writeJSON(w, http.StatusOK, user)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
