#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
export MACOSX_DEPLOYMENT_TARGET=14.0
if ! command -v go >/dev/null; then
    export PATH="$HOME/.local/opt/navigate-go/bin:$PATH"
fi
contents="$PWD/build/NavigateEverywhere.app/Contents"
mkdir -p "$contents/MacOS" "$contents/Resources"
swiftc -O -target "$(uname -m)-apple-macosx14.0" SafariSwitcher.swift -o "$contents/MacOS/SafariSwitcher"
codesign --force --sign - "$contents/MacOS/SafariSwitcher"
cp safari-tabs.applescript "$contents/Resources/"
cp config/navigate.toml "$contents/Resources/"
cp THIRD_PARTY_NOTICES.txt "$contents/Resources/"
export CGO_CFLAGS="-mmacosx-version-min=14.0"
export CGO_LDFLAGS="-mmacosx-version-min=14.0"
cd neru
CGO_ENABLED=1 go build -buildvcs=false -trimpath \
    -ldflags="-X 'github.com/y3owk1n/neru/internal/cli.defaultConfigPath=@bundle'" \
    -o "$contents/MacOS/neru" ./cmd/neru
sed -e 's/>Neru</>NavigateEverywhere</g' -e 's/com.y3owk1n.neru/local.navigateeverywhere.app/g' \
    -e 's/BUNDLE_VERSION/1/g' -e 's/SHORT_VERSION/0.1.0/g' -e 's/BUILD_ID/local/g' \
    resources/Info.plist.template > "$contents/Info.plist"
plutil -insert NSAppleEventsUsageDescription -string "NavigateEverywhere uses Safari to list windows and switch or close tabs when you use a shortcut." "$contents/Info.plist"
cp resources/icon.icns "$contents/Resources/"
cp LICENSE "$contents/Resources/"
codesign --force --sign - "$contents/.."
codesign --verify --deep --strict "$contents/.."
"$contents/MacOS/neru" config validate
