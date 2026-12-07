package serve

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"log"
	"math/big"
	"net"
	"net/http"
	"time"
)

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func rsaJWK(pub *rsa.PublicKey) map[string]any {
	e := big.NewInt(int64(pub.E)).Bytes()
	return map[string]any{"kty": "RSA", "n": b64(pub.N.Bytes()), "e": b64(e)}
}

func thumbprint(pub *rsa.PublicKey) string {
	e := big.NewInt(int64(pub.E)).Bytes()
	sum := sha256.Sum256([]byte(`{"e":"` + b64(e) + `","kty":"RSA","n":"` + b64(pub.N.Bytes()) + `"}`))
	return b64(sum[:])
}

// expiredCert returns a base64 DER certificate for pub that expired long ago.
func expiredCert(priv *rsa.PrivateKey) string {
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "idp.example.com"},
		NotBefore:    time.Date(2018, 1, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:     time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		log.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(der)
}

func selfSignedCert() tls.Certificate {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		log.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

// RunServer serves an OpenID Connect provider's discovery document and JWKS.
//
// vulnerable (plain HTTP):
//   - discovery metadata advertises the none and HS256 signing algorithms, the
//     implicit and password grants, no PKCE S256 and http:// endpoints, and an
//     issuer that does not match where the document is served
//   - the JWKS holds a 1024-bit RSA key and keys without kid / use, one of them
//     with an expired x5c certificate
//   - no protected resource metadata (RFC 9728) is published
//
// fixed (HTTPS, self-signed certificate): compliant metadata, a 2048-bit key
// with kid, use and alg, and a protected resource metadata document.
func RunServer(port string, vulnerable bool) {
	weak, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		log.Fatal(err)
	}
	strong, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	baseURL := func(r *http.Request) string {
		if vulnerable {
			return "http://" + r.Host
		}
		return "https://" + r.Host
	}

	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		base := baseURL(r)
		if vulnerable {
			writeJSON(w, map[string]any{
				// the issuer does not match the URL the document is served from
				"issuer":                                "http://idp.internal.example.com",
				"authorization_endpoint":                base + "/authorize",
				"token_endpoint":                        base + "/token",
				"userinfo_endpoint":                     base + "/userinfo",
				"jwks_uri":                              base + "/jwks.json",
				"response_types_supported":              []string{"code", "token", "id_token", "id_token token"},
				"grant_types_supported":                 []string{"authorization_code", "implicit", "password", "refresh_token"},
				"subject_types_supported":               []string{"public"},
				"id_token_signing_alg_values_supported": []string{"none", "HS256", "RS256"},
				"token_endpoint_auth_methods_supported": []string{"client_secret_basic", "client_secret_post", "none"},
				"code_challenge_methods_supported":      []string{"plain"},
				"scopes_supported":                      []string{"openid", "profile", "email"},
			})
			return
		}
		writeJSON(w, map[string]any{
			"issuer":                                base,
			"authorization_endpoint":                base + "/authorize",
			"token_endpoint":                        base + "/token",
			"userinfo_endpoint":                     base + "/userinfo",
			"jwks_uri":                              base + "/jwks.json",
			"response_types_supported":              []string{"code"},
			"grant_types_supported":                 []string{"authorization_code", "refresh_token"},
			"subject_types_supported":               []string{"public"},
			"id_token_signing_alg_values_supported": []string{"RS256"},
			"token_endpoint_auth_methods_supported": []string{"private_key_jwt", "client_secret_basic"},
			"code_challenge_methods_supported":      []string{"S256"},
			"scopes_supported":                      []string{"openid", "profile", "email"},
		})
	})

	mux.HandleFunc("/jwks.json", func(w http.ResponseWriter, r *http.Request) {
		if vulnerable {
			noMeta := rsaJWK(&weak.PublicKey)
			expired := rsaJWK(&strong.PublicKey)
			// no kid, no use, no alg; the second key carries an expired certificate
			expired["x5c"] = []string{expiredCert(strong)}
			writeJSON(w, map[string]any{"keys": []map[string]any{noMeta, expired}})
			return
		}
		jwk := rsaJWK(&strong.PublicKey)
		jwk["kid"] = thumbprint(&strong.PublicKey)
		jwk["use"] = "sig"
		jwk["alg"] = "RS256"
		writeJSON(w, map[string]any{"keys": []map[string]any{jwk}})
	})

	if !vulnerable {
		mux.HandleFunc("/.well-known/oauth-protected-resource", func(w http.ResponseWriter, r *http.Request) {
			base := baseURL(r)
			writeJSON(w, map[string]any{
				"resource":                 base,
				"authorization_servers":    []string{base},
				"bearer_methods_supported": []string{"header"},
				"scopes_supported":         []string{"openid", "profile", "email"},
			})
		})
	}

	log.Println("Server started at port", port)
	if vulnerable {
		log.Fatal(http.ListenAndServe(":"+port, mux))
	}
	srv := &http.Server{
		Addr:      ":" + port,
		Handler:   mux,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{selfSignedCert()}, MinVersion: tls.VersionTLS12},
	}
	log.Fatal(srv.ListenAndServeTLS("", ""))
}
