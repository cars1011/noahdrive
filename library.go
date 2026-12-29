package main

import (
	"bytes"
	"cmp"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"io/fs"
	"math/rand/v2"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// scan gleicht die geöffneten Archive mit dem Ordner ab.
func (a *App) scan() []*Zim {
	a.mu.Lock()
	defer a.mu.Unlock()
	found := map[string]bool{}
	ents, _ := os.ReadDir(a.archive)
	for _, d := range ents {
		// macOS legt auf USB-Sticks Begleitdateien an, die mit "._" beginnen.
		if d.IsDir() || strings.HasPrefix(d.Name(), ".") || !strings.EqualFold(filepath.Ext(d.Name()), ".zim") {
			continue
		}
		info, err := d.Info()
		if err != nil {
			continue
		}
		p := filepath.Join(a.archive, d.Name())
		stamp := fmt.Sprint(info.Size(), info.ModTime().UnixNano())
		found[p] = true
		if a.stamps[p] == stamp {
			continue
		}
		if z := a.zims[p]; z != nil {
			z.Close()
			delete(a.zims, p)
		}
		delete(a.broken, p)
		a.stamps[p] = stamp
		z, err := openZim(p)
		if err != nil {
			a.broken[p] = err.Error()
			continue
		}
		a.zims[p] = z
		go z.EnsureIndex(a.index)
	}
	for p := range a.stamps {
		if !found[p] {
			if z := a.zims[p]; z != nil {
				z.Close()
			}
			delete(a.zims, p)
			delete(a.broken, p)
			delete(a.stamps, p)
		}
	}
	out := make([]*Zim, 0, len(a.zims))
	for _, z := range a.zims {
		out = append(out, z)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func (a *App) zim(id string) *Zim {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, z := range a.zims {
		if z.ID == id {
			return z
		}
	}
	return nil
}

type zimInfo struct {
	ID        string `json:"id"`
	Datei     string `json:"datei"`
	Titel     string `json:"titel"`
	Text      string `json:"text"`
	Sprache   string `json:"sprache"`
	Datum     string `json:"datum"`
	Groesse   int64  `json:"groesse"`
	Artikel   uint32 `json:"artikel"`
	Variante  string `json:"variante"`
	Bild      string `json:"bild,omitempty"`
	Start     string `json:"start"`
	Indiziert bool   `json:"indiziert"`
}

var artikelRe = regexp.MustCompile(`(?:^|;)text/html=(\d+)`)

func (z *Zim) info() zimInfo {
	i := zimInfo{ID: z.ID, Datei: filepath.Base(z.Path), Titel: z.Meta("Title"), Text: z.Meta("Description"),
		Sprache: z.Meta("Language"), Datum: z.Meta("Date"), Groesse: z.Size, Artikel: z.titleN, Indiziert: z.IndexReady()}
	// Die Titelliste enthält auch Weiterleitungen. Die echte Zahl der Artikel steht in den Angaben zum Archiv.
	if m := artikelRe.FindStringSubmatch(z.Meta("Counter")); m != nil {
		if n, err := strconv.ParseUint(m[1], 10, 32); err == nil && n > 0 && n < uint64(i.Artikel) {
			i.Artikel = uint32(n)
		}
	}
	i.Variante = strings.Trim(z.Meta("Flavour"), "_ ")
	if i.Titel == "" {
		i.Titel = i.Datei
	}
	if e, err := z.Main(); err == nil {
		i.Start = z.URLPath(e)
	}
	for _, n := range []string{"Illustration_48x48@1"} {
		if e, err := z.Find('M', n); err == nil {
			if b, err := z.Bytes(e); err == nil && len(b) < 100<<10 {
				i.Bild = "data:image/png;base64," + base64.StdEncoding.EncodeToString(b)
			}
		}
	}
	return i
}

type fileInfo struct {
	Name    string `json:"name"`
	Pfad    string `json:"pfad"`
	Groesse int64  `json:"groesse"`
}

func (a *App) files() []fileInfo {
	out := []fileInfo{}
	filepath.WalkDir(a.dateien, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() && len(out) < 20000 {
			rel, _ := filepath.Rel(a.dateien, p)
			var n int64
			if i, err := d.Info(); err == nil {
				n = i.Size()
			}
			out = append(out, fileInfo{d.Name(), filepath.ToSlash(rel), n})
		}
		return nil
	})
	return out
}

func listDir(dir, ext string) []fileInfo {
	out := []fileInfo{}
	ents, _ := os.ReadDir(dir)
	for _, d := range ents {
		if d.IsDir() || strings.HasPrefix(d.Name(), ".") || !strings.EqualFold(filepath.Ext(d.Name()), ext) {
			continue
		}
		if i, err := d.Info(); err == nil {
			out = append(out, fileInfo{d.Name(), d.Name(), i.Size()})
		}
	}
	return out
}

func (a *App) hLibrary(w http.ResponseWriter, r *http.Request) {
	zs := []zimInfo{}
	for _, z := range a.scan() {
		zs = append(zs, z.info())
	}
	broken := []map[string]string{}
	a.mu.Lock()
	for p, e := range a.broken {
		broken = append(broken, map[string]string{"datei": filepath.Base(p), "grund": e})
	}
	a.mu.Unlock()
	writeJSON(w, map[string]any{"archive": zs, "defekt": broken, "karten": listDir(a.karten, ".pmtiles"),
		"dateien": a.files(), "modelle": listDir(a.modelle, ".gguf"), "linux": a.images(),
		"pakete": a.paketquellen(), "teile": append(append(listDir(a.archive, ".part"), listDir(a.karten, ".part")...), append(listDir(a.modelle, ".part"), listDir(a.abbilder, ".part")...)...)})
}

type searchHit struct {
	Titel string `json:"titel"`
	Pfad  string `json:"pfad"`
	Seite int    `json:"seite,omitempty"`
}

func (a *App) hSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("n"))
	if limit < 1 || limit > 100 {
		limit = 8
	}
	only := r.URL.Query().Get("id")
	groups := []map[string]any{}
	if q == "" || len(q) > 200 {
		writeJSON(w, groups)
		return
	}
	if only == "" {
		if hs := a.sucheAnleitungen(q, cmp.Or(r.URL.Query().Get("sprache"), "de"), limit); len(hs) > 0 {
			groups = append(groups, map[string]any{"art": "anleitung", "titel": "Anleitungen", "treffer": hs})
		}
	}
	for _, z := range a.scan() {
		if only != "" && z.ID != only {
			continue
		}
		hs := []searchHit{}
		for _, e := range z.Search(q, limit) {
			hs = append(hs, searchHit{Titel: e.Title, Pfad: z.URLPath(e)})
		}
		if len(hs) > 0 {
			t := z.Meta("Title")
			if t == "" {
				t = filepath.Base(z.Path)
			}
			groups = append(groups, map[string]any{"art": "archiv", "id": z.ID, "titel": t, "treffer": hs, "indiziert": z.IndexReady()})
		}
	}
	if only == "" {
		hs := []searchHit{}
		words := strings.Fields(fold(q))
		for _, f := range a.files() {
			if _, ok := score(fold(f.Pfad), fold(q), words); ok && len(hs) < limit {
				hs = append(hs, searchHit{Titel: f.Name, Pfad: f.Pfad})
			}
		}
		if len(hs) > 0 {
			groups = append(groups, map[string]any{"art": "dateien", "titel": "Eigene Dateien", "treffer": hs})
		}
		if hs := a.searchTexts(q, limit); len(hs) > 0 {
			groups = append(groups, map[string]any{"art": "dateien", "titel": "Im Text deiner PDFs", "treffer": hs})
		}
	}
	writeJSON(w, groups)
}

