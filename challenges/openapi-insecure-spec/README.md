# OpenAPI Insecure Specification

This challenge is not a running API: it is a set of OpenAPI documents meant to exercise a static security lint (e.g. `vulnapi lint <document>`) that reports problems visible in the document alone, without sending any traffic. There is one fixture per `spec.*` rule, plus a clean document.

## Layout

```
specs/
  vulnerable/<rule>.yaml   one fixture per rule
  fixed/clean.yaml         clean document
```

## Rules covered

| Fixture | Rule | Flaw |
|---------|------|------|
| `servers-http.yaml` | `spec.servers_http` | a `servers` URL uses plain `http` |
| `no-security-defined.yaml` | `spec.no_security_defined` | no `securitySchemes` and no global `security` |
| `write-operation-without-security.yaml` | `spec.write_operation_without_security` | a `POST` operation with no effective security requirement |
| `optional-security.yaml` | `spec.optional_security` | an operation allows an empty requirement next to a real one |
| `api-key-in-query.yaml` | `spec.api_key_in_query` | an API key scheme with `in: query` |
| `basic-auth.yaml` | `spec.basic_auth` | the HTTP Basic scheme is in use |
| `oauth-implicit-or-password-flow.yaml` | `spec.oauth_implicit_or_password_flow` | an OAuth2 scheme declares the implicit and password flows |
| `oauth-http-urls.yaml` | `spec.oauth_http_urls` | OAuth2 authorization and token URLs over plain `http` |
| `unbounded-array.yaml` | `spec.unbounded_array` | a request array without `maxItems` |
| `unbounded-string.yaml` | `spec.unbounded_string` | a request string without `maxLength` |
| `additional-properties-open.yaml` | `spec.additional_properties_open` | a request object that does not restrict additional properties |
| `missing-error-responses.yaml` | `spec.missing_error_responses` | a secured operation without `401` / `403` responses |
| `numeric-id-path-param.yaml` | `spec.numeric_id_path_param` | an integer path identifier on a secured operation |

Each fixture starts from the clean document and breaks exactly one thing, so a rule is expected to be reported on its own fixture. A fixture can also raise a closely related rule (for instance removing every security scheme leaves the write operations without security).

## How to use it

Point your linter at any fixture, e.g.:

```bash
vulnapi lint specs/vulnerable/servers-http.yaml   # expected: spec.servers_http reported
vulnapi lint specs/fixed/clean.yaml               # expected: no finding
```

The Docker image serves the documents over HTTP on port 8080 (`/vulnerable/<rule>.yaml`, `/fixed/clean.yaml`) so a linter can also fetch them from a URL.

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
