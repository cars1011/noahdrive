package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Ein Image auf einen USB-Stick schreiben. Das löscht den ganzen Zielstick, deshalb gilt:
//   - Angeboten werden nur USB-Laufwerke bis maxZiel. Der Stick mit NoahDrive und jedes Laufwerk,
//     das das System benutzt, sind gesperrt.
//   - Den Schreibzugriff bekommt nur ein eigener, kurzer Prozess mit Administratorrechten. Er liest
//     die Laufwerke selbst neu ein und bricht ab, wenn der gewählte Stick nicht mehr derselbe ist.
//   - Am Ende wird alles zurückgelesen und verglichen.

type laufwerk struct {
	ID      string   `json:"id"` // Gerätepfad oder Nummer
	Name    string   `json:"name"`
	Groesse int64    `json:"groesse"`
	Inhalt  []string `json:"inhalt"` // Namen der Bereiche darauf
	Sperre  string   `json:"sperre,omitempty"`
	Kennung string   `json:"kennung"`
	serie   string
}

const maxZiel = 300e9

const (
	sperreNoah   = "Darauf liegt NoahDrive"
	sperreSystem = "Wird vom Computer benutzt"
	sperreLesen  = "Schreibgeschützt"
	sperreGross  = "Zu groß für einen Stick, vermutlich eine Festplatte"
)

// pruefe ergänzt die gemeinsamen Regeln und die Kennung, an der ein Stick wiedererkannt wird.
func (l *laufwerk) pruefe() {
	if l.Sperre == "" && l.Groesse > maxZiel {
		l.Sperre = sperreGross
	}
	if l.Name == "" {
		l.Name = "USB-Stick"
	}
	s := sha256.Sum256([]byte(strings.Join(append([]string{l.ID, l.Name, l.serie, strconv.FormatInt(l.Groesse, 10)}, l.Inhalt...), "\x00")))
	l.Kennung = hex.EncodeToString(s[:12])
}

type schreibAuftrag struct {
	Image   string
	Groesse int64
	Summe   string // leer bei selbst kopierten Images
	Geraet  string
	Kennung string
	Ordner  string // Ordner von NoahDrive, dessen Laufwerk tabu ist
}

type schreibStand struct {
	Phase  string // schreibt, prueft
	Fertig int64
	Fehler string
	Ende   bool
}

type schreiber struct {
	mu      sync.Mutex
	schluss string // Einmalschlüssel, leer ohne laufenden Auftrag
	auftrag schreibAuftrag
	stand   schreibStand
	halt    bool
}

func (a *App) hLaufwerke(w http.ResponseWriter, r *http.Request) {
	if !isLocal(r) {
		httpErr(w, 403, "Nur am Gerät mit dem Stick möglich")
		return
	}
	l, err := laufwerke(a.root)
	if err != nil {
		httpErr(w, 500, "Die USB-Laufwerke lassen sich nicht auflisten: "+err.Error())
		return
	}
	type image struct {
		fileInfo
		Geprueft bool `json:"geprueft"`
	}
	im := []image{}
	for _, f := range a.images() {
		im = append(im, image{f, storedSum(filepath.Join(a.abbilder, f.Name)) != ""})
	}
	writeJSON(w, map[string]any{"laufwerke": l, "images": im})
}

