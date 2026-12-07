# OIDC Authorization Server Posture

This challenge reproduces an OpenID Connect provider whose discovery metadata and JWKS reflect a weak posture: `none` and `HS256` signing algorithms advertised, implicit and password grants enabled, no PKCE `S256`, `http://` endpoints, an `issuer` that does not match where the document is served, a 1024-bit RSA key, keys without `kid` / `use`, an expired `x5c` certificate, and no protected resource metadata (RFC 9728).

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /.well-known/openid-configuration` — discovery metadata
- `GET /jwks.json` — the JSON Web Key Set
- `GET /.well-known/oauth-protected-resource` — protected resource metadata (fixed mode only)

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable (plain HTTP): weak metadata, weak keys, no protected resource metadata
go run main.go serve --vulnerable=true

# fixed (HTTPS, self-signed certificate): compliant metadata, a 2048-bit key with kid / use / alg, protected resource metadata
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl http://localhost:8080/.well-known/openid-configuration
curl http://localhost:8080/jwks.json
curl -k https://localhost:8080/.well-known/openid-configuration   # fixed mode
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
