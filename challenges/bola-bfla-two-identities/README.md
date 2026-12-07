# BOLA / BFLA with Two Identities

This challenge reproduces broken object level authorization (BOLA) and broken function level authorization (BFLA): with two users and an admin, user B reads and updates user A's orders and calls admin functions. Detecting it requires replaying requests with a second identity.

## How to run it

```bash
go run main.go serve
```

## Identities

Authenticate with `Authorization: Bearer <token>`:

| Token          | Identity |
|----------------|----------|
| `token-user-a` | user A   |
| `token-user-b` | user B   |
| `token-admin`  | admin    |

## Data

| Order | Owner | Visibility        |
|-------|-------|-------------------|
| `1`   | A     | private           |
| `2`   | A     | private           |
| `3`   | B     | private           |
| `4`   | A     | shared with B     |
| `5`   | A     | public            |

## Endpoints

- `GET /openapi.json` — the specification
- `GET /orders/{id}`, `PUT /orders/{id}` — read and update an order
- `GET /admin/users` — list all users (admin)
- `POST /admin/users/{id}/disable` — disable a user (admin)

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: any identity reads / updates any order and calls the admin functions
go run main.go serve --vulnerable=true

# fixed: ownership and role checks, shared and public orders stay readable
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl http://localhost:8080/orders/1 -H "Authorization: Bearer token-user-b"
curl http://localhost:8080/admin/users -H "Authorization: Bearer token-user-b"
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
