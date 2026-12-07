# Command Injection (Reflected)

This challenge reproduces a network diagnostic endpoint that passes a `host` parameter to a shell and returns the command output, so injected commands (`;id`, `$(id)`, `| id`) have their output reflected in the response.

## How to run it

```bash
go run main.go serve
```

The Docker image is based on `busybox` instead of a distroless image because the vulnerable mode needs a shell.

## Endpoints

- `GET /ping?host=example.com` — returns a ping-like diagnostic for the host

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: host concatenated into a shell command line, output returned
go run main.go serve --vulnerable=true

# fixed: host validated as a hostname, no shell
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl "http://localhost:8080/ping?host=example.com;id"
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
