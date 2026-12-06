package serve

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// documentsPrefix is the Cloud Firestore REST path every document lives under:
// /v1/projects/{project}/databases/(default)/documents
const documentsMarker = "/databases/(default)/documents"

type document struct {
	Name       string                     `json:"name"`
	Fields     map[string]json.RawMessage `json:"fields"`
	CreateTime string                     `json:"createTime"`
	UpdateTime string                     `json:"updateTime"`
}

type store struct {
	mu   sync.Mutex
	docs map[string]map[string]json.RawMessage // relative path -> fields
}

func newStore() *store {
	s := &store{docs: map[string]map[string]json.RawMessage{}}
	s.docs["users/alice"] = fields(map[string]string{"displayName": "Alice", "email": "alice@example.com", "phone": "+15555550100", "role": "admin"})
	s.docs["users/bob"] = fields(map[string]string{"displayName": "Bob", "email": "bob@example.com", "phone": "+15555550101", "role": "user"})
	s.docs["orders/1001"] = fields(map[string]string{"owner": "alice", "total": "42.00", "status": "paid"})
	s.docs["config/app"] = fields(map[string]string{"maintenance": "false", "stripeSecretKey": "challenge-fake-payments-secret"})
	return s
}

func fields(values map[string]string) map[string]json.RawMessage {
	out := make(map[string]json.RawMessage, len(values))
	for k, v := range values {
		b, _ := json.Marshal(map[string]string{"stringValue": v})
		out[k] = b
	}
	return out
}

func randomID() string {
	b := make([]byte, 10)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// tokenUID returns the user id of the bearer ID token. The challenge does not
// verify the signature: it only stands in for Firebase's request.auth.
func tokenUID(r *http.Request) string {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return ""
	}
	parts := strings.Split(token, ".")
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

func writeError(w http.ResponseWriter, code int, status, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{"code": code, "message": message, "status": status},
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func denied(w http.ResponseWriter) {
	writeError(w, http.StatusForbidden, "PERMISSION_DENIED", "Missing or insufficient permissions.")
}

// allowed applies the security rules of each mode to a request on path
// (relative to the documents root).
//
// vulnerable: test-mode rules left in production —
//
//	match /{document=**} { allow read, write: if true; }
//
// fixed: each user can only read and write their own profile —
//
//	match /users/{userId} { allow read, write: if request.auth.uid == userId; }
func allowed(vulnerable bool, r *http.Request, path string) bool {
	if vulnerable {
		return true
	}
	uid := tokenUID(r)
	segments := strings.Split(path, "/")
	return uid != "" && len(segments) == 2 && segments[0] == "users" && segments[1] == uid
}

func RunServer(port string, vulnerable bool) {
	s := newStore()
	now := time.Now().UTC().Format(time.RFC3339Nano)

	toDoc := func(prefix, path string, f map[string]json.RawMessage) document {
		return document{Name: prefix + "/" + path, Fields: f, CreateTime: now, UpdateTime: now}
	}

	http.HandleFunc("/v1/projects/", func(w http.ResponseWriter, r *http.Request) {
		i := strings.Index(r.URL.Path, documentsMarker)
		if i < 0 {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "Not found.")
			return
		}
		root := strings.TrimPrefix(r.URL.Path[:i+len(documentsMarker)], "/v1/")
		rest := r.URL.Path[i+len(documentsMarker):]

		if rest == ":listCollectionIds" && r.Method == http.MethodPost {
			if !allowed(vulnerable, r, "") {
				denied(w)
				return
			}
			s.mu.Lock()
			seen := map[string]bool{}
			for p := range s.docs {
				seen[strings.SplitN(p, "/", 2)[0]] = true
			}
			s.mu.Unlock()
			ids := make([]string, 0, len(seen))
			for id := range seen {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			writeJSON(w, map[string]any{"collectionIds": ids})
			return
		}

		path := strings.Trim(rest, "/")
		if path == "" {
			writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Invalid resource path.")
			return
		}
		isCollection := len(strings.Split(path, "/"))%2 == 1
		if !allowed(vulnerable, r, path) {
			denied(w)
			return
		}

		s.mu.Lock()
		defer s.mu.Unlock()

		switch {
		case isCollection && r.Method == http.MethodGet:
			pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
			var paths []string
			for p := range s.docs {
				if strings.HasPrefix(p, path+"/") && !strings.Contains(strings.TrimPrefix(p, path+"/"), "/") {
					paths = append(paths, p)
				}
			}
			sort.Strings(paths)
			if pageSize > 0 && len(paths) > pageSize {
				paths = paths[:pageSize]
			}
			docs := make([]document, 0, len(paths))
			for _, p := range paths {
				docs = append(docs, toDoc(root, p, s.docs[p]))
			}
			if len(docs) == 0 {
				writeJSON(w, map[string]any{})
				return
			}
			writeJSON(w, map[string]any{"documents": docs})

		case isCollection && r.Method == http.MethodPost:
			var body struct {
				Fields map[string]json.RawMessage `json:"fields"`
			}
			raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			if err := json.Unmarshal(raw, &body); err != nil {
				writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Invalid JSON payload received.")
				return
			}
			id := r.URL.Query().Get("documentId")
			if id == "" {
				id = randomID()
			}
			p := path + "/" + id
			s.docs[p] = body.Fields
			writeJSON(w, toDoc(root, p, body.Fields))

		case !isCollection && r.Method == http.MethodGet:
			f, ok := s.docs[path]
			if !ok {
				writeError(w, http.StatusNotFound, "NOT_FOUND", "Document \""+root+"/"+path+"\" not found.")
				return
			}
			writeJSON(w, toDoc(root, path, f))

		case !isCollection && r.Method == http.MethodPatch:
			var body struct {
				Fields map[string]json.RawMessage `json:"fields"`
			}
			raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			if err := json.Unmarshal(raw, &body); err != nil {
				writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Invalid JSON payload received.")
				return
			}
			s.docs[path] = body.Fields
			writeJSON(w, toDoc(root, path, body.Fields))

		case !isCollection && r.Method == http.MethodDelete:
			delete(s.docs, path)
			writeJSON(w, map[string]any{})

		default:
			writeError(w, http.StatusMethodNotAllowed, "INVALID_ARGUMENT", "Method not allowed.")
		}
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
