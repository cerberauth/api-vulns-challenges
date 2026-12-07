package main

import (
	"github.com/cerberauth/api-vulns-challenges/challenges/mass-assignment-readonly/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
)

func main() {
	common.Execute(serve.RunServer)
}
