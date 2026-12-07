# WebSocket Misconfigurations

This challenge reproduces a WebSocket endpoint with common misconfigurations: the upgrade is accepted from any `Origin` while the session is a cookie (cross-site WebSocket hijacking, CSWSH), the endpoint is served over plain `ws://`, and anonymous clients are accepted without credentials.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `ws://localhost:8080/ws` — greets the user (`{"type":"welcome","user":"alice"}` with the `session=valid-session-token` cookie, `anonymous` without) and echoes every message

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: any Origin, no credentials required, plain ws://
go run main.go serve --vulnerable=true

# fixed: Origin allow-list (app.example.com), credentials required, wss:// only (self-signed certificate)
go run main.go serve --vulnerable=false
```

## Try it

```bash
# cross-site upgrade from an unrelated origin, with the victim's session cookie
curl -i http://localhost:8080/ws \
  -H "Connection: Upgrade" -H "Upgrade: websocket" -H "Sec-WebSocket-Version: 13" \
  -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" \
  -H "Origin: https://evil.example.org" -H "Cookie: session=valid-session-token"
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
