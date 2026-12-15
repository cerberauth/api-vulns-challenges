# CORS Weak Origin Validation

This challenge reproduces six weak CORS policies, one per endpoint, all returning the same account data: a wildcard without credentials, an `Origin` reflected without credentials, the `null` origin accepted, a suffix match on the host (`evil-<host>` passes), a prefix match on the host (`<host>.evil.example` passes) and a wildcard combined with `Access-Control-Allow-Credentials: true`.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /` — health check
- `GET /cors/wildcard` — `Access-Control-Allow-Origin: *`
- `GET /cors/reflection` — any `Origin` is reflected in `Access-Control-Allow-Origin`
- `GET /cors/null-origin` — `Origin: null` is accepted, with `Access-Control-Allow-Credentials: true`
- `GET /cors/suffix-match` — accepted when the `Origin` host ends with the server host (`evil-<host>`), with credentials
- `GET /cors/prefix-match` — accepted when the `Origin` host starts with the server host (`<host>.evil.example`), with credentials
- `GET /cors/wildcard-credentials` — `Access-Control-Allow-Origin: *` with `Access-Control-Allow-Credentials: true`

Every endpoint also answers `OPTIONS` preflight requests with the same policy.

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: every endpoint applies its weak policy
go run main.go serve --vulnerable=true

# fixed: every endpoint only accepts the exact allow-listed origin https://app.example.com and sets Vary: Origin
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl -i http://localhost:8080/cors/wildcard -H "Origin: https://evil.example"
curl -i http://localhost:8080/cors/reflection -H "Origin: https://evil.example"
curl -i http://localhost:8080/cors/null-origin -H "Origin: null"
curl -i http://localhost:8080/cors/suffix-match -H "Origin: http://evil-localhost"
curl -i http://localhost:8080/cors/prefix-match -H "Origin: http://localhost.evil.example"
curl -i http://localhost:8080/cors/wildcard-credentials -H "Origin: https://evil.example"
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
