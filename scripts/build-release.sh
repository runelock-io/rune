#!/usr/bin/env bash
set -euo pipefail

VERSION="${1:-dev}"
CLI_LDFLAG="-X rune/internal/cli.Version=${VERSION}"
SRV_LDFLAG="-X rune/internal/cli.Version=${VERSION} -X rune/internal/server.Version=${VERSION}"

rm -rf dist
mkdir -p dist

echo "Building Rune ${VERSION}..."

# Build UI (embedded into server binary)
echo "Building web UI..."
npm --prefix ui install --silent
npm --prefix ui run build

echo "Building CLI binaries..."
GOOS=darwin  GOARCH=arm64 go build -ldflags="-s -w ${CLI_LDFLAG}" -o dist/rune_darwin_arm64       ./cmd/cli
GOOS=darwin  GOARCH=amd64 go build -ldflags="-s -w ${CLI_LDFLAG}" -o dist/rune_darwin_amd64       ./cmd/cli
GOOS=linux   GOARCH=arm64 go build -ldflags="-s -w ${CLI_LDFLAG}" -o dist/rune_linux_arm64        ./cmd/cli
GOOS=linux   GOARCH=amd64 go build -ldflags="-s -w ${CLI_LDFLAG}" -o dist/rune_linux_amd64        ./cmd/cli
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w ${CLI_LDFLAG}" -o dist/rune_windows_amd64.exe  ./cmd/cli

echo "Building server binaries..."
GOOS=darwin  GOARCH=arm64 go build -ldflags="-s -w ${SRV_LDFLAG}" -o dist/rune-server_darwin_arm64       ./cmd/server
GOOS=darwin  GOARCH=amd64 go build -ldflags="-s -w ${SRV_LDFLAG}" -o dist/rune-server_darwin_amd64       ./cmd/server
GOOS=linux   GOARCH=arm64 go build -ldflags="-s -w ${SRV_LDFLAG}" -o dist/rune-server_linux_arm64        ./cmd/server
GOOS=linux   GOARCH=amd64 go build -ldflags="-s -w ${SRV_LDFLAG}" -o dist/rune-server_linux_amd64        ./cmd/server
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w ${SRV_LDFLAG}" -o dist/rune-server_windows_amd64.exe  ./cmd/server

chmod +x dist/*

echo ""
echo "Build complete (${VERSION}):"
ls -lh dist/
