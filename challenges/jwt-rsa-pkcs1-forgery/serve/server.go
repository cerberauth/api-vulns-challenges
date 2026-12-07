package serve

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/cerberauth/api-vulns-challenges/common"
	"github.com/golang-jwt/jwt/v5"
)

// RunServer serves an RS256 API publishing its key at /jwks.json.
//
// vulnerable: the public key has exponent 3 and the signature is checked by a
// custom verifier that does not check the padding bytes and ignores data
// after the digest, so a Bleichenbacher forged signature is accepted.
//
// fixed: standard strict PKCS#1 v1.5 verification (exact length and padding)
// and a key with exponent 65537.
func RunServer(port string, vulnerable bool) {
	pub, err := jwt.ParseRSAPublicKeyFromPEM(PublicKeyPEM)
	if err != nil {
		log.Fatal(err)
	}

	verify := func(raw string) bool {
		if !vulnerable {
			t, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) { return pub, nil }, jwt.WithValidMethods([]string{"RS256"}))
			return err == nil && t.Valid
		}

		parts := strings.Split(raw, ".")
		if len(parts) != 3 {
			return false
		}
		sig, err := base64.RawURLEncoding.DecodeString(parts[2])
		if err != nil {
			return false
		}
		if err := verifyLoose(parts[0]+"."+parts[1], sig); err != nil {
			fmt.Println(err)
			return false
		}
		claims := jwt.MapClaims{}
		if _, _, err := jwt.NewParser().ParseUnverified(raw, claims); err != nil {
			return false
		}
		if exp, ok := claims["exp"].(float64); ok && time.Now().Unix() > int64(exp) {
			return false
		}
		return true
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/jwks.json", func(w http.ResponseWriter, r *http.Request) {
		jwk := map[string]string{"kty": "RSA", "alg": "RS256", "use": "sig"}
		if vulnerable {
			jwk["kid"] = "e3"
			jwk["n"] = b64(E3Modulus().Bytes())
			jwk["e"] = b64(big.NewInt(3).Bytes())
		} else {
			jwk["kid"] = "std"
			jwk["n"] = b64(pub.N.Bytes())
			jwk["e"] = b64(big.NewInt(int64(pub.E)).Bytes())
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{jwk}})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		raw, ok := common.ExtractBearerToken(r)
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if verify(raw) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, common.SecurityHeadersMiddleware(mux)))
}
