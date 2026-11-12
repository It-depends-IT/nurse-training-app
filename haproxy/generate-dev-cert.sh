#!/usr/bin/env sh
# Generates the local TLS certificate HAProxy serves on https://localhost.
#
# Uses mkcert when installed (certificate is trusted by your browser after
# `mkcert -install`), otherwise falls back to a self-signed OpenSSL cert
# (browser will show a warning you need to accept once).
#
# Output: haproxy/certs/dev.pem (certificate + private key, as HAProxy expects)
set -eu

DIR="$(cd "$(dirname "$0")" && pwd)/certs"
OUT="$DIR/dev.pem"
NAMES="localhost *.localhost 127.0.0.1 ::1"

if [ -f "$OUT" ] && [ "${1:-}" != "--force" ]; then
    echo "Certificate already exists at $OUT (use --force to regenerate)"
    exit 0
fi

mkdir -p "$DIR"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

if command -v mkcert >/dev/null 2>&1; then
    echo "Using mkcert"
    # shellcheck disable=SC2086
    mkcert -cert-file "$TMP/cert.pem" -key-file "$TMP/key.pem" $NAMES
elif command -v openssl >/dev/null 2>&1; then
    echo "mkcert not found, generating a self-signed certificate with openssl"
    openssl req -x509 -newkey rsa:2048 -nodes -sha256 -days 825 \
        -keyout "$TMP/key.pem" -out "$TMP/cert.pem" \
        -subj "/CN=localhost/O=Nurse Training App (dev)" \
        -addext "subjectAltName=DNS:localhost,DNS:*.localhost,IP:127.0.0.1,IP:::1" \
        -addext "keyUsage=critical,digitalSignature,keyEncipherment" \
        -addext "extendedKeyUsage=serverAuth" 2>/dev/null
else
    echo "Neither mkcert nor openssl is installed" >&2
    exit 1
fi

cat "$TMP/cert.pem" "$TMP/key.pem" > "$OUT"
chmod 644 "$OUT"

echo "Wrote $OUT"
