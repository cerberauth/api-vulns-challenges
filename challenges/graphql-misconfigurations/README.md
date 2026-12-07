# GraphQL Misconfigurations

This challenge reproduces a GraphQL API exposing several common misconfigurations: introspection enabled, an IDE (GraphiQL) served publicly, field suggestions in error messages, queries accepted over `GET` and `application/x-www-form-urlencoded` while the session is a cookie (CSRF), and a query field readable without credentials.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `/graphql` — the GraphQL endpoint
- `/graphiql` — GraphiQL IDE (vulnerable mode only)

The API exposes the `hello`, `users` and `internalNotes` queries and the `updateEmail` mutation. `users` and `updateEmail` need the `session=valid-session-token` cookie. `internalNotes` is readable without credentials in vulnerable mode.

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: introspection, GraphiQL, field suggestions, GET and form-encoded queries, unauthenticated internalNotes
go run main.go serve --vulnerable=true

# fixed: each behaviour disabled, only POST application/json accepted, every sensitive field needs a session
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl -X POST http://localhost:8080/graphql -H "Content-Type: application/json" -d '{"query":"{ __schema { types { name } } }"}'
curl "http://localhost:8080/graphql?query=%7B%20usr%20%7D"
curl -X POST http://localhost:8080/graphql -d 'query=mutation{updateEmail(email:"a@b.c")}' -H "Cookie: session=valid-session-token"
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
