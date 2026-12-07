package main

import (
	"time"

	"github.com/cerberauth/api-vulns-challenges/challenges/jwt-rsa-pkcs1-forgery/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
	"github.com/golang-jwt/jwt/v5"
)

func generateToken(vulnerable bool) (string, error) {
	claims := jwt.MapClaims{
		"sub":  "2cb307ba-bb46-4194-854f-4774046d9c9b",
		"name": "John Doe",
		"iat":  time.Now().Unix(),
		"exp":  time.Now().Add(time.Hour).Unix(),
	}
	if vulnerable {
		return serve.IssueE3Token(claims)
	}
	key, err := jwt.ParseRSAPrivateKeyFromPEM(serve.PrivateKeyPEM)
	if err != nil {
		return "", err
	}
	return jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(key)
}

func main() {
	common.Execute(serve.RunServer, common.NewJwtCmd(generateToken))
}
