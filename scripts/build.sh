#!/bin/bash
# Builds both programs for this computer into dist/dev. Packages for others to install are
# made by build/linux/package.sh and build/darwin/package.sh.
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p dist/dev
flags="-X click-guardian/internal/version.Version=$(sed -n 's/^VERSION=//p' build/build.conf | tr -d '\r')-dev"
go build -ldflags "$flags" -o dist/dev/click-guardian ./cmd/click-guardian
go build -ldflags "$flags" -o dist/dev/click-guardian-background ./cmd/click-guardian-background
ls -l dist/dev
