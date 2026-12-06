# Firebase Cloud Functions Exposure

This challenge reproduces insecure Cloud Functions: the `api` HTTP function never checks the caller's ID token, reflects any `Origin` with credentials, leaks its environment (a database connection string) in error output, passes raw input into a Firestore query and deep-merges request bodies (prototype pollution); the `createUser` callable function never checks `context.auth`.

The server mimics the Firebase REST API, so a black-box scanner such as [BaaSGuard](https://github.com/cerberauth/baasguard) can be pointed at it with its host-override flags. Bearer ID tokens are decoded but not verified: they only stand in for Firebase's `request.auth`.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET|POST|OPTIONS /functions/api` — HTTP (onRequest) function
- `POST /functions/createUser` — callable (onCall) function, `{"data": ...}`

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: unauthenticated, unrestricted CORS, raw errors and input
go run main.go serve --vulnerable=true

# fixed: ID token required, app origin only, validated input, generic errors
go run main.go serve --vulnerable=false
```

## Scan it

```bash
baasguard scan --project-id demo-project --functions-host http://localhost:8080/functions --aggressive
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
