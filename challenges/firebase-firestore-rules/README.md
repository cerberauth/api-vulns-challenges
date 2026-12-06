# Firebase Firestore Rules

This challenge reproduces Cloud Firestore security rules left in test mode in production (`allow read, write: if true;`): every collection can be listed, read, written and deleted by anyone without authentication, exposing personal data and secrets stored in documents.

The server mimics the Firebase REST API, so a black-box scanner such as [BaaSGuard](https://github.com/cerberauth/baasguard) can be pointed at it with its host-override flags. Bearer ID tokens are decoded but not verified: they only stand in for Firebase's `request.auth`.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /v1/projects/{project}/databases/(default)/documents/{collection}` — list documents
- `GET|PATCH|DELETE /v1/projects/{project}/databases/(default)/documents/{collection}/{id}` — read, write and delete a document
- `POST /v1/projects/{project}/databases/(default)/documents/{collection}` — create a document
- `POST /v1/projects/{project}/databases/(default)/documents:listCollectionIds` — list the root collections

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: test-mode rules, everything is public
go run main.go serve --vulnerable=true

# fixed: a user can only read and write their own users/{uid} document
go run main.go serve --vulnerable=false
```

## Scan it

```bash
baasguard scan --project-id demo-project --firestore-host http://localhost:8080
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
