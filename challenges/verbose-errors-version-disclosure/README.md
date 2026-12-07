# Verbose Errors and Version Disclosure

This challenge reproduces an API that leaks implementation details: malformed JSON or a wrong parameter type returns a framework stack trace, and the `Server` and `X-Powered-By` headers carry the version numbers of components with known CVEs (Apache Tomcat 9.0.30, Spring Boot 2.2.4).

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /users` — list users
- `GET /users/{id}` — a user, `id` must be an integer
- `POST /users` — create a user from a JSON body

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: stack traces in error bodies, versions in Server / X-Powered-By
go run main.go serve --vulnerable=true

# fixed: generic error body, no version in the headers
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl -i http://localhost:8080/users/abc
curl -i -X POST http://localhost:8080/users -d '{bad json'
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
