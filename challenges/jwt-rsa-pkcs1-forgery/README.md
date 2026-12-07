# JWT RSA PKCS#1 Signature Forgery

This challenge reproduces an RS256 API whose public key has exponent 3 and whose custom verifier does not check the PKCS#1 v1.5 padding bytes and ignores any data after the digest. This is the root of Bleichenbacher's low-exponent signature forgery: a signature can be forged for any payload without the private key by crafting a cube.

Related CVEs: CVE-2021-30130, CVE-2021-30246, CVE-2026-85393, CVE-2026-119192.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /jwks.json` — the public key (a 2048-bit key with `e=3` in vulnerable mode)
- `GET /` — `204` with a valid token

Authenticate with `Authorization: Bearer <token>`. Get a valid RS256 token with:

```bash
go run main.go jwt                    # vulnerable server
go run main.go jwt --vulnerable=false # fixed server
```

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: e=3 key, the verifier skips any 0xff run and ignores trailing data after the digest
go run main.go serve --vulnerable=true

# fixed: strict PKCS#1 v1.5 verification (exact length and padding) and a key with exponent 65537
go run main.go serve --vulnerable=false
```

## Try it

Forge a block `00 01 FF 00 <DigestInfo> <SHA-256 of the signing input> <garbage>` whose cube root (rounded up) is the signature, then use it as the token signature:

```bash
curl -i http://localhost:8080/ -H "Authorization: Bearer <header>.<payload>.<forged signature>"
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
