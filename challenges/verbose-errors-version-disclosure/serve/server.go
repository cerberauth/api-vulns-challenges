package serve

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
)

const stackTrace = `java.lang.NumberFormatException: For input string: "%s"
	at java.base/java.lang.NumberFormatException.forInputString(NumberFormatException.java:67)
	at java.base/java.lang.Integer.parseInt(Integer.java:661)
	at org.springframework.web.method.annotation.AbstractNamedValueMethodArgumentResolver.resolveArgument(AbstractNamedValueMethodArgumentResolver.java:122)
	at org.springframework.web.servlet.DispatcherServlet.doDispatch(DispatcherServlet.java:1067)
	at org.apache.catalina.core.StandardWrapperValve.invoke(StandardWrapperValve.java:204)
	at java.base/java.lang.Thread.run(Thread.java:840)`

const jsonStackTrace = `com.fasterxml.jackson.core.JsonParseException: Unexpected character ('%s' (code %d)): was expecting double-quote to start field name
 at [Source: (org.apache.catalina.connector.CoyoteInputStream); line: 1, column: 3]
	at com.fasterxml.jackson.core.JsonParser._constructError(JsonParser.java:2477)
	at com.fasterxml.jackson.databind.ObjectMapper.readValue(ObjectMapper.java:3511)
	at org.springframework.web.servlet.mvc.method.annotation.RequestResponseBodyMethodProcessor.readWithMessageConverters(RequestResponseBodyMethodProcessor.java:166)
	at org.apache.catalina.core.StandardWrapperValve.invoke(StandardWrapperValve.java:204)`

// RunServer serves a small users API.
//
// vulnerable: malformed JSON or a wrong parameter type returns a framework
// stack trace, and the Server / X-Powered-By headers carry version numbers of
// components with known CVEs (Apache Tomcat 9.0.30 and Spring Boot 2.2.4).
//
// fixed: generic error bodies and no version in the headers.
func RunServer(port string, vulnerable bool) {
	mux := http.NewServeMux()

	fail := func(w http.ResponseWriter, code int, generic, trace string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		if vulnerable {
			json.NewEncoder(w).Encode(map[string]any{"status": code, "error": generic, "trace": trace})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"error": generic})
	}

	mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Path[len("/users/"):]
		if _, err := strconv.Atoi(id); err != nil {
			fail(w, http.StatusBadRequest, "Bad Request", fmt.Sprintf(stackTrace, id))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id":%s,"name":"John Doe"}`, id)
	})

	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `[{"id":1,"name":"John Doe"}]`)
			return
		}
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		var payload struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			c := byte('?')
			if len(body) > 1 {
				c = body[1]
			}
			fail(w, http.StatusBadRequest, "Bad Request", fmt.Sprintf(jsonStackTrace, string(c), c))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]any{"id": 2, "name": payload.Name})
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if vulnerable {
			w.Header().Set("Server", "Apache-Coyote/1.1 Apache Tomcat/9.0.30")
			w.Header().Set("X-Powered-By", "Spring Boot 2.2.4.RELEASE")
		}
		mux.ServeHTTP(w, r)
	})))
}
