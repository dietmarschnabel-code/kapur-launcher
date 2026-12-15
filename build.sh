#!/bin/sh
# Builds Kapur for all platforms into ./dist (needs Go 1.18+ installed).
# Copyright (c) 2026 Dietmar Schnabel, dietmar.schnabel<at>gmail.com - MIT License
set -e
cd "$(dirname "$0")"
mkdir -p dist

build() { # os arch outfile ldflags
	GOOS=$1 GOARCH=$2 CGO_ENABLED=0 go build -trimpath -ldflags "$4" -o "dist/$3" .
	echo "built dist/$3"
}

# Embed the icon into the Windows exe (generates rsrc_windows_amd64.syso).
if [ ! -f rsrc_windows_amd64.syso ]; then
	if ! command -v rsrc >/dev/null 2>&1 && [ ! -x "$(go env GOPATH)/bin/rsrc" ]; then
		go install github.com/akavel/rsrc@latest
	fi
	RSRC=$(command -v rsrc || echo "$(go env GOPATH)/bin/rsrc")
	"$RSRC" -ico assets/kapur.ico -arch amd64 -o rsrc_windows_amd64.syso
fi

build linux   amd64 kapur-linux-amd64            "-s -w"
build linux   arm64 kapur-linux-arm64            "-s -w"
build windows amd64 kapur-windows-amd64.exe      "-s -w -H=windowsgui"
build darwin  amd64 kapur-macos-intel            "-s -w"
build darwin  arm64 kapur-macos-apple-silicon    "-s -w"
