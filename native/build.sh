#!/usr/bin/env bash
# Builds the SayRel Swift helper dylibs as universal (arm64 + x86_64)
# binaries into resources/darwin/lib/, where mygo packages them for macOS.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SWIFT_DIR="$ROOT/native/swift"
OUT="$ROOT/resources/darwin/lib"
MODULE_CACHE="$ROOT/.build/modulecache"
mkdir -p "$MODULE_CACHE" "$OUT"

build() {
  local name="$1"
  local src="$SWIFT_DIR/${name}.swift"
  local fat="$OUT/lib${name}.dylib"
  local arm64="$OUT/.${name}-arm64.dylib"
  local x86_64="$OUT/.${name}-x86_64.dylib"

  echo "==> building $name (arm64)"
  xcrun swiftc -O -whole-module-optimization \
    -target arm64-apple-macos13.0 \
    -emit-library -module-name "$name" \
    -module-cache-path "$MODULE_CACHE" \
    -o "$arm64" "$src"

  echo "==> building $name (x86_64)"
  xcrun swiftc -O -whole-module-optimization \
    -target x86_64-apple-macos13.0 \
    -emit-library -module-name "$name" \
    -module-cache-path "$MODULE_CACHE" \
    -o "$x86_64" "$src"

  echo "==> lipo $name"
  lipo -create "$arm64" "$x86_64" -output "$fat"
  rm -f "$arm64" "$x86_64"
  # Strip removable Finder/FileProvider xattrs; com.apple.provenance is
  # harmless to codesign but may remain (it is kernel-protected).
  xattr -c "$fat" 2>/dev/null || true
  echo "   -> $fat"
}

helpers=("$@")
if [ ${#helpers[@]} -eq 0 ]; then
  helpers=(InputHelper KeyboardHelper ContextHelper UtilHelper AudioHelper KeychainHelper LearningHelper LearningInputHelper)
fi
for helper in "${helpers[@]}"; do
  case "$helper" in InputHelper|KeyboardHelper|ContextHelper|UtilHelper|AudioHelper|KeychainHelper|LearningHelper|LearningInputHelper) ;;
    *) echo "Unknown helper: $helper" >&2; exit 1 ;;
  esac
  build "$helper"
done

echo "done"
