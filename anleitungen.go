package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// Eigene Anleitungen für das Überleben im Alltag und in der Not. Sie stecken im Programm, sind
// also immer dabei. Weitere Sprachen oder eigene Texte legt man als Markdown nach
// Inhalte/Anleitungen/<sprache>/; eine Datei gleichen Namens dort ersetzt die eingebaute.
// Bilder liegen für alle Sprachen gemeinsam in bilder/ und stehen im Text als eigene Zeile:
// ![Bildtext](name.svg). Die eingebauten zeichnen die Skripte in zeichnungen/.

//go:embed anleitungen
var anleitungFS embed.FS

// Überschriften des Quellenteils in allen Sprachen.
var quellenTitel = map[string]bool{"Quellen": true, "Sources": true, "Fuentes": true, "Kaynaklar": true, "Джерела": true, "المصادر": true, "स्रोत": true, "来源": true}

type abschnitt struct{ titel, text string }

type anleitung struct {
	Sprache string `json:"sprache"`
	ID      string `json:"id"`
	Titel   string `json:"titel"`
	Kurz    string `json:"kurz"`
	roh     []byte
	teile   []abschnitt
}

type pflanze struct {
	Name      string   `json:"name"`
	Gruppe    string   `json:"gruppe"`
	Vorziehen [][2]int `json:"vorziehen"`
	Saeen     [][2]int `json:"saeen"`
	Pflanzen  [][2]int `json:"pflanzen"`
	Ernten    [][2]int `json:"ernten"`
	Abstand   string   `json:"abstand"`
	Pflege    string   `json:"pflege"`
}

type kalender struct {
	Gebiet   string    `json:"gebiet"`
	Hinweis  string    `json:"hinweis"`
	Quellen  string    `json:"quellen"`
	Pflanzen []pflanze `json:"pflanzen"`
}

