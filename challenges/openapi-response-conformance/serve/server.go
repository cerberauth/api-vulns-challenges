package serve

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

func ref(name string) map[string]string {
	return map[string]string{"$ref": "#/components/schemas/" + name}
}

func jsonContent(schema any) map[string]any {
	return map[string]any{"application/json": map[string]any{"schema": schema}}
}

func resp(desc string, schema any) map[string]any {
	r := map[string]any{"description": desc}
	if schema != nil {
		r["content"] = jsonContent(schema)
	}
	return r
}

var spec = map[string]any{
	"openapi": "3.0.3",
	"info":    map[string]any{"title": "Catalog API", "version": "1.0.0"},
	"servers": []map[string]string{{"url": "http://localhost:8080"}},
	"components": map[string]any{
		"schemas": map[string]any{
			"Supplier": map[string]any{
				"type": "object", "additionalProperties": false, "required": []string{"name"},
				"properties": map[string]any{"name": map[string]string{"type": "string"}},
			},
			"Product": map[string]any{
				"type": "object", "additionalProperties": false, "required": []string{"id", "name", "price"},
				"properties": map[string]any{
					"id":       map[string]string{"type": "integer"},
					"name":     map[string]string{"type": "string"},
					"price":    map[string]string{"type": "number"},
					"supplier": ref("Supplier"),
				},
			},
			"Order": map[string]any{
				"type": "object", "additionalProperties": false, "required": []string{"id", "status", "total"},
				"properties": map[string]any{
					"id":     map[string]string{"type": "integer"},
					"status": map[string]string{"type": "string"},
					"total":  map[string]string{"type": "number"},
				},
			},
			"Account": map[string]any{
				"type": "object", "additionalProperties": false, "required": []string{"email", "password"},
				"properties": map[string]any{
					"id":       map[string]any{"type": "integer", "readOnly": true},
					"email":    map[string]string{"type": "string"},
					"password": map[string]any{"type": "string", "writeOnly": true},
				},
			},
			"Error": map[string]any{
				"type": "object", "additionalProperties": false, "required": []string{"error"},
				"properties": map[string]any{"error": map[string]string{"type": "string"}},
			},
		},
	},
	"paths": map[string]any{
		"/products": map[string]any{"get": map[string]any{"responses": map[string]any{
			"200": resp("The products", map[string]any{"type": "array", "items": ref("Product")}),
		}}},
		"/products/{id}": map[string]any{
			"parameters": []map[string]any{{"name": "id", "in": "path", "required": true, "schema": map[string]any{"type": "integer", "example": 1}}},
			"get": map[string]any{"responses": map[string]any{
				"200": resp("The product", ref("Product")),
				"404": resp("Not found", ref("Error")),
			}},
		},
		"/orders/{id}": map[string]any{
			"parameters": []map[string]any{{"name": "id", "in": "path", "required": true, "schema": map[string]any{"type": "integer", "example": 1}}},
			"get":        map[string]any{"responses": map[string]any{"200": resp("The order", ref("Order"))}},
		},
		"/health": map[string]any{"get": map[string]any{"responses": map[string]any{
			"200": resp("Health", map[string]any{"type": "object", "properties": map[string]any{"status": map[string]string{"type": "string"}}}),
		}}},
		"/accounts": map[string]any{"post": map[string]any{
			"requestBody": map[string]any{"required": true, "content": jsonContent(ref("Account"))},
			"responses":   map[string]any{"201": resp("The account", ref("Account"))},
		}},
	},
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// RunServer serves a catalog API described by /openapi.json.
//
// vulnerable: the responses deviate from the spec in several ways:
//   - undeclared properties, nested (supplier.tax_id) and in array items (cost_price)
//   - an undeclared status code (410 where the spec declares 404)
//   - an undeclared content type (text/html where the spec declares application/json)
//   - a missing required property (the order has no total)
//   - a writeOnly property returned (the account password)
//
// fixed: every response matches the spec.
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	mux.HandleFunc("/openapi.json", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, http.StatusOK, spec) })

	product := func(id int, name string, price float64) map[string]any {
		p := map[string]any{"id": id, "name": name, "price": price, "supplier": map[string]any{"name": "Acme"}}
		if vulnerable {
			p["cost_price"] = price / 2
			p["supplier"].(map[string]any)["tax_id"] = "FR12345678901"
		}
		return p
	}

	mux.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, []map[string]any{product(1, "book", 12.5), product(2, "pen", 1.2)})
	})

	mux.HandleFunc("/products/", func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimPrefix(r.URL.Path, "/products/") {
		case "1":
			writeJSON(w, http.StatusOK, product(1, "book", 12.5))
		case "2":
			writeJSON(w, http.StatusOK, product(2, "pen", 1.2))
		default:
			if vulnerable {
				writeJSON(w, http.StatusGone, map[string]string{"error": "product not found"})
				return
			}
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "product not found"})
		}
	})

	mux.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		order := map[string]any{"id": 1, "status": "shipped"}
		if !vulnerable {
			order["total"] = 13.7
		}
		writeJSON(w, http.StatusOK, order)
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if vulnerable {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, "<html><body>ok</body></html>")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/accounts", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var in struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if json.Unmarshal(raw, &in) != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}
		out := map[string]any{"id": 1, "email": in.Email}
		if vulnerable {
			out["password"] = in.Password
		}
		writeJSON(w, http.StatusCreated, out)
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
