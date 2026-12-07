# Firebase Authentication Configuration

This challenge reproduces a weakly configured Firebase Authentication project: anonymous sign-up is enabled, any 6-character password is accepted, sign-in errors reveal which emails are registered (no email enumeration protection), wrong passwords are never throttled, any `continueUri` is accepted, and changing a password does not revoke existing refresh tokens.

The project starts with one account, `alice@example.com` / `Correct-Horse-Battery-9`, standing in for an account the tester controls.

The server mimics the Firebase REST API, so a black-box scanner such as [BaaSGuard](https://github.com/cerberauth/baasguard) can be pointed at it with its host-override flags. Bearer ID tokens are decoded but not verified: they only stand in for Firebase's `request.auth`.

## How to run it

```bash
go run main.go serve
```

## Endpoints

- `POST /v1/accounts:signUp?key=` — anonymous or email/password sign-up
- `POST /v1/accounts:signInWithPassword?key=` — sign in
- `POST /v1/accounts:createAuthUri?key=` — provider lookup
- `POST /v1/accounts:update?key=` — change the password
- `POST /v1/accounts:delete?key=` — delete the account
- `POST /v1/token?key=` — exchange a refresh token (Secure Token API)

## Modes

The server supports two modes, toggled with the `--vulnerable` flag on the `serve` command (defaults to `true`):

```bash
# vulnerable: weak Auth configuration
go run main.go serve --vulnerable=true

# fixed: no anonymous auth, strong password policy, email enumeration protection,
# sign-in throttling, authorized domains, refresh tokens revoked on password change
go run main.go serve --vulnerable=false
```

## Scan it

```bash
baasguard scan --api-key AIzaChallenge --auth-host http://localhost:8080 --securetoken-host http://localhost:8080 \
  --allow-account-creation --aggressive --account alice@example.com:Correct-Horse-Battery-9
```

## Disclaimer

The challenges provided in this repository are designed to be educational and for testing purposes only. Do not attempt to exploit vulnerabilities in systems or APIs without proper authorization. Always ensure that you have the necessary permissions to conduct security testing on any system or application.

---

Learn more about API security at [Cerberauth](https://www.cerberauth.com/)
