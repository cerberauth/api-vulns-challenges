package main

import (
	"fmt"
	"log"
	"time"

	"github.com/cerberauth/api-vulns-challenges/challenges/jwt-signature-malleability/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/cobra"
)

func claims() jwt.MapClaims {
	return jwt.MapClaims{
		"sub":  "2cb307ba-bb46-4194-854f-4774046d9c9b",
		"name": "John Doe",
		"iat":  time.Now().Unix(),
		"exp":  time.Now().Add(time.Hour).Unix(),
	}
}

// generateToken issues an ES256 token for the /es256 endpoint.
func generateToken(vulnerable bool) (string, error) {
	key, err := jwt.ParseECPrivateKeyFromPEM(serve.ECPrivateKeyPEM)
	if err != nil {
		return "", err
	}
	return jwt.NewWithClaims(jwt.SigningMethodES256, claims()).SignedString(key)
}

func main() {
	hs256 := &cobra.Command{
		Use:   "hs256-jwt",
		Short: "Print an HS256 token for the /hs256 endpoint",
		Run: func(cmd *cobra.Command, args []string) {
			token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims()).SignedString([]byte(serve.HMACSecret))
			if err != nil {
				log.Fatal(err)
			}
			fmt.Print(token)
		},
	}
	common.Execute(serve.RunServer, common.NewJwtCmd(generateToken), hs256)
}
