# Missing Rate Limiting

This challenge reproduces an account API without rate limiting on its sensitive endpoints: login, password reset and OTP verification never answer `429` and never lock out, which allows brute force and credential stuffing, and the list endpoint returns any page size requested.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `POST /login` — `{"username": "alice", "password": "correct-horse"}`
- `POST /reset-password` — `{"email": "alice@example.com"}`
- `POST /verify-otp` — `{"code": "123456"}`
- `GET /items?limit=` — paginated list of up to 1000 items

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: no 429, no lockout, any page size
go run main.go serve --vulnerable=true

# fixed: 429 with Retry-After after 5 attempts per minute and per client, limit capped to 100
go run main.go serve --vulnerable=false
```

## Try it

```bash
for i in $(seq 1 20); do curl -s -o /dev/null -w "%{http_code}\n" -X POST http://localhost:8080/login -d '{"username":"alice","password":"wrong"}'; done
curl -s "http://localhost:8080/items?limit=1000" | head -c 200
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
