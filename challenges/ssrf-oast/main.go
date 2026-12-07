package main

import (
	"github.com/cerberauth/api-vulns-challenges/challenges/ssrf-oast/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
)

func main() {
	common.Execute(serve.RunServer)
}
