#!/bin/sh
# Builds everything and creates the installers in ./dist:
#   kapur_<version>_amd64.deb / _arm64.deb      (Debian, Ubuntu, Mint ...)
#   kapur-<version>-1.x86_64.rpm / .aarch64.rpm (Fedora, openSUSE ...)
#   kapur-setup-<version>.exe                   (Windows installer, via NSIS)
#   kapur-windows-amd64.exe                     (Windows, portable, no install)
# Copyright (c) 2026 Dietmar Schnabel, dietmar.schnabel<at>gmail.com - MIT License
set -e
cd "$(dirname "$0")"
VERSION=$(cat VERSION)

# The MIT license text is shipped inside the packages and shown by the installer.
if [ ! -f LICENSE ]; then
	echo "LICENSE file missing in $(pwd)" >&2
	exit 1
fi

./build.sh

# --- .deb and .rpm with nfpm ---------------------------------------------
NFPM=$(command -v nfpm || true)
if [ -z "$NFPM" ]; then
	echo "nfpm not found - installing it with 'go install' ..."
	go install github.com/goreleaser/nfpm/v2/cmd/nfpm@latest
	NFPM="$(go env GOPATH)/bin/nfpm"
fi
for arch in amd64 arm64; do
	sed -e "s/@ARCH@/$arch/g" -e "s/@VERSION@/$VERSION/g" packaging/nfpm.yaml.in > "dist/nfpm-$arch.yaml"
	"$NFPM" package --config "dist/nfpm-$arch.yaml" --packager deb --target dist/
	"$NFPM" package --config "dist/nfpm-$arch.yaml" --packager rpm --target dist/
done

# --- Windows installer with NSIS (runs fine on Linux) --------------------
if command -v makensis >/dev/null 2>&1; then
	makensis -V2 -DVERSION="$VERSION" -DROOT="$(pwd)" packaging/kapur.nsi
else
	echo "makensis not found - Windows installer skipped." >&2
	echo "Install NSIS (Debian/Ubuntu: sudo apt install nsis, Fedora: sudo dnf install mingw32-nsis) and run again." >&2
fi

echo
ls -1 dist | grep -E '\.(deb|rpm|exe)$' || true
