# Cache Poisoning: URL Parser Discrepancy

This challenge reproduces a shared cache and an origin that parse the request target differently, so an attacker chooses the key a response is stored under. The cache decodes percent-encoding before cutting the path at `?` and `#`, treats `\` as `/`, cleans the path and reduces an absolute-form request target to its path. The origin routes on the standard parse, where `%3f`, `%23` and `\` stay part of the path, and reflects the path of an unknown page in its `404` body.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /home` — the home page
- `GET /static/app.js` — a script
- `GET /<anything else>` — a `404` page reflecting the path

Responses carry `X-Cache: HIT|MISS` and are cached for 60 seconds (every status, `404` included).

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: the cache and the origin disagree on the request target
go run main.go serve --vulnerable=true

# fixed: same parser on both sides, backslash targets rejected
go run main.go serve --vulnerable=false
```

## Try it

```bash
# the cache stores the origin's 404 for "/home#x" under the key /home
curl -i "http://localhost:8080/home%23x"
curl -i "http://localhost:8080/home"        # served the poisoned page

curl -i "http://localhost:8080/static/..%5Chome"  # backslash variant
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
