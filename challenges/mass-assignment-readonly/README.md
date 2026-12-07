# Mass Assignment of Read-Only Properties

This challenge reproduces a mass assignment flaw: the OpenAPI document declares the `id`, `role`, `verified` and `created_at` properties `readOnly` and the schema `additionalProperties: false`, yet the API persists them (and any unknown property) when they are sent on a write request.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /openapi.json` — the specification
- `POST /users` — create a user, `{"name": "...", "email": "..."}`
- `GET /users/{id}` — read a user
- `PATCH /users/{id}` — update a user

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: readOnly and unknown properties are persisted
go run main.go serve --vulnerable=true

# fixed: readOnly properties are ignored, unknown properties are rejected with 400
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl -X PATCH http://localhost:8080/users/2 -H "Content-Type: application/json" -d '{"role":"admin","isStaff":true}'
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
