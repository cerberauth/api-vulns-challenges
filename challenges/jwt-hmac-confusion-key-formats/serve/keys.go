package serve

import (
	"crypto/rsa"
	"crypto/x509"
)

// derEncodings returns the SubjectPublicKeyInfo and PKCS#1 DER encodings of
// the public key.
func derEncodings(pub *rsa.PublicKey) (spki, pkcs1 []byte) {
	spki, _ = x509.MarshalPKIXPublicKey(pub)
	pkcs1 = x509.MarshalPKCS1PublicKey(pub)
	return spki, pkcs1
}
