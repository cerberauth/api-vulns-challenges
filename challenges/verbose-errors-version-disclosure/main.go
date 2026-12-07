package main

import (
	"github.com/cerberauth/api-vulns-challenges/challenges/verbose-errors-version-disclosure/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
)

func main() {
	common.Execute(serve.RunServer)
}
