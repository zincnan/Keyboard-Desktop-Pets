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

# Keep notices with the existing release credits, without runtime dependencies.
{
    printf '\n\nPDFium\n'
    cat internal/office/PDFium-LICENSE.txt
    for module in github.com/klippa-app/go-pdfium github.com/tetratelabs/wazero github.com/xuri/excelize/v2 github.com/pdfcpu/pdfcpu; do
        printf '\n\n%s\n' "$module"
        directory="$(go list -m -f '{{.Dir}}' "$module")"
        if [[ -f "$directory/LICENSE" ]]; then
            cat "$directory/LICENSE"
        else
            cat "$directory/LICENSE.txt"
        fi
    done
} >> dist/asset-credits.txt
