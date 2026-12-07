package serve

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"log"
	"math/big"
	"net"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

const (
	sessionCookie = "session"
	sessionValue  = "valid-session-token"
	allowedOrigin = "app.example.com"
)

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

func authenticated(r *http.Request) bool {
	if c, err := r.Cookie(sessionCookie); err == nil && c.Value == sessionValue {
		return true
	}
	return r.Header.Get("Authorization") == "Bearer "+sessionValue
}

// RunServer serves a chat WebSocket endpoint on /ws that greets the
// authenticated user by name and echoes the messages it receives.
//
// vulnerable: the upgrade is accepted from any Origin (cross-site WebSocket
// hijacking: the browser sends the session cookie along), without any
// credentials (anonymous clients are welcome) and over plain ws://.
//
// fixed: the Origin must be the application one, credentials are required and
// the server only speaks TLS (wss://, self-signed certificate).
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		opts := &websocket.AcceptOptions{}
		if vulnerable {
			opts.InsecureSkipVerify = true // do not check the Origin header
		} else {
			if !authenticated(r) {
				http.Error(w, "authentication required", http.StatusUnauthorized)
				return
			}
			opts.OriginPatterns = []string{allowedOrigin}
		}

		c, err := websocket.Accept(w, r, opts)
		if err != nil {
			return
		}
		defer c.CloseNow()

		user := "anonymous"
		if authenticated(r) {
			user = "alice"
		}
		ctx := r.Context()
		if err := c.Write(ctx, websocket.MessageText, []byte(`{"type":"welcome","user":"`+user+`"}`)); err != nil {
			return
		}
		for {
			typ, msg, err := c.Read(ctx)
			if err != nil {
				return
			}
			if err := c.Write(ctx, typ, msg); err != nil {
				return
			}
		}
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("WebSocket endpoint: /ws\n"))
	})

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
