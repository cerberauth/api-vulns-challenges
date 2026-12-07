package main

import (
	"github.com/cerberauth/api-vulns-challenges/challenges/openapi-response-conformance/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
)

func main() {
	common.Execute(serve.RunServer)
}
