# Firebase Realtime Database Rules

This challenge reproduces Realtime Database rules left in test mode in production (`".read": true, ".write": true` at the root): the whole tree can be dumped, enumerated with `shallow=true` and overwritten by anyone over the REST API, with no `.validate` rule on written data.

The server mimics the Firebase REST API, so a black-box scanner such as [BaaSGuard](https://github.com/cerberauth/baasguard) can be pointed at it with its host-override flags. Bearer ID tokens are decoded but not verified: they only stand in for Firebase's `request.auth`.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /{path}.json[?shallow=true]` — read a node
- `PUT|PATCH|POST|DELETE /{path}.json` — write, push or delete a node
- `?auth={idToken}` — authenticate a request

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: root-level public read and write
go run main.go serve --vulnerable=true

# fixed: a user can only read and write their own users/$uid node, validated
go run main.go serve --vulnerable=false
```

## Scan it

```bash
baasguard scan --database-url http://localhost:8080
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
