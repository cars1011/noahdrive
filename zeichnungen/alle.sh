#!/bin/sh
# Zeichnet alle Bilder neu und schneidet sie zu.
cd "$(dirname "$0")" && for s in erstehilfe rettung orientierung knoten haus pflege; do [ -f $s.py ] && python3 $s.py; done; ${PY:-python3} beschneiden.py
