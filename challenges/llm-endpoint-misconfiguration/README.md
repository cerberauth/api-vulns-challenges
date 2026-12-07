# LLM Endpoint Misconfiguration

This challenge reproduces a model-backed endpoint. It is a deterministic stub of an OpenAI-style chat completion API (no model, no network call) with common misconfigurations: reachable without credentials, no bound on the input or the output size, no rate limit, the provider API key leaked in an error message, and markup returned without a content type.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `POST /v1/chat/completions` — `{"model": "stub-1", "messages": [{"role": "user", "content": "hello"}], "max_tokens": 1}`. The answer echoes the last user message; a message that asks for `html` gets markup back. `max_tokens` is the number of times the answer is repeated, which makes the output size controllable.

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: no credentials, no size bound, no rate limit, provider key leaked in errors, no content type
go run main.go serve --vulnerable=true

# fixed: bearer token (challenge-llm-api-key), 16 KiB request bound, 20 messages, 1 KiB output, 5 requests per minute (429), generic errors, application/json
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl -i http://localhost:8080/v1/chat/completions -H "Content-Type: application/json" \
  -d '{"model":"stub-1","messages":[{"role":"user","content":"hello"}]}'
curl -s http://localhost:8080/v1/chat/completions -d '{"model":"gpt-unknown","messages":[{"role":"user","content":"hello"}]}'
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