func (a *App) hSchreiben(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Datei, Geraet, Kennung string
		Loeschen               bool // ausdrückliche Zustimmung
	}
	json.NewDecoder(r.Body).Decode(&in)
	if !in.Loeschen {
		httpErr(w, 400, "Bestätige zuerst, dass der Stick gelöscht werden darf")
		return
	}
	var img string
	var size int64
	for _, f := range a.images() {
		if f.Name == in.Datei {
			img, size = filepath.Join(a.abbilder, f.Name), f.Groesse
		}
	}
	if img == "" {
		httpErr(w, 404, "Dieses Image liegt nicht auf dem Stick")
		return
	}
	if err := startfaehig(img); err != nil {
		httpErr(w, 409, err.Error())
		return
	}
	l, err := laufwerke(a.root)
	if err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	ziel, err := waehle(l, in.Geraet, in.Kennung, size)
	if err != nil {
		httpErr(w, 409, err.Error())
		return
	}
	b := make([]byte, 24)
	rand.Read(b)
	auftrag := schreibAuftrag{img, size, storedSum(img), ziel.ID, ziel.Kennung, a.root}
	err = a.jobs.start("Auf "+ziel.Name+" schreiben: "+in.Datei, "schreiben:"+ziel.ID, size, func(ctx context.Context, set func(func(*job))) error {
		return a.schreibe(ctx, set, auftrag, hex.EncodeToString(b))
	})
	if err != nil {
		httpErr(w, 409, "Auf diesen Stick wird gerade geschrieben")
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// waehle findet das Ziel und lehnt alles ab, was nicht eindeutig der gewählte, freie Stick ist.
func waehle(l []laufwerk, id, kennung string, size int64) (laufwerk, error) {
	for _, x := range l {
		if x.ID != id {
			continue
		}
		switch {
		case x.Sperre != "":
			return x, errors.New("Dieses Laufwerk ist gesperrt: " + x.Sperre)
		case kennung == "" || x.Kennung != kennung:
			return x, errors.New("Der Stick hat sich verändert, seit du ihn gewählt hast. Lies die Sticks neu ein und wähle noch einmal.")
		case x.Groesse < size:
			return x, fmt.Errorf("Der Stick ist zu klein. Gebraucht werden %s.", human(size))
		}
		return x, nil
	}
	return laufwerk{}, errors.New("Dieser Stick ist nicht mehr angesteckt")
}

// startfaehig erkennt Images, die direkt auf einen Stick geschrieben starten. Windows-Images gehören nicht dazu.
func startfaehig(p string) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	b := make([]byte, 512)
	if _, err := io.ReadFull(f, b); err != nil || b[510] != 0x55 || b[511] != 0xAA {
		return errors.New("Dieses Image startet nicht, wenn man es direkt auf einen Stick schreibt. Das gilt zum Beispiel für Windows-Images.")
	}
	return nil
}

func (a *App) schreibe(ctx context.Context, set func(func(*job)), auftrag schreibAuftrag, schluss string) error {
	s := &a.schreiber
	s.mu.Lock()
	s.schluss, s.auftrag, s.stand, s.halt = schluss, auftrag, schreibStand{}, false
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.schluss = ""; s.mu.Unlock() }()
	set(func(x *job) { x.Status = "freigabe" })
	ende := make(chan error, 1)
	go func() { ende <- mitRechten("-schreiben", fmt.Sprintf("%d:%s", a.port, schluss)) }()
	tick := time.NewTicker(300 * time.Millisecond)
	defer tick.Stop()
	for {
		var err error
		fertig := false
		select {
		case err = <-ende:
			fertig = true
		case <-tick.C:
			if ctx.Err() != nil {
				s.mu.Lock()
				s.halt = true
				s.mu.Unlock()
			}
		}
		s.mu.Lock()
		st := s.stand
		s.mu.Unlock()
		if st.Phase != "" {
			set(func(x *job) { x.Status, x.Fertig = st.Phase, st.Fertig })
		}
		if !fertig {
			if ctx.Err() != nil && st.Phase == "" {
				return ctx.Err() // Die Passwortabfrage steht noch offen. Ohne Schlüssel kann der Helfer nichts mehr tun.
			}
			continue
		}
		switch {
		case st.Ende && st.Fehler == "":
			return nil
		case st.Fehler != "":
			return errors.New(st.Fehler)
		case ctx.Err() != nil:
			return ctx.Err()
		case err != nil && st.Phase == "":
			return fmt.Errorf("Ohne Administratorrechte geht es nicht. Auf dem Stick wurde nichts verändert. (%v)", err)
		}
		return errors.New("Das Schreiben ist unerwartet abgebrochen. Der Stick ist jetzt unvollständig, starte noch einmal.")
	}
}

// hHelfer ist die Verbindung zum Prozess mit Administratorrechten.
func (a *App) hHelfer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Schluss string
		Stand   *schreibStand
	}
	json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in)
	s := &a.schreiber
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.schluss == "" || subtle.ConstantTimeCompare([]byte(in.Schluss), []byte(s.schluss)) != 1 {
		httpErr(w, 403, "Kein Auftrag")
		return
	}
	if in.Stand != nil {
		s.stand = *in.Stand
	}
	writeJSON(w, map[string]any{"auftrag": s.auftrag, "halt": s.halt})
}

