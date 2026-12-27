#!/usr/bin/env python3
"""Baut anleitungen/<sprache>/ aus den Übersetzungen in uebersetzung/<sprache>/.

Kurzschreibung in den Übersetzungen:
  ![Bildtext]   Der Dateiname kommt aus dem deutschen Text, in derselben Reihenfolge.
  ohne-quelle.txt  Zeile 1 Einleitung, dann je Ratgeber: Nummer und Themen ohne öffentliche Quelle
  @quellen      Der Quellenteil mit den Links aus dem deutschen Text.
kalender.txt:   Zeile 1 Hinweis, Zeile 2 Quellen, dann je Pflanze: Name | Gruppe | Pflege [| Abstand]
Geprüft wird, dass Abschnitte, Bilder, Listenpunkte und Warnungen zum deutschen Text passen.
"""
import json, pathlib, re, sys
W = pathlib.Path(__file__).resolve().parent; A = W.parent / "anleitungen"
QUELLEN = {
 "en": ("Sources", "Based on the German guide and these public documents (mostly in German)."),
 "es": ("Fuentes", "Basado en la guía alemana y en estos documentos públicos (casi todos en alemán)."),
 "fr": ("Sources", "D’après le guide allemand et ces documents publics (presque tous en allemand)."),
 "tr": ("Kaynaklar", "Almanca rehbere ve herkese açık şu belgelere (çoğu Almanca) dayanır."),
 "uk": ("Джерела", "За німецьким посібником і цими публічними документами (здебільшого німецькою)."),
 "ar": ("المصادر", "يستند إلى الدليل الألماني وإلى هذه الوثائق العامة (معظمها بالألمانية)."),
 "hi": ("स्रोत", "जर्मन मार्गदर्शिका और इन सार्वजनिक दस्तावेज़ों पर आधारित (ज़्यादातर जर्मन में)।"),
 "zh": ("来源", "依据德语指南和以下公开文件（大多为德语）。"),
}
BILD = re.compile(r"^!\[(.+?)\](?:\(([^)]+)\))?\s*$", re.M)
def form(t):
    """Aufbau je Abschnitt: Zahl der Bilder, nummerierten Schritte, Punkte, Warnungen."""
    t = re.split(r"^## ", t, flags=re.M)
    return [(len(BILD.findall(x)), len(re.findall(r"^\d+\. ", x, re.M)), len(re.findall(r"^- ", x, re.M)), len(re.findall(r"^> ", x, re.M))) for x in t]
def zahlen(t): return sorted(re.findall(r"\d+(?:[.,]\d+)?", re.sub(r"\]\([^)]*\)", "]", t)))
fehler = 0
def klage(*a):
    global fehler; fehler += 1; print(*a)
for s in sys.argv[1:] or sorted(p.name for p in W.iterdir() if p.is_dir()):
    ziel = A / s; ziel.mkdir(exist_ok=True)
    ohne = (W / s / "ohne-quelle.txt").read_text().splitlines(); fehlt = dict(x.split(" ", 1) for x in ohne[1:])
    for alt in ziel.iterdir(): alt.unlink()
    for d in sorted((A / "de").glob("*.md")):
        u = W / s / d.name
        if not u.exists(): klage(s, d.name, "fehlt"); continue
        de, t = d.read_text(), u.read_text().strip() + "\n"
        links = re.findall(r"\[[^\]]+\]\(https?://\S+?\)(?=[\s,:.]|$)", de)
        de_ohne, quelle = de.split("\n## Quellen\n")
        titel, satz = QUELLEN[s]
        namen = [m[2] for m in BILD.finditer(de)]; n = len(BILD.findall(t))
        if n != len(namen): klage(s, d.name, f"{n} Bilder statt {len(namen)}")
        it = iter(namen); t = BILD.sub(lambda m: f"![{m[1]}]({next(it, 'fehlt.svg')})", t)
        a, b = form(de_ohne), form(t.split("@quellen")[0])
        if len(a) != len(b): klage(s, d.name, f"{len(b)} Abschnitte statt {len(a)}")
        for i, (x, y) in enumerate(zip(a, b)):
            if x != y: klage(s, d.name, "Abschnitt", i, "(Bilder, Schritte, Punkte, Warnungen)", y, "statt", x)
        for x, y, i in zip(re.split(r"^## ", de_ohne, flags=re.M), re.split(r"^## ", t.split("@quellen")[0], flags=re.M), range(99)):
            p, q = [[w.replace(",", ".") for w in zahlen(z)] for z in (x, y)]
            for w in list(p):
                if w in q: p.remove(w); q.remove(w)
            if p or q: print("  Zahlen prüfen:", s, d.name, i, "nur de:", p, "nur", s + ":", q)
        t = t.replace("@quellen", f"## {titel}\n{satz}\n" + "".join(f"- {l}\n" for l in links) + (f"- {ohne[0]}: {fehlt[d.name.split('-')[0]]}\n" if d.name.split("-")[0] in fehlt else ""))
        if ("Ohne öffentliche Quelle" in quelle) != (d.name.split("-")[0] in fehlt): klage(s, d.name, "ohne-quelle.txt passt nicht zum deutschen Text")
        if "## " + titel not in t: klage(s, d.name, "@quellen fehlt")
        (ziel / d.name).write_text(t.strip() + "\n")
    k = W / s / "kalender.txt"
    if k.exists():
        z = [x for x in k.read_text().splitlines() if x.strip()]; de = json.loads((A / "de/kalender.json").read_text())
        if len(z) - 2 != len(de["pflanzen"]): klage(s, "Kalender:", len(z) - 2, "Pflanzen statt", len(de["pflanzen"]))
        de["gebiet"] = ""; links = re.findall(r"\[[^\]]+\]\(https?://\S+?\)(?=[\s,:.]|$)", de["quellen"]); de["hinweis"], de["quellen"] = z[0], z[1] + " " + ", ".join(links)
        for p, x in zip(de["pflanzen"], z[2:]):
            f = [y.strip() for y in x.split("|")]
            p["name"], p["gruppe"], p["pflege"] = f[:3]
            if len(f) > 3: p["abstand"] = f[3]
            elif re.search(r"[A-Za-zäöü]{3}", p["abstand"]): klage(s, "Abstand mit Wörtern:", p["name"], p["abstand"])
        (ziel / "kalender.json").write_text(json.dumps(de, ensure_ascii=False, indent=0) + "\n")
    else: klage(s, "Kalender fehlt")
    w = W / s / "stichworte.txt"
    if w.exists():
        for x in w.read_text().splitlines():
            m = re.match(r"([\w-]+)/(\d+) \S", x)
            if x and not (m and (A / "de" / (m[1] + ".md")).exists() and int(m[2]) < (A / "de" / (m[1] + ".md")).read_text().count("\n## ")): klage(s, "Stichwort:", x)
        (ziel / "stichworte.txt").write_text(w.read_text())
    else: klage(s, "Stichworte fehlen")
sys.exit(fehler > 0)
