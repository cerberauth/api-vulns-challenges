# HTTP Weak Security Headers

This challenge reproduces weak HTTP security headers, one flaw per endpoint, each served as an HTML and a JSON variant: a CSP with `unsafe-inline`, an HSTS `max-age` below six months, a missing `Permissions-Policy`, `Referrer-Policy: unsafe-url`, a `Referrer-Policy` comma-separated list ending with `no-referrer-when-downgrade`, an authenticated response with `Cache-Control: public` and an authenticated response without `Cache-Control`. Every other header of an endpoint carries its strict value, so an endpoint only reports the flaw it is named after.

## How to run it

```bash
go run main.go serve
```

## Endpoints

Each path below is served as `<path>.html`, `<path>.json` and `<path>` (HTML when the `Accept` header asks for `text/html`, JSON otherwise).

- `GET /` — health check
- `GET /csp-unsafe-inline` — `Content-Security-Policy` allows `'unsafe-inline'` scripts and styles
- `GET /hsts-short-max-age` — `Strict-Transport-Security: max-age=300`
- `GET /permissions-policy-missing` — no `Permissions-Policy`
- `GET /referrer-policy-unsafe-url` — `Referrer-Policy: unsafe-url`
- `GET /referrer-policy-list` — `Referrer-Policy: no-referrer, no-referrer-when-downgrade`
- `GET /cache-control-public` — authenticated response with `Cache-Control: public, max-age=3600`
- `GET /cache-control-missing` — authenticated response without `Cache-Control`

The two `cache-control` endpoints require an `Authorization` header (any value) and answer `401` without it.

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: every endpoint sends its weak header
go run main.go serve --vulnerable=true

# fixed: strict CSP, HSTS max-age of two years, Permissions-Policy, Referrer-Policy: no-referrer and Cache-Control: no-store on authenticated responses
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl -i http://localhost:8080/csp-unsafe-inline.html
curl -i http://localhost:8080/hsts-short-max-age.json
curl -i http://localhost:8080/permissions-policy-missing.html
curl -i http://localhost:8080/referrer-policy-unsafe-url.json
curl -i http://localhost:8080/referrer-policy-list.html
curl -i http://localhost:8080/cache-control-public.json -H "Authorization: Bearer token"
curl -i http://localhost:8080/cache-control-missing.html -H "Authorization: Bearer token"
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
