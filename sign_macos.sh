#!/bin/sh
# Signs the two macOS programs in dist/ with Developer ID and sends them to Apple, whose ticket lets macOS open them after a download.
# Needs APPLE_TEAM, the ID of a paid developer team whose account is signed in to Xcode. Xcode holds the certificate and the password,
# and it cannot read them while the screen is locked.
# Xcode sends only apps to Apple, so an empty app carries the programs there. The ticket covers each program in it.
set -e
cd "$(dirname "$0")"
: "${APPLE_TEAM:?Set APPLE_TEAM to the ID of the developer team}"
ID=online.huangjin.poe2-tree
PROGRAMS="poe2-tree-macos-arm64 poe2-tree-macos-intel"
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
ARCHIVE=$WORK/poe2-tree.xcarchive
APP=$ARCHIVE/Products/Applications/poe2-tree.app
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Helpers"

echo 'int main(void) { return 0; }' > "$WORK/empty.c"
clang -arch arm64 -arch x86_64 -mmacosx-version-min=12.0 -o "$APP/Contents/MacOS/carrier" "$WORK/empty.c"
cat > "$APP/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>$ID.carrier</string>
<key>CFBundleName</key><string>poe2-tree</string>
<key>CFBundleExecutable</key><string>carrier</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleInfoDictionaryVersion</key><string>6.0</string>
<key>CFBundleShortVersionString</key><string>1.0</string>
<key>CFBundleVersion</key><string>1.0</string>
<key>CFBundleSupportedPlatforms</key><array><string>MacOSX</string></array>
<key>LSMinimumSystemVersion</key><string>12.0</string>
</dict></plist>
EOF
cat > "$ARCHIVE/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>ArchiveVersion</key><integer>2</integer>
<key>CreationDate</key><date>$(date -u +%Y-%m-%dT%H:%M:%SZ)</date>
<key>Name</key><string>poe2-tree</string>
<key>SchemeName</key><string>poe2-tree</string>
<key>ApplicationProperties</key><dict>
<key>ApplicationPath</key><string>Applications/poe2-tree.app</string>
<key>Architectures</key><array><string>arm64</string><string>x86_64</string></array>
<key>CFBundleIdentifier</key><string>$ID.carrier</string>
<key>CFBundleShortVersionString</key><string>1.0</string>
<key>CFBundleVersion</key><string>1.0</string>
<key>SigningIdentity</key><string>Apple Development</string>
<key>Team</key><string>$APPLE_TEAM</string>
</dict>
</dict></plist>
EOF
cat > "$WORK/options.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>method</key><string>developer-id</string>
<key>destination</key><string>upload</string>
<key>signingStyle</key><string>automatic</string>
<key>teamID</key><string>$APPLE_TEAM</string>
</dict></plist>
EOF

# Xcode replaces these signatures, and keeps the name and the hardened runtime that Apple asks for.
for program in $PROGRAMS; do
  cp "dist/$program" "$APP/Contents/Helpers/"
  codesign --force --options runtime --timestamp --identifier "$ID" --sign 'Apple Development' "$APP/Contents/Helpers/$program"
done
codesign --force --options runtime --timestamp --sign 'Apple Development' "$APP"

echo 'Sending the programs to Apple'
xcodebuild -exportArchive -archivePath "$ARCHIVE" -exportPath "$WORK/sent" -exportOptionsPlist "$WORK/options.plist" \
  -allowProvisioningUpdates > "$WORK/log" 2>&1 || { tail -20 "$WORK/log"; exit 1; }

# Xcode keeps what it sent. Apple files its ticket under the hash of each program, and macOS looks it up on the first start,
# so the programs can go out before Apple answers, but only these files and not a new build.
for program in $PROGRAMS; do
  cp "$ARCHIVE"/Submissions/*/poe2-tree.app/Contents/Helpers/"$program" dist/
  codesign --verify --strict "dist/$program"
done
echo 'Signed. "spctl --assess --verbose=2 --type install dist/poe2-tree-macos-arm64" prints "Notarized Developer ID" when Apple is done'
