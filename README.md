# API Vulnerabilities Challenges

Welcome to the API Vulnerabilities Challenges repository! This project aims to provide a collection of deliberately vulnerable APIs along with corresponding challenges to help individuals and security professionals enhance their skills in identifying, exploiting, and securing API vulnerabilities. Whether you're a beginner looking to learn about API security or an experienced penetration tester, this repository offers a valuable resource for self-training and testing of security tools.

## Why API Vulnerabilities Challenges?

APIs (Application Programming Interfaces) are a fundamental part of modern web applications and are crucial for data exchange between different systems. However, the increasing reliance on APIs has also made them a prime target for attackers. To mitigate risks and protect sensitive data, it's essential to understand common API vulnerabilities and how they can be exploited.

This repository serves the following purposes:

1. **Educational Resource**: Learn about various API vulnerabilities, such as Authentication Bypass, and more through hands-on challenges.
2. **Testing Ground**: Use these intentionally vulnerable APIs to test and validate the effectiveness of your security scanning and penetration testing tools.
3. **Skill Enhancement**: Develop your skills in identifying and exploiting API vulnerabilities, which are valuable for securing web applications and systems.
4. **Security Awareness**: Raise awareness about the importance of API security among developers and security professionals.

## Getting Started

To get started with the API Vulnerabilities Challenges, follow these steps:

1. Clone the Repository: Clone this repository to your local environment using Git.

```bash
git clone https://github.com/cerberauth/api-vulns-challenges.git
```

2. Choose a Challenge: Browse through the challenges in the `challenges` directory and choose one that interests you. Each challenge folder contains detailed instructions on how to set up and exploit the vulnerability.

3. Set Up the Environment: Follow the setup instructions provided within the challenge folder to create a running server with the known vulnerability.

4. Exploit the Vulnerability: Once the environment is set up, attempt to exploit the vulnerability as per the challenge instructions. Document your findings and the steps you took.

### Vulnerable vs. fixed mode

Every challenge server can run in two modes, toggled with the `--vulnerable` flag on its `serve` command (`--vulnerable=true` by default): the vulnerable mode reproduces the flaw the challenge is named after, while `--vulnerable=false` runs the fixed, non-vulnerable implementation of the same API. This lets you validate a scanner or exploit against the vulnerable server, then confirm it no longer works against the fixed one. See each challenge's README for the specific behavior difference between modes.

5. Share Your Results: If you wish, you can share your findings, write-ups, or solutions by submitting a pull request to this repository.

## Challenges

The following challenges are available in this repository:

