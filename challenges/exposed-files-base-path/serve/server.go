package serve

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

const spaPage = `<!doctype html>
<html><head><meta charset="utf-8"><title>App</title></head>
<body><div id="root"></div><script src="/static/app.js"></script></body></html>`

const directoryListing = `<html><head><title>Index of /api/v1/uploads/</title></head>
<body><h1>Index of /api/v1/uploads/</h1><hr><pre>
<a href="../">../</a>
<a href="invoice-2026-01.pdf">invoice-2026-01.pdf</a>   07-Dec-2026 10:12   48213
<a href="users-export.csv">users-export.csv</a>       07-Dec-2026 10:14   91822
</pre><hr></body></html>`

var sensitive = map[string]struct {
	contentType string
	body        string
}{
	"/api/v1/.env": {"text/plain", "APP_ENV=production\nDB_HOST=10.0.3.12\nDB_PASSWORD=challenge-fake-db-password\nSECRET_KEY=challenge-fake-secret-key\n"},
	"/api/v1/config.php.bak": {"application/octet-stream", `<?php
$db_host = "10.0.3.12";
$db_user = "root";
$db_pass = "challenge-fake-db-password";
`},
	"/api/v1/actuator/env":      {"application/json", `{"activeProfiles":["prod"],"propertySources":[{"name":"systemEnvironment","properties":{"DB_PASSWORD":{"value":"******"},"JAVA_HOME":{"value":"/usr/lib/jvm/java-17"}}}]}`},
	"/api/v1/actuator/heapdump": {"application/octet-stream", "JAVA PROFILE 1.0.2\x00challenge-fake-heap-dump"},
}

// RunServer serves a single-page app that answers 200 with the same HTML for
// every path, with an API mounted under /api/v1/.
//
// vulnerable: sensitive files (/api/v1/.env, /api/v1/config.php.bak), Spring
// Boot actuator endpoints and a directory listing are reachable under the
// base path.
//
// fixed: only the catch-all page remains, so every probe gets the same
// soft-404 answer.
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/items", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"id":1,"name":"item"}]`)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if vulnerable {
			if f, ok := sensitive[r.URL.Path]; ok {
				w.Header().Set("Content-Type", f.contentType)
				fmt.Fprint(w, f.body)
				return
			}
			if r.URL.Path == "/api/v1/uploads/" || strings.TrimSuffix(r.URL.Path, "/") == "/api/v1/uploads" {
				w.Header().Set("Content-Type", "text/html")
				fmt.Fprint(w, directoryListing)
				return
			}
		}

		// single-page app fallback: 200 with the same HTML for every path
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, spaPage)
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