// ---- Prozess mit Administratorrechten ----

type helfer struct {
	url, schluss string
	letzte       time.Time
	halt         bool
	verloren     int
}

func (h *helfer) sende(st *schreibStand) (schreibAuftrag, error) {
	b, _ := json.Marshal(map[string]any{"Schluss": h.schluss, "Stand": st})
	q, err := http.NewRequest("POST", h.url, bytes.NewReader(b))
	if err != nil {
		return schreibAuftrag{}, err
	}
	q.Header.Set("X-NoahDrive", "1")
	// Der Aufruf bleibt auf diesem Rechner, ein Proxy darf ihn nicht umleiten.
	c := http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{}}
	defer c.CloseIdleConnections()
	r, err := c.Do(q)
	if err != nil {
		return schreibAuftrag{}, err
	}
	defer r.Body.Close()
	var v struct {
		Auftrag schreibAuftrag
		Halt    bool
	}
	if r.StatusCode != 200 {
		return schreibAuftrag{}, errors.New("Kein Auftrag")
	}
	err = json.NewDecoder(r.Body).Decode(&v)
	h.halt = h.halt || v.Halt
	return v.Auftrag, err
}

func (h *helfer) melde(phase string, n int64) error {
	if time.Since(h.letzte) < 400*time.Millisecond {
		return nil
	}
	h.letzte = time.Now()
	if _, err := h.sende(&schreibStand{Phase: phase, Fertig: n}); err != nil {
		if h.verloren++; h.verloren > 10 {
			return errors.New("NoahDrive wurde beendet")
		}
	} else {
		h.verloren = 0
	}
	if h.halt {
		return errors.New("Angehalten. Der Stick ist jetzt unvollständig und startet nicht.")
	}
	return nil
}

// helferLauf führt den Auftrag aus, den die laufende NoahDrive-Instanz unter dem Einmalschlüssel bereithält.
func helferLauf(arg string) int {
	port, schluss, ok := strings.Cut(arg, ":")
	if n, err := strconv.Atoi(port); !ok || err != nil || n < 1 || n > 65535 {
		return 2
	}
	h := &helfer{url: "http://127.0.0.1:" + port + "/api/schreiben/helfer", schluss: schluss}
	auf, err := h.sende(nil)
	if err != nil {
		return 3
	}
	err = fuehreAus(h, auf)
	st := &schreibStand{Phase: "prueft", Fertig: auf.Groesse, Ende: true}
	if err != nil {
		st.Fehler = err.Error()
	}
	h.sende(st)
	if err != nil {
		return 1
	}
	return 0
}

func fuehreAus(h *helfer, auf schreibAuftrag) error {
	// Nichts von dem glauben, was die andere Seite über das Laufwerk sagt: selbst nachsehen.
	l, err := laufwerke(auf.Ordner)
	if err != nil {
		return err
	}
	src, err := os.Open(auf.Image)
	if err != nil {
		return err
	}
	defer src.Close()
	st, err := src.Stat()
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() || st.Size() != auf.Groesse {
		return errors.New("Das Image hat sich verändert. Lade es neu.")
	}
	ziel, err := waehle(l, auf.Geraet, auf.Kennung, auf.Groesse)
	if err != nil {
		return err
	}
	oeffne, zu, err := bereite(ziel)
	if err != nil {
		return fmt.Errorf("Der Stick lässt sich nicht freigeben. Schließe alle Programme und Fenster, die ihn benutzen. (%w)", err)
	}
	defer zu()
	return uebertrage(src, auf.Groesse, ziel.Groesse, auf.Summe, oeffne, h.melde)
}

type geraet interface {
	io.ReaderAt
	io.WriterAt
	Sync() error
	Close() error
}

const block = 4 << 20

