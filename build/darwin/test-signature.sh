#!/bin/bash
# For CI, after package.sh: signs two versions with a throwaway certificate, and checks that
# the second meets the first one's requirement. That is what macOS goes by to keep the
# Accessibility permission.
set -euo pipefail
cd "$(dirname "$0")/../.."
here="$PWD"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
mkdir "$work/certificate"
(cd "$work/certificate" && bash "$here/build/darwin/make-certificate.sh" > /dev/null)
MAC_SIGN_P12="$(cat "$work/certificate/click-guardian-sign.p12.base64.txt")"
MAC_SIGN_PASSWORD="$(cat "$work/certificate/click-guardian-sign.password.txt")"
inner="Contents/Helpers/Click Guardian Background.app"
rule() { codesign --display -r- "$1" 2> /dev/null | sed -n 's/.*designated => //p'; }

for version in 1.0.0 1.0.1; do
    cp -R "dist/darwin/Click Guardian.app" "$work/$version.app"
    for app in "$work/$version.app" "$work/$version.app/$inner"; do
        plutil -replace CFBundleShortVersionString -string "$version" "$app/Contents/Info.plist"
    done
done
cp -R "$work/1.0.1.app" "$work/stranger.app"

export MAC_SIGN_P12 MAC_SIGN_PASSWORD
bash build/darwin/sign.sh "$work/1.0.0.app"
bash build/darwin/sign.sh "$work/1.0.1.app"
MAC_SIGN_P12="" bash build/darwin/sign.sh "$work/stranger.app"
for part in "" "/$inner"; do
    codesign --verify -R "=$(rule "$work/1.0.0.app$part")" "$work/1.0.1.app$part"
    if codesign --verify -R "=$(rule "$work/1.0.0.app$part")" "$work/stranger.app$part" 2> /dev/null; then
        echo "An app signed by someone else counts as ours"
        exit 1
    fi
done
echo "A new version counts as the same app"
