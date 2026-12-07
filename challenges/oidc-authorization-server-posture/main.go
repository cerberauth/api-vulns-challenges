package main

import (
	"github.com/cerberauth/api-vulns-challenges/challenges/oidc-authorization-server-posture/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
)

func main() {
	common.Execute(serve.RunServer)
}