// uebertrage schreibt src auf das Gerät und vergleicht danach alles. Der erste Block kommt zuletzt:
// Solange er fehlt, hängt kein System den halbfertigen Stick ein, und er wirkt auch nicht fertig.
func uebertrage(src io.ReaderAt, size, platz int64, want string, oeffne func(schreiben bool) (geraet, error), melde func(string, int64) error) error {
	d, err := oeffne(true)
	if err != nil {
		return fmt.Errorf("Der Stick lässt sich nicht zum Schreiben öffnen: %w", err)
	}
	offen := true
	defer func() {
		if offen {
			d.Close()
		}
	}()
	buf := make([]byte, block)
	// lies füllt buf und rundet mit Nullen auf ganze Sektoren auf, wie es Geräte verlangen.
	lies := func(off int64) ([]byte, int, error) {
		n, err := src.ReadAt(buf[:min(block, size-off)], off)
		if int64(n) != min(block, size-off) {
			return nil, 0, fmt.Errorf("Das Image lässt sich nicht vollständig lesen: %w", err)
		}
		m := (n + 4095) / 4096 * 4096
		if off+int64(m) > platz {
			m = n
		}
		clear(buf[n:m])
		return buf[:m], n, nil
	}
	schreib := func(b []byte, off int64) error {
		if _, err := d.WriteAt(b, off); err != nil {
			return fmt.Errorf("Schreibfehler. Der Stick ist vielleicht defekt oder wurde abgezogen. (%w)", err)
		}
		return nil
	}
	sum := sha256.New()
	erster, n, err := lies(0)
	if err != nil {
		return err
	}
	sum.Write(erster[:n])
	erster = bytes.Clone(erster)
	// Alte Einträge am Anfang und am Ende löschen, sonst findet das System noch die frühere Aufteilung.
	leer := make([]byte, block)
	if err := schreib(leer[:min(block, platz)/4096*4096], 0); err != nil {
		return err
	}
	if platz > size+2<<20 && platz%512 == 0 {
		if err := schreib(leer[:1<<20], platz-1<<20); err != nil {
			return err
		}
	}
	for off := int64(block); off < size; off += block {
		b, n, err := lies(off)
		if err != nil {
			return err
		}
		sum.Write(b[:n])
		if err := schreib(b, off); err != nil {
			return err
		}
		if off%(64<<20) == 0 { // sonst sammelt das System alles im Speicher, und die Anzeige lügt
			if err := d.Sync(); err != nil {
				return fmt.Errorf("Schreibfehler: %w", err)
			}
		}
		if err := melde("schreibt", off+int64(n)); err != nil {
			return err
		}
	}
	got := hex.EncodeToString(sum.Sum(nil))
	if want != "" && got != want {
		return errors.New("Das Image auf dem NoahDrive-Stick ist beschädigt. Lösche es, lade es neu und schreibe dann noch einmal.")
	}
	if err := schreib(erster, 0); err != nil {
		return err
	}
	if err := d.Sync(); err != nil {
		return fmt.Errorf("Schreibfehler: %w", err)
	}
	offen = false
	if err := d.Close(); err != nil {
		return fmt.Errorf("Schreibfehler: %w", err)
	}
	// Neu öffnen und zurücklesen
	r, err := oeffne(false)
	if err != nil {
		return fmt.Errorf("Der Stick ist beschrieben, lässt sich zur Kontrolle aber nicht lesen: %w", err)
	}
	defer r.Close()
	sum.Reset()
	for off := int64(0); off < size; off += block {
		n := min(block, size-off)
		m := min((n+4095)/4096*4096, platz-off)
		if k, err := r.ReadAt(buf[:m], off); int64(k) < n {
			return fmt.Errorf("Lesefehler bei der Kontrolle. Der Stick ist vermutlich defekt. (%w)", err)
		}
		sum.Write(buf[:n])
		if err := melde("prueft", off+n); err != nil {
			return errors.New("Die Kontrolle wurde angehalten. Der Stick ist beschrieben, aber nicht geprüft.")
		}
	}
	if hex.EncodeToString(sum.Sum(nil)) != got {
		return errors.New("Die Kontrolle ist fehlgeschlagen: Auf dem Stick steht etwas anderes als im Image. Nimm einen anderen Stick.")
	}
	return nil
}
