package main

import (
	"github.com/cerberauth/api-vulns-challenges/challenges/rate-limit-missing/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
)

func main() {
	common.Execute(serve.RunServer)
}
