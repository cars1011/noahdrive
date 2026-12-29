#!/bin/bash
# Baut das fertige Paket für den Stick nach dist/.
set -e
cd "$(dirname "$0")"
Z=dist/NoahDrive; rm -rf dist; mkdir -p "$Z/Programm" "$Z/Lizenzen" "$Z/Inhalte/Archive" "$Z/Inhalte/Karten" "$Z/Inhalte/Dateien/Ratgeber" "$Z/Programm/ki"
b() { CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags "-s -w" -o "$Z/Programm/$3" .; }
b darwin arm64 mac-apple & b darwin amd64 mac-intel & wait
b windows amd64 windows-x64.exe & b linux amd64 linux-x64 & b linux arm64 linux-arm64 & wait
[ "$(ls "$Z/Programm" | wc -l)" = 6 ] || { echo "Bau unvollständig"; exit 1; }
cp paket/* "$Z/"; cp ki/* "$Z/Programm/ki/"; cp handbuecher/* "$Z/Inhalte/Dateien/Ratgeber/"; chmod +x "$Z/Start Mac.command" "$Z/Start Linux.sh"; cp lizenzen/* "$Z/Lizenzen/"
echo "Ordner für .zim-Dateien von Kiwix" > "$Z/Inhalte/Archive/Hinweis.txt"; echo "Ordner für .pmtiles-Karten" > "$Z/Inhalte/Karten/Hinweis.txt"
go list -deps -f '{{with .Module}}{{.Path}} {{.Version}} {{.Dir}}{{end}}' . | sort -u | while read -r p v d; do
  [ -n "$d" ] || continue
  for f in "$d"/LICENSE* "$d"/COPYING* "$d"/NOTICE*; do [ -f "$f" ] && { echo "==== $p $v ($(basename "$f")) ===="; cat "$f"; echo; }; done; true
done > "$Z/Lizenzen/go-module.txt"
# Wer NoahDrive weitergibt, gibt damit auch den Quellcode weiter (GPL 3). Handbücher und KI-Programm liegen schon daneben.
tar czf "$Z/Programm/Quellcode.tar.gz" --exclude=./dist --exclude=./.git --exclude=./handbuecher --exclude=./ki --exclude=__pycache__ .
