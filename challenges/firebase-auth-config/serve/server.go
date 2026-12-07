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
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	projectID = "demo-project"
	// SeedEmail and SeedPassword are the account the challenge starts with,
	// standing in for an account the tester controls.
	SeedEmail    = "alice@example.com"
	SeedPassword = "Correct-Horse-Battery-9"

	maxFailedSignIns = 3
)

// authorizedDomains is the fixed mode's redirect allowlist.
var authorizedDomains = []string{"localhost", "app.example.com"}

type account struct {
	uid        string
	email      string
	password   string
	validSince int64 // refresh tokens issued before are revoked (fixed mode)
	failed     int
}

type refreshToken struct {
	uid    string
	issued int64
}

type server struct {
	vulnerable bool

	mu       sync.Mutex
	accounts map[string]*account // by uid
	byEmail  map[string]*account
	refresh  map[string]refreshToken
	now      func() int64
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError answers in the Identity Toolkit error format.
func writeError(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, map[string]any{"error": map[string]any{
		"code": code, "message": message,
		"errors": []map[string]string{{"message": message, "domain": "global", "reason": "invalid"}},
	}})
}

// idToken builds a Firebase-shaped ID token. The signature is not valid: the
// challenge only needs the claims to be readable.
func idToken(acc *account, provider string) string {
	now := time.Now().Unix()
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "challenge", "typ": "JWT"})
	claims := map[string]any{
		"iss": "https://securetoken.google.com/" + projectID, "aud": projectID,
		"auth_time": now, "user_id": acc.uid, "sub": acc.uid, "iat": now, "exp": now + 3600,
		"firebase": map[string]any{"identities": map[string]any{}, "sign_in_provider": provider},
	}
	if acc.email != "" {
		claims["email"] = acc.email
		claims["email_verified"] = false
	}
	payload, _ := json.Marshal(claims)
	enc := base64.RawURLEncoding
	return enc.EncodeToString(header) + "." + enc.EncodeToString(payload) + "." + enc.EncodeToString([]byte(randomHex(32)))
}

func tokenUID(token string) string {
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
	}
	_ = json.Unmarshal(payload, &claims)
	return claims.UserID
}

// strongPassword is the fixed mode's password policy: at least 12 characters
// with upper case, lower case and a digit.
func strongPassword(p string) bool {
	var upper, lower, digit bool
	for _, r := range p {
		switch {
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsLower(r):
			lower = true
		case unicode.IsDigit(r):
			digit = true
		}
	}
	return len(p) >= 12 && upper && lower && digit
}

func (s *server) session(acc *account, provider string) map[string]any {
	rt := randomHex(32)
	s.refresh[rt] = refreshToken{uid: acc.uid, issued: s.now()}
	out := map[string]any{
		"kind": "identitytoolkit#SignupNewUserResponse", "idToken": idToken(acc, provider),
		"refreshToken": rt, "expiresIn": "3600", "localId": acc.uid,
	}
	if acc.email != "" {
		out["email"] = acc.email
	}
	return out
}

func (s *server) signUp(w http.ResponseWriter, body map[string]any) {
	email, _ := body["email"].(string)
	password, _ := body["password"].(string)
	if email == "" {
		// Anonymous sign-up.
		if !s.vulnerable {
			writeError(w, http.StatusBadRequest, "ADMIN_ONLY_OPERATION")
			return
		}
		acc := &account{uid: randomHex(14)}
		s.accounts[acc.uid] = acc
		writeJSON(w, http.StatusOK, s.session(acc, "anonymous"))
		return
	}
	if _, exists := s.byEmail[strings.ToLower(email)]; exists {
		writeError(w, http.StatusBadRequest, "EMAIL_EXISTS")
		return
	}
	if !s.vulnerable && !strongPassword(password) {
		writeError(w, http.StatusBadRequest, "PASSWORD_DOES_NOT_MEET_REQUIREMENTS : Missing password requirements: [Password must contain at least 12 characters, Password must contain an upper case character, Password must contain a numeric character]")
		return
	}
	if len(password) < 6 {
		writeError(w, http.StatusBadRequest, "WEAK_PASSWORD : Password should be at least 6 characters")
		return
	}
	acc := &account{uid: randomHex(14), email: strings.ToLower(email), password: password}
	s.accounts[acc.uid] = acc
	s.byEmail[acc.email] = acc
	writeJSON(w, http.StatusOK, s.session(acc, "password"))
}

func (s *server) signInWithPassword(w http.ResponseWriter, body map[string]any) {
	email, _ := body["email"].(string)
	password, _ := body["password"].(string)
	acc, ok := s.byEmail[strings.ToLower(email)]
	if !s.vulnerable {
		// Email enumeration protection, and brute-force throttling of wrong
		// passwords per account.
		if ok && acc.password == password {
			writeJSON(w, http.StatusOK, s.session(acc, "password"))
			return
		}
		if ok {
			acc.failed++
			if acc.failed > maxFailedSignIns {
				writeError(w, http.StatusBadRequest, "TOO_MANY_ATTEMPTS_TRY_LATER : Access to this account has been temporarily disabled due to many failed login attempts.")
				return
			}
		}
		writeError(w, http.StatusBadRequest, "INVALID_LOGIN_CREDENTIALS")
		return
	}
	switch {
	case !ok:
		writeError(w, http.StatusBadRequest, "EMAIL_NOT_FOUND")
	case acc.password != password:
		writeError(w, http.StatusBadRequest, "INVALID_PASSWORD")
	default:
		writeJSON(w, http.StatusOK, s.session(acc, "password"))
	}
}

