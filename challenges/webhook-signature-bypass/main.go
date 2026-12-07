package main

import (
	"github.com/cerberauth/api-vulns-challenges/challenges/webhook-signature-bypass/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
)

func main() {
	common.Execute(serve.RunServer)
}