var (
	spracheRe = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]{2,8})?$`)
	linkRe    = regexp.MustCompile(`\[([^\]]+)\]\([^)\s]+\)`)
	bildRe    = regexp.MustCompile(`^!\[([^\]]+)\]\(([a-z0-9][a-z0-9-]*\.(svg|png|jpg|webp))\)\s*$`)
)

// anleitungOrte nennt eingebaute und eigene Texte, die eigenen zuerst.
func (a *App) anleitungOrte() []fs.FS {
	eingebaut, _ := fs.Sub(anleitungFS, "anleitungen")
	return []fs.FS{os.DirFS(a.anleitungen), eingebaut}
}

func leseText(f fs.FS, name string) ([]byte, bool) {
	st, err := fs.Stat(f, name)
	if err != nil || !st.Mode().IsRegular() || st.Size() > 1<<20 {
		return nil, false
	}
	b, err := fs.ReadFile(f, name)
	return b, err == nil
}

func (a *App) alleAnleitungen() []anleitung {
	out, da := []anleitung{}, map[string]bool{}
	for _, f := range a.anleitungOrte() {
		dirs, _ := fs.ReadDir(f, ".")
		for _, d := range dirs {
			if !spracheRe.MatchString(d.Name()) {
				continue
			}
			ds, _ := fs.ReadDir(f, d.Name())
			for _, e := range ds {
				id, ok := strings.CutSuffix(e.Name(), ".md")
				k := d.Name() + "/" + id
				if !ok || strings.HasPrefix(id, ".") || da[k] {
					continue
				}
				if b, ok := leseText(f, k+".md"); ok {
					da[k] = true
					out = append(out, zerlege(d.Name(), id, b))
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Sprache != out[j].Sprache {
			return out[i].Sprache < out[j].Sprache
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// zerlege teilt den Text an den Zwischenüberschriften. Teil 0 ist der Vorspann.
func zerlege(sprache, id string, b []byte) anleitung {
	x := anleitung{Sprache: sprache, ID: id, Titel: id, roh: b, teile: []abschnitt{{}}}
	namen := []string{}
	for _, z := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if t, ok := strings.CutPrefix(z, "# "); ok {
			x.Titel = strings.TrimSpace(t)
		} else if t, ok := strings.CutPrefix(z, "## "); ok {
			t = strings.TrimSpace(t)
			x.teile = append(x.teile, abschnitt{titel: t})
			if !quellenTitel[t] {
				namen = append(namen, t)
			}
		} else if !bildRe.MatchString(z) {
			z = strings.ReplaceAll(linkRe.ReplaceAllString(strings.TrimPrefix(z, "> "), "$1"), "**", "")
			x.teile[len(x.teile)-1].text += z + "\n"
		}
	}
	for i := range x.teile {
		x.teile[i].text = strings.TrimSpace(x.teile[i].text)
	}
	x.Kurz = strings.Join(namen[:min(4, len(namen))], ", ")
	return x
}

func (a *App) leseKalender() map[string]kalender {
	out := map[string]kalender{}
	for _, f := range a.anleitungOrte() {
		dirs, _ := fs.ReadDir(f, ".")
		for _, d := range dirs {
			if _, da := out[d.Name()]; da || !spracheRe.MatchString(d.Name()) {
				continue
			}
			var k kalender
			if b, ok := leseText(f, d.Name()+"/kalender.json"); ok && json.Unmarshal(b, &k) == nil && k.gueltig() {
				out[d.Name()] = k
			}
		}
	}
	return out
}

func (k *kalender) gueltig() bool {
	for i := range k.Pflanzen {
		p := &k.Pflanzen[i]
		for _, l := range []*[][2]int{&p.Vorziehen, &p.Saeen, &p.Pflanzen, &p.Ernten} {
			if *l == nil {
				*l = [][2]int{}
			}
			for _, z := range *l {
				if z[0] < 0 || z[0] > 35 || z[1] < 0 || z[1] > 35 {
					return false
				}
			}
		}
	}
	return len(k.Pflanzen) > 0
}

func (a *App) hAnleitungen(w http.ResponseWriter, r *http.Request) {
	kal := a.leseKalender()
	sprachen := []string{}
	for s := range kal {
		sprachen = append(sprachen, s)
	}
	sort.Strings(sprachen)
	writeJSON(w, map[string]any{"anleitungen": a.alleAnleitungen(), "kalender": sprachen})
}

func (a *App) hAnleitung(w http.ResponseWriter, r *http.Request) {
	s, id := r.PathValue("sprache"), r.PathValue("id")
	if id == "kalender" {
		if k, ok := a.leseKalender()[s]; ok {
			writeJSON(w, k)
			return
		}
	}
	for _, x := range a.alleAnleitungen() {
		if x.Sprache == s && x.ID == id {
			writeJSON(w, map[string]any{"sprache": s, "id": id, "titel": x.Titel, "text": string(x.roh)})
			return
		}
	}
	httpErr(w, 404, "Diese Anleitung gibt es nicht.")
}

var bildnameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*\.(svg|png|jpg|webp)$`)

// Fest hier, weil Windows die Art sonst aus der Registry nimmt.
var bildarten = map[string]string{".svg": "image/svg+xml", ".png": "image/png", ".jpg": "image/jpeg", ".webp": "image/webp"}

func (a *App) hAnleitungsbild(w http.ResponseWriter, r *http.Request) {
	n := r.PathValue("name")
	if bildnameRe.MatchString(n) {
		for _, f := range a.anleitungOrte() {
			if b, ok := leseText(f, "bilder/"+n); ok {
				w.Header().Set("Content-Type", bildarten[path.Ext(n)])
				w.Header().Set("X-Content-Type-Options", "nosniff")
				// Ein fremdes SVG darf auch direkt geöffnet kein Skript ausführen.
				w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
				w.Header().Set("Cache-Control", "no-cache")
				w.Write(b)
				return
			}
		}
	}
	httpErr(w, 404, "Dieses Bild gibt es nicht.")
}

// ---- Suche und Assistent ----

