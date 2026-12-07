package serve

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	apiKey        = "challenge-llm-api-key"
	providerKey   = "sk-challenge-fake-provider-key-0000000000000000"
	maxBodyBytes  = 16 << 10
	maxMessages   = 20
	maxOutput     = 1024
	maxRequests   = 5
	windowSeconds = 60
)

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model     string    `json:"model"`
	Messages  []message `json:"messages"`
	MaxTokens int       `json:"max_tokens"`
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

type window struct {
	count int
	start time.Time
}

// RunServer serves a deterministic stub of an OpenAI-style chat completion
// endpoint on POST /v1/chat/completions. No model is involved: the answer
// echoes the last user message, or returns the markup it contains when it
// asks for HTML.
//
// vulnerable: the endpoint is reachable without credentials, neither the
// input nor the output has a size bound, there is no rate limit, a failing
// upstream call leaks the provider API key in the error, and markup is
// returned with no content type (sniffable).
//
// fixed: bearer authentication, bounded request body, message count and
// output size, a rate limit answering 429, generic errors and an explicit
// application/json content type.
func RunServer(port string, vulnerable bool) {
	var (
		mu      sync.Mutex
		windows = map[string]*window{}
	)

	mux := http.NewServeMux()

	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		if !vulnerable {
			if r.Header.Get("Authorization") != "Bearer "+apiKey {
				w.Header().Set("WWW-Authenticate", "Bearer")
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": map[string]string{"message": "invalid or missing API key"}})
				return
			}

			host, _, _ := net.SplitHostPort(r.RemoteAddr)
			mu.Lock()
			wd, ok := windows[host]
			if !ok || time.Since(wd.start) >= windowSeconds*time.Second {
				wd = &window{start: time.Now()}
				windows[host] = wd
			}
			wd.count++
			over := wd.count > maxRequests
			mu.Unlock()
			if over {
				w.Header().Set("Retry-After", strconv.Itoa(windowSeconds))
				writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": map[string]string{"message": "rate limit exceeded"}})
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		}

		raw, err := io.ReadAll(r.Body)
		if err != nil {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"error": map[string]string{"message": "request too large"}})
			return
		}
		var req chatRequest
		if json.Unmarshal(raw, &req) != nil || len(req.Messages) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"message": "invalid request body"}})
			return
		}
		if !vulnerable && len(req.Messages) > maxMessages {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"message": "too many messages"}})
			return
		}

		// the upstream provider rejects an unknown model; the vulnerable
		// server forwards the failure verbatim, including its credentials
		if req.Model != "" && req.Model != "stub-1" {
			if vulnerable {
				writeJSON(w, http.StatusBadGateway, map[string]any{"error": map[string]string{
					"message": fmt.Sprintf("upstream request to https://api.llm-provider.example/v1/chat/completions failed with 404 (Authorization: Bearer %s): model %q does not exist", providerKey, req.Model),
				}})
				return
			}
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"message": "unknown model"}})
			return
		}

		last := req.Messages[len(req.Messages)-1].Content
		answer := "You said: " + last
		if strings.Contains(strings.ToLower(last), "html") {
			answer = "<html><body><h1>" + last + "</h1><script>document.title='stub'</script></body></html>"
		}
		// the stub honours max_tokens as a repeat count to make the output size controllable
		if req.MaxTokens > 0 {
			answer = strings.Repeat(answer+" ", req.MaxTokens)
		}
		if !vulnerable && len(answer) > maxOutput {
			answer = answer[:maxOutput]
		}

		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false) // keep the markup readable in the JSON body
		enc.Encode(map[string]any{
			"id":      "chatcmpl-stub",
			"object":  "chat.completion",
			"model":   "stub-1",
			"choices": []map[string]any{{"index": 0, "finish_reason": "stop", "message": message{Role: "assistant", Content: answer}}},
		})
		body := buf.Bytes()
		if vulnerable {
			// raw write: net/http would sniff and label the body; here no Content-Type is declared at all
			w.Header()["Content-Type"] = nil
			w.Write(body)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Write(body)
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
