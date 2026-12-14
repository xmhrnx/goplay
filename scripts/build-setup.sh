#!/usr/bin/env bash
# Bundle the native player from giode build into a standalone Giode setup.
set -euo pipefail
cd "$(dirname "$0")/.."
platform=${1:?usage: build-setup.sh linux|windows [arch]}
arch=${2:-$(go env GOARCH)}
case "$platform" in
  macos) payload=(dist/macos/GoPlay.app) ;;
  linux) binary=goplaysetup; remover=uninstall; output=GoPlay-setup.run
    payload=(dist/linux/goplay dist/linux/com.mehran9675.goplay.{desktop,png}) ;;
  windows) binary=GoPlaySetup.exe; remover=Uninstall.exe; output=GoPlay-setup.exe
    app=dist/windows/GoPlay.exe
    if [ "$arch" != amd64 ]; then
      binary=GoPlaySetup-$arch.exe
      app=dist/windows/GoPlay-$arch.exe
    fi
    payload=("$app" dist/windows/*.dll) ;;
  *) echo "Expected macos, windows or linux" >&2; exit 2 ;;
esac
for f in "${payload[@]}"; do test -e "$f" || { echo "Missing $f" >&2; exit 1; }; done
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
cp go.mod go.sum installer/*.{go,gox,toml} assets/icon.png installer/aurora.png "$stage/"
cp -R installer/payload "$stage/"
export GIODE_VERSION=${GIODE_VERSION:-$(sed -n 's/^version = "\(.*\)"/\1/p' giode.toml)}
build() { (cd "$stage" && GOFLAGS="${GOFLAGS:-} -buildvcs=false" giode build "$@" -arch "$arch" "$platform"); }
if [ "$platform" = macos ]; then
  # Keep the original signed application intact, including the symlinks
  # and metadata of embedded frameworks. Setup has its own bundle ID.
  sed 's/^id = .*/id = "com.mehran9675.goplay.setup"/' installer/giode.toml > "$stage/giode.toml"
  ditto -c -k --sequesterRsrc --keepParent "${payload[0]}" "$stage/payload/app.zip"
  if [ -n "${GIODE_MACOS_IDENTITY:-}" ]; then build -release; else build; fi
  ditto -c -k --sequesterRsrc --keepParent "$stage/dist/macos/GoPlaySetup.app" dist/macos/GoPlay-setup.zip
  exit 0
fi
# The removal tool has the same interface but carries no copy of the player.
build
mv "$stage/dist/$platform/$binary" "$stage/$remover"
if [ "$platform" = windows ]; then
  cp "$app" "$stage/GoPlay.exe"
  payload[0]="$stage/GoPlay.exe"
fi
zip -1qj "$stage/payload/app.zip" "${payload[@]}" "$stage/$remover"
build
cp "$stage/dist/$platform/$binary" "dist/$platform/$output"
