#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")"
mkdir -p dist

for architecture in amd64 arm64; do
    artifact="dist/desktop-pet-windows-${architecture}.exe"
    GOOS=windows GOARCH="$architecture" CGO_ENABLED=0 \
        go build -trimpath -ldflags="-H=windowsgui -s -w" -o "$artifact" .
    printf '%s\n' "$artifact"
done

cat internal/pet/assets/CREDITS.txt internal/pet/assets/blue-fish-LICENSE.txt > dist/asset-credits.txt
