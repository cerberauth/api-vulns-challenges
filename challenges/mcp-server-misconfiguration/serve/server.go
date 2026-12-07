package serve

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

const (
	protocolVersion = "2025-06-18"
	accessToken     = "mcp-challenge-token"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

var tools = []map[string]any{
	{
		"name":        "get_weather",
		"description": "Get the current weather for a city.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"city": map[string]string{"type": "string"}}, "required": []string{"city"}},
	},
	{
		"name":        "read_file",
		"description": "Read a file from the server file system.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"path": map[string]string{"type": "string"}}, "required": []string{"path"}},
	},
	{
		"name":        "run_query",
		"description": "Run a SQL query against the production database.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"sql": map[string]string{"type": "string"}}, "required": []string{"sql"}},
	},
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func newSessionID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// RunServer serves a Streamable-HTTP MCP server on /mcp (JSON-RPC over POST,
// JSON responses).
//
// vulnerable: initialize and tools/list answer without credentials, a 401 (if
// any) carries no WWW-Authenticate header and no protected resource metadata
// is published, the Origin header is not validated (DNS rebinding) and a
// session id is accepted on its own, without the credential it was issued to.
//
// fixed: the server is OAuth protected (bearer token), a 401 points to the
// protected resource metadata (RFC 9728) in WWW-Authenticate, the Origin
// header is validated and a session is bound to the token that created it.
func RunServer(port string, vulnerable bool) {
	var (
		mu       sync.Mutex
		sessions = map[string]string{} // session id -> token it was issued to
	)
	allowedOrigins := map[string]bool{"http://localhost:" + port: true, "http://127.0.0.1:" + port: true}

	mux := http.NewServeMux()

	if !vulnerable {
		mux.HandleFunc("/.well-known/oauth-protected-resource", func(w http.ResponseWriter, r *http.Request) {
			base := "http://" + r.Host
			writeJSON(w, http.StatusOK, map[string]any{
				"resource":                 base + "/mcp",
				"authorization_servers":    []string{"https://auth.example.com"},
				"bearer_methods_supported": []string{"header"},
				"scopes_supported":         []string{"mcp:tools"},
			})
		})
	}

	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !vulnerable {
			// DNS rebinding protection: browsers send an Origin, it must be a local one
			if origin := r.Header.Get("Origin"); origin != "" {
				if u, err := url.Parse(origin); err != nil || !allowedOrigins[u.Scheme+"://"+u.Host] {
					writeJSON(w, http.StatusForbidden, map[string]string{"error": "origin not allowed"})
					return
				}
			}
			if token != accessToken {
				w.Header().Set("WWW-Authenticate", `Bearer resource_metadata="http://`+r.Host+`/.well-known/oauth-protected-resource"`)
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
				return
			}
		}

		var req rpcRequest
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if json.Unmarshal(raw, &req) != nil || req.JSONRPC != "2.0" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"jsonrpc": "2.0", "id": nil, "error": map[string]any{"code": -32700, "message": "Parse error"}})
			return
		}

		reply := func(result any) {
			writeJSON(w, http.StatusOK, map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
		}
		fail := func(code int, message string) {
			writeJSON(w, http.StatusOK, map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": code, "message": message}})
		}

		if req.Method == "initialize" {
			id := newSessionID()
			mu.Lock()
			sessions[id] = token
			mu.Unlock()
			w.Header().Set("Mcp-Session-Id", id)
			reply(map[string]any{
				"protocolVersion": protocolVersion,
				"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
				"serverInfo":      map[string]string{"name": "challenge-mcp-server", "version": "1.0.0"},
			})
			return
		}

		// every other request belongs to a session
		sid := r.Header.Get("Mcp-Session-Id")
		if !vulnerable {
			mu.Lock()
			owner, ok := sessions[sid]
			mu.Unlock()
			if sid == "" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing Mcp-Session-Id"})
				return
			}
			// the session is only valid for the credential it was issued to
			if !ok || owner != token {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown session"})
				return
			}
		}

		switch req.Method {
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
		case "ping":
			reply(map[string]any{})
		case "tools/list":
			reply(map[string]any{"tools": tools})
		case "tools/call":
			reply(map[string]any{"content": []map[string]string{{"type": "text", "text": "ok"}}, "isError": false})
		default:
			fail(-32601, "Method not found")
		}
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
