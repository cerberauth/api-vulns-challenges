package serve

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
)

// Secret is the shared HMAC secret between the payment provider and the
// receiver.
const Secret = "whsec_challenge_shared_secret_0123456789"

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func sign(secret string, body []byte) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

// verifyVulnerable is the flawed check:
//
//   - the check is skipped when the X-Signature header is absent or empty
//   - a signature of another length is accepted, only the bytes that were sent
//     are compared
//   - an empty secret is accepted as HMAC key (what an empty key signs verifies)
func verifyVulnerable(secret string, body []byte, signature string) bool {
	if signature == "" {
		return true
	}
	// the receiver falls back to an empty key when the secret is unset, and
	// keeps accepting what that key signs
	for _, key := range []string{secret, ""} {
		expected := sign(key, body)
		if len(signature) <= len(expected) && hmac.Equal([]byte(signature), []byte(expected[:len(signature)])) {
			return true
		}
	}
	return false
}

// verifyStrict rejects a missing, empty, truncated or wrong signature and
// compares in constant time against the configured secret.
func verifyStrict(secret string, body []byte, signature string) bool {
	if secret == "" || signature == "" {
		return false
	}
	expected := sign(secret, body)
	return len(signature) == len(expected) && subtle.ConstantTimeCompare([]byte(signature), []byte(expected)) == 1
}

// RunServer serves a payment webhook receiver: POST /webhooks/payments verifies
// an X-Signature header holding the hex HMAC-SHA256 of the raw body.
//
// vulnerable: the check is skipped when the header is absent or empty, a
// signature of another length is accepted (a truncated one passes) and an
// empty secret is accepted as the HMAC key.
//
// fixed: a missing, empty, truncated or wrong signature gets 401 and the
// comparison is constant time against the configured secret.
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	mux.HandleFunc("/webhooks/payments", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		signature := strings.TrimSpace(r.Header.Get("X-Signature"))

		ok := verifyStrict(Secret, body, signature)
		if vulnerable {
			ok = verifyVulnerable(Secret, body, signature)
		}
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid signature"})
			return
		}

		var event struct {
			Type   string `json:"type"`
			Amount int    `json:"amount"`
		}
		if json.Unmarshal(body, &event) != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid event"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "type": event.Type, "amount": event.Amount})
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
