package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// NoahDrive weitergeben, ganz ohne Internet. Dafür gibt es zwei Wege:
//   - Der neue Stick steckt in diesem Rechner: Programm und Inhalte werden direkt darauf kopiert.
//   - Er steckt in einem anderen Gerät, etwa weil NoahDrive als Container auf einem Raspberry Pi
//     läuft: Der Browser lädt nur das Programm. Vom Stick gestartet, holt es die Inhalte über das Netz.
// Nie weitergegeben werden Passwort, Einstellungen, Lesezeichen und der Text eigener PDFs.

// posten ist etwas, das man als Ganzes auswählt: ein Archiv, eine Karte, eine Paketquelle.
type posten struct {
	ID       string `json:"id"` // Pfad unter Inhalte
	Gruppe   string `json:"gruppe"`
	Titel    string `json:"titel"`
	Groesse  int64  `json:"groesse"`
	Groesste int64  `json:"groesste"` // größte einzelne Datei, wichtig für FAT32
	Privat   bool   `json:"privat,omitempty"`
	Gesperrt bool   `json:"gesperrt,omitempty"`
	Da       bool   `json:"da"` // beim Übernehmen: liegt schon hier
	index    string
}

// teil ist eine einzelne Datei. Stand ändert sich, sobald sie ersetzt wird.
type teil struct {
	Pfad    string `json:"pfad"`
	Groesse int64  `json:"groesse"`
	Stand   int64  `json:"stand"`
}

const (
	wBlock     = 8 << 20
	herkunft   = "herkunft.json"
	maxTeile   = 2000000
	clusterMax = 128 << 10 // exFAT belegt je Datei mindestens so viel
	// Kleine Dateien einzeln auf den Stick zu zwingen dauert bei Paketquellen Stunden.
	kleineDatei = 1 << 20
)

// Handbücher von US-Behörden sind gemeinfrei und gehören zum Programm.
var freieHandbuecher = []string{"US Army Survival Manual (FM 21-76).pdf", "FEMA Are You Ready (2020).pdf"}

func (a *App) inhalte() string { return filepath.Dir(a.archive) }

var weitergabeOrdner = []string{"Archive", "Karten", "KI-Modelle", "Linux", "Paketquellen", "Dateien", "Anleitungen"}

// weitergebbar prüft einen Pfad unter Inhalte. Er kommt aus dem Netz, auch von fremden Geräten.
func weitergebbar(p string) bool {
	if len(p) > 1000 || strings.ContainsAny(p, "\\\x00") || path.Clean(p) != p || !filepath.IsLocal(filepath.FromSlash(p)) {
		return false
	}
	t := strings.Split(p, "/")
	return len(t) > 1 && slices.Contains(weitergabeOrdner, t[0]) && !slices.ContainsFunc(t, func(s string) bool { return strings.HasPrefix(s, ".") }) &&
		!strings.HasSuffix(p, ".part") && !geschuetzt(p)
}

// geschuetzt: Diese Hefte darf nur der Herausgeber verteilen. Der Empfänger lädt sie dort selbst.
func geschuetzt(p string) bool {
	name := path.Base(p)
	return slices.ContainsFunc(extras, func(e extra) bool {
		return e.Art == "buch" && (strings.EqualFold(name, e.Datei) || slices.ContainsFunc(e.filme, func(f film) bool { return strings.EqualFold(name, f.datei) }))
	})
}

// teileVon listet die Dateien eines Postens.
func (a *App) teileVon(id string) ([]teil, error) {
	if id != "Dateien" && id != "Anleitungen" && !weitergebbar(id) {
		return nil, errors.New("Diesen Inhalt gibt es hier nicht")
	}
	out := []teil{}
	basis := a.inhalte()
	voll := filepath.Join(basis, filepath.FromSlash(id))
	st, err := os.Stat(voll)
	if err != nil {
		return nil, errors.New("Diesen Inhalt gibt es hier nicht mehr")
	}
	if !st.IsDir() {
		out = append(out, teil{id, st.Size(), st.ModTime().Unix()})
		if s, err := os.Stat(voll + ".sha256"); err == nil {
			out = append(out, teil{id + ".sha256", s.Size(), s.ModTime().Unix()})
		}
		return out, nil
	}
	err = filepath.WalkDir(voll, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(basis, p)
		rel = filepath.ToSlash(rel)
		if p != voll && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !weitergebbar(rel) || slices.Contains(freieHandbuecher, d.Name()) {
			return nil
		}
		i, err := d.Info()
		if err != nil {
			return err
		}
		if len(out) >= maxTeile {
			return errors.New("Zu viele Dateien")
		}
		out = append(out, teil{rel, i.Size(), i.ModTime().Unix()})
		return nil
	})
	return out, err
}

