package serve

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
)

type identity struct {
	User string
	Role string
}

// Static bearer tokens for the two users and the admin.
var tokens = map[string]identity{
	"token-user-a": {User: "a", Role: "user"},
	"token-user-b": {User: "b", Role: "user"},
	"token-admin":  {User: "admin", Role: "admin"},
}

type order struct {
	ID       string   `json:"id"`
	Owner    string   `json:"owner"`
	Item     string   `json:"item"`
	Public   bool     `json:"public"`
	SharedTo []string `json:"shared_with"`
}

var spec = map[string]any{
	"openapi": "3.0.3",
	"info":    map[string]any{"title": "Orders API", "version": "1.0.0"},
	"servers": []map[string]string{{"url": "http://localhost:8080"}},
	"components": map[string]any{
		"securitySchemes": map[string]any{"bearerAuth": map[string]string{"type": "http", "scheme": "bearer"}},
	},
	"security": []map[string]any{{"bearerAuth": []string{}}},
	"paths": map[string]any{
		"/orders/{id}": map[string]any{
			"parameters": []map[string]any{{"name": "id", "in": "path", "required": true, "schema": map[string]string{"type": "string", "example": "1"}}},
			"get":        map[string]any{"summary": "Read an order", "responses": map[string]any{"200": map[string]any{"description": "The order"}}},
			"put": map[string]any{
				"summary": "Update an order",
				"requestBody": map[string]any{"content": map[string]any{"application/json": map[string]any{
					"schema": map[string]any{"type": "object", "properties": map[string]any{"item": map[string]string{"type": "string"}}},
				}}},
				"responses": map[string]any{"200": map[string]any{"description": "The updated order"}},
			},
		},
		"/admin/users": map[string]any{
			"get": map[string]any{"summary": "List all users (admin)", "responses": map[string]any{"200": map[string]any{"description": "The users"}}},
		},
		"/admin/users/{id}/disable": map[string]any{
			"parameters": []map[string]any{{"name": "id", "in": "path", "required": true, "schema": map[string]string{"type": "string", "example": "b"}}},
			"post":       map[string]any{"summary": "Disable a user (admin)", "responses": map[string]any{"200": map[string]any{"description": "The user was disabled"}}},
		},
	},
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func (o order) readableBy(id identity) bool {
	if id.Role == "admin" || o.Owner == id.User || o.Public {
		return true
	}
	for _, u := range o.SharedTo {
		if u == id.User {
			return true
		}
	}
	return false
}

// RunServer serves an orders API with two users (a and b) and an admin,
// authenticated with the bearer tokens token-user-a, token-user-b and
// token-admin.
//
// Orders: 1 and 2 belong to a, 3 belongs to b, 4 belongs to a and is shared
// with b, 5 belongs to a and is public.
//
// vulnerable: any authenticated identity reads or updates any order (BOLA)
// and calls the admin functions (BFLA).
//
// fixed: ownership and role checks; shared and public orders stay readable.
func RunServer(port string, vulnerable bool) {
	var mu sync.Mutex
	orders := map[string]*order{
		"1": {ID: "1", Owner: "a", Item: "book"},
		"2": {ID: "2", Owner: "a", Item: "pen"},
		"3": {ID: "3", Owner: "b", Item: "laptop"},
		"4": {ID: "4", Owner: "a", Item: "gift", SharedTo: []string{"b"}},
		"5": {ID: "5", Owner: "a", Item: "catalog", Public: true},
	}

	authenticate := func(w http.ResponseWriter, r *http.Request) (identity, bool) {
		h := r.Header.Get("Authorization")
		id, ok := tokens[strings.TrimPrefix(h, "Bearer ")]
		if !strings.HasPrefix(h, "Bearer ") || !ok {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "authentication required"})
			return identity{}, false
		}
		return id, true
	}

	admin := func(next func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			id, ok := authenticate(w, r)
			if !ok {
				return
			}
			if !vulnerable && id.Role != "admin" {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "admin role required"})
				return
			}
			next(w, r)
		}
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/openapi.json", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, http.StatusOK, spec) })

	mux.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		id, ok := authenticate(w, r)
		if !ok {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		o, found := orders[strings.TrimPrefix(r.URL.Path, "/orders/")]
		if !found {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
			return
		}

		switch r.Method {
		case http.MethodGet:
			if !vulnerable && !o.readableBy(id) {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "not your order"})
				return
			}
			writeJSON(w, http.StatusOK, o)
		case http.MethodPut:
			// shared and public orders are read-only for everybody but the owner
			if !vulnerable && o.Owner != id.User && id.Role != "admin" {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "not your order"})
				return
			}
			var body struct {
				Item string `json:"item"`
			}
			raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			if json.Unmarshal(raw, &body) != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
				return
			}
			if body.Item != "" {
				o.Item = body.Item
			}
			writeJSON(w, http.StatusOK, o)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/admin/users", admin(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, []map[string]string{
			{"id": "a", "email": "a@example.com", "role": "user"},
			{"id": "b", "email": "b@example.com", "role": "user"},
			{"id": "admin", "email": "admin@example.com", "role": "admin"},
		})
	}))

	mux.HandleFunc("/admin/users/", admin(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/disable") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "disabled"})
	}))

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
