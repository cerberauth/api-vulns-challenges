# JWT HMAC Confusion: Key Formats

This challenge reproduces an RS256 API whose verifier picks the algorithm from the token header. A hardened check refuses PEM-armored keys as HMAC secret, which blocks the textbook HMAC confusion attack, but the DER encodings of the very same public key (SubjectPublicKeyInfo and PKCS#1) are not refused, so an `HS256` token signed with the DER public key is accepted.

Related CVE: CVE-2026-85394.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /public-key` — the public key (PEM)
- `GET /` — `204` with a valid token

Authenticate with `Authorization: Bearer <token>`. Get a valid RS256 token with:

```bash
go run main.go jwt
```

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: the algorithm comes from the header, DER-encoded public keys work as HMAC secret
go run main.go serve --vulnerable=true

# fixed: only RS256 is accepted
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl -s http://localhost:8080/public-key | openssl rsa -pubin -outform DER > public_key.der
# sign an HS256 token with the raw bytes of public_key.der as the secret, then:
curl -i http://localhost:8080/ -H "Authorization: Bearer <forged token>"
```

The PEM-only probe (the public key file as downloaded) is refused by the vulnerable server too: only the DER encodings get through.

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
