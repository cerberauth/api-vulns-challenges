# HTTP TRACE / TRACK Enabled

This challenge reproduces two HTTP method handling flaws: the `TRACE` and `TRACK` methods echo the request back (including headers such as cookies and `Authorization`), and `X-HTTP-Method-Override` is honoured on one endpoint, letting a client reach a method that the direct request would be refused.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /` — health check
- `TRACE /`, `TRACK /` — echo of the received request
- `GET /resource` — a resource; `DELETE` is only reachable through the override header

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: TRACE/TRACK echo the request, X-HTTP-Method-Override is honoured on /resource
go run main.go serve --vulnerable=true

# fixed: TRACE/TRACK answer 405, the override header is ignored (every request gets the same answer whatever the header)
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl -X TRACE http://localhost:8080/ -H "Cookie: session=secret"
curl -X POST http://localhost:8080/resource -H "X-HTTP-Method-Override: DELETE"
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
