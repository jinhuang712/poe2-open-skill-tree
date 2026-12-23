#!/bin/sh
# Builds everything that a release holds into dist/: the program for each system, and the planner as one HTML file.
set -e
cd "$(dirname "$0")"
rm -rf dist
build() {
  CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags '-s -w' -o "dist/$3" ./cmd/poe2-tree
}
build darwin arm64 poe2-tree-macos-arm64
build darwin amd64 poe2-tree-macos-intel
# Without APPLE_TEAM the macOS programs have no certificate, and macOS blocks them after a download in a browser.
if [ -n "$APPLE_TEAM" ]; then ./sign_macos.sh; fi
build windows amd64 poe2-tree-windows.exe
build linux amd64 poe2-tree-linux
go run ./cmd/poe2-tree planner dist/poe2-skill-tree-planner.html
