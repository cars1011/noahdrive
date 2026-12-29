package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const userAgent = "NoahDrive/" + version

// ---- Aufträge (Downloads) ----

type job struct {
	ID      int    `json:"id"`
	Titel   string `json:"titel"`
	Datei   string `json:"datei"`
	Status  string `json:"status"` // wartet, laedt, prueft, fertig, fehler, abgebrochen
	Fehler  string `json:"fehler,omitempty"`
	Fertig  int64  `json:"fertig"`
	Gesamt  int64  `json:"gesamt"`
	Prozent int    `json:"prozent"`
	cancel  context.CancelFunc
}

type jobs struct {
	mu   sync.Mutex
	all  []*job
	next int
	sem  chan struct{}
	lang chan struct{} // Paketquellen laden tagelang und dürfen nichts anderes aufhalten
}

func (j *jobs) list() []job {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := []job{}
	for _, x := range j.all {
		c := *x
		if c.Gesamt > 0 {
			c.Prozent = int(c.Fertig * 100 / c.Gesamt)
		}
		out = append(out, c)
	}
	return out
}

func (x *job) running() bool {
	return x.Status == "wartet" || x.Status == "laedt" || x.Status == "liest" || x.Status == "prueft" || x.Status == "freigabe" || x.Status == "schreibt"
}

func (j *jobs) active(file string) bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, x := range j.all {
		if x.running() && (x.Datei == file || strings.HasPrefix(file, x.Datei+".") && strings.HasSuffix(file, ".part")) {
			return true
		}
	}
	return false
}

func (j *jobs) cancelAll() {
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, x := range j.all {
		x.cancel()
	}
}

// start führt Aufträge nacheinander aus: Ein USB-Stick wird durch paralleles Schreiben nur langsamer.
func (j *jobs) start(titel, datei string, size int64, run func(ctx context.Context, set func(func(*job))) error) error {
	if j.active(datei) {
		return errors.New("Wird bereits geladen")
	}
	ctx, cancel := context.WithCancel(context.Background())
	j.mu.Lock()
	if j.sem == nil {
		j.sem, j.lang = make(chan struct{}, 1), make(chan struct{}, 1)
	}
	keep := j.all[:0]
	for _, x := range j.all {
		if x.Datei != datei {
			keep = append(keep, x)
		}
	}
	j.next++
	x := &job{ID: j.next, Titel: titel, Datei: datei, Status: "wartet", Gesamt: size, cancel: cancel}
	j.all = append(keep, x)
	j.mu.Unlock()
	sem := j.sem
	if strings.HasPrefix(datei, "pakete:") {
		sem = j.lang
	}
	set := func(f func(*job)) { j.mu.Lock(); f(x); j.mu.Unlock() }
	go func() {
		defer cancel()
		var err error
		select {
		case sem <- struct{}{}:
			set(func(x *job) { x.Status = "laedt" })
			err = run(ctx, set)
			<-sem
		case <-ctx.Done():
			err = ctx.Err()
		}
		set(func(x *job) {
			switch {
			case err == nil:
				x.Status = "fertig"
			case ctx.Err() != nil && (errors.Is(err, context.Canceled) || !strings.HasPrefix(x.Datei, "schreiben:")):
				x.Status = "abgebrochen"
			default:
				x.Status, x.Fehler = "fehler", wort(friendly(err))
			}
		})
	}()
	return nil
}

func friendly(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		return "Keine Verbindung zum Server. Prüfe die Internetverbindung und starte den Download erneut, er wird fortgesetzt."
	}
	return err.Error()
}

func (a *App) hCancel(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID int }
	json.NewDecoder(r.Body).Decode(&in)
	a.jobs.mu.Lock()
	for i, x := range a.jobs.all {
		if x.ID == in.ID {
			if x.running() {
				x.cancel()
			} else {
				a.jobs.all = append(a.jobs.all[:i:i], a.jobs.all[i+1:]...)
			}
			break
		}
	}
	a.jobs.mu.Unlock()
	writeJSON(w, map[string]bool{"ok": true})
}

func (a *App) space(need int64) error {
	if free := freeSpace(a.root); free > 0 && need > 0 && uint64(need)+50<<20 > free {
		return fmt.Errorf("Zu wenig Platz: gebraucht werden %s, frei sind %s", human(need), human(int64(free)))
	}
	if need >= 4<<30-1 && isFAT32(a.root) {
		return errors.New("Der Stick ist mit FAT32 formatiert und kann keine Dateien ab 4 GB speichern. Formatiere ihn als exFAT (das löscht alles auf dem Stick)")
	}
	return nil
}

