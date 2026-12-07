package main

import (
	"github.com/cerberauth/api-vulns-challenges/challenges/cache-poisoning-unkeyed-input-impact/serve"
	"github.com/cerberauth/api-vulns-challenges/common"
)

func main() {
	common.Execute(serve.RunServer)
}
