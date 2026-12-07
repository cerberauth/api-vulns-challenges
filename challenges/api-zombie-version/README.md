# API Zombie Version

This challenge reproduces an API whose OpenAPI document only declares `/v2`, while older and undeclared versions (`/v1`, `/beta`, `/internal`) and debug / staging endpoints are still deployed and answer. These zombie surfaces are usually unmaintained and return more data or skip authorization.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /openapi.json` — the specification, which only declares `/v2/users` and `/v2/users/{id}`
- `GET /v2/users`, `GET /v2/users/{id}` — the declared API

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: /v1, /beta, /internal, /staging, /test, /debug and /debug/vars still answer
go run main.go serve --vulnerable=true

# fixed: undeclared versions and debug endpoints return 404
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl http://localhost:8080/v1/users
curl http://localhost:8080/debug/vars
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
