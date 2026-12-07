package serve

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

var (
	// PrivateKeyPEM is the 2048-bit, e=65537 key used in fixed mode.
	//go:embed keys/private_key.pem
	PrivateKeyPEM []byte
	// PublicKeyPEM is its public half.
	//go:embed keys/public_key.pem
	PublicKeyPEM []byte

	//go:embed keys/e3_n.hex
	e3NHex string
	//go:embed keys/e3_d.hex
	e3DHex string
)

// sha256DigestInfo is the DER DigestInfo prefix of a SHA-256 digest
// (RFC 8017 section 9.2, note 1).
var sha256DigestInfo = []byte{0x30, 0x31, 0x30, 0x0d, 0x06, 0x09, 0x60, 0x86, 0x48, 0x01, 0x65, 0x03, 0x04, 0x02, 0x01, 0x05, 0x00, 0x04, 0x20}

const modulusBytes = 256

func bigFromHex(s string) *big.Int {
	n, ok := new(big.Int).SetString(strings.TrimSpace(s), 16)
	if !ok {
		panic("invalid key material")
	}
	return n
}

// E3Modulus is the modulus of the weak key, whose public exponent is 3.
func E3Modulus() *big.Int { return bigFromHex(e3NHex) }

// SignE3 signs a JWS signing input with RSASSA-PKCS1-v1_5 / SHA-256 using
// the weak e=3 key.
func SignE3(signingInput string) []byte {
	sum := sha256.Sum256([]byte(signingInput))
	em := make([]byte, modulusBytes)
	em[1] = 0x01
	tail := len(sha256DigestInfo) + len(sum)
	for i := 2; i < modulusBytes-tail-1; i++ {
		em[i] = 0xff
	}
	copy(em[modulusBytes-tail:], sha256DigestInfo)
	copy(em[modulusBytes-len(sum):], sum[:])
	sig := new(big.Int).Exp(new(big.Int).SetBytes(em), bigFromHex(e3DHex), E3Modulus())
	return sig.FillBytes(make([]byte, modulusBytes))
}

// IssueE3Token returns an RS256 token signed with the weak e=3 key.
func IssueE3Token(claims jwt.MapClaims) (string, error) {
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT", "kid": "e3"})
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	input := b64(header) + "." + b64(payload)
	return input + "." + b64(SignE3(input)), nil
}

// verifyLoose is the custom PKCS#1 v1.5 verifier of the vulnerable mode. It
// computes sig^3 mod n, then:
//
//   - skips any run of 0xff bytes without requiring that they fill the block
//     (the padding length and content are not checked)
//   - reads the DigestInfo and the digest and ignores whatever follows
//
// which is what Bleichenbacher's low-exponent signature forgery needs.
func verifyLoose(signingInput string, sig []byte) error {
	n := E3Modulus()
	s := new(big.Int).SetBytes(sig)
	if s.Cmp(n) >= 0 {
		return fmt.Errorf("signature out of range")
	}
	em := new(big.Int).Exp(s, big.NewInt(3), n).FillBytes(make([]byte, modulusBytes))

	if em[0] != 0x00 || em[1] != 0x01 {
		return fmt.Errorf("bad block header")
	}
	i := 2
	for i < len(em) && em[i] == 0xff {
		i++
	}
	if i >= len(em) || em[i] != 0x00 {
		return fmt.Errorf("bad padding terminator")
	}
	i++
	if i+len(sha256DigestInfo)+sha256.Size > len(em) || string(em[i:i+len(sha256DigestInfo)]) != string(sha256DigestInfo) {
		return fmt.Errorf("bad DigestInfo")
	}
	i += len(sha256DigestInfo)
	want := sha256.Sum256([]byte(signingInput))
	if string(em[i:i+sha256.Size]) != string(want[:]) {
		return fmt.Errorf("digest mismatch")
	}
	// flaw: the bytes after the digest are never looked at
	return nil
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
