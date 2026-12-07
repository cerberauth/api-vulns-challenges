package serve

import (
	"bytes"
	_ "embed"
	"fmt"
	"log"
	"net/http"

	"github.com/cerberauth/api-vulns-challenges/common"
	"github.com/golang-jwt/jwt/v5"
)

var (
	// PrivateKeyPEM signs the tokens issued by the `jwt` command.
	//go:embed keys/private_key.pem
	PrivateKeyPEM []byte
	// PublicKeyPEM is the published verification key.
	//go:embed keys/public_key.pem
	PublicKeyPEM []byte
)

// hmacSecrets returns the byte strings a verifier could end up using as an
// HMAC secret when it feeds the RSA public key to an HS256 verification, in
// the order they are tried.
//
// The PEM-armored form is the one the well-known HMAC confusion exploit
// uses, and this verifier refuses it: it checks that the secret does not
// start with a PEM header. The DER encodings (SubjectPublicKeyInfo and
// PKCS#1) carry the same key material without the armor and slip through.
func hmacSecrets(keyPEM []byte, spki, pkcs1 []byte) [][]byte {
	candidates := [][]byte{keyPEM, spki, pkcs1}
	var out [][]byte
	for _, c := range candidates {
		if bytes.HasPrefix(c, []byte("-----BEGIN")) {
			continue // PEM-armored keys are refused as HMAC secret
		}
		out = append(out, c)
	}
	return out
}

// RunServer serves an RS256 API.
//
// vulnerable: the verifier picks the algorithm from the token header. For an
// HS256 token it uses the public key as the HMAC secret, after refusing the
// PEM-armored form: the DER-encoded SPKI and PKCS#1 forms are not refused,
// so an HS256 token signed with the DER public key is accepted.
//
// fixed: only RS256 is accepted.
func RunServer(port string, vulnerable bool) {
	pub, err := jwt.ParseRSAPublicKeyFromPEM(PublicKeyPEM)
	if err != nil {
		log.Fatal(err)
	}
	spki, pkcs1 := derEncodings(pub)

	verifyRSA := func(raw string) bool {
		t, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) { return pub, nil }, jwt.WithValidMethods([]string{"RS256"}))
		return err == nil && t.Valid
	}

	verify := func(raw string) bool {
		if !vulnerable {
			return verifyRSA(raw)
		}
		// vulnerable: the algorithm comes from the (unverified) header
		unverified, _, err := jwt.NewParser().ParseUnverified(raw, jwt.MapClaims{})
		if err != nil {
			return false
		}
		alg, _ := unverified.Header["alg"].(string)
		switch alg {
		case "RS256":
			return verifyRSA(raw)
		case "HS256", "HS384", "HS512":
			for _, secret := range hmacSecrets(PublicKeyPEM, spki, pkcs1) {
				t, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) { return secret, nil }, jwt.WithValidMethods([]string{alg}))
				if err == nil && t.Valid {
					return true
				}
			}
		}
		return false
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/public-key", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-pem-file")
		w.Write(PublicKeyPEM)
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
		fmt.Println("token rejected")
		w.WriteHeader(http.StatusUnauthorized)
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, common.SecurityHeadersMiddleware(mux)))
}
