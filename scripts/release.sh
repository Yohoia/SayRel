#!/usr/bin/env bash
# Build in isolation so Finder metadata and stale helper libraries stay out.
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
export GOCACHE="${GOCACHE:-/private/tmp/mygo-sayrel-gocache}"
mode=${1:-local}
case "$mode" in
  local) identity=- ;;
  draft)
    identity=${SAYREL_SIGN_IDENTITY:?Set SAYREL_SIGN_IDENTITY to your Developer ID Application identity}
    : "${SAYREL_NOTARY_PROFILE:?Set SAYREL_NOTARY_PROFILE to your notarytool keychain profile}"
    [[ "$identity" == "Developer ID Application: "* ]] || exit 1
    if [[ -n "$(git status --porcelain)" ]]; then
      echo "Commit the release version and changelog before creating a draft." >&2
      exit 1
    fi
    ;;
  *) echo "Usage: bash scripts/release.sh [local|draft]" >&2; exit 2 ;;
esac

key="$HOME/Library/Application Support/mygo/update-keys/SayRel/mygo-update.key"
if [[ -z "${MYGO_UPDATER_PRIVATE_KEY:-}" && ! -s "$key" ]]; then
  echo "Missing SayRel signing key. Restore $key or set MYGO_UPDATER_PRIVATE_KEY." >&2
  exit 1
fi

stage=$(mktemp -d /private/tmp/sayrel-release.XXXXXXXX)
trap 'rm -rf "$stage"' EXIT
git ls-files -z -- go.mod go.sum main.go internal native resources ui sayrel.entitlements |
  COPYFILE_DISABLE=1 tar -cf - --null -T - | tar -xf - -C "$stage"
cp -X mygo.json CHANGELOG.md "$stage/"
cd "$stage"
if [[ "$mode" == draft ]]; then
  plutil -insert macos.notarize -json '{}' mygo.json
  plutil -insert macos.notarize.keychainProfile -string "$SAYREL_NOTARY_PROFILE" mygo.json
  plutil -convert json mygo.json
fi
bash native/build.sh
export MYGO_UPDATER_PRIVATE_KEY="${MYGO_UPDATER_PRIVATE_KEY:-$(cat "$key")}"
go tool mygo build -platform darwin/arm64 -sign "$identity"
unset MYGO_UPDATER_PRIVATE_KEY
version=$(plutil -extract version raw mygo.json)
repo=$(plutil -extract updates.github raw mygo.json)
cd build/darwin-arm64
manifest=update-darwin-arm64.json
archive="sayrel-$version-darwin-arm64.tar.gz"
dmg="sayrel-$version-arm64.dmg"
test -s "$manifest" && test -s "$archive" && test -s "$dmg" || exit 1
codesign --verify --deep --strict SayRel.app
dest="$root/build/releases/$mode/$version"
mkdir -p "$dest"
cp -X "$manifest" "$archive" "$dmg" "$dest/"
echo "Release files: $dest"
if [[ "$mode" == draft ]]; then
  plutil -extract notes raw "$manifest" > "$stage/notes.md"
  gh release create "v$version" --repo "$repo" --target "$(git -C "$root" rev-parse HEAD)" \
    --draft --title "SayRel $version" --notes-file "$stage/notes.md" "$manifest" "$archive" "$dmg"
fi
