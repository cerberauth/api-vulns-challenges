package serve

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// ECPrivateKeyPEM is the P-256 decryption key of the API.
//
//go:embed keys/ec_private_key.pem
var ECPrivateKeyPEM []byte

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func unb64(s string) ([]byte, error) { return base64.RawURLEncoding.DecodeString(s) }

type epk struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

type jweHeader struct {
	Alg string `json:"alg"`
	Enc string `json:"enc"`
	EPK epk    `json:"epk"`
}

// Errors the server reports. errInvalidCurve is the distinct error of the
// vulnerable mode: it tells an attacker the epk was off the curve.
var (
	errInvalidJWE   = errors.New("invalid JWE")
	errTag          = errors.New("decryption failed: authentication tag mismatch")
	errInvalidCurve = errors.New("decryption failed: epk is not a point of P-256")
)

// concatKDF is the Concat KDF of RFC 7518 section 4.6.2 for a 128-bit key
// (enc A128GCM, no apu / apv).
func concatKDF(z []byte) []byte {
	enc := "A128GCM"
	other := make([]byte, 0, 64)
	other = binary.BigEndian.AppendUint32(other, uint32(len(enc)))
	other = append(other, enc...)
	other = binary.BigEndian.AppendUint32(other, 0) // apu
	other = binary.BigEndian.AppendUint32(other, 0) // apv
	other = binary.BigEndian.AppendUint32(other, 128)
	h := sha256.New()
	h.Write([]byte{0, 0, 0, 1})
	h.Write(z)
	h.Write(other)
	return h.Sum(nil)[:16]
}

func deriveCEK(d *big.Int, x, y *big.Int) []byte {
	shared := scalarMult(&point{x, y}, d)
	if shared == nil {
		return concatKDF(make([]byte, 32))
	}
	return concatKDF(shared.x.FillBytes(make([]byte, 32)))
}

// Encrypt produces a compact JWE (ECDH-ES, A128GCM) for the public key.
func Encrypt(pub *ecdsa.PublicKey, plaintext []byte) (string, error) {
	eph, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", err
	}
	header, _ := json.Marshal(jweHeader{Alg: "ECDH-ES", Enc: "A128GCM", EPK: epk{
		Kty: "EC", Crv: "P-256",
		X: b64(eph.X.FillBytes(make([]byte, 32))), Y: b64(eph.Y.FillBytes(make([]byte, 32))),
	}})
	cek := deriveCEK(eph.D, pub.X, pub.Y)
	block, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(block)
	iv := make([]byte, gcm.NonceSize())
	rand.Read(iv)
	protected := b64(header)
	sealed := gcm.Seal(nil, iv, plaintext, []byte(protected))
	ct, tag := sealed[:len(sealed)-gcm.Overhead()], sealed[len(sealed)-gcm.Overhead():]
	return strings.Join([]string{protected, "", b64(iv), b64(ct), b64(tag)}, "."), nil
}

// Decrypt decrypts a compact JWE.
//
// vulnerable: the epk is never checked to lie on the curve, an off-curve epk
// is reported with a distinct error, and the tag is compared on the bytes
// that were sent (a truncated tag passes).
//
// fixed: the epk is validated (and rejected with the same generic error as any
// other failure) and the full tag is compared in constant time.
func Decrypt(key *ecdsa.PrivateKey, token string, vulnerable bool) ([]byte, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 5 || parts[1] != "" {
		return nil, errInvalidJWE
	}
	rawHeader, err := unb64(parts[0])
	if err != nil {
		return nil, errInvalidJWE
	}
	var h jweHeader
	if json.Unmarshal(rawHeader, &h) != nil || h.Alg != "ECDH-ES" || h.Enc != "A128GCM" || h.EPK.Crv != "P-256" {
		return nil, errInvalidJWE
	}
	xb, err1 := unb64(h.EPK.X)
	yb, err2 := unb64(h.EPK.Y)
	iv, err3 := unb64(parts[2])
	ct, err4 := unb64(parts[3])
	tag, err5 := unb64(parts[4])
	if err := errors.Join(err1, err2, err3, err4, err5); err != nil || len(iv) != 12 {
		return nil, errInvalidJWE
	}
	x, y := new(big.Int).SetBytes(xb), new(big.Int).SetBytes(yb)

	valid := onCurve(x, y)
	if !vulnerable && !valid {
		return nil, errInvalidJWE
	}

	block, _ := aes.NewCipher(deriveCEK(key.D, x, y))
	gcm, _ := cipher.NewGCM(block)
	aad := []byte(parts[0])

	if !vulnerable {
		plain, err := gcm.Open(nil, iv, append(append([]byte{}, ct...), tag...), aad)
		if err != nil {
			return nil, errInvalidJWE
		}
		return plain, nil
	}

	// vulnerable: decrypt with the counter mode, recompute the tag over what
	// came out and compare it on the bytes that were sent
	ctr := cipher.NewCTR(block, append(append([]byte{}, iv...), 0, 0, 0, 2))
	plain := make([]byte, len(ct))
	ctr.XORKeyStream(plain, ct)
	sealed := gcm.Seal(nil, iv, plain, aad)
	expected := sealed[len(sealed)-gcm.Overhead():]
	if len(tag) == 0 || len(tag) > len(expected) || subtle.ConstantTimeCompare(tag, expected[:len(tag)]) != 1 {
		if !valid {
			return nil, errInvalidCurve
		}
		return nil, errTag
	}
	return plain, nil
}

// PublicJWK returns the public key as a JWK.
func PublicJWK(pub *ecdsa.PublicKey) map[string]string {
	return map[string]string{
		"kty": "EC", "crv": "P-256", "use": "enc", "alg": "ECDH-ES", "kid": "enc-1",
		"x": b64(pub.X.FillBytes(make([]byte, 32))), "y": b64(pub.Y.FillBytes(make([]byte, 32))),
	}
}

// LoadKey parses the embedded private key.
func LoadKey() (*ecdsa.PrivateKey, error) {
	k, err := jwt.ParseECPrivateKeyFromPEM(ECPrivateKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("loading key: %w", err)
	}
	return k, nil
}
