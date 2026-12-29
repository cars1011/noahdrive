package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/protomaps/go-pmtiles/pmtiles"
)

// Alles aktualisieren: Archive, Karten und Handbücher auf dem Stick mit dem Angebot im
// Internet vergleichen. Das Alte wird erst gelöscht, wenn das Neue vollständig und geprüft ist.

type updateItem struct {
	Art     string      `json:"art"` // archiv, karte, buch, linux, pakete
	Titel   string      `json:"titel"`
	Alt     string      `json:"alt"`
	Datei   string      `json:"datei"`
	Stand   string      `json:"stand"`
	Neu     string      `json:"neu"`
	Groesse int64       `json:"groesse"`
	ID      string      `json:"id"`
	Sprache string      `json:"sprache,omitempty"`
	Bereich *[4]float64 `json:"bereich,omitempty"`
	Zoom    int         `json:"zoom,omitempty"`
}

var stampRe = regexp.MustCompile(`_(\d{4}-\d{2}[a-z]?)\.zim$`)

func (a *App) updates(ctx context.Context) ([]updateItem, error) {
	out := []updateItem{}
	cats := map[string][]catItem{}
	for _, z := range a.scan() {
		file := filepath.Base(z.Path)
		m := stampRe.FindStringSubmatch(file)
		if m == nil {
			continue
		}
		lang := strings.Split(z.Meta("Language"), ",")[0]
		if !langRe.MatchString(lang) {
			lang = "eng"
		}
		items, ok := cats[lang]
		if !ok {
			var err error
			if items, _, err = a.catalog(ctx, lang, true); err != nil {
				return nil, err
			}
			cats[lang] = items
		}
		base := stampRe.ReplaceAllString(file, "")
		for _, it := range items {
			n := stampRe.FindStringSubmatch(it.Datei)
			if n != nil && stampRe.ReplaceAllString(it.Datei, "") == base && n[1] > m[1] {
				out = append(out, updateItem{Art: "archiv", Titel: it.Titel, Alt: file, Datei: it.Datei, Stand: m[1], Neu: n[1], Groesse: it.Groesse, ID: it.ID, Sprache: lang})
				break
			}
		}
	}
	now := time.Now()
	for _, f := range listDir(a.karten, ".pmtiles") {
		p := filepath.Join(a.karten, f.Name)
		st, err := os.Stat(p)
		if err != nil || now.Sub(st.ModTime()) < 60*24*time.Hour {
			continue
		}
		fh, err := os.Open(p)
		if err != nil {
			continue
		}
		b := make([]byte, pmtiles.HeaderV3LenBytes)
		_, err = fh.ReadAt(b, 0)
		fh.Close()
		if err != nil {
			continue
		}
		h, err := pmtiles.DeserializeHeader(b)
		if err != nil {
			continue
		}
		box := [4]float64{float64(h.MinLonE7) / 1e7, float64(h.MinLatE7) / 1e7, float64(h.MaxLonE7) / 1e7, float64(h.MaxLatE7) / 1e7}
		out = append(out, updateItem{Art: "karte", Titel: "Karte: " + strings.TrimSuffix(f.Name, ".pmtiles"), Alt: f.Name, Datei: f.Name, Stand: st.ModTime().Format("2006-01"), Neu: now.Format("2006-01"),
			Groesse: f.Groesse, Bereich: &box, Zoom: int(h.MaxZoom)})
	}
	for _, e := range extras {
		// Modelle sind auf eine geprüfte Fassung festgelegt, nur Handbücher ändern sich.
		// Die Filme sind groß und bekommen bei einer Neuauflage eine neue Adresse.
		if e.Art != "buch" || e.filme != nil {
			continue
		}
		if st, err := os.Stat(a.extraPath(e)); err == nil && now.Sub(st.ModTime()) > 180*24*time.Hour {
			out = append(out, updateItem{Art: "buch", Titel: e.Titel, Alt: e.Datei, Datei: e.Datei, Stand: st.ModTime().Format("2006-01"), Neu: now.Format("2006-01"), Groesse: e.Groesse, ID: e.ID})
		}
	}
	if len(a.images()) > 0 {
		for _, x := range a.linuxList(ctx) {
			if x.Alt != "" && !x.Da {
				out = append(out, updateItem{Art: "linux", Titel: x.Titel, Alt: x.Alt, Datei: x.Datei, Stand: x.Alt, Neu: x.Datei, Groesse: x.Groesse, ID: x.ID})
			}
		}
	}
	out = append(out, a.pqUpdates()...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Groesse < out[j].Groesse })
	return out, nil
}

func (a *App) hUpdates(w http.ResponseWriter, r *http.Request) {
	if !isLocal(r) {
		httpErr(w, 403, nurHier)
		return
	}
	l, err := a.updates(r.Context())
	if err != nil {
		httpErr(w, 502, err.Error())
		return
	}
	writeJSON(w, map[string]any{"eintraege": l, "frei": freeSpace(a.root)})
}

// removeArchive entfernt ein Archiv samt Index.
func (a *App) removeArchive(file string) error {
	p := filepath.Join(a.archive, file)
	a.mu.Lock()
	defer a.mu.Unlock()
	if z := a.zims[p]; z != nil {
		z.Close() // Windows löscht keine geöffneten Dateien
		os.Remove(filepath.Join(a.index, z.ID+".idx"))
		delete(a.zims, p)
	}
	delete(a.stamps, p)
	return os.Remove(p)
}

// supersedes prüft, dass old eine ältere Ausgabe desselben Archivs ist.
func supersedes(neu, old string) bool {
	n, o := stampRe.FindStringSubmatch(neu), stampRe.FindStringSubmatch(old)
	return n != nil && o != nil && old == filepath.Base(old) && n[1] > o[1] && stampRe.ReplaceAllString(neu, "") == stampRe.ReplaceAllString(old, "")
}
