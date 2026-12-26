#!/usr/bin/env bash
# Detect logging statements in backend Go code that may expose secrets or unmasked PII.
set -euo pipefail

repo_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

# Exclude test files and the sanitization package itself.
matches="$(grep -rnE \
  '(log\.(Print|Printf|Println|Fatal|Fatalf|Panic|Panicf)|Logger\.(Debug|Info|Warn|Error|Fatal|Panic)|zap\.(String|Any))\([^)]*(PlainText|Password|JWTSecret|PrivateKey|SecretKey|APIKey|AccessToken|RefreshToken|Authorization)' \
  backend \
  --include='*.go' \
  --exclude='*_test.go' \
  --exclude-dir='logger' || true)"

if [[ -n "$matches" ]]; then
  echo "ERROR: Potential sensitive data exposure in logging statements:"
  echo "$matches"
  exit 1
fi

echo "Log safety check passed."