func human(n int64) string {
	f, u := float64(n), "B"
	for _, x := range []string{"KB", "MB", "GB", "TB"} {
		if f < 1000 {
			break
		}
		f, u = f/1000, x
	}
	return strings.Replace(strconv.FormatFloat(f, 'f', 1, 64), ".", ",", 1) + " " + u
}

func partSize(dst string) int64 {
	if st, err := os.Stat(dst + ".part"); err == nil {
		return st.Size()
	}
	return 0
}

// ---- Kiwix-Katalog (OPDS) ----

type feed struct {
	Entries []struct {
		ID       string `xml:"id"`
		Title    string `xml:"title"`
		Summary  string `xml:"summary"`
		Language string `xml:"language"`
		Name     string `xml:"name"`
		Flavour  string `xml:"flavour"`
		Category string `xml:"category"`
		Articles int64  `xml:"articleCount"`
		Updated  string `xml:"updated"`
		Links    []struct {
			Rel    string `xml:"rel,attr"`
			Href   string `xml:"href,attr"`
			Length int64  `xml:"length,attr"`
			Type   string `xml:"type,attr"`
		} `xml:"link"`
	} `xml:"entry"`
}

type catItem struct {
	ID        string `json:"id"`
	Titel     string `json:"titel"`
	Text      string `json:"text"`
	Name      string `json:"name"`
	Variante  string `json:"variante"`
	Kategorie string `json:"kategorie"`
	Artikel   int64  `json:"artikel"`
	Datum     string `json:"datum"`
	Groesse   int64  `json:"groesse"`
	Datei     string `json:"datei"`
	Da        string `json:"da"` // "", "ja" oder "alt"
	url       string
}

