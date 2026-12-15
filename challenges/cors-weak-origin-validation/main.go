package main

import (
	"github.com/cerberauth/api-vulns-challenges/challenges/cors-weak-origin-validation/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
)

func main() {
	common.Execute(serve.RunServer)
}
