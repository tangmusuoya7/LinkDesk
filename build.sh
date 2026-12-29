#!/bin/sh
set -eu
cd "$(dirname "$0")"
(cd ui && npm ci --no-audit --no-fund && npm run build)
(cd desktop && go test ./... && GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H=windowsgui" -o ../LinkDesk.exe .)
