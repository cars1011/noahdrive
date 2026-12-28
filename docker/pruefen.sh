#!/bin/bash
# Startet ein fertiges Image und prüft es: pruefen.sh <Image> <Plattform> [browser]
# Ohne "browser" nur Start, Anmeldung, Ratgeber und Neustart (reicht für die emulierte Raspberry-Fassung).
set -euo pipefail
image=$1 plattform=$2 art=${3:-kurz} name=noahdrive-pruefung-$$ port=${PORT:-18480}
hier=$(cd "$(dirname "$0")" && pwd); d=$(mktemp -d)
ende() { r=$?; [ $r = 0 ] || docker logs "$name" 2>&1 | tail -20; docker rm -f "$name" >/dev/null 2>&1 || true; rm -rf "$d"; exit $r; }
trap ende EXIT
trap 'echo "FEHLER  pruefen.sh, Zeile $LINENO"' ERR
mkdir -p "$d/Inhalte/Karten" "$d/Inhalte/KI-Modelle"
if [ "$art" = browser ]; then
  OG_MAP_OUT="$d/Inhalte/Karten/Test.pmtiles" go test -count=1 -run TestMapExtractAndPlaces "$hier/.." >/dev/null
  curl -fsSL --retry 5 -o "$d/Inhalte/KI-Modelle/klein.gguf" https://huggingface.co/ggml-org/models/resolve/main/tinyllamas/stories260K.gguf
fi
chmod -R a+rwX "$d"
docker run -d --name "$name" --platform "$plattform" --read-only --cap-drop ALL --cap-add CHOWN --cap-add DAC_OVERRIDE --cap-add SETGID --cap-add SETUID --security-opt no-new-privileges \
  -p "127.0.0.1:$port:$port" -p "127.0.0.1:$((port + 1)):$((port + 1))" -v "$d:/daten" \
  -e NOAHDRIVE_PORT="$port" -e NOAHDRIVE_PASSWORT=nur-zum-pruefen -e NOAHDRIVE_AKTUALISIEREN=aus "$image" >/dev/null
ruf() { curl -fsS --noproxy localhost --max-time 20 "http://localhost:$port$1" "${@:2}"; }
bereit() { for _ in $(seq 60); do ruf /api/ping >/dev/null 2>&1 && return; sleep 1; done; echo "NoahDrive startet nicht"; return 1; }
bereit
docker exec "$name" /app/noahdrive -gesund
ruf /api/anmelden -H 'X-NoahDrive: 1' -d '{"passwort":"nur-zum-pruefen"}' -c "$d/keks" | grep -q '"ok":true'
ruf /api/status -b "$d/keks" | grep -q '"lokal":true'
ruf /api/status | grep -q '"lokal":false'
[ "$(curl -s --noproxy localhost -o /dev/null -w '%{http_code}' -X POST -H 'X-NoahDrive: 1' -d '{}' "http://localhost:$port/api/loeschen")" = 403 ]
ruf /api/anleitungen/de/01-erste-hilfe | grep -q Blutung
ruf /ki/wllama.wasm -o "$d/wasm"; [ "$(wc -c < "$d/wasm")" -gt 1000000 ]
[ "$art" != browser ] || node "$hier/rauchtest.mjs" "http://localhost:$port" nur-zum-pruefen
docker restart -t 10 "$name" >/dev/null; bereit
echo "ok      $image ($plattform)"