func (a *App) weitergabe() []posten {
	out := []posten{}
	for _, z := range a.scan() {
		i := z.info()
		out = append(out, posten{ID: "Archive/" + i.Datei, Gruppe: "archiv", Titel: i.Titel, Groesse: i.Groesse, Groesste: i.Groesse, index: z.ID + ".idx"})
	}
	einzeln := func(l []fileInfo, ordner, gruppe, ende string) {
		for _, f := range l {
			if weitergebbar(ordner + "/" + f.Name) {
				out = append(out, posten{ID: ordner + "/" + f.Name, Gruppe: gruppe, Titel: strings.TrimSuffix(f.Name, ende), Groesse: f.Groesse, Groesste: f.Groesse})
			}
		}
	}
	einzeln(listDir(a.karten, ".pmtiles"), "Karten", "karte", ".pmtiles")
	einzeln(listDir(a.modelle, ".gguf"), "KI-Modelle", "modell", ".gguf")
	einzeln(a.images(), "Linux", "linux", "")
	for _, p := range a.paketquellen() {
		if p.Fertig {
			out = append(out, posten{ID: "Paketquellen/" + p.Ordner, Gruppe: "pakete", Titel: "Paketquelle " + p.Titel, Groesse: p.Groesse})
		}
	}
	for _, x := range [][2]string{{"Anleitungen", "Eigene Anleitungen"}, {"Dateien", "Eigene Dateien"}} {
		p := posten{ID: x[0], Gruppe: "eigene", Titel: x[1], Privat: true}
		l, _ := a.teileVon(x[0])
		for _, t := range l {
			p.Groesse += t.Groesse
			p.Groesste = max(p.Groesste, t.Groesse)
		}
		if len(l) > 0 {
			p.Titel += fmt.Sprintf(" (%d)", len(l))
			out = append(out, p)
		}
	}
	for _, f := range a.files() {
		if geschuetzt(f.Pfad) {
			out = append(out, posten{ID: "Dateien/" + f.Pfad, Gruppe: "eigene", Titel: strings.TrimSuffix(f.Name, filepath.Ext(f.Name)), Groesse: f.Groesse, Gesperrt: true})
		}
	}
	return out
}

// ---- Programm ----

type programmDatei struct{ von, nach string } // nach: mit Schrägstrichen, unter NoahDrive/

// programm nennt alles, was ein neuer Stick zum Starten braucht. Im Container liegt es im Image.
func (a *App) programm() ([]programmDatei, error) {
	wurzel, buecher := a.root, filepath.Join(a.dateien, "Ratgeber")
	if container.an {
		exe, err := os.Executable()
		if err != nil {
			return nil, err
		}
		wurzel = filepath.Join(filepath.Dir(exe), "stick")
		buecher = filepath.Join(filepath.Dir(exe), "handbuecher")
	}
	out := []programmDatei{}
	for _, ordner := range []string{"Programm", "Lizenzen"} {
		err := filepath.WalkDir(filepath.Join(wurzel, ordner), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.Type().IsRegular() && !strings.HasPrefix(d.Name(), ".") && !strings.HasSuffix(d.Name(), ".neu") {
				rel, _ := filepath.Rel(wurzel, p)
				out = append(out, programmDatei{p, filepath.ToSlash(rel)})
			}
			return nil
		})
		if err != nil {
			return nil, errors.New("Die Programmdateien für einen neuen USB-Stick fehlen hier. Lade NoahDrive neu herunter.")
		}
	}
	for _, n := range []string{"LIES MICH.txt", "Start Windows.bat", "Start Mac.command", "Start Linux.sh"} {
		if _, err := os.Stat(filepath.Join(wurzel, n)); err == nil {
			out = append(out, programmDatei{filepath.Join(wurzel, n), n})
		}
	}
	for _, n := range freieHandbuecher {
		if _, err := os.Stat(filepath.Join(buecher, n)); err == nil {
			out = append(out, programmDatei{filepath.Join(buecher, n), "Inhalte/Dateien/Ratgeber/" + n})
		}
	}
	return out, nil
}

