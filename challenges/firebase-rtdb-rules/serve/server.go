package serve

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
)

// tree is the in-memory Realtime Database: a JSON tree addressed by
// slash-separated paths.
type tree struct {
	mu   sync.Mutex
	root map[string]any
}

func newTree() *tree {
	return &tree{root: map[string]any{
		"users": map[string]any{
			"alice": map[string]any{"name": "Alice", "email": "alice@example.com", "phone": "+15555550100", "isAdmin": true},
			"bob":   map[string]any{"name": "Bob", "email": "bob@example.com", "phone": "+15555550101", "isAdmin": false},
		},
		"messages": map[string]any{
			"m1": map[string]any{"from": "alice", "to": "bob", "text": "hi"},
		},
		"config": map[string]any{"maintenance": false},
	}}
}

func split(path string) []string {
	path = strings.Trim(path, "/")
	if path == "" {
		return nil
	}
	return strings.Split(path, "/")
}

func (t *tree) get(path string) (any, bool) {
	var node any = t.root
	for _, seg := range split(path) {
		m, ok := node.(map[string]any)
		if !ok {
			return nil, false
		}
		if node, ok = m[seg]; !ok {
			return nil, false
		}
	}
	return node, true
}

func (t *tree) set(path string, value any) {
	segs := split(path)
	if len(segs) == 0 {
		if m, ok := value.(map[string]any); ok {
			t.root = m
		}
		return
	}
	node := t.root
	for _, seg := range segs[:len(segs)-1] {
		child, ok := node[seg].(map[string]any)
		if !ok {
			child = map[string]any{}
			node[seg] = child
		}
		node = child
	}
	if value == nil {
		delete(node, segs[len(segs)-1])
		return
	}
	node[segs[len(segs)-1]] = value
}

// authUID returns the user id of the ?auth= ID token. The challenge does not
// verify the signature: it only stands in for Firebase's auth variable.
func authUID(r *http.Request) string {
	parts := strings.Split(r.URL.Query().Get("auth"), ".")
	if len(parts) != 3 {
		return ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var claims struct {
		UserID string `json:"user_id"`
		Sub    string `json:"sub"`
	}
	if json.Unmarshal(payload, &claims) != nil {
		return ""
	}
	if claims.UserID != "" {
		return claims.UserID
	}
	return claims.Sub
}

// allowed applies the database rules of each mode to a request on path.
//
// vulnerable: test-mode rules left in production —
//
//	{ "rules": { ".read": true, ".write": true } }
//
// fixed: each user can only read and write their own node, validated —
//
//	{ "rules": { "users": { "$uid": {
//	    ".read": "auth.uid === $uid", ".write": "auth.uid === $uid",
//	    ".validate": "newData.hasChildren(['name'])" } } } }
func allowed(vulnerable bool, r *http.Request, path string) bool {
	if vulnerable {
		return true
	}
	uid := authUID(r)
	segs := split(path)
	return uid != "" && len(segs) >= 2 && segs[0] == "users" && segs[1] == uid
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func shallow(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	out := make(map[string]any, len(m))
	for k := range m {
		out[k] = true
	}
	return out
}

func RunServer(port string, vulnerable bool) {
	t := newTree()
	pushed := 0

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, ".json") {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "404 Not Found"})
			return
		}
		path := strings.TrimSuffix(strings.TrimSuffix(r.URL.Path, ".json"), "/")
		if !allowed(vulnerable, r, path) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Permission denied"})
			return
		}

		t.mu.Lock()
		defer t.mu.Unlock()

		switch r.Method {
		case http.MethodGet:
			v, ok := t.get(path)
			if !ok {
				writeJSON(w, http.StatusOK, nil)
				return
			}
			q := r.URL.Query()
			if orderBy := q.Get("orderBy"); orderBy != "" && orderBy != `"$key"` {
				// No .indexOn in either mode's rules.
				writeJSON(w, http.StatusBadRequest, map[string]string{
					"error": "Index not defined, add \".indexOn\": " + orderBy + ", for path \"" + path + "\", to the rules",
				})
				return
			}
			if q.Get("shallow") == "true" {
				v = shallow(v)
			}
			writeJSON(w, http.StatusOK, v)

		case http.MethodPut, http.MethodPatch, http.MethodPost:
			raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			var v any
			if err := json.Unmarshal(raw, &v); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid data; couldn't parse JSON object, array, or value."})
				return
			}
			if !vulnerable {
				m, ok := v.(map[string]any)
				if _, hasName := m["name"]; !ok || !hasName {
					writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Permission denied"})
					return
				}
			}
			switch r.Method {
			case http.MethodPost:
				pushed++
				name := fmt.Sprintf("-Nchallenge%08d", pushed)
				t.set(path+"/"+name, v)
				writeJSON(w, http.StatusOK, map[string]string{"name": name})
				return
			case http.MethodPatch:
				if m, ok := v.(map[string]any); ok {
					for k, child := range m {
						t.set(path+"/"+k, child)
					}
				}
			default:
				t.set(path, v)
			}
			writeJSON(w, http.StatusOK, v)

		case http.MethodDelete:
			t.set(path, nil)
			writeJSON(w, http.StatusOK, nil)

		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		}
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