func (s *server) createAuthURI(w http.ResponseWriter, body map[string]any) {
	identifier, _ := body["identifier"].(string)
	continueURI, _ := body["continueUri"].(string)
	if !s.vulnerable {
		u, err := url.Parse(continueURI)
		allowed := false
		for _, d := range authorizedDomains {
			if err == nil && u.Hostname() == d {
				allowed = true
			}
		}
		if !allowed {
			writeError(w, http.StatusBadRequest, "UNAUTHORIZED_DOMAIN : Domain not allowlisted by project")
			return
		}
		// Email enumeration protection: nothing about the identifier is disclosed.
		writeJSON(w, http.StatusOK, map[string]any{"kind": "identitytoolkit#CreateAuthUriResponse", "sessionId": randomHex(16)})
		return
	}
	_, registered := s.byEmail[strings.ToLower(identifier)]
	out := map[string]any{
		"kind": "identitytoolkit#CreateAuthUriResponse", "registered": registered,
		"allProviders": []string{"password", "google.com"}, "sessionId": randomHex(16),
	}
	if registered {
		out["signinMethods"] = []string{"password"}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) update(w http.ResponseWriter, body map[string]any) {
	token, _ := body["idToken"].(string)
	acc, ok := s.accounts[tokenUID(token)]
	if !ok {
		writeError(w, http.StatusBadRequest, "INVALID_ID_TOKEN")
		return
	}
	if password, _ := body["password"].(string); password != "" {
		if !s.vulnerable && !strongPassword(password) {
			writeError(w, http.StatusBadRequest, "PASSWORD_DOES_NOT_MEET_REQUIREMENTS")
			return
		}
		acc.password = password
		// Fixed: changing the password revokes every refresh token issued before.
		acc.validSince = s.now()
	}
	writeJSON(w, http.StatusOK, s.session(acc, "password"))
}

func (s *server) delete(w http.ResponseWriter, body map[string]any) {
	token, _ := body["idToken"].(string)
	acc, ok := s.accounts[tokenUID(token)]
	if !ok {
		writeError(w, http.StatusBadRequest, "INVALID_ID_TOKEN")
		return
	}
	delete(s.accounts, acc.uid)
	if acc.email != "" && acc.email != SeedEmail {
		delete(s.byEmail, acc.email)
	}
	writeJSON(w, http.StatusOK, map[string]string{"kind": "identitytoolkit#DeleteAccountResponse"})
}

func (s *server) token(w http.ResponseWriter, raw []byte) {
	var refresh string
	var body map[string]any
	if json.Unmarshal(raw, &body) == nil {
		refresh, _ = body["refresh_token"].(string)
	} else if form, err := url.ParseQuery(string(raw)); err == nil {
		refresh = form.Get("refresh_token")
	}
	rt, ok := s.refresh[refresh]
	acc, exists := s.accounts[rt.uid]
	if !ok || !exists {
		writeError(w, http.StatusBadRequest, "INVALID_REFRESH_TOKEN")
		return
	}
	if !s.vulnerable && rt.issued < acc.validSince {
		writeError(w, http.StatusBadRequest, "TOKEN_EXPIRED")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": idToken(acc, "password"), "id_token": idToken(acc, "password"),
		"expires_in": "3600", "token_type": "Bearer", "refresh_token": refresh,
		"user_id": acc.uid, "project_id": projectID,
	})
}

func RunServer(port string, vulnerable bool) {
	var clock int64
	s := &server{
		vulnerable: vulnerable,
		accounts:   map[string]*account{},
		byEmail:    map[string]*account{},
		refresh:    map[string]refreshToken{},
		// A logical clock: every token issue or password change is a tick, so
		// "issued before the password change" is exact.
		now: func() int64 { clock++; return clock },
	}
	seed := &account{uid: "alice", email: SeedEmail, password: SeedPassword}
	s.accounts[seed.uid] = seed
	s.byEmail[seed.email] = seed

	handle := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED")
			return
		}
		if r.URL.Query().Get("key") == "" {
			writeError(w, http.StatusForbidden, "API key not valid. Please pass a valid API key.")
			return
		}
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))

		s.mu.Lock()
		defer s.mu.Unlock()

		if r.URL.Path == "/v1/token" {
			s.token(w, raw)
			return
		}
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_JSON")
			return
		}
		switch strings.TrimPrefix(r.URL.Path, "/v1/accounts:") {
		case "signUp":
			s.signUp(w, body)
		case "signInWithPassword":
			s.signInWithPassword(w, body)
		case "createAuthUri":
			s.createAuthURI(w, body)
		case "update":
			s.update(w, body)
		case "delete":
			s.delete(w, body)
		default:
			writeError(w, http.StatusNotFound, "NOT_FOUND")
		}
	}
	http.HandleFunc("/v1/", handle)

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
