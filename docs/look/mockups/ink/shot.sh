#!/bin/sh
# Usage: shot.sh page.html out.png [width height]
exec "${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}" --headless=new --disable-gpu --hide-scrollbars --no-first-run --allow-file-access-from-files --virtual-time-budget=20000 --user-data-dir="$(mktemp -d)" --window-size="${3:-1920},${4:-1080}" --screenshot="$2" "file://$PWD/$1"
