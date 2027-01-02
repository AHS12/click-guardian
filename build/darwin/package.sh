#!/bin/bash
# Builds the universal app, its disk image, and the zip that the app updates itself from,
# into dist/release. Runs on a Mac with Xcode's command line tools and Go.
set -euo pipefail
cd "$(dirname "$0")/../.."

VERSION="$(sed -n 's/^VERSION=//p' build/build.conf | tr -d '\r')"
work=dist/darwin
out=dist/release
app="$work/Click Guardian.app"
helper="$app/Contents/Helpers/Click Guardian Background.app"
rm -rf "$work"
mkdir -p "$out" "$app/Contents/MacOS" "$app/Contents/Resources" "$helper/Contents/MacOS" "$helper/Contents/Resources"

export CGO_ENABLED=1 GOOS=darwin MACOSX_DEPLOYMENT_TARGET=12.0
export CGO_CFLAGS="-mmacosx-version-min=12.0" CGO_LDFLAGS="-mmacosx-version-min=12.0"
flags="-s -w -X click-guardian/internal/version.Version=$VERSION -X click-guardian/internal/version.GitCommit=$(git rev-parse --short HEAD) -X 'click-guardian/internal/version.BuildTime=$(date -u '+%Y-%m-%d %H:%M')'"

build() { # program, destination
    for arch in amd64 arm64; do
        GOARCH=$arch go build -trimpath -ldflags "$flags" -o "$work/$1-$arch" "./cmd/$1"
    done
    lipo -create -output "$2/$1" "$work/$1-amd64" "$work/$1-arm64"
}
build click-guardian "$app/Contents/MacOS"
build click-guardian-background "$helper/Contents/MacOS"

iconset="$work/icons.iconset"
mkdir -p "$iconset"
for size in 16 32 128 256 512; do
    sips -z $size $size build/appicon.png --out "$iconset/icon_${size}x${size}.png" >/dev/null
    sips -z $((size * 2)) $((size * 2)) build/appicon.png --out "$iconset/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns "$iconset" -o "$app/Contents/Resources/icons.icns"
cp "$app/Contents/Resources/icons.icns" "$helper/Contents/Resources/"

sed "s/@VERSION@/$VERSION/" build/darwin/Info.plist > "$app/Contents/Info.plist"
sed "s/@VERSION@/$VERSION/" build/darwin/Background-Info.plist > "$helper/Contents/Info.plist"
plutil -lint "$app/Contents/Info.plist" "$helper/Contents/Info.plist"

bash build/darwin/sign.sh "$app"

# Without extra attributes, which would add files to the app and break its signature
zip="$PWD/$out/click-guardian-$VERSION-mac-universal.zip"
rm -f "$zip"
(cd "$work" && zip -qryX "$zip" "Click Guardian.app")

staging="$work/dmg"
mkdir -p "$staging"
cp -R "$app" "$staging/"
ln -s /Applications "$staging/Applications"
dmg="$out/click-guardian-$VERSION-mac-universal.dmg"
rm -f "$dmg"
# macOS sometimes still scans the new files, and then this fails with "Resource busy"
for try in 1 2 3 4 5; do
    hdiutil create -volname "Click Guardian" -srcfolder "$staging" -ov -format UDZO "$dmg" && break
    [ "$try" -lt 5 ] || exit 1
    sleep 5
done
ls -l "$out"
