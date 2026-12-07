package serve

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/cerberauth/api-vulns-challenges/common"
	"github.com/golang-jwt/jwt/v5"
)

// HMACSecret is the HS256 secret of the API.
const HMACSecret = "HrRTjeiKsE0oHEH1zslgk9kGa6PEDl6Q1eIqWw4DNlo"

var (
	// ECPrivateKeyPEM signs the ES256 tokens issued by the `jwt` command.
	//go:embed keys/ec_private_key.pem
	ECPrivateKeyPEM []byte
	//go:embed keys/ec_public_key.pem
	ecPublicKeyPEM []byte
)

const b64Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"

// decodeSignatureLoose is the lenient base64url decoder of the vulnerable
// mode: it ignores every character outside the base64url alphabet (newlines,
// spaces, '*', ...), maps the standard alphabet ('+' and '/') and tolerates
// padding, so many different strings decode to the same signature.
func decodeSignatureLoose(s string) ([]byte, error) {
	var clean strings.Builder
	for _, c := range s {
		switch {
		case strings.ContainsRune(b64Alphabet, c):
			clean.WriteRune(c)
		case c == '+':
			clean.WriteRune('-')
		case c == '/':
			clean.WriteRune('_')
		}
	}
	return base64.RawURLEncoding.DecodeString(clean.String())
}

// decodeSignatureStrict only accepts canonical unpadded base64url.
func decodeSignatureStrict(s string) ([]byte, error) {
	for _, c := range s {
		if !strings.ContainsRune(b64Alphabet, c) {
			return nil, errors.New("character outside base64url")
		}
	}
	return base64.RawURLEncoding.Strict().DecodeString(s)
}

// parseBER reads a BER SEQUENCE of two INTEGERs. Unlike DER it accepts
// long-form lengths that are not minimal and indefinite-looking padding in
// the integers.
func parseBER(b []byte) (r, s *big.Int, err error) {
	readLen := func(b []byte) (n int, rest []byte, err error) {
		if len(b) == 0 {
			return 0, nil, errors.New("truncated")
		}
		if b[0] < 0x80 {
			return int(b[0]), b[1:], nil
		}
		k := int(b[0] & 0x7f)
		if k == 0 || k > 4 || len(b) < 1+k {
			return 0, nil, errors.New("bad length")
		}
		for _, x := range b[1 : 1+k] {
			n = n<<8 | int(x)
		}
		return n, b[1+k:], nil
	}
	readInt := func(b []byte) (*big.Int, []byte, error) {
		if len(b) == 0 || b[0] != 0x02 {
			return nil, nil, errors.New("expected INTEGER")
		}
		n, rest, err := readLen(b[1:])
		if err != nil || n > len(rest) {
			return nil, nil, errors.New("bad INTEGER")
		}
		return new(big.Int).SetBytes(rest[:n]), rest[n:], nil
	}
	if len(b) == 0 || b[0] != 0x30 {
		return nil, nil, errors.New("expected SEQUENCE")
	}
	n, rest, err := readLen(b[1:])
	if err != nil || n > len(rest) {
		return nil, nil, errors.New("bad SEQUENCE")
	}
	rest = rest[:n]
	if r, rest, err = readInt(rest); err != nil {
		return nil, nil, err
	}
	if s, _, err = readInt(rest); err != nil {
		return nil, nil, err
	}
	return r, s, nil
}

func verifyES256(pub *ecdsa.PublicKey, signingInput string, sig []byte, vulnerable bool) bool {
	digest := sha256.Sum256([]byte(signingInput))
	n := elliptic.P256().Params().N

	if !vulnerable {
		// exactly r || s, 32 bytes each; ecdsa.Verify rejects r, s outside [1, n-1]
		if len(sig) != 64 {
			return false
		}
		return ecdsa.Verify(pub, digest[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:]))
	}

	var r, s *big.Int
	if len(sig) > 0 && sig[0] == 0x30 {
		var err error
		if r, s, err = parseBER(sig); err != nil { // BER encoded signature
			return false
		}
	} else {
		if len(sig) == 0 || len(sig)%2 != 0 {
			return false
		}
		half := len(sig) / 2 // oversized halves are accepted
		r, s = new(big.Int).SetBytes(sig[:half]), new(big.Int).SetBytes(sig[half:])
	}
	// r and s are reduced instead of range-checked: r + n verifies like r
	r, s = new(big.Int).Mod(r, n), new(big.Int).Mod(s, n)
	return ecdsa.Verify(pub, digest[:], r, s)
}

func verifyHS256(signingInput string, sig []byte, vulnerable bool) bool {
	mac := hmac.New(sha256.New, []byte(HMACSecret))
	mac.Write([]byte(signingInput))
	want := mac.Sum(nil)
	if !vulnerable {
		return len(sig) == len(want) && hmac.Equal(sig, want)
	}
	// flaw: only the bytes that were sent are compared, a truncated MAC passes
	return len(sig) > 0 && len(sig) <= len(want) && hmac.Equal(sig, want[:len(sig)])
}

// RunServer serves two JWT protected endpoints:
//
//   - GET /es256  ES256 token, the key is published at /public-key
//   - GET /hs256  HS256 token
//
// vulnerable: the signature is decoded with a lenient base64url decoder
// (characters outside the alphabet are ignored), an HMAC is compared on the
// bytes that were sent (a truncated MAC passes), and an ECDSA signature may be
// BER-encoded or have oversized r and s (reduced modulo the group order
// instead of being range-checked).
//
// fixed: canonical base64url, exact signature length and r, s in [1, n-1].
func RunServer(port string, vulnerable bool) {
	pub, err := jwt.ParseECPublicKeyFromPEM(ecPublicKeyPEM)
	if err != nil {
		log.Fatal(err)
	}

	verify := func(raw, alg string) bool {
		parts := strings.Split(raw, ".")
		if len(parts) != 3 {
			return false
		}
		decode := decodeSignatureStrict
		if vulnerable {
			decode = decodeSignatureLoose
		}
		sig, err := decode(parts[2])
		if err != nil {
			return false
		}
		input := parts[0] + "." + parts[1]

		claims := jwt.MapClaims{}
		// the header and claims are read without their signature, which is checked below
		token, _, err := jwt.NewParser().ParseUnverified(parts[0]+"."+parts[1]+".", claims)
		if err != nil || token.Header["alg"] != alg {
			return false
		}
		if exp, ok := claims["exp"].(float64); ok && time.Now().Unix() > int64(exp) {
			return false
		}

		if alg == "ES256" {
			return verifyES256(pub, input, sig, vulnerable)
		}
		return verifyHS256(input, sig, vulnerable)
	}

	handler := func(alg string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			raw, ok := common.ExtractBearerToken(r)
			if !ok {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if verify(raw, alg) {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			fmt.Println("token rejected")
			w.WriteHeader(http.StatusUnauthorized)
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/es256", handler("ES256"))
	mux.HandleFunc("/hs256", handler("HS256"))
	mux.HandleFunc("/public-key", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-pem-file")
		w.Write(ecPublicKeyPEM)
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, common.SecurityHeadersMiddleware(mux)))
}
