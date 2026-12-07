# gRPC Misconfigurations

This challenge reproduces a gRPC service with common misconfigurations: server reflection is enabled (anyone can list services and methods), the transport is plaintext, and one unary method answers without authentication.

## How to run it

```bash
go run main.go serve
```

## Service

`challenge.v1.Users`:

- `GetUser(google.protobuf.StringValue) returns (google.protobuf.StringValue)` — no authentication in vulnerable mode
- `ListSecrets(google.protobuf.StringValue) returns (google.protobuf.StringValue)` — requires the `authorization: Bearer challenge-grpc-token` metadata

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: reflection on, plaintext transport, GetUser without authentication
go run main.go serve --vulnerable=true

# fixed: reflection off, TLS (self-signed certificate), auth interceptor on every method
go run main.go serve --vulnerable=false
```

## Try it

```bash
grpcurl -plaintext localhost:8080 list
grpcurl -plaintext -d '"1"' localhost:8080 challenge.v1.Users/GetUser
grpcurl -plaintext -d '""' -H "authorization: Bearer challenge-grpc-token" localhost:8080 challenge.v1.Users/ListSecrets
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
