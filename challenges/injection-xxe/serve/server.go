package serve

import (
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
)

var (
	doctypeRe = regexp.MustCompile(`(?s)<!DOCTYPE[^\[>]*(\[(.*?)\])?\s*>`)
	entityRe  = regexp.MustCompile(`<!ENTITY\s+(\w+)\s+(?:SYSTEM\s+"([^"]*)"|"([^"]*)")\s*>`)
)

// resolveEntities mimics an XML parser configured to load external entities:
// it reads the internal DTD subset, resolves general entities (inline values
// and SYSTEM file:// identifiers) and substitutes their references in the
// document body.
func resolveEntities(doc string) string {
	m := doctypeRe.FindStringSubmatch(doc)
	if m == nil {
		return doc
	}
	body := strings.Replace(doc, m[0], "", 1)
	for _, e := range entityRe.FindAllStringSubmatch(m[2], -1) {
		name, system, value := e[1], e[2], e[3]
		if system != "" {
			path, ok := strings.CutPrefix(system, "file://")
			if !ok {
				continue
			}
			data, err := os.ReadFile(path)
			if err != nil {
				value = ""
			} else {
				value = string(data)
			}
		}
		body = strings.ReplaceAll(body, "&"+name+";", xmlEscape(value))
	}
	return body
}

func xmlEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

type contact struct {
	Name    string `xml:"name"`
	Message string `xml:"message"`
}

// RunServer serves a contact form that takes XML bodies.
//
// vulnerable: the XML parser resolves entities declared in the DOCTYPE,
// including external ones (SYSTEM "file:///etc/passwd"), and the parsed
// values are reflected in the response (in-band XXE).
//
// fixed: documents declaring a DOCTYPE are rejected, entities are never
// resolved.
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	mux.HandleFunc("/contact", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		doc := string(raw)

		if vulnerable {
			doc = resolveEntities(doc)
		} else if strings.Contains(strings.ToUpper(doc), "<!DOCTYPE") {
			http.Error(w, "DOCTYPE declarations are not allowed", http.StatusBadRequest)
			return
		}

		var c contact
		if err := xml.Unmarshal([]byte(doc), &c); err != nil {
			http.Error(w, "invalid XML document", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/xml")
		fmt.Fprintf(w, "<?xml version=\"1.0\"?>\n<response><status>received</status><name>%s</name><message>%s</message></response>\n", xmlEscape(c.Name), xmlEscape(c.Message))
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
