#!/bin/bash
# Holt die neuesten Fassungen der enthaltenen Bausteine in diesen Ordner. Für den Bau auf GitHub gedacht.
#   auffrischen.sh go    Go-Bibliotheken (Webserver und Basis-Image kommen beim Bau immer frisch)
#   auffrischen.sh web   Bausteine im Browser: Karte, PDF, QR-Code und KI, nur innerhalb der Hauptversion
set -euo pipefail
cd "$(dirname "$0")/.."

frisch_go() { go get -u ./... && go mod tidy; }

# hole <npm-Paket> <Hauptversion> <Datei im Paket> <Ziel> [<Datei> <Ziel> ...]
hole() {
  local paket=$1 haupt=$2 t v; shift 2
  t=$(mktemp -d)
  v=$(npm view "$paket@^$haupt" version --json | node -e 'let s="";process.stdin.on("data",d=>s+=d).on("end",()=>{const v=[].concat(JSON.parse(s)).filter(x=>!x.includes("-"));const z=x=>x.split(".").map(Number);v.sort((a,b)=>{a=z(a);b=z(b);return a[0]-b[0]||a[1]-b[1]||a[2]-b[2]});console.log(v.pop())})')
  (cd "$t" && npm pack --silent "$paket@$v" >/dev/null && tar -xzf ./*.tgz)
  while [ $# -gt 0 ]; do
    [ -s "$t/package/$1" ] || { echo "$paket $v enthält $1 nicht mehr"; return 1; }
    sed -e '/^\/\/# sourceMappingURL=/d' "$t/package/$1" > "$2"; shift 2
  done
  echo "$paket $v" | tee -a lizenzen/web-versionen.txt
  rm -rf "$t"
}

frisch_web() {
  : > lizenzen/web-versionen.txt
  hole maplibre-gl 6 dist/maplibre-gl.mjs web/vendor/maplibre-gl.mjs dist/maplibre-gl-worker.mjs web/vendor/maplibre-gl-worker.mjs dist/maplibre-gl.css web/vendor/maplibre-gl.css
  hole pmtiles 4 dist/pmtiles.js web/vendor/pmtiles.js
  hole @protomaps/basemaps 5 dist/basemaps.js web/vendor/basemaps.js
  hole qrcode-generator 2 dist/qrcode.mjs web/vendor/qrcode.mjs
  hole pdfjs-dist 6 legacy/build/pdf.min.mjs web/vendor/pdf/pdf.min.mjs legacy/build/pdf.worker.min.mjs web/vendor/pdf/pdf.worker.min.mjs
  hole @wllama/wllama 4 esm/index.min.js ki/wllama.js
  hole_binaer
}

# Die KI besteht aus drei Dateien, die genau zueinander passen müssen.
hole_binaer() {
  local v t; v=$(sed -n 's/^@wllama\/wllama //p' lizenzen/web-versionen.txt); t=$(mktemp -d)
  (cd "$t" && npm pack --silent "@wllama/wllama@$v" "@wllama/wllama-compat@$v" >/dev/null && for f in *.tgz; do mkdir "${f%.tgz}"; tar -xzf "$f" -C "${f%.tgz}"; done)
  cp "$t/wllama-wllama-$v/package/esm/wasm/wllama.wasm" ki/wllama.wasm
  cp "$t/wllama-wllama-compat-$v/package/wasm/wllama.wasm" ki/wllama-compat.wasm
  rm -rf "$t"
}

case "${1:-}" in go) frisch_go ;; web) frisch_web ;; *) echo "Aufruf: auffrischen.sh go|web"; exit 2 ;; esac
