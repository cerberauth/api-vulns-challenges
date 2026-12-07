package serve

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/cerberauth/api-vulns-challenges/common"
	"github.com/golang-jwt/jwt/v5"
)

// Keys is the key set of the API, selected by the kid header. The sandbox key
// is handed out to every integrator, the prod key is secret.
var Keys = map[string]string{
	"prod":    "prod-secret-challenge-0123456789abcdef0123456789abcdef",
	"sandbox": "sandbox-secret",
}

type jwsSignature struct {
	Protected string         `json:"protected"`
	Header    map[string]any `json:"header"`
	Signature string         `json:"signature"`
}

// jwsJSON is a JWS in JSON serialization (RFC 7515 section 7.2), either
// flattened (protected / signature at the top level) or general (signatures).
type jwsJSON struct {
	Payload    string         `json:"payload"`
	Signatures []jwsSignature `json:"signatures"`
	jwsSignature
}

func sign(key, input string) []byte {
	m := hmac.New(sha256.New, []byte(key))
	m.Write([]byte(input))
	return m.Sum(nil)
}

// verifyJSON is the flawed JSON serialization verifier: a missing signature
// is treated as already verified, and a signature is checked against every
// key of the key set whatever the kid says.
func verifyJSON(raw string) (jwt.MapClaims, error) {
	var j jwsJSON
	if err := json.Unmarshal([]byte(raw), &j); err != nil {
		return nil, fmt.Errorf("invalid JWS JSON: %w", err)
	}
	sigs := j.Signatures
	if len(sigs) == 0 {
		sigs = []jwsSignature{j.jwsSignature}
	}
	payload, err := base64.RawURLEncoding.DecodeString(j.Payload)
	if err != nil {
		return nil, fmt.Errorf("invalid payload encoding")
	}
	var claims jwt.MapClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("invalid payload")
	}

	for _, s := range sigs {
		if s.Signature == "" {
			return claims, nil // flaw: nothing to verify, treated as verified
		}
		got, err := base64.RawURLEncoding.DecodeString(s.Signature)
		if err != nil {
			continue
		}
		for _, secret := range Keys { // flaw: every key, whatever the kid
			if hmac.Equal(got, sign(secret, s.Protected+"."+j.Payload)) {
				return claims, nil
			}
		}
	}
	return nil, fmt.Errorf("signature verification failed")
}

func verifyCompact(raw string) (jwt.MapClaims, error) {
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		secret, ok := Keys[kid]
		if !ok {
			return nil, fmt.Errorf("unknown kid")
		}
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	return claims, err
}

// RunServer serves an API protected by an HS256 bearer token.
//
//   - GET /me     any valid token
//   - GET /admin  a valid token with role=admin
//
// The endpoint takes a compact JWT, but when the vulnerable verifier is given
// a JSON object it also accepts it as a JWS in JSON serialization. That path
// returns the payload as verified when the signature is empty, and accepts a
// signature made by any key of the key set whatever the kid (so the sandbox
// key forges prod tokens).
//
// fixed: only the compact form is accepted and the key is selected by kid.
func RunServer(port string, vulnerable bool) {
	authenticate := func(w http.ResponseWriter, r *http.Request) (jwt.MapClaims, bool) {
		raw, ok := common.ExtractBearerToken(r)
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			return nil, false
		}
		var claims jwt.MapClaims
		var err error
		if vulnerable && strings.HasPrefix(strings.TrimSpace(raw), "{") {
			claims, err = verifyJSON(raw)
		} else {
			claims, err = verifyCompact(raw)
		}
		if err != nil {
			log.Println(err)
			w.WriteHeader(http.StatusUnauthorized)
			return nil, false
		}
		if exp, ok := claims["exp"].(float64); ok && time.Now().Unix() > int64(exp) {
			w.WriteHeader(http.StatusUnauthorized)
			return nil, false
		}
		return claims, true
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/me", func(w http.ResponseWriter, r *http.Request) {
		claims, ok := authenticate(w, r)
		if !ok {
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"sub": claims["sub"], "role": claims["role"]})
	})
	mux.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		claims, ok := authenticate(w, r)
		if !ok {
			return
		}
		if claims["role"] != "admin" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"secret":"admin data"}`))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := authenticate(w, r); ok {
			w.WriteHeader(http.StatusNoContent)
		}
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, common.SecurityHeadersMiddleware(mux)))
}