func (a *App) hRandom(w http.ResponseWriter, r *http.Request) {
	z := a.zim(r.URL.Query().Get("id"))
	if z == nil || z.titleN == 0 {
		httpErr(w, 404, "Archiv nicht gefunden")
		return
	}
	for n := 0; n < 50; n++ {
		e, err := z.titleEntry(rand.Uint32N(z.titleN))
		if err != nil || e.NS != z.contentNS() {
			continue
		}
		if e, err = z.Resolve(e); err == nil && strings.HasPrefix(e.Mime, "text/html") {
			writeJSON(w, searchHit{Titel: e.Title, Pfad: z.URLPath(e)})
			return
		}
	}
	httpErr(w, 404, "Kein Artikel gefunden")
}

func (a *App) hDelete(w http.ResponseWriter, r *http.Request) {
	var in struct{ Art, Datei string }
	json.NewDecoder(r.Body).Decode(&in)
	if in.Art == "pakete" {
		if err := a.paketeLoeschen(in.Datei); err != nil {
			httpErr(w, 409, err.Error())
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
		return
	}
	dir := map[string]string{"archiv": a.archive, "karte": a.karten, "modell": a.modelle, "linux": a.abbilder}[in.Art]
	ext := strings.ToLower(filepath.Ext(in.Datei))
	if dir == "" || in.Datei != filepath.Base(in.Datei) || (ext != ".zim" && ext != ".pmtiles" && ext != ".gguf" && ext != ".iso" && ext != ".img" && ext != ".part") {
		httpErr(w, 400, "Ungültige Datei")
		return
	}
	if a.jobs.active(in.Datei) {
		httpErr(w, 409, "Diese Datei wird gerade geladen. Brich den Download zuerst ab.")
		return
	}
	var err error
	if in.Art == "archiv" {
		err = a.removeArchive(in.Datei)
	} else {
		err = os.Remove(filepath.Join(dir, in.Datei))
	}
	if os.IsNotExist(err) && ext == ".part" {
		if err = os.Remove(filepath.Join(a.karten, in.Datei)); os.IsNotExist(err) {
			if err = os.Remove(filepath.Join(a.modelle, in.Datei)); os.IsNotExist(err) {
				err = os.Remove(filepath.Join(a.abbilder, in.Datei))
			}
		}
	}
	if err != nil {
		httpErr(w, 500, "Löschen fehlgeschlagen: "+err.Error())
		return
	}
	os.Remove(filepath.Join(a.index, in.Datei+".orte.json"))
	if in.Art == "linux" {
		os.Remove(filepath.Join(a.abbilder, in.Datei+".sha256"))
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// ---- Auslieferung der Inhalte auf eigenem Port ----
// Archive enthalten fremde Skripte. Der zweite Port ist für den Browser ein anderer
// Ursprung, damit diese Skripte die Oberfläche und ihre Schnittstelle nicht steuern können.

//go:embed bridge.js
var bridge []byte

var headRe = regexp.MustCompile(`(?i)<head[^>]*>`)

func inject(b []byte) []byte {
	s := append(append([]byte("<script>"), bridge...), "</script>"...)
	if loc := headRe.FindIndex(b); loc != nil {
		return bytes.Join([][]byte{b[:loc[1]], b[loc[1]:]}, s)
	}
	return append(b[:len(b):len(b)], s...)
}

func (a *App) contentHandler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /z/{id}/{path...}", a.hContent)
	// Wer den Port der Inhalte direkt öffnet, soll zur Oberfläche finden.
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		http.Redirect(w, r, fmt.Sprintf("http://%s/", net.JoinHostPort(strings.Trim(host, "[]"), strconv.Itoa(a.port))), http.StatusFound)
	})
	files := http.FileServer(noDot{http.Dir(a.dateien)})
	m.Handle("GET /d/", http.StripPrefix("/d", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch strings.ToLower(path.Ext(r.URL.Path)) {
		case ".md", ".txt", ".csv", ".log":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		case ".mp4": // nicht jedes System kennt die Endung
			w.Header().Set("Content-Type", "video/mp4")
		}
		files.ServeHTTP(w, r)
	})))
	return guard(m)
}