var monate = []string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"}

func zeitraum(l [][2]int) string {
	t := []string{}
	for _, z := range l {
		n := func(i int) string { return []string{"Anfang ", "Mitte ", "Ende "}[i%3] + monate[i/3] }
		if z[0] == z[1] {
			t = append(t, n(z[0]))
		} else {
			t = append(t, n(z[0])+" bis "+n(z[1]))
		}
	}
	return strings.Join(t, " oder ")
}

func (p pflanze) satz() string {
	t := p.Name + ":"
	for _, x := range []struct {
		n string
		l [][2]int
	}{{"drinnen vorziehen", p.Vorziehen}, {"draußen säen", p.Saeen}, {"draußen pflanzen", p.Pflanzen}, {"ernten", p.Ernten}} {
		if len(x.l) > 0 {
			t += " " + x.n + " " + zeitraum(x.l) + ","
		}
	}
	return t + " Abstand " + p.Abstand + ". " + p.Pflege
}

// imMonat prüft auch Zeiträume über den Jahreswechsel.
func imMonat(l [][2]int, m int) bool {
	for _, z := range l {
		for d := m * 3; d < m*3+3; d++ {
			if z[0] <= z[1] && d >= z[0] && d <= z[1] || z[0] > z[1] && (d >= z[0] || d <= z[1]) {
				return true
			}
		}
	}
	return false
}

var gartenworte = []string{"garten", "gemues", "obst", "beet", "pflanz", "saee", "saen", "aussa", "aussaet", "ernt", "vorzieh", "anbau", "kalender"}

func beginntMit(woerter, anfaenge []string) bool {
	return slices.ContainsFunc(woerter, func(w string) bool {
		return slices.ContainsFunc(anfaenge, func(g string) bool { return strings.HasPrefix(w, g) })
	})
}

// kalenderStellen beantwortet "Wann säe ich Möhren?" und "Was ernte ich im Mai?" genau aus den Daten.
func (a *App) kalenderStellen(frage string, jetzt time.Time) []passage {
	alle := wordRe.FindAllString(fold(frage), -1)
	garten := beginntMit(alle, gartenworte)
	if !garten {
		return nil
	}
	k, ok := a.leseKalender()["de"]
	if !ok {
		return nil
	}
	stelle := func(text string) passage {
		return passage{Titel: "Aussaat- und Erntekalender", Werk: "Anleitungen", Art: "anleitung", ID: "de", Pfad: "kalender", Text: text, punkt: 100}
	}
	saetze := []string{}
	for _, p := range k.Pflanzen {
		for _, n := range wordRe.FindAllString(fold(p.Name), -1) {
			if len(n) > 3 && !slices.Contains([]string{"sommer", "herbst", "fruehjahr", "knolle", "gesaet", "gesteckt"}, n) &&
				slices.ContainsFunc(alle, func(w string) bool {
					return stem(w) == stem(n) || len(w) > 5 && strings.HasSuffix(n, stem(w)) || len(n) > 4 && strings.HasSuffix(w, n)
				}) {
				saetze = append(saetze, p.satz())
				break
			}
		}
	}
	if len(saetze) > 0 {
		return []passage{stelle(strings.Join(saetze[:min(6, len(saetze))], "\n"))}
	}
	monat := -1
	for i, m := range monate {
		if slices.Contains(alle, fold(m)) {
			monat = i
		}
	}
	if monat < 0 && beginntMit(alle, []string{"jetzt", "heute", "gerade", "aktuell"}) {
		monat = int(jetzt.Month()) - 1
	}
	if monat < 0 {
		return nil
	}
	t := "Im " + monate[monat] + ":"
	for _, x := range []struct {
		n string
		l func(pflanze) [][2]int
	}{{"Drinnen vorziehen", func(p pflanze) [][2]int { return p.Vorziehen }}, {"Draußen säen", func(p pflanze) [][2]int { return p.Saeen }},
		{"Draußen pflanzen", func(p pflanze) [][2]int { return p.Pflanzen }}, {"Ernten", func(p pflanze) [][2]int { return p.Ernten }}} {
		n := []string{}
		for _, p := range k.Pflanzen {
			if imMonat(x.l(p), monat) {
				n = append(n, strings.ReplaceAll(p.Name, ",", ""))
			}
		}
		if len(n) == 0 {
			n = []string{"nichts"}
		}
		t += "\n" + x.n + ": " + strings.Join(n, ", ") + "."
	}
	return []passage{stelle(t)}
}

