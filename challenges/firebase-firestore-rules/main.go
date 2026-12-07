package main

import (
	"github.com/cerberauth/api-vulns-challenges/challenges/firebase-firestore-rules/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
)

func main() {
	common.Execute(serve.RunServer)
}
