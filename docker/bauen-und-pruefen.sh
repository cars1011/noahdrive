#!/bin/bash
# Nur für GitHub: baut das Image mit den neuesten Bausteinen und prüft beide Fassungen.
# Klappt etwas mit einem neuen Baustein nicht, geht es mit den zuletzt geprüften Fassungen weiter.
set -uo pipefail
cd "$(dirname "$0")/.."
[ "${CI:-}" = true ] || { echo "Dieses Skript setzt Änderungen im Ordner zurück und läuft deshalb nur auf GitHub."; exit 2; }
versuch() (
  set -e
  case $1 in alles) bash docker/auffrischen.sh go; bash docker/auffrischen.sh web ;; go) bash docker/auffrischen.sh go ;; esac
  go vet .
  go test -count=1 .
  for p in amd64 arm64; do docker buildx build --pull --platform "linux/$p" --load -t "pruefung:$p" .; done
  bash docker/pruefen.sh pruefung:amd64 linux/amd64 browser
  bash docker/pruefen.sh pruefung:arm64 linux/arm64
)
for stufe in alles go nichts; do
  git checkout -q -- . && git clean -fdq
  echo "::group::Bau mit neuen Bausteinen: $stufe"
  versuch $stufe; r=$?
  echo "::endgroup::"
  if [ $r = 0 ]; then
    case $stufe in
      alles) echo "Alle Bausteine sind auf dem neuesten Stand." ;;
      go) echo "::warning::Neue Browser-Bausteine haben die Prüfung nicht bestanden. Das Image enthält dort die bisherigen Fassungen." ;;
      nichts) echo "::warning::Neue Bibliotheken haben die Prüfung nicht bestanden. Das Image enthält die bisherigen Fassungen, aber ein frisches Go und Basis-Image." ;;
    esac
    exit 0
  fi
  echo "::notice::Stufe „$stufe“ hat die Prüfung nicht bestanden."
done
echo "::error::Das Image besteht die Prüfung nicht. Auf Docker Hub bleibt die bisherige Fassung."
exit 1
