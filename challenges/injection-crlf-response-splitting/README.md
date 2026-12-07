# CRLF Response Splitting

This challenge reproduces an endpoint that writes a query parameter raw into a response header. A `%0d%0a` sequence in the value ends the header and lets an attacker inject new headers (`Set-Cookie`, `Location`) or a whole second response.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /locale?lang=fr` — confirms the language and echoes it in an `X-Language` response header

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: the parameter is written raw into the response header
go run main.go serve --vulnerable=true

# fixed: CR / LF are rejected
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl -i "http://localhost:8080/locale?lang=fr%0d%0aSet-Cookie:%20injected=1"
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
