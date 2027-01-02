#!/bin/sh
# Build both downloads on a Mac with the Command Line Tools installed.
set -eu
cd "$(dirname "$0")/../.."
mkdir -p dist
# Fresh archives keep removed assets out. Publish only after both builds succeed.
work=$(mktemp -d "$PWD/dist/build.XXXXXXXX")
trap 'rm -rf "$work"' EXIT

# Both packages ship the same snapshot, without hidden editor or Finder files.
app="$work/Knifedrop.app"
resources="$app/Contents/Resources"
mkdir -p "$app/Contents/MacOS" "$resources"
rsync -a --exclude='.*' --exclude='/assets/look/' assets "$resources/"
go run ./tools/prepare "$resources/assets/look"

# Bundle the driver notices from exactly the versions in this build.
# The cross-compiled Windows driver has some platform-specific dependencies.
for target in darwin windows; do
    GOOS="$target" GOARCH=amd64 CGO_ENABLED=0 go list -deps -f '{{with .Module}}{{.Dir}}{{end}}' modernc.org/sqlite
done > "$work/sqlite-modules"
notices="$resources/SQLite-notices.txt"
sort -u "$work/sqlite-modules" | while IFS= read -r module; do
    [ -n "$module" ] || continue
    printf '\n%s\n' "${module##*/}"
    cat "$module"/LICENSE*
done > "$notices"

echo "Building Windows x64"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o "$work/Knifedrop.exe" ./cmd/game
zip -qj "$work/windows.zip" "$work/Knifedrop.exe" "$notices"
(cd "$resources" && zip -qr "$work/windows.zip" assets)

for arch in arm64 amd64; do
    echo "Building macOS $arch"
    GOOS=darwin GOARCH=$arch CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o "$work/$arch" ./cmd/game
done
lipo -create "$work/arm64" "$work/amd64" -output "$app/Contents/MacOS/Knifedrop"
cp cmd/game/Info.plist "$app/Contents/"
# Keep the loader's executable-relative path while storing data in Resources.
ln -s ../Resources/assets "$app/Contents/MacOS/assets"
codesign --force --sign - "$app"
codesign --verify --strict "$app"
ditto -c -k --norsrc --keepParent "$app" "$work/macos.zip"

mv "$work/windows.zip" dist/Knifedrop-windows-amd64.zip
mv "$work/macos.zip" dist/Knifedrop-macos-universal.zip
echo "Built dist/Knifedrop-windows-amd64.zip and dist/Knifedrop-macos-universal.zip"
