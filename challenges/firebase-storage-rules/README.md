# Firebase Storage Rules

This challenge reproduces Cloud Storage for Firebase rules left in test mode in production (`allow read, write: if true;`): the bucket can be listed and every object read, overwritten or deleted by anyone, uploads are not limited in size or type, and any origin is allowed by CORS.

The server mimics the Firebase REST API, so a black-box scanner such as [BaaSGuard](https://github.com/cerberauth/baasguard) can be pointed at it with its host-override flags. Bearer ID tokens are decoded but not verified: they only stand in for Firebase's `request.auth`.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /v0/b/{bucket}/o?maxResults=` — list objects
- `POST /v0/b/{bucket}/o?name={object}&uploadType=media` — upload an object
- `GET|DELETE /v0/b/{bucket}/o/{object}` — read the metadata of, or delete, an object
- `OPTIONS /v0/b/{bucket}/o` — CORS preflight

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: public read/write, no upload validation, any CORS origin
go run main.go serve --vulnerable=true

# fixed: users only access users/{uid}/{file}, images under 5 MB, app origin only
go run main.go serve --vulnerable=false
```

## Scan it

```bash
baasguard scan --storage-bucket demo-project.appspot.com --storage-host http://localhost:8080 --aggressive
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
