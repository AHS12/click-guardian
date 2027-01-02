#!/bin/bash
# Makes the certificate that every Mac release is signed with. Run it once, in a folder
# outside this repository:  bash .../build/darwin/make-certificate.sh
# It writes click-guardian-sign.p12 and the two secrets for GitHub. Keep a copy of all
# three somewhere safe: with another certificate, everyone on a Mac has to allow the app
# again, and copies with the old one refuse to update themselves.
set -euo pipefail
out=click-guardian-sign
for f in "$out.p12" "$out.p12.base64.txt" "$out.password.txt"; do
    [ ! -e "$f" ] || { echo "$f is here already. Use that one."; exit 1; }
done
umask 077
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

cat > "$work/config" <<'END'
[req]
prompt = no
distinguished_name = name
x509_extensions = extensions
[name]
CN = Click Guardian
[extensions]
basicConstraints = critical, CA:false
keyUsage = critical, digitalSignature
extendedKeyUsage = critical, codeSigning
END
(
    cd "$work"
    openssl req -x509 -newkey rsa:2048 -nodes -days 7300 -config config \
        -keyout key.pem -out certificate.pem 2> /dev/null
    openssl rand -hex 24 | tr -d '\r\n' > password
    # macOS can't read the newer encryption that OpenSSL 3 uses by default
    openssl pkcs12 -export -name "Click Guardian" -inkey key.pem -in certificate.pem \
        -certpbe PBE-SHA1-3DES -keypbe PBE-SHA1-3DES -macalg sha1 -passout file:password -out sign.p12
)
cp "$work/sign.p12" "$out.p12"
base64 < "$work/sign.p12" | tr -d '\r\n' > "$out.p12.base64.txt"
cp "$work/password" "$out.password.txt"
echo "Add these to GitHub, and then keep the files somewhere safe:"
echo "  gh secret set MAC_SIGN_P12 --repo AHS12/click-guardian < $out.p12.base64.txt"
echo "  gh secret set MAC_SIGN_PASSWORD --repo AHS12/click-guardian < $out.password.txt"
