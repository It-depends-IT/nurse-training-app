#!/usr/bin/env sh
# Generates the local TLS certificate HAProxy serves on https://localhost.
#
# Requires mkcert (https://github.com/FiloSottile/mkcert). Also runs
# `mkcert -install` so your browser trusts the certificates it creates, and
# adds the same CA to Waterfox profiles, which mkcert doesn't handle itself.
#
# Output: haproxy/certs/dev.pem (certificate + private key, as HAProxy expects)
set -eu

DIR="$(cd "$(dirname "$0")" && pwd)/certs"
OUT="$DIR/dev.pem"
NAMES="localhost *.localhost 127.0.0.1 ::1"

if ! command -v mkcert >/dev/null 2>&1; then
    echo "mkcert is not installed, see https://github.com/FiloSottile/mkcert#installation" >&2
    exit 1
fi

mkcert -install

# mkcert only knows Firefox and Chrome profiles, so also trust its CA in
# Waterfox. Re-adding an existing CA is a no-op; restart Waterfox afterwards.
CA="$(mkcert -CAROOT)/rootCA.pem"
for DB in "$HOME"/.waterfox/*/cert9.db \
          "$HOME"/.var/app/net.waterfox.waterfox/.waterfox/*/cert9.db \
          "$HOME/Library/Application Support/Waterfox/Profiles"/*/cert9.db; do
    [ -f "$DB" ] || continue
    if ! command -v certutil >/dev/null 2>&1; then
        echo "certutil not found (install nss-tools), skipping Waterfox" >&2
        break
    fi
    PROFILE="$(dirname "$DB")"
    certutil -A -d "sql:$PROFILE" -t "C,," -n "mkcert development CA" -i "$CA"
    echo "Trusted mkcert CA in Waterfox profile $PROFILE"
done

if [ -f "$OUT" ] && [ "${1:-}" != "--force" ]; then
    echo "Certificate already exists at $OUT (use --force to regenerate)"
    exit 0
fi

mkdir -p "$DIR"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

mkcert -cert-file "$TMP/cert.pem" -key-file "$TMP/key.pem" $NAMES

cat "$TMP/cert.pem" "$TMP/key.pem" > "$OUT"
chmod 644 "$OUT"

echo "Wrote $OUT"