func ausfuehrbar(nach string) bool {
	return strings.HasPrefix(nach, "Programm/mac-") || strings.HasPrefix(nach, "Programm/linux-") || strings.HasSuffix(nach, ".command") || strings.HasSuffix(nach, ".sh")
}

// hStickPaket liefert das Programm als ZIP. Darin steht, wo die Inhalte zu holen sind.
func (a *App) hStickPaket(w http.ResponseWriter, r *http.Request) {
	l, err := a.programm()
	if err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	schema := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		schema = "https"
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="NoahDrive.zip"`)
	z := zip.NewWriter(w)
	z.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) { return flate.NewWriter(w, flate.BestSpeed) })
	leg := func(nach string, inhalt io.Reader) error {
		k := &zip.FileHeader{Name: "NoahDrive/" + nach, Method: zip.Deflate, Modified: time.Now()}
		k.SetMode(0o644)
		if ausfuehrbar(nach) {
			k.SetMode(0o755)
		}
		f, err := z.CreateHeader(k)
		if err == nil {
			_, err = io.Copy(f, inhalt)
		}
		return err
	}
	for _, d := range l {
		f, err := os.Open(d.von)
		if err == nil {
			err = leg(d.nach, f)
			f.Close()
		}
		if err != nil {
			panic(http.ErrAbortHandler) // Ein halbes ZIP darf nicht wie ein ganzes aussehen.
		}
	}
	host := r.Host
	if n, _, err := net.SplitHostPort(host); err == nil && !container.an && (n == "localhost" || net.ParseIP(n).IsLoopback()) {
		if ips := a.lanIPs(); len(ips) > 0 { // 127.0.0.1 wäre auf dem anderen Gerät das Gerät selbst.
			host = net.JoinHostPort(ips[0], strconv.Itoa(a.port))
		}
	}
	b, _ := json.Marshal(map[string]string{"adresse": schema + "://" + host})
	if leg("Inhalte/"+herkunft, bytes.NewReader(b)) != nil || z.Close() != nil {
		panic(http.ErrAbortHandler)
	}
}

// herkunftsAdresse nennt das NoahDrive, von dem dieser Stick stammt.
func (a *App) herkunftsAdresse() string {
	var h struct{ Adresse string }
	b, err := os.ReadFile(filepath.Join(a.inhalte(), herkunft))
	if err != nil || json.Unmarshal(b, &h) != nil {
		return ""
	}
	return h.Adresse
}

// ---- Ausgeben an andere Geräte ----

func (a *App) hWeitergabe(w http.ResponseWriter, r *http.Request) {
	if id := r.URL.Query().Get("id"); id != "" {
		l, err := a.teileVon(id)
		if err != nil {
			httpErr(w, 404, err.Error())
			return
		}
		writeJSON(w, l)
		return
	}
	writeJSON(w, a.weitergabe())
}

// Mehrere Blöcke gleichzeitig würden einem Raspberry Pi den Speicher füllen.
var blockSperre = make(chan struct{}, 4)

// hBlock liefert ein Stück einer Datei samt Prüfsumme. So lässt sich jederzeit weitermachen.
func (a *App) hBlock(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p := q.Get("pfad")
	nr, err := strconv.ParseInt(q.Get("nr"), 10, 64)
	if err != nil || nr < 0 || nr > 1<<30 || !weitergebbar(p) {
		httpErr(w, 404, "Diesen Inhalt gibt es hier nicht")
		return
	}
	f, err := os.Open(filepath.Join(a.inhalte(), filepath.FromSlash(p)))
	if err != nil {
		httpErr(w, 404, "Diesen Inhalt gibt es hier nicht mehr")
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		httpErr(w, 404, "Diesen Inhalt gibt es hier nicht")
		return
	}
	if strconv.FormatInt(st.ModTime().Unix(), 10) != q.Get("stand") {
		httpErr(w, 409, "Diese Datei wurde dort inzwischen ersetzt. Lies die Liste neu ein.")
		return
	}
	select {
	case blockSperre <- struct{}{}:
		defer func() { <-blockSperre }()
	case <-r.Context().Done():
		return
	}
	b := make([]byte, max(0, min(wBlock, st.Size()-nr*wBlock)))
	if _, err := f.ReadAt(b, nr*wBlock); err != nil && len(b) > 0 && err != io.EOF {
		httpErr(w, 500, "Die Datei lässt sich dort nicht lesen")
		return
	}
	s := sha256.Sum256(b)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-Pruefsumme", hex.EncodeToString(s[:]))
	w.Header().Set("Content-Length", strconv.Itoa(len(b)))
	w.Write(b)
}

// ---- Übernehmen von einem anderen NoahDrive ----

// Geräte im selben Netz erreicht man nie über einen Proxy.
var nachbar = &http.Client{Timeout: 3 * time.Minute, Transport: &http.Transport{DialContext: (&net.Dialer{Timeout: 8 * time.Second}).DialContext}}

func nachbarAdresse(s string) (string, error) {
	falsch := errors.New("Das ist keine gültige Adresse. Sie sieht zum Beispiel so aus: http://192.168.178.20:8480")
	s = strings.TrimSpace(s)
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return "", falsch
	}
	if u.Port() == "" && u.Scheme == "http" {
		u.Host += ":8480"
	}
	return u.Scheme + "://" + u.Host, nil
}

func frageNachbar(ctx context.Context, u string, ziel any) error {
	q, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return err
	}
	r, err := nachbar.Do(q)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("Das andere NoahDrive antwortet nicht. Läuft es noch, und sind beide Geräte im selben Netz?")
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		if r.StatusCode == 409 {
			return errors.New("Dort hat sich etwas geändert. Lies die Liste neu ein.")
		}
		return errors.New("Dort läuft kein NoahDrive ab Version 0.12 oder der Inhalt fehlt inzwischen.")
	}
	if json.NewDecoder(io.LimitReader(r.Body, 512<<20)).Decode(ziel) != nil {
		return errors.New("Unter dieser Adresse läuft kein passendes NoahDrive.")
	}
	return nil
}

func (a *App) hUebernahmeListe(w http.ResponseWriter, r *http.Request) {
	var in struct{ Adresse string }
	json.NewDecoder(r.Body).Decode(&in)
	basis, err := nachbarAdresse(in.Adresse)
	if err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	l, err := a.angebot(r.Context(), basis)
	if err != nil {
		httpErr(w, 502, err.Error())
		return
	}
	writeJSON(w, map[string]any{"adresse": basis, "posten": l, "frei": freeSpace(a.root), "fat32": isFAT32(a.root)})
}

func (a *App) angebot(ctx context.Context, basis string) ([]posten, error) {
	var l []posten
	if err := frageNachbar(ctx, basis+"/api/weitergabe", &l); err != nil {
		return nil, err
	}
	fertig := map[string]bool{}
	for _, p := range a.paketquellen() {
		fertig["Paketquellen/"+p.Ordner] = p.Fertig
	}
	out := []posten{}
	for _, p := range l {
		if !p.Gesperrt && p.ID != "Dateien" && p.ID != "Anleitungen" && !weitergebbar(p.ID) || p.Groesse < 0 || len(p.Titel) > 500 {
			continue
		}
		p.Da = fertig[p.ID] || !p.Privat && !p.Gesperrt && gleichGross(filepath.Join(a.inhalte(), filepath.FromSlash(p.ID)), p.Groesse)
		out = append(out, p)
	}
	return out, nil
}

func gleichGross(p string, n int64) bool {
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular() && st.Size() == n
}

func (a *App) hUebernehmen(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Adresse string
		Auswahl []string
	}
	json.NewDecoder(r.Body).Decode(&in)
	basis, err := nachbarAdresse(in.Adresse)
	if err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	l, err := a.angebot(r.Context(), basis)
	if err != nil {
		httpErr(w, 502, err.Error())
		return
	}
	l = slices.DeleteFunc(l, func(p posten) bool { return p.Gesperrt || p.Da || !slices.Contains(in.Auswahl, p.ID) })
	if len(l) == 0 {
		httpErr(w, 409, "Wähle zuerst aus, was du übernehmen möchtest")
		return
	}
	var summe, groesste int64
	for _, p := range l {
		summe += p.Groesse
		groesste = max(groesste, p.Groesste)
	}
	if err := a.platz(summe, groesste); err != nil {
		httpErr(w, 409, err.Error())
		return
	}
	for _, p := range l {
		name := path.Base(p.ID)
		if p.Gruppe == "pakete" {
			name = "pakete:" + name
		}
		a.jobs.start(p.Titel, name, p.Groesse, func(ctx context.Context, set func(func(*job))) error {
			return a.uebernimm(ctx, basis, p, set)
		}) // Ein Fehler heißt nur, dass dieser Posten schon geladen wird.
	}
	writeJSON(w, map[string]int{"anzahl": len(l)})
}

// platz prüft den freien Platz für alles zusammen, die Grenze von FAT32 aber nur für die größte Datei.
func (a *App) platz(summe, groesste int64) error {
	if frei := freeSpace(a.root); frei > 0 && summe > 0 && uint64(summe)+50<<20 > frei {
		return fmt.Errorf("Zu wenig Platz: gebraucht werden %s, frei sind %s", human(summe), human(int64(frei)))
	}
	if groesste >= 4<<30-1 {
		return a.space(1 << 32) // meldet FAT32
	}
	return nil
}

func (a *App) uebernimm(ctx context.Context, basis string, p posten, set func(func(*job))) error {
	var teile []teil
	if err := frageNachbar(ctx, basis+"/api/weitergabe?id="+url.QueryEscape(p.ID), &teile); err != nil {
		return err
	}
	var summe int64
	for _, t := range teile {
		if !weitergebbar(t.Pfad) || t.Pfad != p.ID && t.Pfad != p.ID+".sha256" && !strings.HasPrefix(t.Pfad, p.ID+"/") || t.Groesse < 0 || len(teile) > maxTeile {
			return errors.New("Die Gegenseite liefert eine ungültige Liste.")
		}
		summe += t.Groesse
	}
	if err := a.platz(summe-p.vorhanden(a), p.Groesste); err != nil {
		return err
	}
	// Die Beschreibung einer Paketquelle kommt zuletzt: Ohne sie gilt die Quelle als nicht vorhanden.
	slices.SortStableFunc(teile, func(x, y teil) int { return letzte(x.Pfad) - letzte(y.Pfad) })
	set(func(x *job) { x.Gesamt, x.Fertig = summe, 0 })
	for _, t := range teile {
		if err := a.holeTeil(ctx, basis, t, p.Privat, set); err != nil {
			return err
		}
	}
	return nil
}

func (p posten) vorhanden(a *App) int64 {
	if p.Gruppe != "pakete" {
		return 0
	}
	var n int64
	filepath.WalkDir(filepath.Join(a.inhalte(), filepath.FromSlash(p.ID)), func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if i, err := d.Info(); err == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return n
}

func letzte(p string) int {
	if path.Base(p) == pqInfo {
		return 1
	}
	return 0
}

func (a *App) holeTeil(ctx context.Context, basis string, t teil, privat bool, set func(func(*job))) error {
	dst := filepath.Join(a.inhalte(), filepath.FromSlash(sichererName(t.Pfad)))
	mehr := func(n int64) { set(func(x *job) { x.Fertig += n }) }
	if st, err := os.Stat(dst); err == nil && (privat || st.Size() == t.Groesse) {
		mehr(t.Groesse) // Eigene Dateien werden nie überschrieben.
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	halb := fmt.Sprintf("%s.%x.part", dst, t.Stand)
	if alt, _ := filepath.Glob(filepath.Join(filepath.Dir(dst), "*.part")); len(alt) > 0 {
		for _, x := range alt { // Reste einer älteren Fassung passen nicht mehr zu dieser.
			if x != halb && strings.HasPrefix(x, dst+".") {
				os.Remove(x)
			}
		}
	}
	f, err := os.OpenFile(halb, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	nr := min(st.Size(), t.Groesse) / wBlock
	if err := f.Truncate(nr * wBlock); err != nil {
		return err
	}
	mehr(nr * wBlock)
	for off := nr * wBlock; off < t.Groesse; off += wBlock {
		b, err := holeBlock(ctx, basis, t, off/wBlock)
		if err != nil {
			return err
		}
		if _, err := f.WriteAt(b, off); err != nil {
			return schreibFehler(err)
		}
		mehr(int64(len(b)))
	}
	if t.Groesse >= kleineDatei {
		if err := f.Sync(); err != nil {
			return schreibFehler(err)
		}
	}
	if err := f.Close(); err != nil {
		return schreibFehler(err)
	}
	os.Chtimes(halb, time.Time{}, time.Unix(t.Stand, 0))
	return os.Rename(halb, dst)
}

func holeBlock(ctx context.Context, basis string, t teil, nr int64) ([]byte, error) {
	u := fmt.Sprintf("%s/weitergabe/block?pfad=%s&nr=%d&stand=%d", basis, url.QueryEscape(t.Pfad), nr, t.Stand)
	want := min(wBlock, t.Groesse-nr*wBlock)
	for versuch := 0; ; versuch++ {
		b, code, err := func() ([]byte, int, error) {
			q, err := http.NewRequestWithContext(ctx, "GET", u, nil)
			if err != nil {
				return nil, 0, err
			}
			r, err := nachbar.Do(q)
			if err != nil {
				return nil, 0, err
			}
			defer r.Body.Close()
			b, err := io.ReadAll(io.LimitReader(r.Body, wBlock+1))
			s := sha256.Sum256(b)
			if err == nil && r.StatusCode == 200 && (int64(len(b)) != want || hex.EncodeToString(s[:]) != r.Header.Get("X-Pruefsumme")) {
				err = errors.New("beschädigt")
			}
			return b, r.StatusCode, err
		}()
		switch {
		case ctx.Err() != nil:
			return nil, ctx.Err()
		case code == 409 || code == 404:
			return nil, errors.New("Diese Datei wurde auf dem anderen NoahDrive inzwischen ersetzt oder gelöscht. Lies die Liste neu ein.")
		case err == nil && code == 200:
			return b, nil
		case versuch == 5:
			return nil, errors.New("Die Verbindung zum anderen NoahDrive ist abgerissen. Prüfe, ob es noch läuft, und starte noch einmal. Es geht dann an dieser Stelle weiter.")
		}
		select {
		case <-time.After(time.Duration(1<<versuch) * time.Second):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func schreibFehler(err error) error {
	return fmt.Errorf("Der USB-Stick lässt sich nicht beschreiben. Vielleicht ist er voll, defekt oder wurde abgezogen. (%w)", err)
}

// sichererName ersetzt Zeichen, die exFAT und Windows in Namen nicht erlauben.
func sichererName(p string) string {
	t := strings.Split(p, "/")
	for i, s := range t {
		s = strings.Map(func(r rune) rune {
			if r < 32 || strings.ContainsRune(`<>:"|?*`, r) {
				return '_'
			}
			return r
		}, s)
		if e := strings.TrimRight(s, ". "); e != s {
			s = e + "_"
		}
		t[i] = s
	}
	return strings.Join(t, "/")
}

