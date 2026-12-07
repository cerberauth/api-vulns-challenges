# OpenAPI Response Conformance

This challenge reproduces an API whose responses deviate from its OpenAPI document: undeclared properties (nested and in array items), an undeclared status code and content type, a missing required property, and a `writeOnly` property returned in a response.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `GET /openapi.json` — the specification
- `GET /products` — undeclared `cost_price` in every array item and `supplier.tax_id` nested
- `GET /products/{id}` — `410` instead of the declared `404` for an unknown product
- `GET /orders/{id}` — the required `total` property is missing
- `GET /health` — `text/html` instead of the declared `application/json`
- `POST /accounts` — the `writeOnly` `password` is returned

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: the responses deviate from the specification
go run main.go serve --vulnerable=true

# fixed: the responses match the specification
go run main.go serve --vulnerable=false
```

## Try it

```bash
curl http://localhost:8080/products
curl -X POST http://localhost:8080/accounts -H "Content-Type: application/json" -d '{"email":"a@b.c","password":"hunter2"}'
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