var langRe = regexp.MustCompile(`^[a-z]{3}$`)
var dateRe = regexp.MustCompile(`_\d{4}-\d{2}[a-z]?\.zim$`)
var zimRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._@+-]*\.zim$`)

func parseCatalog(b []byte) ([]catItem, error) {
	var f feed
	if err := xml.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	out := []catItem{}
	for _, e := range f.Entries {
		for _, l := range e.Links {
			if !strings.Contains(l.Rel, "opds-spec.org/acquisition") {
				continue
			}
			href := strings.TrimSuffix(l.Href, ".meta4")
			u, err := url.Parse(href)
			if err != nil || u.Scheme != "https" && u.Hostname() != "127.0.0.1" || !zimRe.MatchString(path.Base(u.Path)) {
				continue
			}
			d := e.Updated
			if len(d) > 10 {
				d = d[:10]
			}
			out = append(out, catItem{ID: e.ID, Titel: e.Title, Text: e.Summary, Name: e.Name, Variante: strings.Trim(e.Flavour, "_ "),
				Kategorie: e.Category, Artikel: e.Articles, Datum: d, Groesse: l.Length, Datei: path.Base(u.Path), url: href})
			break
		}
	}
	return out, nil
}

func get(ctx context.Context, u string, hdr map[string]string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	return http.DefaultClient.Do(req)
}

// catalog liest den Katalog aus dem Zwischenspeicher oder, falls gewünscht oder nötig, aus dem Netz.
func (a *App) catalog(ctx context.Context, lang string, refresh bool) ([]catItem, time.Time, error) {
	file := filepath.Join(a.index, "katalog-"+lang+".xml")
	st, serr := os.Stat(file)
	if !refresh && serr == nil {
		if b, err := os.ReadFile(file); err == nil {
			if items, err := parseCatalog(b); err == nil {
				return items, st.ModTime(), nil
			}
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	r, err := get(ctx, a.catalogURL+"?count=-1&lang="+lang, nil)
	if err != nil {
		return nil, time.Time{}, errors.New("Der Katalog braucht einmal Internet. Verbinde den Rechner und versuche es erneut.")
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, time.Time{}, fmt.Errorf("Der Kiwix-Katalog antwortet nicht (Code %d). Versuche es später erneut.", r.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 64<<20))
	if err != nil {
		return nil, time.Time{}, errors.New("Der Katalog wurde nicht vollständig geladen. Versuche es erneut.")
	}
	items, err := parseCatalog(b)
	if err != nil {
		return nil, time.Time{}, errors.New("Der Katalog hat ein unerwartetes Format.")
	}
	os.WriteFile(file, b, 0o644)
	return items, time.Now(), nil
}

func (a *App) hCatalog(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("sprache")
	if !langRe.MatchString(lang) {
		httpErr(w, 400, "Ungültige Sprache")
		return
	}
	if !isLocal(r) {
		httpErr(w, 403, nurHier)
		return
	}
	items, at, err := a.catalog(r.Context(), lang, r.URL.Query().Get("neu") == "1")
	if err != nil {
		httpErr(w, 502, err.Error())
		return
	}
	have := map[string]bool{}
	bases := map[string]bool{}
	for _, f := range listDir(a.archive, ".zim") {
		have[f.Name] = true
		bases[dateRe.ReplaceAllString(f.Name, "")] = true
	}
	for i := range items {
		if have[items[i].Datei] {
			items[i].Da = "ja"
		} else if bases[dateRe.ReplaceAllString(items[i].Datei, "")] {
			items[i].Da = "alt"
		}
	}
	writeJSON(w, map[string]any{"stand": at, "eintraege": items})
}

func (a *App) hCatalogDownload(w http.ResponseWriter, r *http.Request) {
	var in struct{ Sprache, ID, Ersetzt string }
	json.NewDecoder(r.Body).Decode(&in)
	antworte(w, a.ladeArchiv(r.Context(), in.Sprache, in.ID, in.Ersetzt))
}

// ladeArchiv reiht ein Archiv aus dem Katalog zum Laden ein. Die ältere Ausgabe ersetzt
// verschwindet erst, wenn die neue geprüft ist.
func (a *App) ladeArchiv(ctx context.Context, sprache, id, ersetzt string) error {
	if !langRe.MatchString(sprache) {
		return &httpFehler{400, "Ungültige Sprache"}
	}
	items, _, err := a.catalog(ctx, sprache, false)
	if err != nil {
		return &httpFehler{502, err.Error()}
	}
	for _, it := range items {
		if it.ID != id {
			continue
		}
		dst := filepath.Join(a.archive, it.Datei)
		if _, err := os.Stat(dst); err == nil {
			return &httpFehler{409, "Dieses Archiv ist schon auf dem Stick"}
		}
		if err := a.space(it.Groesse - partSize(dst)); err != nil {
			return &httpFehler{409, err.Error()}
		}
		return konflikt(a.jobs.start(it.Titel, it.Datei, it.Groesse, func(ctx context.Context, set func(func(*job))) error {
			if err := a.space(it.Groesse - partSize(dst)); err != nil { // Seit dem Einreihen kann der Platz knapp geworden sein
				return err
			}
			if err := download(ctx, it.url, dst, set); err != nil {
				return err
			}
			if ersetzt != "" && supersedes(it.Datei, ersetzt) {
				a.removeArchive(ersetzt)
			}
			a.scan()
			return nil
		}))
	}
	return &httpFehler{404, "Eintrag nicht im Katalog. Lade den Katalog neu."}
}

type meta4 struct {
	Files []struct {
		Size   int64 `xml:"size"`
		Hashes []struct {
			Type  string `xml:"type,attr"`
			Value string `xml:",chardata"`
		} `xml:"hash"`
		URLs []string `xml:"url"`
	} `xml:"file"`
}

// expected liest Prüfsumme, Größe und Spiegelserver (nach Rangfolge) aus der Metalink-Datei.
func expected(ctx context.Context, u string) (sum string, size int64, mirrors []string) {
	r, err := get(ctx, u+".meta4", nil)
	if err != nil {
		return
	}
	defer r.Body.Close()
	var m meta4
	if r.StatusCode != 200 || xml.NewDecoder(io.LimitReader(r.Body, 16<<20)).Decode(&m) != nil || len(m.Files) == 0 {
		return
	}
	f := m.Files[0]
	for _, h := range f.Hashes {
		if h.Type == "sha-256" {
			sum = strings.ToLower(strings.TrimSpace(h.Value))
		}
	}
	for _, x := range f.URLs {
		if x = strings.TrimSpace(x); strings.HasPrefix(x, "https://") {
			mirrors = append(mirrors, x)
		}
	}
	return sum, f.Size, mirrors
}

// download lädt ein Archiv von Kiwix samt Prüfsumme und Spiegelservern.
func download(ctx context.Context, u, dst string, set func(func(*job))) error {
	want, size, mirrors := expected(ctx, u)
	if want == "" {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("Die Prüfsumme zum Archiv ist nicht abrufbar. Prüfe die Internetverbindung und starte erneut.")
	}
	return fetchVerified(ctx, append([]string{u}, mirrors...), want, size, dst, set)
}

// downloadPDF lädt ein Handbuch beim Herausgeber. Eine Prüfsumme gibt es dort nicht,
// geprüft wird deshalb nur, ob wirklich ein vollständiges PDF ankommt.
func downloadPDF(ctx context.Context, u, dst string, set func(func(*job))) error {
	r, err := get(ctx, u, nil)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("Der Herausgeber antwortet mit Code %d. Die Datei ist womöglich umgezogen.", r.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 200<<20))
	if err != nil {
		return err
	}
	tail := b[max(0, len(b)-2048):]
	if !strings.HasPrefix(string(b), "%PDF") || !strings.Contains(string(tail), "%%EOF") {
		return errors.New("Der Herausgeber hat kein vollständiges PDF geliefert. Versuche es später erneut.")
	}
	set(func(x *job) { x.Fertig, x.Gesamt = int64(len(b)), int64(len(b)) })
	if err := os.WriteFile(dst+".part", b, 0o644); err != nil {
		return fmt.Errorf("Auf den Stick kann nicht geschrieben werden: %w", err)
	}
	return os.Rename(dst+".part", dst)
}

// fetchVerified lädt nach dst.part, setzt Abgebrochenes fort und prüft am Ende SHA-256.
func fetchVerified(ctx context.Context, sources []string, want string, size int64, dst string, set func(func(*job))) error {
	part := dst + ".part"
	f, err := os.OpenFile(part, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return fmt.Errorf("Auf den Stick kann nicht geschrieben werden: %w", err)
	}
	defer f.Close()
	have, _ := f.Seek(0, io.SeekEnd)
	if size > 0 && have > size {
		f.Truncate(0)
		have = 0
	}
	if size > 0 {
		set(func(x *job) { x.Gesamt = size })
	}
	last := time.Now()
	buf := make([]byte, 1<<20)
	// Fällt ein Server aus, geht es beim nächsten Spiegelserver weiter. Die Prüfsumme sichert den Inhalt.
	src, fails := 0, 0
	for size <= 0 || have < size {
		n, complete, err := fetchPart(ctx, sources[src%len(sources)], f, &have, buf, func() {
			if time.Since(last) > 200*time.Millisecond {
				last = time.Now()
				h := have
				set(func(x *job) { x.Fertig = h })
			}
		})
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if complete {
			break
		}
		if n > 0 {
			fails = 0
		}
		if err != nil {
			var pe *os.PathError
			if errors.As(err, &pe) {
				return fmt.Errorf("Schreibfehler auf dem Stick: %w", err)
			}
			src++
			if fails++; fails > max(5, len(sources)) {
				return err
			}
			select {
			case <-time.After(time.Duration(1+fails/3) * time.Second):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	set(func(x *job) { x.Status, x.Fertig = "prueft", 0 })
	h := sha256.New()
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	var hashed int64
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		n, err := f.Read(buf)
		h.Write(buf[:n])
		hashed += int64(n)
		set(func(x *job) { x.Fertig = hashed })
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	if hex.EncodeToString(h.Sum(nil)) != want {
		f.Close()
		os.Remove(part)
		return errors.New("Die Prüfsumme stimmt nicht, die Datei wurde verworfen. Starte den Download neu.")
	}
	if err := f.Sync(); err != nil {
		return err
	}
	f.Close()
	return os.Rename(part, dst)
}

func fetchPart(ctx context.Context, u string, f *os.File, have *int64, buf []byte, tick func()) (n int64, complete bool, err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	// Ohne Daten seit 60 Sekunden gilt die Verbindung als tot.
	stall := time.AfterFunc(60*time.Second, cancel)
	defer stall.Stop()
	hdr := map[string]string{}
	if *have > 0 {
		hdr["Range"] = fmt.Sprintf("bytes=%d-", *have)
	}
	r, err := get(ctx, u, hdr)
	if err != nil {
		return 0, false, err
	}
	defer r.Body.Close()
	switch r.StatusCode {
	case 200:
		*have = 0
		if err := f.Truncate(0); err != nil {
			return 0, false, err
		}
	case 206:
		if !strings.HasPrefix(r.Header.Get("Content-Range"), fmt.Sprintf("bytes %d-", *have)) {
			return 0, false, errors.New("Der Server liefert einen falschen Abschnitt")
		}
	case 416:
		return 0, true, nil
	default:
		return 0, false, fmt.Errorf("Der Server antwortet mit Code %d", r.StatusCode)
	}
	if _, err := f.Seek(*have, io.SeekStart); err != nil {
		return 0, false, err
	}
	for {
		k, rerr := r.Body.Read(buf)
		if k > 0 {
			stall.Reset(60 * time.Second)
			if _, err := f.Write(buf[:k]); err != nil {
				return n, false, err
			}
			*have += int64(k)
			n += int64(k)
			tick()
		}
		if rerr == io.EOF {
			return n, true, nil
		}
		if rerr != nil {
			return n, false, rerr
		}
	}
}
