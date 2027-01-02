#!/bin/bash
# For the maintainer, once: makes the keys that releases are signed with, and gives them to
# GitHub. Needs Go, OpenSSL and GitHub's gh, signed in. It can be run again if it stops: it
# keeps what is there already. See docs/UPDATE_SIGNING.md and docs/MAC_SIGNING.md.
set -euo pipefail
cd "$(dirname "$0")/.."
repository=AHS12/click-guardian
folder="$HOME/click-guardian-signing"
certificate="$PWD/build/darwin/make-certificate.sh"
gh auth status > /dev/null || { echo "Sign in first, with: gh auth login"; exit 1; }
mkdir -p "$folder"

[ -e "$folder/click-guardian-sign.p12" ] || (cd "$folder" && bash "$certificate" > /dev/null)
grep -qE '^[A-Za-z0-9+/]{43}=' internal/update/keys.txt || go run ./cmd/sign-release --folder "$folder" --new-keys

gh secret set MAC_SIGN_P12 --repo $repository < "$folder/click-guardian-sign.p12.base64.txt"
gh secret set MAC_SIGN_PASSWORD --repo $repository < "$folder/click-guardian-sign.password.txt"
gh secret set UPDATE_SIGN_KEY --repo $repository < "$folder/update-key.txt"
echo
echo "Done. GitHub signs every release from now on."
echo "Keep a copy of this folder somewhere safe, and never share it: $folder"
