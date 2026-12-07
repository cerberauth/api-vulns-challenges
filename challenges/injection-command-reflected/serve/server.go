package serve

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"strings"
)

var hostnameRe = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9.-]{0,251}[a-zA-Z0-9])?$`)

// queryParam reads a query parameter splitting on "&" only: net/http drops
// parameters containing a raw ";", which are exactly the payloads this
// challenge is about.
func queryParam(r *http.Request, name string) string {
	for _, pair := range strings.Split(r.URL.RawQuery, "&") {
		k, v, _ := strings.Cut(pair, "=")
		if k, err := url.QueryUnescape(k); err != nil || k != name {
			continue
		}
		if v, err := url.QueryUnescape(v); err == nil {
			return v
		}
	}
	return ""
}

// RunServer serves a network diagnostic API: GET /ping?host= returns the
// output of a ping-like diagnostic for the host.
//
// vulnerable: the host parameter is concatenated into a shell command line
// and the command output is returned, so shell metacharacters (`;`, `|`,
// `$(...)`) inject commands whose output is reflected.
//
// fixed: the host is validated as a hostname and no shell is involved.
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		host := queryParam(r, "host")
		if host == "" {
			http.Error(w, "missing host parameter", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")

		if vulnerable {
			cmd := "echo PING " + host + "; echo 64 bytes from " + host + ": icmp_seq=1 ttl=64 time=0.04 ms"
			out, _ := exec.Command("sh", "-c", cmd).CombinedOutput()
			w.Write(out)
			return
		}

		if !hostnameRe.MatchString(host) {
			http.Error(w, "invalid host", http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, "PING %s\n64 bytes from %s: icmp_seq=1 ttl=64 time=0.04 ms\n", host, host)
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
