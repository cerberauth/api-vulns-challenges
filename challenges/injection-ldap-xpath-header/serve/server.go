package serve

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/antchfx/xmlquery"
)

const usersXML = `<users>
  <user><name>alice</name><email>alice@example.com</email><role>user</role></user>
  <user><name>bob</name><email>bob@example.com</email><role>user</role></user>
  <user><name>admin</name><email>admin@example.com</email><role>admin</role></user>
</users>`

var (
	safeName      = regexp.MustCompile(`^[a-zA-Z0-9_.@-]*$`)
	safeRequestID = regexp.MustCompile(`^[a-zA-Z0-9_.-]{0,64}$`)
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, vulnerable bool, err error) {
	if vulnerable {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}

// writeRawResponse writes a response straight on the connection so a header
// value is emitted byte for byte (net/http would otherwise sanitise it).
func writeRawResponse(w http.ResponseWriter, headers []string, body string) {
	conn, buf, err := w.(http.Hijacker).Hijack()
	if err != nil {
		return
	}
	defer conn.Close()
	fmt.Fprint(buf, "HTTP/1.1 200 OK\r\n")
	for _, h := range headers {
		fmt.Fprintf(buf, "%s\r\n", h)
	}
	fmt.Fprintf(buf, "Content-Length: %d\r\nConnection: close\r\n\r\n%s", len(body), body)
	buf.Flush()
}

// RunServer serves a user lookup API with three injection points:
//
//   - GET /ldap/users?uid=   builds the LDAP filter (&(objectClass=person)(uid=<uid>))
//   - GET /xpath/users?name= builds the XPath //user[name='<name>']
//   - GET /track             reflects the X-Request-Id request header into the
//     X-Request-Id response header
//
// vulnerable: the values are concatenated as is, and parser errors are
// returned. The request id is URL-decoded then written raw, so an encoded CR LF
// injects headers.
//
// fixed: LDAP values are escaped (RFC 4515), the XPath name is validated
// against an allow-list and the request id is restricted to safe characters.
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	mux.HandleFunc("/ldap/users", func(w http.ResponseWriter, r *http.Request) {
		uid := r.URL.Query().Get("uid")
		if !vulnerable {
			uid = escapeLDAP(uid)
		}
		entries, err := searchDirectory("(&(objectClass=person)(uid=" + uid + "))")
		if err != nil {
			fail(w, vulnerable, err)
			return
		}
		writeJSON(w, http.StatusOK, entries)
	})

	mux.HandleFunc("/xpath/users", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if !vulnerable && !safeName.MatchString(name) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid name"})
			return
		}
		doc, err := xmlquery.Parse(strings.NewReader(usersXML))
		if err != nil {
			fail(w, vulnerable, err)
			return
		}
		nodes, err := xmlquery.QueryAll(doc, "//user[name='"+name+"']")
		if err != nil {
			fail(w, vulnerable, fmt.Errorf("XPath error: %w", err))
			return
		}
		users := []map[string]string{}
		for _, n := range nodes {
			users = append(users, map[string]string{
				"name":  xmlquery.FindOne(n, "name").InnerText(),
				"email": xmlquery.FindOne(n, "email").InnerText(),
			})
		}
		writeJSON(w, http.StatusOK, users)
	})

	mux.HandleFunc("/track", func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if vulnerable {
			if decoded, err := url.PathUnescape(id); err == nil {
				id = decoded
			}
		} else if !safeRequestID.MatchString(id) {
			id = "invalid"
		}
		writeRawResponse(w, []string{
			"Content-Type: text/plain; charset=utf-8",
			"X-Request-Id: " + id,
		}, "tracked\n")
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