// anleitungStellen bewertet die Abschnitte der Anleitungen. Wörter in Überschriften zählen am meisten.
func (a *App) anleitungStellen(sprache string, frage, eigene, stems []string) []passage {
	out := []passage{}
	for _, x := range a.alleAnleitungen() {
		if x.Sprache != sprache {
			continue
		}
		for i, t := range x.teile {
			if t.text == "" || quellenTitel[t.titel] || !belegt(t.titel+" "+t.text, "", eigene, stems) {
				continue
			}
			o, kopf := overlap(t.text, stems, nil), treffer(t.titel, eigene)
			if kopf == 0 && treffer(t.text, eigene) < min(2, len(eigene)) {
				continue
			}
			titel := x.Titel
			if t.titel != "" {
				titel = t.titel
			}
			for _, c := range pages(t.text, 2000) {
				out = append(out, passage{Titel: titel, Werk: "Anleitungen", Text: c, Art: "anleitung", ID: x.Sprache, Pfad: x.ID, Seite: i,
					punkt: o + 2 + 3*float64(kopf+treffer(t.titel, frage)) + float64(min(1, treffer(x.Titel, eigene)))})
			}
		}
	}
	return out
}

// sucheAnleitungen findet Abschnitte, in denen alle Wörter vorkommen, Treffer in Überschriften zuerst.
// Gibt es Treffer in der gewählten Sprache, bleiben die anderen Sprachen weg.
func (a *App) sucheAnleitungen(q, sprache string, limit int) []map[string]any {
	woerter := strings.Fields(fold(q))
	type fund struct {
		m    map[string]any
		kopf int
	}
	fs := []fund{}
	for _, x := range a.alleAnleitungen() {
		for i, t := range x.teile {
			titel := x.Titel
			if t.titel != "" {
				titel += ": " + t.titel
			}
			ganz, kopf := fold(titel+" "+t.text), 0
			if t.text == "" || slices.ContainsFunc(woerter, func(w string) bool { return !strings.Contains(ganz, w) }) {
				continue
			}
			for _, w := range woerter {
				if strings.Contains(fold(t.titel), w) {
					kopf++
				}
			}
			fs = append(fs, fund{map[string]any{"titel": titel, "pfad": x.Sprache + "/" + x.ID, "teil": i}, kopf})
		}
	}
	for s, k := range a.leseKalender() {
		for _, p := range k.Pflanzen {
			if len(woerter) > 0 && strings.Contains(fold(p.Name), strings.Join(woerter, " ")) {
				fs = append(fs, fund{map[string]any{"titel": "Kalender: " + p.Name, "pfad": s + "/kalender", "name": p.Name}, 9})
			}
		}
	}
	meine := func(f fund) bool { return strings.HasPrefix(f.m["pfad"].(string), sprache+"/") }
	if slices.ContainsFunc(fs, meine) {
		fs = slices.DeleteFunc(fs, func(f fund) bool { return !meine(f) })
	}
	sort.SliceStable(fs, func(i, j int) bool { return fs[i].kopf > fs[j].kopf })
	out, je := []map[string]any{}, map[any]int{}
	for _, f := range fs {
		// Eine lange Anleitung soll die anderen Treffer nicht verdrängen.
		if je[f.m["pfad"]]++; len(out) < limit && (je[f.m["pfad"]] <= 3 || f.m["name"] != nil) {
			out = append(out, f.m)
		}
	}
	return out
}
