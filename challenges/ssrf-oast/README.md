# SSRF Out-of-Band

This challenge reproduces a blind server-side request forgery: an image import endpoint fetches the `url` parameter server side without an allow-list, but never reflects the response. The flaw can only be confirmed through an out-of-band callback endpoint that receives the request made by the server.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /import?url=https://images.example.com/a.png` — imports a remote image, answers `202`
- `POST /import` — same with a JSON body, `{"url": "https://images.example.com/a.png"}`

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: any URL is fetched server side, nothing is reflected
go run main.go serve --vulnerable=true

# fixed: only http(s) URLs on an allow-listed host (images.example.com, cdn.example.com) are fetched
go run main.go serve --vulnerable=false
```

## Try it

Point the `url` parameter at an endpoint you control (a request catcher, an interactsh payload) and watch for the incoming request:

```bash
curl "http://localhost:8080/import?url=http://127.0.0.1:9999/callback"
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
