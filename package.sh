#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
./build.sh
cd build
name="NavigateEverywhere-$(uname -m)"
ditto -c -k --keepParent --norsrc --noextattr NavigateEverywhere.app "$name.zip"
shasum -a 256 "$name.zip" > "$name.zip.sha256"
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
ditto -x -k "$name.zip" "$stage/Team Mac"
app="$stage/Team Mac/NavigateEverywhere.app"
codesign --verify --deep --strict "$app"
"$app/Contents/MacOS/neru" config validate
"$app/Contents/MacOS/SafariSwitcher" --test
test -s "$app/Contents/Resources/safari-tabs.applescript"
shasum -a 256 -c "$name.zip.sha256"
