package main

import (
	"github.com/cerberauth/api-vulns-challenges/challenges/firebase-remote-config-exposure/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
)

func main() {
	common.Execute(serve.RunServer)
}
