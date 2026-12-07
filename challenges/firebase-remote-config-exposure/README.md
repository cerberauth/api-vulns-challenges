# Firebase Remote Config Exposure

This challenge reproduces a Remote Config template that ships secrets to every client — a payment secret key and an internal endpoint with inline credentials — with App Check not enforced, so any script can fetch it with the public API key.

The server mimics the Firebase REST API, so a black-box scanner such as [BaaSGuard](https://github.com/cerberauth/baasguard) can be pointed at it with its host-override flags. Bearer ID tokens are decoded but not verified: they only stand in for Firebase's `request.auth`.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `POST /v1/projects/{project}/namespaces/firebase:fetch?key=` — client template fetch, `{"appId": ..., "appInstanceId": ...}`

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: no App Check, secrets in the template
go run main.go serve --vulnerable=true

# fixed: App Check enforced, client-safe values only
go run main.go serve --vulnerable=false
```

## Scan it

```bash
baasguard scan --messaging-sender-id 123456789012 --api-key AIzaChallenge --app-id 1:123456789012:web:abc \
  --remoteconfig-host http://localhost:8080
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
