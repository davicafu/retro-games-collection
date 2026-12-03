#!/bin/sh
# Builds the web app into web/dist: the static page, Go's wasm_exec.js and
# the games compiled to WebAssembly. Serve it with: go run ./cmd/webserve
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
out="$root/web/dist"

rm -rf "$out"
mkdir -p "$out"
cp "$root/web/index.html" "$root/web/style.css" "$root/web/motion.js" "$root/web/pad.js" "$root/web/view.js" "$root/web/app.js" "$root/web/favicon.svg" \
  "$root/web/manifest.json" "$root/web/icon-192.png" "$root/web/icon-512.png" "$root/web/apple-touch-icon.png" "$out/"
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/"
(cd "$root" && GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o "$out/retro.wasm" ./cmd/web)

echo "built $out ($(wc -c < "$out/retro.wasm" | tr -d ' ') bytes of wasm)"
