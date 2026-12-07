# JWT JWE Invalid Curve

This challenge reproduces an API taking encrypted bearer tokens (JWE, `ECDH-ES` with `A128GCM`) with two flaws in its decryption:

- the ephemeral public key (`epk`) in the header is not checked to lie on the P-256 curve (invalid curve attack), and an off-curve `epk` gets a distinct error message that tells an attacker what happened
- the AES-GCM authentication tag is compared on a prefix (only the bytes that were sent), so a modified ciphertext with a truncated forged tag is accepted

Related CVEs: CVE-2017-12974, CVE-2018-1000539.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /jwks.json` — the public encryption key
- `GET /me` — decrypts the token and returns its claims

Authenticate with `Authorization: Bearer <JWE>`. Get a valid JWE with:

```bash
go run main.go jwt
```

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: epk not validated (distinct error), tag compared on a prefix
go run main.go serve --vulnerable=true

# fixed: epk validated, full tag compared in constant time, one generic error for every failure
go run main.go serve --vulnerable=false
```

## Try it

Replace the `epk` coordinates in the protected header with a point that is not on the curve, such as `(1, 1)`, and read the error:

```bash
curl -i http://localhost:8080/me -H "Authorization: Bearer <JWE with a tampered epk>"
# vulnerable: {"error":"decryption failed: epk is not a point of P-256"}
# fixed:      {"error":"invalid JWE"}
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