// ---- Direkt auf einen Stick in diesem Rechner ----

type volumen struct {
	Pfad     string `json:"pfad"`
	Name     string `json:"name"`
	Format   string `json:"format"`
	Frei     int64  `json:"frei"`
	FAT32    bool   `json:"fat32"`
	Schon    bool   `json:"schon"` // Darauf liegt bereits ein NoahDrive.
	Wechsler bool   `json:"wechsler"`
}

func (a *App) volumina() []volumen {
	out := volumes(a.root)
	for i := range out {
		v := &out[i]
		v.Frei, v.FAT32 = int64(freeSpace(v.Pfad)), isFAT32(v.Pfad)
		v.Schon = dirExists(filepath.Join(v.Pfad, "NoahDrive", "Programm"))
	}
	return out
}

func (a *App) hWeitergebenZiele(w http.ResponseWriter, r *http.Request) {
	if !isLocal(r) {
		httpErr(w, 403, nurHier)
		return
	}
	writeJSON(w, a.volumina())
}

type kopie struct {
	von, nach string
	groesse   int64
	start     bool // ausführbar
	summe     []byte
}

func (a *App) hWeitergeben(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Ziel    string
		Auswahl []string
	}
	json.NewDecoder(r.Body).Decode(&in)
	var v *volumen
	for _, x := range a.volumina() {
		if x.Pfad == in.Ziel {
			v = &x
			break
		}
	}
	if v == nil {
		httpErr(w, 404, "Dieser USB-Stick ist nicht mehr angesteckt. Lies die Liste neu ein.")
		return
	}
	l, brauche, err := a.plane(filepath.Join(v.Pfad, "NoahDrive"), in.Auswahl)
	if err != nil {
		httpErr(w, 409, err.Error())
		return
	}
	var summe int64
	for _, k := range l {
		summe += k.groesse
		if v.FAT32 && k.groesse >= 4<<30-1 {
			httpErr(w, 409, "Dieser USB-Stick ist mit FAT32 formatiert und speichert keine Dateien ab 4 GB. Betroffen ist „"+filepath.Base(k.von)+"“. Formatiere ihn als exFAT (das löscht alles darauf) oder wähle diesen Inhalt ab.")
			return
		}
	}
	if brauche+50<<20 > v.Frei {
		httpErr(w, 409, fmt.Sprintf("Zu wenig Platz: gebraucht werden %s, frei sind %s. Wähle weniger aus.", human(brauche), human(v.Frei)))
		return
	}
	err = a.jobs.start("Neuer USB-Stick: "+v.Name, "weitergeben:"+v.Pfad, summe, func(ctx context.Context, set func(func(*job))) error {
		set(func(x *job) { x.Status = "schreibt" })
		return kopiereAlles(ctx, filepath.Join(v.Pfad, "NoahDrive"), l, set)
	})
	if err != nil {
		httpErr(w, 409, "Auf diesen USB-Stick wird gerade geschrieben")
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// plane stellt zusammen, was noch zu kopieren ist und wie viel Platz das braucht.
func (a *App) plane(ziel string, auswahl []string) (l []kopie, brauche int64, err error) {
	prog, err := a.programm()
	if err != nil {
		return nil, 0, err
	}
	dazu := func(von, nach string, immer, nurNeu bool) error {
		st, err := os.Stat(von)
		if err != nil {
			return err
		}
		k := kopie{von: von, nach: filepath.Join(ziel, filepath.FromSlash(sichererName(nach))), groesse: st.Size(), start: immer && ausfuehrbar(nach)}
		alt, err := os.Stat(k.nach)
		if err == nil && !immer && (nurNeu || alt.Size() == k.groesse) {
			return nil
		}
		l = append(l, k)
		if !k.liegtHalb(st.ModTime()) {
			brauche += k.groesse + clusterMax
		}
		return nil
	}
	for _, p := range prog {
		if err := dazu(p.von, p.nach, true, false); err != nil {
			return nil, 0, err
		}
	}
	for _, p := range a.weitergabe() {
		if p.Gesperrt || !slices.Contains(auswahl, p.ID) {
			continue
		}
		teile, err := a.teileVon(p.ID)
		if err != nil {
			return nil, 0, err
		}
		slices.SortStableFunc(teile, func(x, y teil) int { return letzte(x.Pfad) - letzte(y.Pfad) })
		for _, t := range teile {
			if err := dazu(filepath.Join(a.inhalte(), filepath.FromSlash(t.Pfad)), "Inhalte/"+t.Pfad, false, p.Privat); err != nil {
				return nil, 0, err
			}
		}
		if p.index != "" { // Der fertige Suchindex erspart dem Empfänger viele Minuten.
			dazu(filepath.Join(a.index, p.index), "Inhalte/Index/"+p.index, false, false)
		}
	}
	return l, brauche, nil
}

// liegtHalb: Ein früherer Versuch hat diese Datei schon ganz geschrieben, aber noch nicht geprüft.
func (k *kopie) liegtHalb(stand time.Time) bool {
	st, err := os.Stat(k.nach + ".part")
	return err == nil && st.Size() == k.groesse && st.ModTime().Sub(stand).Abs() <= 2*time.Second // FAT32 rundet
}

// kopiereAlles schreibt zuerst alles unter vorläufigem Namen und liest es dann zurück: Billige Sticks
// melden oft Erfolg und speichern nichts. Erst was stimmt, bekommt seinen richtigen Namen.
func kopiereAlles(ctx context.Context, ziel string, l []kopie, set func(func(*job))) error {
	if err := os.MkdirAll(ziel, 0o755); err != nil {
		return fmt.Errorf("Auf diesen USB-Stick darf NoahDrive nicht schreiben. (%w)", err)
	}
	for i := range l {
		if err := l[i].schreibe(ctx, set); err != nil {
			return err
		}
	}
	set(func(x *job) { x.Status, x.Fertig = "prueft", 0 })
	for _, k := range l {
		s, err := k.lies(ctx, set)
		if err != nil {
			return err
		}
		if !bytes.Equal(s, k.summe) {
			os.Remove(k.nach + ".part")
			return errors.New("Die Kontrolle ist fehlgeschlagen: Auf dem USB-Stick steht etwas anderes als kopiert wurde. Er ist vermutlich defekt oder hat weniger Platz als angegeben. Nimm einen anderen.")
		}
		if err := os.Rename(k.nach+".part", k.nach); err != nil {
			return schreibFehler(err)
		}
	}
	return nil
}

type mitAbbruch struct {
	ctx context.Context
	r   io.Reader
}

func (m mitAbbruch) Read(b []byte) (int, error) {
	if err := m.ctx.Err(); err != nil {
		return 0, err
	}
	return m.r.Read(b)
}

func (k *kopie) schreibe(ctx context.Context, set func(func(*job))) (err error) {
	src, err := os.Open(k.von)
	if err != nil {
		return err
	}
	defer src.Close()
	st, err := src.Stat()
	if err != nil {
		return err
	}
	halb, sum := k.nach+".part", sha256.New()
	ziel := io.Writer(sum)
	var dst *os.File
	if !k.liegtHalb(st.ModTime()) {
		if err := os.MkdirAll(filepath.Dir(k.nach), 0o755); err != nil {
			return schreibFehler(err)
		}
		if dst, err = os.Create(halb); err != nil {
			return schreibFehler(err)
		}
		defer func() {
			dst.Close()
			if err != nil {
				os.Remove(halb)
			}
		}()
		ziel = io.MultiWriter(sum, dst)
	}
	buf, offen := make([]byte, min(4<<20, k.groesse+1)), 0
	in := mitAbbruch{ctx, src}
	for {
		n, err := in.Read(buf)
		if _, err := ziel.Write(buf[:n]); err != nil {
			return schreibFehler(err)
		}
		if offen += n; dst != nil && offen >= 64<<20 { // sonst sammelt das System alles im Speicher, und die Anzeige lügt
			offen = 0
			if err := dst.Sync(); err != nil {
				return schreibFehler(err)
			}
		}
		set(func(x *job) { x.Fertig += int64(n) })
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	k.summe = sum.Sum(nil)
	if dst == nil {
		return nil
	}
	if k.groesse >= kleineDatei {
		if err := dst.Sync(); err != nil {
			return schreibFehler(err)
		}
	}
	if err := dst.Close(); err != nil {
		return schreibFehler(err)
	}
	if k.start {
		os.Chmod(halb, 0o755)
	}
	os.Chtimes(halb, time.Time{}, st.ModTime())
	return nil
}

func (k *kopie) lies(ctx context.Context, set func(func(*job))) ([]byte, error) {
	f, err := os.Open(k.nach + ".part")
	if err != nil {
		return nil, fmt.Errorf("Lesefehler bei der Kontrolle. Der USB-Stick ist vermutlich defekt. (%w)", err)
	}
	defer f.Close()
	f.Sync()
	ohnePuffer(f)
	sum, buf := sha256.New(), make([]byte, min(4<<20, k.groesse+1))
	in := mitAbbruch{ctx, f}
	for {
		n, err := in.Read(buf)
		sum.Write(buf[:n])
		set(func(x *job) { x.Fertig += int64(n) })
		if err == io.EOF {
			return sum.Sum(nil), nil
		}
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, fmt.Errorf("Lesefehler bei der Kontrolle. Der USB-Stick ist vermutlich defekt. (%w)", err)
		}
	}
}
