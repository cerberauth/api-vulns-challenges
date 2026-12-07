# Exposed Files under a Base Path

This challenge reproduces an API mounted at `/api/v1/` behind a single-page app that answers `200` with the same HTML for every unknown path. Because of this soft-404 behaviour, a naive scanner either misses real exposures or reports false positives, and a good one has to compare against a baseline.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /api/v1/items` — the API
- `GET /*` — single-page app catch-all, `200` for every path

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: /api/v1/.env, /api/v1/config.php.bak, /api/v1/actuator/env, /api/v1/actuator/heapdump and the /api/v1/uploads/ directory listing are reachable
go run main.go serve --vulnerable=true

# fixed: only the catch-all page remains
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl http://localhost:8080/api/v1/.env
curl http://localhost:8080/api/v1/does-not-exist
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
