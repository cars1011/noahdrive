#!/bin/sh
# Sammelt die Lizenztexte aller verwendeten Go-Module.
go list -deps -f '{{with .Module}}{{.Path}} {{.Version}} {{.Dir}}{{end}}' . | sort -u | while read -r p v d; do
  [ -n "$d" ] || continue
  for f in "$d"/LICENSE* "$d"/COPYING* "$d"/NOTICE*; do
    [ -f "$f" ] && { echo "==== $p $v ($(basename "$f")) ===="; cat "$f"; echo; }
  done
done
true
