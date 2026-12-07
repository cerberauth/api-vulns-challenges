# MCP Server Misconfiguration

This challenge reproduces a [Model Context Protocol](https://modelcontextprotocol.io) server (Streamable HTTP transport) with common misconfigurations: `initialize` and `tools/list` answer without credentials, no `WWW-Authenticate` header and no protected resource metadata (RFC 9728) tell clients how to authenticate, the `Origin` header is not validated (DNS rebinding), and a session id is accepted without the credential it was issued to.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `POST /mcp` — JSON-RPC 2.0 (`initialize`, `notifications/initialized`, `ping`, `tools/list`, `tools/call`)
- `GET /.well-known/oauth-protected-resource` — protected resource metadata (fixed mode only)

The server exposes three tools: `get_weather`, `read_file` and `run_query`.

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: no credentials, no WWW-Authenticate, no metadata, no Origin validation, session id on its own
go run main.go serve --vulnerable=true

# fixed: bearer token (mcp-challenge-token) required, WWW-Authenticate with resource_metadata, protected resource metadata, Origin validated, session bound to its token
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl -i http://localhost:8080/mcp -H "Content-Type: application/json" -H "Origin: https://evil.example.org" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"curl","version":"1"}}}'
curl http://localhost:8080/mcp -H "Content-Type: application/json" -d '{"jsonrpc":"2.0","id":2,"method":"tools/list"}'
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
