#!/bin/bash
# Builds the .deb, .rpm, Arch package and AppImage into dist/release. Runs on Linux:
#   sudo apt-get install build-essential pkg-config libgl1-mesa-dev xorg-dev \
#     libwayland-dev libxkbcommon-dev librsvg2-bin file
#   go install github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.46.3
set -euo pipefail
cd "$(dirname "$0")/../.."

VERSION="$(sed -n 's/^VERSION=//p' build/build.conf | tr -d '\r')"
export VERSION
work=dist/linux
out=dist/release
rm -rf "$work"
mkdir -p "$work" "$out"

flags="-s -w -X click-guardian/internal/version.Version=$VERSION -X click-guardian/internal/version.GitCommit=$(git rev-parse --short HEAD) -X 'click-guardian/internal/version.BuildTime=$(date -u '+%Y-%m-%d %H:%M')'"
CGO_ENABLED=1 go build -trimpath -ldflags "$flags" -o "$work/click-guardian" ./cmd/click-guardian
CGO_ENABLED=0 go build -trimpath -ldflags "$flags" -o "$work/click-guardian-background" ./cmd/click-guardian-background

for size in 16 24 32 48 64 128 256 512; do
    folder="$work/icons/hicolor/${size}x${size}/apps"
    mkdir -p "$folder"
    rsvg-convert -w $size -h $size assets/icon-modern-shield-solid.svg -o "$folder/click-guardian.png"
done
mkdir -p "$work/icons/hicolor/scalable/apps"
cp assets/icon-modern-shield-solid.svg "$work/icons/hicolor/scalable/apps/click-guardian.svg"

for format in deb rpm archlinux; do
    case $format in
        deb) name="click-guardian-$VERSION-linux-amd64.deb" ;;
        rpm) name="click-guardian-$VERSION-linux-x86_64.rpm" ;;
        archlinux) name="click-guardian-$VERSION-linux-x86_64.pkg.tar.zst" ;;
    esac
    nfpm package --config build/linux/nfpm.yaml --packager $format --target "$out/$name"
done

# linuxdeploy in a fixed version, checked, rather than its changing "continuous" build
release=1-alpha-20251107-1
sum=c20cd71e3a4e3b80c3483cef793cda3f4e990aca14014d23c544ca3ce1270b4d
tool="$work/linuxdeploy-x86_64.AppImage"
curl -fsSL -o "$tool" "https://github.com/linuxdeploy/linuxdeploy/releases/download/$release/linuxdeploy-x86_64.AppImage"
echo "$sum  $tool" | sha256sum -c
chmod +x "$tool"
export APPIMAGE_EXTRACT_AND_RUN=1 # works without FUSE
export LDAI_OUTPUT="$out/click-guardian-$VERSION-linux-x86_64.AppImage"
chmod +x build/linux/AppRun
"$tool" --appdir "$work/AppDir" \
    -e "$work/click-guardian" -e "$work/click-guardian-background" \
    -d build/linux/io.github.ahs12.click-guardian.desktop \
    -i "$work/icons/hicolor/256x256/apps/click-guardian.png" \
    --custom-apprun build/linux/AppRun --output appimage

ls -l "$out"
