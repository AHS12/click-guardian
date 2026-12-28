#!/bin/bash
# Checks that the changelog starts with the version in build/build.conf, from which
# everything else takes it. With a release tag, checks that as well.
set -euo pipefail
cd "$(dirname "$0")/.."

version="$(sed -n 's/^VERSION=//p' build/build.conf | tr -d '\r')"
latest="$(sed -n 's/^## \([0-9.]*\).*/\1/p' CHANGELOG.md | head -1)"
if [ "$latest" != "$version" ]; then
    echo "::error file=CHANGELOG.md::CHANGELOG.md starts with $latest, but VERSION is $version"
    exit 1
fi
if [ $# -gt 0 ] && [ "${1#v}" != "$version" ]; then
    echo "::error file=build/build.conf::The tag is $1, but VERSION is $version"
    exit 1
fi
echo "Version $version"
