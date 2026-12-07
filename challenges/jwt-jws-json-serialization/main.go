package main

import (
	"time"

	"github.com/cerberauth/api-vulns-challenges/challenges/jwt-jws-json-serialization/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
	"github.com/golang-jwt/jwt/v5"
)

// generateToken issues a regular user token signed with the sandbox key.
func generateToken(vulnerable bool) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  "2cb307ba-bb46-4194-854f-4774046d9c9b",
		"name": "John Doe",
		"role": "user",
		"iat":  time.Now().Unix(),
		"exp":  time.Now().Add(time.Hour).Unix(),
	})
	token.Header["kid"] = "sandbox"
	return token.SignedString([]byte(serve.Keys["sandbox"]))
}

func main() {
	common.Execute(serve.RunServer, common.NewJwtCmd(generateToken))
}
