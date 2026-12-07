package main

import (
	"github.com/cerberauth/api-vulns-challenges/challenges/injection-command-reflected/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
)

func main() {
	common.Execute(serve.RunServer)
}
