# Firebase Hosting Misconfiguration

This challenge reproduces a misconfigured Firebase Hosting site: no security headers, a catch-all rewrite that serves admin routes to anyone, a service-account key deployed in the public directory and bundled into the client JavaScript, and a Web API key with no referrer restriction.

The server mimics the Firebase REST API, so a black-box scanner such as [BaaSGuard](https://github.com/cerberauth/baasguard) can be pointed at it with its host-override flags. Bearer ID tokens are decoded but not verified: they only stand in for Firebase's `request.auth`.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /` and any route — the site
- `GET /__/firebase/init.json` — the public web config
- `GET /service-account.json` — the leaked key (vulnerable mode)
- `POST /v1/accounts:createAuthUri?key=` — an API call made with the site's API key

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: no headers, catch-all rewrite, leaked service account, unrestricted key
go run main.go serve --vulnerable=true

# fixed: security headers, explicit routes, no credentials, key restricted to the app origin
go run main.go serve --vulnerable=false
```

## Scan it

```bash
baasguard scan --api-key AIzaSyChallengeChallengeChallenge0000000 --hosting-url http://localhost:8080 --auth-host http://localhost:8080
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
