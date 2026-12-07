# Webhook Signature Bypass

This challenge reproduces a payment webhook receiver that authenticates events with an `X-Signature` header holding the hex HMAC-SHA256 of the raw body, with a flawed check: the verification is skipped when the header is absent or empty, a signature of another length is accepted (only the bytes that were sent are compared, so a truncated signature passes), and an empty secret is accepted as HMAC key.

Related CVEs: CVE-2024-21491, CVE-2026-119037, CVE-2026-137059, CVE-2026-71481, CVE-2026-76100, CVE-2026-121970, CVE-2026-135446.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `POST /webhooks/payments` — `{"type": "payment.succeeded", "amount": 4200}`, verified with the `X-Signature` header

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: missing / empty / truncated signature accepted
go run main.go serve --vulnerable=true

# fixed: a missing, empty, truncated or wrong signature gets 401, constant-time comparison
go run main.go serve --vulnerable=false
```

## Try it

```bash
# no signature at all
curl -i -X POST http://localhost:8080/webhooks/payments -d '{"type":"payment.succeeded","amount":4200}'

# empty signature
curl -i -X POST http://localhost:8080/webhooks/payments -H "X-Signature:" -d '{"type":"payment.succeeded","amount":4200}'

# the webhook secret is whsec_challenge_shared_secret_0123456789
BODY='{"type":"payment.succeeded","amount":4200}'
SIG=$(printf '%s' "$BODY" | openssl dgst -sha256 -hmac whsec_challenge_shared_secret_0123456789 | awk '{print $2}')
curl -i -X POST http://localhost:8080/webhooks/payments -H "X-Signature: ${SIG:0:8}" -d "$BODY"   # truncated
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
