#!/bin/sh
# Builds the card builder as a Mac app that you can open from Finder. Run it with:
# mise run cards-app
set -eu
cd "$(dirname "$0")/../.."

app="dist/Knifedrop Card Builder.app"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# The app remembers which code it was built from, so it can tell you when it's old.
built=$(go run ./cmd/studio -fingerprint)
new="$work/new.app/Contents"
mkdir -p "$new/MacOS" "$new/Resources" "$work/icon.iconset"
go build -tags production -trimpath -ldflags "-s -w -X main.built=$built" -o "$new/MacOS/cards" ./cmd/studio

for size in 16 32 128 256 512; do
	sips -z $size $size cmd/studio/icon.png --out "$work/icon.iconset/icon_${size}x$size.png" >/dev/null
	sips -z $((size * 2)) $((size * 2)) cmd/studio/icon.png --out "$work/icon.iconset/icon_${size}x$size@2x.png" >/dev/null
done
iconutil -c icns "$work/icon.iconset" -o "$new/Resources/icon.icns"

cat >"$new/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key><string>Knifedrop Card Builder</string>
	<key>CFBundleIdentifier</key><string>dev.knifedrop.cards</string>
	<key>CFBundleExecutable</key><string>cards</string>
	<key>CFBundleIconFile</key><string>icon</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleShortVersionString</key><string>1.0</string>
	<key>CFBundleVersion</key><string>1</string>
	<key>LSMinimumSystemVersion</key><string>13.0</string>
	<key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
PLIST
codesign --force --sign - "$work/new.app" 2>/dev/null # for this Mac only

# Only replace the last one now that everything has worked.
mkdir -p dist
rm -rf "$app"
mv "$work/new.app" "$app"
echo "It's at $app. You can move it to your Applications folder."
