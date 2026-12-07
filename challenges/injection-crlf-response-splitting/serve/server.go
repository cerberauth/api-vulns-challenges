package serve

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
)

// queryParam reads a query parameter splitting on "&" only.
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

// writeRawResponse writes an HTTP response straight on the connection, the
// way a hand-rolled or legacy server would, so a header value is emitted
// byte for byte (net/http would otherwise sanitise CR and LF).
func writeRawResponse(w http.ResponseWriter, status string, headers []string, body string) {
	conn, buf, err := w.(http.Hijacker).Hijack()
	if err != nil {
		return
	}
	defer conn.Close()
	fmt.Fprintf(buf, "HTTP/1.1 %s\r\n", status)
	for _, h := range headers {
		fmt.Fprintf(buf, "%s\r\n", h)
	}
	fmt.Fprintf(buf, "Content-Length: %d\r\nConnection: close\r\n\r\n%s", len(body), body)
	buf.Flush()
}

// RunServer serves a locale selection endpoint: GET /locale?lang= confirms the
// language and echoes it in an X-Language response header.
//
// vulnerable: the parameter is written raw into the response header, so
// %0d%0a injects arbitrary headers or splits the response.
//
// fixed: values containing CR or LF are rejected.
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	mux.HandleFunc("/locale", func(w http.ResponseWriter, r *http.Request) {
		lang := queryParam(r, "lang")
		if lang == "" {
			lang = "en"
		}

		if !vulnerable && strings.ContainsAny(lang, "\r\n") {
			http.Error(w, "invalid lang parameter", http.StatusBadRequest)
			return
		}

		writeRawResponse(w, "200 OK", []string{
			"Content-Type: text/plain; charset=utf-8",
			"X-Language: " + lang,
		}, "language set\n")
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
