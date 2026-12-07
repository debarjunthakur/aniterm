#!/bin/sh
# aniterm installer for Linux and macOS.
#   curl -fsSL https://raw.githubusercontent.com/debarjunthakur/aniterm/main/install.sh | sh
#
# It downloads the release for this machine, checks its SHA-256 against
# checksums.txt, installs the binary, then runs `aniterm install` to add the
# shell hooks. `aniterm uninstall` removes them again.

set -eu

REPO="${ANITERM_REPO:-debarjunthakur/aniterm}"
VERSION="${ANITERM_VERSION:-latest}"
BIN_DIR="${ANITERM_BIN_DIR:-$HOME/.local/bin}"

fail() { printf 'aniterm install: %s\n' "$1" >&2; exit 1; }

need() { command -v "$1" >/dev/null 2>&1 || fail "missing required tool: $1"; }
need curl
need tar
need uname

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case $os in
  linux) os=linux ;;
  darwin) os=darwin ;;
  *) fail "unsupported system: $os (on Windows use install.ps1)" ;;
esac

arch=$(uname -m)
case $arch in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) fail "unsupported architecture: $arch" ;;
esac

asset="aniterm_${os}_${arch}.tar.gz"
if [ -n "${ANITERM_BASE_URL:-}" ]; then
  base=$ANITERM_BASE_URL
elif [ "$VERSION" = latest ]; then
  base="https://github.com/$REPO/releases/latest/download"
else
  base="https://github.com/$REPO/releases/download/$VERSION"
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT INT TERM

printf 'Downloading %s\n' "$asset"
curl -fsSL "$base/$asset" -o "$tmp/$asset" || fail "download failed: $base/$asset"
curl -fsSL "$base/checksums.txt" -o "$tmp/checksums.txt" || fail "download failed: checksums.txt"

expected=$(grep "  $asset\$" "$tmp/checksums.txt" | cut -d' ' -f1)
[ -n "$expected" ] || fail "no checksum listed for $asset"

if command -v sha256sum >/dev/null 2>&1; then
  actual=$(sha256sum "$tmp/$asset" | cut -d' ' -f1)
else
  need shasum
  actual=$(shasum -a 256 "$tmp/$asset" | cut -d' ' -f1)
fi
[ "$expected" = "$actual" ] || fail "checksum mismatch for $asset; refusing to install"

tar -xzf "$tmp/$asset" -C "$tmp" aniterm || fail "archive does not contain the aniterm binary"
mkdir -p "$BIN_DIR"
install -m 755 "$tmp/aniterm" "$BIN_DIR/aniterm"
printf 'Installed %s\n' "$BIN_DIR/aniterm"

"$BIN_DIR/aniterm" install

case ":$PATH:" in
  *":$BIN_DIR:"*) ;;
  *) printf '\nNote: %s is not on your PATH. Add this to your shell profile:\n  export PATH="%s:$PATH"\n' "$BIN_DIR" "$BIN_DIR" ;;
esac

printf '\nDone. Open a new terminal to see aniterm. Try: aniterm styles\n'
