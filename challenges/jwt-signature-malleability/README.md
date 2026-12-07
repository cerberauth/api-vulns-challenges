# JWT Signature Malleability

This challenge reproduces JWT verifiers that accept many encodings of one valid signature, or signatures that are not valid at all, instead of the single canonical form. An `ES256` endpoint and an `HS256` endpoint accept:

- a signature with characters outside base64url (ignored by a lenient decoder: `*`, spaces, newlines, `+` and `/`)
- a truncated HMAC (only the bytes that were sent are compared)
- a BER-encoded ECDSA signature (instead of the raw `r || s` of JWS)
- an ECDSA signature with oversized `r` and `s` (`r + n` verifies like `r`, because the values are reduced instead of range-checked)

Related CVEs: CVE-2022-25898, CVE-2020-28042, CVE-2020-14966, CVE-2024-42461, CVE-2024-48949, CVE-2019-14859, CVE-2021-38195, CVE-2016-1000338, CVE-2016-1000342.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /es256` — `204` with a valid ES256 token
- `GET /hs256` — `204` with a valid HS256 token
- `GET /public-key` — the ES256 public key (PEM)

Authenticate with `Authorization: Bearer <token>`. Get a valid token with:

```bash
go run main.go jwt         # ES256, for /es256
go run main.go hs256-jwt   # HS256, for /hs256
```

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: lenient base64url, truncated HMAC, BER and oversized ECDSA signatures accepted
go run main.go serve --vulnerable=true

# fixed: canonical base64url, exact signature length, r and s in [1, n-1]
go run main.go serve --vulnerable=false
```

## Try it

Take a valid token, truncate its HS256 signature to 16 bytes, and replay it:

```bash
TOKEN=$(go run main.go hs256-jwt)
curl -i http://localhost:8080/hs256 -H "Authorization: Bearer ${TOKEN%.*}.$(echo ${TOKEN##*.} | cut -c1-22)"
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
