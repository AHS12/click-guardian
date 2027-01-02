#!/bin/bash
# Signs an app, the one inside it first:  bash build/darwin/sign.sh "dist/Click Guardian.app"
# With MAC_SIGN_P12 (base64) and MAC_SIGN_PASSWORD it uses that certificate, from
# make-certificate.sh. macOS then knows a new version by it, and keeps the Accessibility
# permission. Without one each build is a stranger, but Apple silicon still runs it.
set -euo pipefail
app="$1"
helper="$app/Contents/Helpers/Click Guardian Background.app"
xattr -cr "$app"

if [ -z "${MAC_SIGN_P12:-}" ]; then
    echo "Signing without a certificate"
    codesign --force --sign - "$helper"
    codesign --force --sign - "$app"
else
    work="$(mktemp -d)"
    keychain="$work/sign.keychain-db"
    password="$(uuidgen)"
    before=()
    while IFS= read -r line; do before+=("$line"); done < <(security list-keychains -d user | sed 's/^ *"//; s/"$//')
    cleanup() {
        security list-keychains -d user -s "${before[@]}"
        security delete-keychain "$keychain" || true
        rm -rf "$work"
    }
    trap cleanup EXIT
    printf '%s' "$MAC_SIGN_P12" | base64 --decode > "$work/sign.p12"
    security create-keychain -p "$password" "$keychain"
    security unlock-keychain -p "$password" "$keychain"
    security import "$work/sign.p12" -k "$keychain" -P "$MAC_SIGN_PASSWORD" -T /usr/bin/codesign
    security set-key-partition-list -S apple-tool:,apple: -s -k "$password" "$keychain" > /dev/null
    security list-keychains -d user -s "$keychain" "${before[@]}"
    # Not "-v": nobody but us trusts this certificate, which doesn't matter here
    certificate="$(security find-identity -p codesigning "$keychain" | sed -n 's/^ *1) \([0-9A-F]\{40\}\) .*/\1/p' | head -1)"
    [ -n "$certificate" ] || { echo "There is no certificate for signing code in MAC_SIGN_P12"; exit 1; }
    sign() { # app, identifier
        codesign --force --keychain "$keychain" --sign "$certificate" --identifier "$2" \
            -r "=designated => identifier \"$2\" and certificate leaf = H\"$certificate\"" "$1"
    }
    sign "$helper" io.github.ahs12.click-guardian.background
    sign "$app" io.github.ahs12.click-guardian
fi
codesign --verify --deep --strict "$app"
codesign --display -r- "$app"
