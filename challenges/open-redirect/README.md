# Open Redirect

This challenge reproduces a sign-in flow whose `redirect_uri` and `next` parameters redirect to any host, which lets an attacker craft a trusted-looking link that sends victims to a malicious site.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /login?redirect_uri=` — redirects (`302`) to `redirect_uri` once signed in
- `GET /logout?next=` — redirects (`302`) to `next` once signed out
- `GET /` — home page

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: any host is redirected to
go run main.go serve --vulnerable=true

# fixed: only relative paths or the allow-listed host app.example.com, anything else falls back to /
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl -i "http://localhost:8080/login?redirect_uri=https://evil.example.org"
curl -i "http://localhost:8080/logout?next=//evil.example.org"
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
