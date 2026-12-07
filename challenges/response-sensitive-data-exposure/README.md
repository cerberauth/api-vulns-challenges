# Response Sensitive Data Exposure

This challenge reproduces an API whose responses leak sensitive data: PII (SSN, credit card, phone number), secrets (cloud access keys, API tokens, a private key), private IP addresses and internal hostnames, and plaintext `http://` URLs to third-party hosts. All the credentials are documentation or test values, none of them is real.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /users/{id}` — a user profile
- `GET /config` — the service configuration

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: PII, secrets, private addresses, internal hostnames and http:// third-party URLs in the responses
go run main.go serve --vulnerable=true

# fixed: clean responses
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl http://localhost:8080/users/1
curl http://localhost:8080/config
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
