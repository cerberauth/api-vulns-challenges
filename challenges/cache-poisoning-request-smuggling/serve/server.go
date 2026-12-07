package serve

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const ttl = 60 * time.Second

type cached struct {
	raw     []byte // the serialized response
	expires time.Time
}

// origin is a regular net/http server: for a request carrying both
// Content-Length and Transfer-Encoding: chunked it follows RFC 9112 and
// reads the chunked body, ignoring Content-Length.
func origin() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/static/app.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")
		fmt.Fprint(w, "console.log('app');")
	})
	mux.HandleFunc("/go", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://"+r.URL.Query().Get("to")+"/", http.StatusFound)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, "ok")
	})
	return mux
}

type frontEnd struct {
	vulnerable bool
	backend    string

	mu     sync.Mutex // serialises the use of the shared backend connection
	conn   net.Conn
	reader *bufio.Reader

	cacheMu sync.Mutex
	store   map[string]*cached
}

// readHead reads the request line and the headers, returning the raw head
// (including the blank line) and the parsed header lines.
func readHead(br *bufio.Reader) (head []byte, requestLine string, headers []string, err error) {
	var buf bytes.Buffer
	for {
		line, err := br.ReadString('\n')
		buf.WriteString(line)
		if err != nil {
			return nil, "", nil, err
		}
		trimmed := strings.TrimRight(line, "\r\n")
		if requestLine == "" {
			if trimmed == "" {
				continue // tolerate a leading empty line
			}
			requestLine = trimmed
			continue
		}
		if trimmed == "" {
			return buf.Bytes(), requestLine, headers, nil
		}
		headers = append(headers, trimmed)
	}
}

// bodyLength decides how many body bytes the front end forwards.
//
// vulnerable: only Content-Length is honoured, Transfer-Encoding is ignored
// (CL.TE desync against the origin).
//
// fixed: requests that are ambiguous (both headers, a repeated or invalid
// Content-Length, a Transfer-Encoding header at all, or a header name with
// whitespace before the colon) are rejected.
func (f *frontEnd) bodyLength(headers []string) (int, error) {
	var cl []string
	hasTE := false
	for _, h := range headers {
		name, value, ok := strings.Cut(h, ":")
		if !ok {
			return 0, fmt.Errorf("malformed header")
		}
		if name != strings.TrimSpace(name) && !f.vulnerable {
			return 0, fmt.Errorf("whitespace in header name")
		}
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "content-length":
			cl = append(cl, strings.TrimSpace(value))
		case "transfer-encoding":
			hasTE = true
		}
	}
	if !f.vulnerable && (hasTE || len(cl) > 1) {
		return 0, fmt.Errorf("ambiguous message framing")
	}
	if len(cl) == 0 {
		return 0, nil
	}
	n, err := strconv.Atoi(cl[0])
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid Content-Length")
	}
	return n, nil
}

// forward sends a raw request on the shared backend connection and returns the
// serialized response. The connection is reused across clients, which is what
// lets a smuggled prefix poison the next request.
func (f *frontEnd) forward(raw []byte, method string) ([]byte, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for attempt := 0; attempt < 2; attempt++ {
		if f.conn == nil {
			conn, err := net.Dial("tcp", f.backend)
			if err != nil {
				return nil, 0, err
			}
			f.conn, f.reader = conn, bufio.NewReader(conn)
		}
		f.conn.SetDeadline(time.Now().Add(5 * time.Second))
		if _, err := f.conn.Write(raw); err != nil {
			f.conn.Close()
			f.conn = nil
			continue
		}
		resp, err := http.ReadResponse(f.reader, &http.Request{Method: method})
		if err != nil {
			f.conn.Close()
			f.conn = nil
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
		resp.Header.Del("Transfer-Encoding")
		resp.TransferEncoding = nil
		resp.ContentLength = int64(len(body))
		resp.Body = io.NopCloser(bytes.NewReader(body))
		var out bytes.Buffer
		resp.Header.Set("X-Cache", "MISS")
		resp.Write(&out)
		return out.Bytes(), resp.StatusCode, nil
	}
	return nil, 0, fmt.Errorf("backend unavailable")
}

func (f *frontEnd) serve(c net.Conn) {
	defer c.Close()
	br := bufio.NewReader(c)
	for {
		c.SetReadDeadline(time.Now().Add(30 * time.Second))
		head, requestLine, headers, err := readHead(br)
		if err != nil {
			return
		}
		fields := strings.Fields(requestLine)
		if len(fields) != 3 {
			c.Write([]byte("HTTP/1.1 400 Bad Request\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"))
			return
		}
		method, target := fields[0], fields[1]

		n, err := f.bodyLength(headers)
		if err != nil {
			msg := "ambiguous or invalid request"
			fmt.Fprintf(c, "HTTP/1.1 400 Bad Request\r\nContent-Type: text/plain\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", len(msg), msg)
			return
		}
		body := make([]byte, n)
		if _, err := io.ReadFull(br, body); err != nil {
			return
		}

		key := ""
		if method == http.MethodGet {
			key = target
			f.cacheMu.Lock()
			e, ok := f.store[key]
			if ok && time.Now().After(e.expires) {
				delete(f.store, key)
				ok = false
			}
			f.cacheMu.Unlock()
			if ok {
				c.Write(bytes.Replace(e.raw, []byte("X-Cache: MISS"), []byte("X-Cache: HIT"), 1))
				continue
			}
		}

		resp, status, err := f.forward(append(head, body...), method)
		if err != nil {
			c.Write([]byte("HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"))
			return
		}
		if key != "" && (status == http.StatusOK || status == http.StatusFound) {
			f.cacheMu.Lock()
			f.store[key] = &cached{raw: resp, expires: time.Now().Add(ttl)}
			f.cacheMu.Unlock()
		}
		c.Write(resp)
	}
}

// RunServer serves a caching front end and, behind it, an origin.
//
// The front end reads a request body by Content-Length only and forwards the
// raw bytes over one persistent backend connection; the origin follows
// Transfer-Encoding: chunked over Content-Length. A request carrying both
// headers desynchronises the two: the bytes the origin does not consume (a
// smuggled request prefix) are glued to the next request on the shared
// connection, and the response to the smuggled request is stored in the cache
// under the URL the victim asked for.
//
// vulnerable: CL.TE desync, GET responses (200 and 302) are cached by target.
//
// fixed: ambiguous requests (both headers, repeated Content-Length, any
// Transfer-Encoding, whitespace before the colon) are rejected with 400.
func RunServer(port string, vulnerable bool) {
	backend, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	go func() { log.Fatal(http.Serve(backend, origin())) }()

	f := &frontEnd{vulnerable: vulnerable, backend: backend.Addr().String(), store: map[string]*cached{}}

	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Server started at port", port)
	for {
		c, err := ln.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go f.serve(c)
	}
}
