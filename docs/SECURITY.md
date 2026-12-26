# Backend security configuration

For vulnerability reporting, see the root [security policy](../SECURITY.md).

## JWT signing keys

`JWT_SECRET` is mandatory in every environment. The backend exits before
connecting to services if it is absent, blank, or shorter than 32 characters.
It has no fallback. HTTP access/refresh tokens and WebSocket authentication all
use the validated value. The performance test client must use the same secret.

Run `./scripts/generate_jwt_secret.sh` to generate 32 random bytes represented as
64 hexadecimal characters. Supply the result through a secret manager, Docker
secret, or an untracked local `.env` file with restricted permissions. Use a
different key for each environment and for other purposes such as CSRF or webhook
verification. Do not put secrets in source code, logs, PRs, or shared examples.

Startup warns about common placeholder/password words and values with fewer
than eight distinct characters, without logging the secret. This heuristic is
not an entropy guarantee: use a cryptographic generator even when no warning
appears. A long weak value meets the length requirement but still needs replacing.

Rotate keys when compromised and according to your deployment policy. All
instances must receive the same new value. Rotation invalidates existing JWTs,
including refresh tokens, so plan for users to sign in again and WebSocket clients
to reconnect. The application does not currently support overlapping signing keys.

## CSRF protection

When `CSRF_SECRET` is configured, POST, PUT, PATCH, and DELETE requests must send
that exact value in `X-CSRF-Token`. Verification uses
`crypto/subtle.ConstantTimeCompare` rather than string equality. For equal-length
tokens the comparison does not depend on the position of the first mismatch;
tokens of a different length are rejected. GET, HEAD, and OPTIONS remain exempt.
An unset `CSRF_SECRET` preserves the existing behavior of disabling this middleware.

Generate an independent random CSRF value and deliver it only to trusted clients
over HTTPS. This middleware uses a shared token, not a per-session synchronizer
token protocol; configuring it does not replace origin controls, secure cookie
settings, or careful management of which clients receive the token.

Regression tests cover every protected method, equal-length mismatches at the
first/middle/last byte, missing/truncated/longer tokens, and the standard-library
comparison primitive. They avoid flaky wall-clock timing assertions.

## Database queries

Bind values with SQL placeholders, including filters and date granularity.
See [Development](DEVELOPMENT.md) for examples, the SQL review checklist, and the
Semgrep check used by CI.

## CORS configuration

`FRONTEND_URL` defines the comma-separated list of trusted frontend origins
allowed to make credentialed cross-origin requests (`Access-Control-Allow-Credentials: true`).
Wildcard `*` origins are rejected. In non-release builds without `FRONTEND_URL`,
`http://localhost:3000` is allowed by default; in production (`GIN_MODE=release`),
set `FRONTEND_URL` explicitly to your deployed frontend origin.

## Application logging security

All backend logs are emitted as structured JSON (`zap`) to `stdout`, controlled by
`LOG_LEVEL` (`debug`, `info`, `warn`, `error`; default `info`).

### Prohibited log data

Never log:
- JWT access or refresh tokens, session tokens, or `Authorization` / `Cookie` / `X-API-Key` / `X-CSRF-Token` headers
- User passwords, password hashes, OTPs, or reset/verification tokens
- Stellar secret keys (`S...`), private keys, mnemonics, or signing secrets
- Unmasked email bodies, phone numbers, or other raw PII

### Sanitization utilities

Use the helpers in `backend/logger/logger.go` and `middleware.SanitizedRequestLogger`:
- `logger.MaskEmail` masks email addresses (`elena@domain.com` -> `e***@domain.com`)
- `logger.MaskPhone` masks phone numbers (`+15551234567` -> `***4567`)
- `logger.MaskToken` / `logger.RedactSensitive` / `logger.SafeField` redact credentials and secrets
- `logger.SanitizeHeaders`, `logger.SanitizeQuery`, `logger.SanitizeJSON` redact sensitive HTTP request/response data

Run `./scripts/check_log_safety.sh` (also enforced in CI) to verify no banned secret patterns are logged.
