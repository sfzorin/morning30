#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -r "$tmp"' EXIT
setdir="$tmp/morning30.iconset"
mkdir "$setdir"
for size in 16 32 128 256 512; do
  for scale in 1 2; do
    pixels=$((size * scale))
    suffix=''
    if [ "$scale" = 2 ]; then suffix='@2x'; fi
    sips -z "$pixels" "$pixels" ../ios/Morning30/Assets.xcassets/AppIcon.appiconset/icon-1024.png --out "$setdir/icon_${size}x${size}${suffix}.png" >/dev/null
  done
done
iconutil -c icns "$setdir" -o Morning30Mac/morning30.icns
