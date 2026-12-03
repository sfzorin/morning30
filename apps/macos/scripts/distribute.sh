#!/bin/bash
# Build from a clean tree with Apple's Xcode and macOS command-line tools.
set -euo pipefail
mode=${1:-}
if [[ "$mode" != preview && "$mode" != release ]]; then echo "Usage: $0 preview|release" >&2; exit 2; fi
root=$(cd "$(dirname "$0")/.." && pwd)
out=${MORNING30_MAC_OUTPUT:-"$root/../build/mac"}
mkdir -p "$out"
out=$(cd "$out" && pwd)
work=$(mktemp -d "$out/.build-XXXXXXXX")
trap 'rm -rf "$work"' EXIT
entitlements="$root/Morning30Mac/Desktop.entitlements"
if [[ "$mode" = release ]]; then
    : "${DEVELOPER_ID_APPLICATION:?Set the full Developer ID Application identity name shown by security find-identity -v -p codesigning}"
    : "${NOTARY_PROFILE:?Set the name of the notarytool Keychain profile}"
    if [[ "$DEVELOPER_ID_APPLICATION" != 'Developer ID Application: '* ]]; then
        echo 'Select a Developer ID Application identity.' >&2; exit 2
    fi
    if ! security find-identity -v -p codesigning | grep -F -- "\"$DEVELOPER_ID_APPLICATION\"" >/dev/null; then
        echo 'The selected Developer ID identity and its private key must be available in Keychain.' >&2; exit 1
    fi
fi
xcodebuild -project "$root/Morning30Mac.xcodeproj" -scheme Morning30Mac -configuration Release \
  -derivedDataPath "$out/DerivedData" -destination 'generic/platform=macOS,variant=Mac Catalyst' \
  ARCHS='arm64 x86_64' ONLY_ACTIVE_ARCH=NO CODE_SIGNING_ALLOWED=NO build
built="$out/DerivedData/Build/Products/Release-maccatalyst/morning30.app"
version=$(/usr/libexec/PlistBuddy -c 'Print :CFBundleShortVersionString' "$built/Contents/Info.plist")
bundle=$(/usr/libexec/PlistBuddy -c 'Print :CFBundleIdentifier' "$built/Contents/Info.plist")
[[ "$bundle" = com.morning30.mac ]]
archs=$(lipo -archs "$built/Contents/MacOS/morning30")
for arch in arm64 x86_64; do
    if [[ " $archs " != *" $arch "* ]]; then echo "Missing architecture: $arch" >&2; exit 1; fi
done
mkdir "$work/image"
app="$work/image/morning30.app"
ditto "$built" "$app"
ln -s /Applications "$work/image/Applications"
name="morning30-$version-mac"
if [[ "$mode" = preview ]]; then name="$name-unsigned-preview"; fi
final="$out/$name.dmg"
if [[ -e "$final" ]]; then echo "Already exists: $final. Set MORNING30_MAC_OUTPUT to a fresh directory to build another copy." >&2; exit 1; fi
image="$work/$name.dmg"
notarize() {
    local target=$1 label=$2 report status
    report=$(mktemp "$out/notary-$label-XXXXXXXX")
    xcrun notarytool submit "$target" --keychain-profile "$NOTARY_PROFILE" --wait --output-format json >"$report"
    status=$(plutil -extract status raw -o - "$report")
    if [[ "$status" != Accepted ]]; then
        echo "Notarization status: $status. Submission ID and details: $report" >&2; exit 1
    fi
}
if [[ "$mode" = release ]]; then
    codesign --force --timestamp --options runtime --sign "$DEVELOPER_ID_APPLICATION" --entitlements "$entitlements" "$app"
    codesign --verify --deep --strict --verbose=2 "$app"
    ditto -c -k --keepParent "$app" "$work/application.zip"
    notarize "$work/application.zip" app
    xcrun stapler staple "$app"
    xcrun stapler validate "$app"
fi
hdiutil create -ov -volname morning30 -fs HFS+ -srcfolder "$work/image" -format UDZO "$image"
hdiutil verify "$image"
if [[ "$mode" = release ]]; then
    codesign --timestamp --sign "$DEVELOPER_ID_APPLICATION" --identifier com.morning30.mac.dmg "$image"
    notarize "$image" dmg
    xcrun stapler staple "$image"
    xcrun stapler validate "$image"
    codesign --verify --verbose=2 "$image"
    spctl --assess --type open --context context:primary-signature --verbose=4 "$image"
    mkdir "$work/mounted"
    hdiutil attach -readonly -nobrowse -mountpoint "$work/mounted" "$image"
    trap 'hdiutil detach "$work/mounted" >/dev/null; rm -rf "$work"' EXIT
    installed="$work/mounted/morning30.app"
    codesign --verify --deep --strict --verbose=2 "$installed"
    xcrun stapler validate "$installed"
    spctl --assess --type execute --verbose=4 "$installed"
    syspolicy_check distribution "$installed"
    hdiutil detach "$work/mounted"
    trap 'rm -rf "$work"' EXIT
fi
mv "$image" "$final"
shasum -a 256 "$final"
