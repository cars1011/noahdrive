#!/bin/sh
# Startet NoahDrive unter Linux.
cd "$(dirname "$0")" || exit 1
case "$(uname -m)" in aarch64|arm64) B=linux-arm64 ;; *) B=linux-x64 ;; esac
chmod +x "Programm/$B" 2>/dev/null
[ -x "Programm/$B" ] && exec "./Programm/$B" "$@"
# Manche Systeme verbieten das Ausführen vom Stick: dann aus einer Kopie starten.
T=$(mktemp -d) && cp "Programm/$B" "$T/" && chmod +x "$T/$B" && "$T/$B" -ordner "$(pwd)" "$@"
rm -rf "$T"
