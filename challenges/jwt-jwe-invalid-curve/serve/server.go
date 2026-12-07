package serve

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/cerberauth/api-vulns-challenges/common"
)

// RunServer serves an API taking encrypted bearer tokens (JWE, ECDH-ES with
// A128GCM).
//
//   - GET /jwks.json  the public encryption key
//   - GET /me         decrypts the token and returns its claims
//
// vulnerable: the epk is not checked to be on the curve (and an off-curve epk
// gets a distinct error), and the AES-GCM tag is compared on a prefix, so a
// modified ciphertext with a truncated forged tag is accepted.
//
// fixed: the epk is validated and the full tag is compared in constant time;
// every failure gets the same generic error.
func RunServer(port string, vulnerable bool) {
	key, err := LoadKey()
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/jwks.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{PublicJWK(&key.PublicKey)}})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		raw, ok := common.ExtractBearerToken(r)
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		plain, err := Decrypt(key, raw, vulnerable)
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		w.Write(plain)
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, common.SecurityHeadersMiddleware(mux)))
}