type noDot struct{ fs http.FileSystem }

func (n noDot) Open(name string) (http.File, error) {
	for _, p := range strings.Split(name, "/") {
		if strings.HasPrefix(p, ".") {
			return nil, fs.ErrNotExist
		}
	}
	return n.fs.Open(name)
}

func (a *App) hContent(w http.ResponseWriter, r *http.Request) {
	z := a.zim(r.PathValue("id"))
	if z == nil {
		notFound(w, "Dieses Archiv ist nicht (mehr) auf dem Stick.")
		return
	}
	p := r.PathValue("path")
	base := "/z/" + z.ID + "/"
	redirect := func(e *Entry) {
		u := (&url.URL{Path: base + z.URLPath(e)}).EscapedPath()
		if r.URL.RawQuery != "" {
			u += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, u, http.StatusFound)
	}
	if p == "" {
		e, err := z.Main()
		if err != nil {
			notFound(w, "Dieses Archiv hat keine Startseite. Nutze die Suche.")
			return
		}
		redirect(e)
		return
	}
	var e *Entry
	var err error
	if r.URL.RawQuery != "" { // Manche Archive führen die Abfrage als Teil des Pfads
		e, err = z.Lookup(p + "?" + r.URL.RawQuery)
	}
	if e == nil {
		e, err = z.Lookup(p)
	}
	if err != nil {
		notFound(w, "Diese Seite ist im Archiv nicht enthalten.")
		return
	}
	if e.redirect {
		if e, err = z.Resolve(e); err != nil {
			notFound(w, "Defekte Weiterleitung im Archiv.")
			return
		}
		redirect(e)
		return
	}
	body, _, err := z.Reader(e)
	if err != nil {
		http.Error(w, "Lesefehler: "+err.Error(), 500)
		return
	}
	mt := e.Mime
	if mt == "" {
		mt = mime.TypeByExtension(path.Ext(e.Path))
	}
	if strings.HasPrefix(mt, "text/") && !strings.Contains(mt, "charset") {
		mt += "; charset=utf-8"
	}
	w.Header().Set("Content-Type", mt)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Header().Set("ETag", fmt.Sprintf(`"%s-%d-%s"`, z.ID[:12], e.Index, version))
	if strings.HasPrefix(mt, "text/html") {
		b, err := io.ReadAll(body)
		if err != nil {
			http.Error(w, "Lesefehler", 500)
			return
		}
		body = bytes.NewReader(inject(b))
	}
	http.ServeContent(w, r, "", time.Time{}, body)
}

func notFound(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(404)
	fmt.Fprintf(w, `<!doctype html><html lang="de"><meta charset="utf-8"><meta name="color-scheme" content="light dark"><title>Nicht gefunden</title><body style="font:17px/1.5 system-ui;max-width:32em;margin:15vh auto;padding:0 1.5em"><h1 style="font-size:1.4em">Nicht gefunden</h1><p>%s</p></body></html>`, html.EscapeString(wort(msg)))
}
