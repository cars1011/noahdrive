#!/bin/bash
# Startet NoahDrive auf dem Mac.
cd "$(dirname "$0")" || exit 1
case "$(uname -m)" in arm64) B=mac-apple ;; *) B=mac-intel ;; esac
# Aus dem Internet geladene Programme sperrt macOS. Hier nur für diesen Ordner aufheben.
xattr -dr com.apple.quarantine Programm "Start Mac.command" 2>/dev/null
chmod +x "Programm/$B" 2>/dev/null
exec "./Programm/$B"
