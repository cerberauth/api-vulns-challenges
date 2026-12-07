package main

import (
	"github.com/cerberauth/api-vulns-challenges/challenges/injection-sql-error-based/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
)

func main() {
	common.Execute(serve.RunServer)
}