- [API Zombie Version](challenges/api-zombie-version)
- [Apollo GraphQL Server](challenges/apollo)
- [Auth Not Verified](challenges/auth-not-verified)
- [Exposed Files under a Base Path](challenges/exposed-files-base-path)
- [SQL Injection Error-Based](challenges/injection-sql-error-based)
- [HTTP TRACE / TRACK Enabled](challenges/http-trace-track-enabled)
- [Command Injection Reflected](challenges/injection-command-reflected)
- [CRLF Response Splitting](challenges/injection-crlf-response-splitting)
- [LDAP, XPath and Header Injection](challenges/injection-ldap-xpath-header)
- [Open Redirect](challenges/open-redirect)
- [SSRF Out-of-Band](challenges/ssrf-oast)
- [GraphQL Misconfigurations](challenges/graphql-misconfigurations)
- [gRPC Misconfigurations](challenges/grpc-misconfigurations)
- [Missing Rate Limiting](challenges/rate-limit-missing)
- [Response Sensitive Data Exposure](challenges/response-sensitive-data-exposure)
- [BOLA / BFLA Two Identities](challenges/bola-bfla-two-identities)
- [Mass Assignment Read-Only Properties](challenges/mass-assignment-readonly)
- [OpenAPI Response Conformance](challenges/openapi-response-conformance)
- [OIDC Authorization Server Posture](challenges/oidc-authorization-server-posture)
- [MCP Server Misconfiguration](challenges/mcp-server-misconfiguration)
- [LLM Endpoint Misconfiguration](challenges/llm-endpoint-misconfiguration)
- [OpenAPI Insecure Specification](challenges/openapi-insecure-spec)
- [Cache Poisoning Unkeyed Input Impact](challenges/cache-poisoning-unkeyed-input-impact)
- [Cache Poisoning URL Parser Discrepancy](challenges/cache-poisoning-url-parser-discrepancy)
- [Cache Poisoning via Request Smuggling](challenges/cache-poisoning-request-smuggling)
- [JWT JWS JSON Serialization](challenges/jwt-jws-json-serialization)
- [JWT HMAC Confusion Key Formats](challenges/jwt-hmac-confusion-key-formats)
- [JWT RSA PKCS1 Forgery](challenges/jwt-rsa-pkcs1-forgery)
- [JWT Signature Malleability](challenges/jwt-signature-malleability)
- [JWT JWE Invalid Curve](challenges/jwt-jwe-invalid-curve)
- [Unauthenticated Endpoint](challenges/auth-unauthenticated-endpoint)
- [Cache Conditional Validators](challenges/cache-conditional-validators)
- [Cache Control Directive Validation](challenges/cache-control-directive-validation)
- [Cache CPDoS Header Oversize](challenges/cache-cpdos-header-oversize)
- [Cache CPDoS Meta Character](challenges/cache-cpdos-meta-character)
- [Cache CPDoS Method Override](challenges/cache-cpdos-method-override)
- [Cache Deception via Delimiter](challenges/cache-deception-delimiter)
- [Cache Deception via Normalization/Traversal](challenges/cache-deception-normalization)
- [Cache Deception via Static Directory](challenges/cache-deception-static-directory)
- [Cache Deception via Static Extension](challenges/cache-deception-static-extension)
- [Cache Freshness Heuristic Caching](challenges/cache-freshness-heuristic)
- [Cache Key Explosion DoS](challenges/cache-key-explosion-dos)
- [Cache Poisoning via Fat GET](challenges/cache-poisoning-fat-get)
- [Cache Poisoning via Key Collision](challenges/cache-poisoning-key-collision)
- [Cache Poisoning via Parameter Cloaking](challenges/cache-poisoning-parameter-cloaking)
- [Cache Poisoning via Unkeyed Header](challenges/cache-poisoning-unkeyed-header)
- [Cache Sensitive Data Exposure](challenges/cache-sensitive-data-exposure)
- [Cache Stale Directive Bypass](challenges/cache-stale-directive-bypass)
- [Cache Vary Misconfiguration](challenges/cache-vary-misconfiguration)
- [Discoverable](challenges/discoverable)
- [Firebase Authentication Configuration](challenges/firebase-auth-config)
- [Firebase Cloud Functions Exposure](challenges/firebase-functions-exposure)
- [Firebase Firestore Rules](challenges/firebase-firestore-rules)
- [Firebase Hosting Misconfiguration](challenges/firebase-hosting-misconfiguration)
- [Firebase Realtime Database Rules](challenges/firebase-rtdb-rules)
- [Firebase Remote Config Exposure](challenges/firebase-remote-config-exposure)
- [Firebase Storage Rules](challenges/firebase-storage-rules)
- [HTTP Misconfigurations](challenges/http-misconfigurations)
- [JWT None Algorithm Bypass](challenges/jwt-alg-none-bypass)
- [JWT Apple Token Relay](challenges/jwt-apple-token-relay)
- [JWT Blank Secret](challenges/jwt-blank-secret)
- [JWT Claim Oversized Value](challenges/jwt-claim-oversized-value)
- [JWT Claim Removal](challenges/jwt-claim-removal)
- [JWT Claim Special Characters](challenges/jwt-claim-special-chars)
- [JWT Claim Type Confusion](challenges/jwt-claim-type-confusion)
- [JWT Cross Service Relay](challenges/jwt-cross-service-relay)
- [JWT Facebook Token Relay](challenges/jwt-facebook-token-relay)
- [JWT Google Token Relay](challenges/jwt-google-token-relay)
- [JWT HMAC/RSA Confusion](challenges/jwt-hmac-confusion)
- [JWT HMAC Confusion via JWKS](challenges/jwt-hmac-confusion-jwks)
- [JWT Issuer Confusion](challenges/jwt-issuer-confusion)
- [JWT Issuer Not Validated](challenges/jwt-issuer-not-validated)
- [JWT JKU Header Injection](challenges/jwt-jku-header-injection)
- [JWT JWK Header Injection](challenges/jwt-jwk-header-injection)
- [JWT JWKS Issuer Injection](challenges/jwt-jwks-issuer-injection)
- [JWT KID Command Injection](challenges/jwt-kid-command-injection)
- [JWT KID LDAP Injection](challenges/jwt-kid-ldap-injection)
- [JWT KID Path Traversal](challenges/jwt-kid-path-traversal)
- [JWT KID SQL Injection](challenges/jwt-kid-sql-injection)
- [JWT Long Lifetime](challenges/jwt-long-lifetime)
- [JWT Microsoft Token Relay](challenges/jwt-microsoft-token-relay)
- [JWT Missing Expiry](challenges/jwt-missing-expiry)
- [JWT Not Verified](challenges/jwt-not-verified)
- [JWT Null Signature](challenges/jwt-null-signature)
- [JWT Psychic Signature](challenges/jwt-psychic-signature)
- [JWT Scope Not Validated](challenges/jwt-scope-not-validated)
- [JWT Strong EdDSA Key](challenges/jwt-strong-eddsa-key)
- [JWT Timestamp Tampering](challenges/jwt-timestamp-tampering)
- [JWT Weak HMAC Secret](challenges/jwt-weak-hmac-secret)
- [JWT Weak RSA Key](challenges/jwt-weak-rsa-key)
- [JWT x5c/x5u Header Injection](challenges/jwt-x5c-x5u-header-injection)
- [Nginx Alias Traversal](challenges/nginx-alias-traversal)
- [Proxy Cache Deception](challenges/proxy-cache-deception)
- [Proxy Client-IP Spoofing](challenges/proxy-client-ip-spoofing)
- [Proxy Config Static Analysis](challenges/proxy-config-static-analysis)
- [Proxy CORS Misconfiguration](challenges/proxy-cors-misconfiguration)
- [Proxy Host Header Injection](challenges/proxy-host-header-injection)
- [Proxy HTTP/2 Authority Spoofing](challenges/proxy-http2-authority-spoofing)
- [Proxy Information Disclosure](challenges/proxy-info-disclosure)
- [Proxy Open SSRF](challenges/proxy-open-ssrf)
- [Proxy Path Bypass](challenges/proxy-path-bypass)
- [Proxy Rate Limit Bypass](challenges/proxy-rate-limit-bypass)
- [Proxy Request Smuggling](challenges/proxy-request-smuggling)
- [Proxy Security Headers](challenges/proxy-security-headers)
- [Proxy Template Injection](challenges/proxy-template-injection)
- [Proxy TLS Misconfiguration](challenges/proxy-tls-misconfiguration)
- [Proxy WAF Bypass](challenges/proxy-waf-bypass)
- [Strong API Key](challenges/strong-api-key)
- [Strong HTTP Basic](challenges/strong-http-basic)
- [TLS Certificate Misconfiguration](challenges/tls-certificate-misconfiguration)
- [TLS HTTP Accepted](challenges/tls-http-accepted)
- [TLS Known CVEs](challenges/tls-known-cves)
- [TLS Weak DH](challenges/tls-weak-dh)
- [Verbose Errors and Version Disclosure](challenges/verbose-errors-version-disclosure)
- [XXE In-Band](challenges/injection-xxe)
- [WebSocket Misconfigurations](challenges/websocket-misconfigurations)
- [Webhook Signature Bypass](challenges/webhook-signature-bypass)
- [CORS Weak Origin Validation](challenges/cors-weak-origin-validation)
- [HTTP Weak Security Headers](challenges/http-weak-security-headers)

## Contributing

We encourage contributions from the community to expand the repository with new challenges, improve existing challenges, or provide better documentation. If you would like to contribute, please read our Contribution Guidelines for details on how to get started.

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

## License

This repository is licensed under the GPL-3.0 license License. You are free to use, modify, and distribute the contents of this repository for educational and testing purposes.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
