package main

import (
	"encoding/json"
	"time"

	"github.com/cerberauth/api-vulns-challenges/challenges/jwt-jwe-invalid-curve/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
)

func generateToken(vulnerable bool) (string, error) {
	key, err := serve.LoadKey()
	if err != nil {
		return "", err
	}
	claims, _ := json.Marshal(map[string]any{
		"sub":  "2cb307ba-bb46-4194-854f-4774046d9c9b",
		"name": "John Doe",
		"iat":  time.Now().Unix(),
		"exp":  time.Now().Add(time.Hour).Unix(),
	})
	return serve.Encrypt(&key.PublicKey, claims)
}

func main() {
	common.Execute(serve.RunServer, common.NewJwtCmd(generateToken))
}
