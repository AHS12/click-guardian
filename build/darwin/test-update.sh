#!/bin/bash
# For CI, after package.sh: has the helper replace an app with one that works, and then with
# one that doesn't. A small stand-in takes the window's place, as GitHub's Macs may not be
# able to open it. Don't run it on your own Mac: it closes a running Click Guardian.
set -euo pipefail
cd "$(dirname "$0")/../.."
work="$(mktemp -d)"
app="$work/Click Guardian.app"
update="$work/.click-guardian-update"
cache="$HOME/Library/Caches/ClickGuardian"
window="Contents/MacOS/click-guardian"

stand_in() { # app, what it reports, its name
    cat > "$1/$window" <<END
#!/bin/bash
echo "$3 \$*" >> "$work/opened"
case "\$*" in *--updated*)
    mkdir -p "$cache/update"
    echo \$\$ > "$cache/update/started"
    printf '%s' "$2" > "$cache/update/result.new"
    mv "$cache/update/result.new" "$cache/update/result"
esac
END
    chmod +x "$1/$window"
    codesign --force --sign - "$1"
}

run() { # what the new version reports
    rm -rf "$app" "$update" "$work/opened"
    cp -R "dist/darwin/Click Guardian.app" "$app"
    mkdir -p "$update/new"
    cp -R "$app" "$update/new/"
    stand_in "$update/new/Click Guardian.app" "$1" new
    "$app/$window" --finish-update 99999999 --stopped & helper=$!
    wait $helper && status=0 || status=$?
    sleep 2
    cat "$cache/update.log" "$work/opened" 2> /dev/null || true
}

run ok
[ "$status" = 0 ]
grep -q "^new --stopped --updated" "$work/opened"
[ ! -e "$update" ]
echo "--- updated"

run "error: does not work"
[ "$status" != 0 ]
file "$app/$window" | grep -q Mach-O # the real program is back
codesign --verify --deep --strict "$app"
[ ! -e "$update" ]
"$app/Contents/Helpers/Click Guardian Background.app/Contents/MacOS/click-guardian-background" --close || true
pkill -x click-guardian || true
rm -rf "$work"
echo "--- undone"
