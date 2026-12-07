# Cache Poisoning: Unkeyed Input Impact

This challenge reproduces a shared cache in front of an origin that reflects several unkeyed inputs into different sinks: `X-Host` into a script URL, `X-Forwarded-Server` into a redirect `Location`, and `X-Original-URL` and a `lang` cookie into a JSON body. The cache keys responses on the path and query only, so whoever populates an entry decides what every later visitor gets, and the impact depends on the sink (script injection, open redirect, content spoofing).

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /page` — HTML with a `<script src>` built from `X-Host`
- `GET /go` — `302` to `https://<X-Forwarded-Server>/landing`
- `GET /api/context` — JSON echoing `X-Original-URL` and the `lang` cookie

Responses carry `X-Cache: HIT|MISS` and are cached for 60 seconds.

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: the inputs are reflected and are not part of the cache key
go run main.go serve --vulnerable=true

# fixed: the origin ignores the headers and the language and X-Original-URL are keyed
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl -i "http://localhost:8080/page?cb=1" -H "X-Host: evil.example.org"
curl -i "http://localhost:8080/page?cb=1"   # poisoned
curl -i "http://localhost:8080/go?cb=1" -H "X-Forwarded-Server: evil.example.org"
curl -s "http://localhost:8080/api/context?cb=1" -H "X-Original-URL: /injected" --cookie "lang=xx"
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
