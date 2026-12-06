package serve

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	trustedOrigin = "https://app.example.com"
	maxUploadSize = 5 << 20
)

type object struct {
	Name           string `json:"name"`
	Bucket         string `json:"bucket"`
	ContentType    string `json:"contentType"`
	Size           string `json:"size"`
	TimeCreated    string `json:"timeCreated"`
	DownloadTokens string `json:"downloadTokens"`
	data           []byte
}

type bucket struct {
	mu      sync.Mutex
	objects map[string]*object
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func newObject(bucketName, name, contentType string, data []byte) *object {
	return &object{
		Name:           name,
		Bucket:         bucketName,
		ContentType:    contentType,
		Size:           strconv.Itoa(len(data)),
		TimeCreated:    time.Now().UTC().Format(time.RFC3339Nano),
		DownloadTokens: randomHex(16),
		data:           data,
	}
}

// tokenUID returns the user id of the bearer ID token. The challenge does not
// verify the signature: it only stands in for Firebase's request.auth.
func tokenUID(r *http.Request) string {
	header := r.Header.Get("Authorization")
	token, ok := strings.CutPrefix(header, "Firebase ")
	if !ok {
		token, ok = strings.CutPrefix(header, "Bearer ")
	}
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

// allowed applies the storage rules of each mode to a request on the object
// name ("" for a listing).
//
// vulnerable: test-mode rules left in production —
//
//	match /{allPaths=**} { allow read, write: if true; }
//
// fixed: each user can only read and write their own images, under 5 MB —
//
//	match /users/{uid}/{file} {
//	  allow read: if request.auth.uid == uid;
//	  allow write: if request.auth.uid == uid
//	    && request.resource.size < 5 * 1024 * 1024
//	    && request.resource.contentType.matches('image/.*');
//	}
func allowed(vulnerable bool, r *http.Request, name string) bool {
	if vulnerable {
		return true
	}
	uid := tokenUID(r)
	segs := strings.Split(name, "/")
	return uid != "" && len(segs) == 3 && segs[0] == "users" && segs[1] == uid
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, map[string]any{"error": map[string]any{"code": code, "message": message}})
}

func RunServer(port string, vulnerable bool) {
	buckets := map[string]*bucket{}
	var mu sync.Mutex
	getBucket := func(name string) *bucket {
		mu.Lock()
		defer mu.Unlock()
		b, ok := buckets[name]
		if !ok {
			b = &bucket{objects: map[string]*object{}}
			b.objects["users/alice/avatar.png"] = newObject(name, "users/alice/avatar.png", "image/png", []byte("\x89PNG\r\n\x1a\n"))
			b.objects["invoices/2026-11.pdf"] = newObject(name, "invoices/2026-11.pdf", "application/pdf", []byte("%PDF-1.7 invoice"))
			b.objects["backups/users.csv"] = newObject(name, "backups/users.csv", "text/csv", []byte("email,phone\nalice@example.com,+15555550100\n"))
			buckets[name] = b
		}
		return b
	}

	http.HandleFunc("/v0/b/", func(w http.ResponseWriter, r *http.Request) {
		// /v0/b/{bucket}/o[/{object}]
		rest := strings.TrimPrefix(r.URL.EscapedPath(), "/v0/b/")
		bucketName, objPath, ok := strings.Cut(rest, "/o")
		if !ok || bucketName == "" {
			writeError(w, http.StatusNotFound, "Not Found.")
			return
		}
		name, err := url.PathUnescape(strings.TrimPrefix(objPath, "/"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid object name.")
			return
		}

		if r.Method == http.MethodOptions {
			origin := r.Header.Get("Origin")
			switch {
			case vulnerable && origin != "":
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Headers", "*")
			case origin == trustedOrigin:
				w.Header().Set("Access-Control-Allow-Origin", trustedOrigin)
				w.Header().Set("Access-Control-Allow-Headers", "authorization, content-type")
				w.Header().Set("Vary", "Origin")
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE")
			w.WriteHeader(http.StatusOK)
			return
		}

		b := getBucket(bucketName)
		b.mu.Lock()
		defer b.mu.Unlock()

		switch {
		case name == "" && r.Method == http.MethodGet:
			if !allowed(vulnerable, r, "") {
				writeError(w, http.StatusForbidden, "Permission denied.")
				return
			}
			names := make([]string, 0, len(b.objects))
			for n := range b.objects {
				if strings.HasPrefix(n, r.URL.Query().Get("prefix")) {
					names = append(names, n)
				}
			}
			sort.Strings(names)
			if max, _ := strconv.Atoi(r.URL.Query().Get("maxResults")); max > 0 && len(names) > max {
				names = names[:max]
			}
			items := make([]map[string]string, 0, len(names))
			for _, n := range names {
				items = append(items, map[string]string{"name": n, "bucket": bucketName})
			}
			writeJSON(w, http.StatusOK, map[string]any{"prefixes": []string{}, "items": items})

		case name == "" && r.Method == http.MethodPost:
			name = r.URL.Query().Get("name")
			if name == "" {
				writeError(w, http.StatusBadRequest, "Missing object name.")
				return
			}
			data, _ := io.ReadAll(io.LimitReader(r.Body, 50<<20))
			contentType := r.Header.Get("Content-Type")
			if !allowed(vulnerable, r, name) ||
				(!vulnerable && (len(data) >= maxUploadSize || !strings.HasPrefix(contentType, "image/"))) {
				writeError(w, http.StatusForbidden, "Permission denied.")
				return
			}
			obj := newObject(bucketName, name, contentType, data)
			b.objects[name] = obj
			writeJSON(w, http.StatusOK, obj)

		case r.Method == http.MethodGet:
			if !allowed(vulnerable, r, name) {
				writeError(w, http.StatusForbidden, "Permission denied.")
				return
			}
			obj, ok := b.objects[name]
			if !ok {
				writeError(w, http.StatusNotFound, "Not Found.")
				return
			}
			if r.URL.Query().Get("alt") == "media" {
				w.Header().Set("Content-Type", obj.ContentType)
				_, _ = w.Write(obj.data)
				return
			}
			writeJSON(w, http.StatusOK, obj)

		case r.Method == http.MethodDelete:
			if !allowed(vulnerable, r, name) {
				writeError(w, http.StatusForbidden, "Permission denied.")
				return
			}
			delete(b.objects, name)
			w.WriteHeader(http.StatusNoContent)

		default:
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		}
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
