# SQL Injection (Error-Based and Boolean)

This challenge reproduces a user search API where query and JSON body parameters are concatenated into an SQL statement. Database errors are returned to the client (error-based injection) and boolean conditions change the result (boolean-based injection). The data lives in an in-memory SQLite database.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /users?name=alice` — search a user by name
- `POST /search` — search a user by name, `{"name": "alice"}`

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: parameters concatenated into the SQL statement, database errors returned
go run main.go serve --vulnerable=true

# fixed: bound parameters and generic errors
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl "http://localhost:8080/users?name=alice'"
curl "http://localhost:8080/users?name=x'%20OR%20'1'='1"
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
