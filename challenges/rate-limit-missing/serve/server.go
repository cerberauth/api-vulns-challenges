package serve

import (
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	maxAttempts = 5
	window      = time.Minute
	maxLimit    = 100
	totalItems  = 1000
)

// limiter is a fixed-window counter per client and endpoint.
type limiter struct {
	mu      sync.Mutex
	entries map[string]*bucket
}

type bucket struct {
	count int
	start time.Time
}

func newLimiter() *limiter { return &limiter{entries: map[string]*bucket{}} }

// allow counts an attempt and reports whether it is within the limit, along
// with the seconds left before the window resets.
func (l *limiter) allow(key string) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	b, ok := l.entries[key]
	if !ok || now.Sub(b.start) >= window {
		b = &bucket{start: now}
		l.entries[key] = b
	}
	b.count++
	return b.count <= maxAttempts, int(window.Seconds() - now.Sub(b.start).Seconds())
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// RunServer serves an account API with sensitive endpoints:
//
//   - POST /login           {"username", "password"}
//   - POST /reset-password  {"email"}
//   - POST /verify-otp      {"code"}
//   - GET  /items?limit=    paginated list
//
// vulnerable: the sensitive endpoints never answer 429 and never lock out,
// and /items returns any page size.
//
// fixed: after a few attempts the sensitive endpoints answer 429 with a
// Retry-After header, and /items caps limit to 100.
func RunServer(port string, vulnerable bool) {
	rl := newLimiter()
	mux := http.NewServeMux()

	throttled := func(name string, handle func(map[string]any) (int, any)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			if !vulnerable {
				host, _, _ := net.SplitHostPort(r.RemoteAddr)
				if ok, retry := rl.allow(name + "|" + host); !ok {
					w.Header().Set("Retry-After", strconv.Itoa(retry))
					writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too many attempts"})
					return
				}
			}
			var body map[string]any
			raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			if json.Unmarshal(raw, &body) != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
				return
			}
			code, resp := handle(body)
			writeJSON(w, code, resp)
		}
	}

	mux.HandleFunc("/login", throttled("login", func(b map[string]any) (int, any) {
		if b["username"] == "alice" && b["password"] == "correct-horse" {
			return http.StatusOK, map[string]string{"token": "challenge-session-token"}
		}
		return http.StatusUnauthorized, map[string]string{"error": "invalid credentials"}
	}))
	mux.HandleFunc("/reset-password", throttled("reset", func(b map[string]any) (int, any) {
		// same answer whether or not the account exists
		return http.StatusAccepted, map[string]string{"status": "if the account exists, a reset email was sent"}
	}))
	mux.HandleFunc("/verify-otp", throttled("otp", func(b map[string]any) (int, any) {
		if b["code"] == "123456" {
			return http.StatusOK, map[string]string{"status": "verified"}
		}
		return http.StatusUnauthorized, map[string]string{"error": "invalid code"}
	}))

	mux.HandleFunc("/items", func(w http.ResponseWriter, r *http.Request) {
		limit := 10
		if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 {
			limit = v
		}
		if !vulnerable && limit > maxLimit {
			limit = maxLimit
		}
		limit = min(limit, totalItems)
		items := make([]map[string]any, 0, limit)
		for i := 1; i <= limit; i++ {
			items = append(items, map[string]any{"id": i, "name": "item-" + strconv.Itoa(i)})
		}
		writeJSON(w, http.StatusOK, items)
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
