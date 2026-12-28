package main

import (
	"bytes"
	"cmp"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Betrieb im Container: NoahDrive läuft als Dienst auf einem PC oder Raspberry Pi. Lesen darf
// jeder im Netz, verwalten nur, wer das Passwort kennt. Eingestellt wird über Umgebungsvariablen.

const nurHier = "Nur am Gerät mit dem Stick möglich"

type containerBetrieb struct {
	an       bool
	namen    []string // weitere erlaubte Rechnernamen
	passwort string
	sitzung  string // Wert des Cookies nach der Anmeldung
	hinweis  string
	offen    bool // NOAHDRIVE_OHNE_PASSWORT: jeder im Netz darf verwalten
	mu       sync.Mutex
}

var container containerBetrieb

func portAus(name string, sonst int) int {
	if n, err := strconv.Atoi(os.Getenv(name)); err == nil && n > 0 && n < 65535 {
		return n
	}
	return sonst
}

func antwortet(port int) bool {
	c := http.Client{Timeout: 5 * time.Second}
	r, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/api/ping", port))
	if err != nil {
		return false
	}
	r.Body.Close()
	return r.StatusCode == 200
}

func (c *containerBetrieb) einrichten(a *App) error {
	in := filepath.Dir(a.archive)
	if err := os.MkdirAll(in, 0o755); err != nil {
		return nichtBeschreibbar(a.root, err)
	}
	datei := filepath.Join(in, "zugang.json")
	var z struct {
		Geheim   string `json:"geheim"`
		Passwort string `json:"passwort,omitempty"` // nur, wenn keines vorgegeben ist
	}
	if b, err := os.ReadFile(datei); err == nil {
		json.Unmarshal(b, &z)
	} else if !os.IsNotExist(err) {
		return nichtBeschreibbar(a.root, err)
	}
	if len(z.Geheim) < 32 {
		z.Geheim = rand.Text() + rand.Text()
	}
	c.passwort = os.Getenv("NOAHDRIVE_PASSWORT")
	c.offen = false
	switch strings.ToLower(strings.TrimSpace(os.Getenv("NOAHDRIVE_OHNE_PASSWORT"))) {
	case "1", "ja", "true", "yes", "an", "on":
		c.offen = true
	}
	if c.offen {
		c.passwort = cmp.Or(z.Passwort, rand.Text()) // ungenutzt, solange offen gilt
		c.hinweis = "Verwalten geht ohne Passwort (NOAHDRIVE_OHNE_PASSWORT). Jeder im Netz kann Inhalte laden und löschen."
	} else if c.passwort != "" {
		if len([]rune(c.passwort)) < 8 {
			return errors.New("NOAHDRIVE_PASSWORT braucht mindestens 8 Zeichen.")
		}
		z.Passwort = ""
		c.hinweis = "Zum Verwalten meldest du dich mit dem Passwort aus NOAHDRIVE_PASSWORT an."
	} else {
		if z.Passwort == "" {
			t := strings.ToLower(rand.Text())
			z.Passwort = t[:5] + "-" + t[5:10] + "-" + t[10:15]
		}
		c.passwort = z.Passwort
		c.hinweis = "Passwort zum Verwalten: " + z.Passwort
	}
	b, _ := json.Marshal(z)
	// Auch der Schreibtest für den ganzen Ordner.
	if err := schreibeGeheim(datei, b); err != nil {
		return nichtBeschreibbar(a.root, err)
	}
	h := hmac.New(sha256.New, []byte(z.Geheim))
	h.Write([]byte("sitzung|" + c.passwort)) // Ein neues Passwort meldet alle Geräte ab.
	c.sitzung = hex.EncodeToString(h.Sum(nil))
	for _, n := range strings.Split(os.Getenv("NOAHDRIVE_HOSTS"), ",") {
		if n = strings.ToLower(strings.TrimSpace(n)); n != "" {
			c.namen = append(c.namen, n)
		}
	}
	c.an = true
	return handbuecherAblegen(filepath.Join(a.dateien, "Ratgeber"))
}

func schreibeGeheim(p string, b []byte) error {
	if err := os.WriteFile(p+".neu", b, 0o600); err != nil {
		return err
	}
	return os.Rename(p+".neu", p)
}

func nichtBeschreibbar(ordner string, err error) error {
	return fmt.Errorf("Der Ordner %s ist für NoahDrive nicht beschreibbar (%v).\nNoahDrive läuft als Benutzer %d. Starte den Container ohne --user (in compose.yaml ohne user:) und mit\ncap_add: [CHOWN, DAC_OVERRIDE, SETGID, SETUID], dann richtet NoahDrive die Rechte selbst ein.\nOder gib ihm den Ordner auf dem Rechner frei:\n  sudo chown -R %d DEIN_ORDNER", ordner, err, os.Getuid(), os.Getuid())
}

// handbuecherAblegen kopiert die Handbücher aus dem Image zu den eigenen Dateien, falls sie dort fehlen.
func handbuecherAblegen(ziel string) error {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	von := filepath.Join(filepath.Dir(exe), "handbuecher")
	for _, f := range listDir(von, ".pdf") {
		p := filepath.Join(ziel, f.Name)
		if _, err := os.Stat(p); err == nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join(von, f.Name))
		if err != nil {
			return err
		}
		if err := os.MkdirAll(ziel, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p+".part", b, 0o644); err != nil {
			return err
		}
		if err := os.Rename(p+".part", p); err != nil {
			return err
		}
	}
	return nil
}

// kennt erlaubt neben IP-Adressen Namen, die es nur im Heimnetz gibt, zum Beispiel raspberrypi.local.
// Alle anderen Namen könnten einer fremden Webseite gehören und müssen in NOAHDRIVE_HOSTS stehen.
func (c *containerBetrieb) kennt(host string) bool {
	if !c.an {
		return false
	}
	h := strings.ToLower(strings.TrimSuffix(host, "."))
	for _, e := range []string{".local", ".fritz.box", ".home.arpa", ".internal"} {
		if strings.HasSuffix(h, e) {
			return true
		}
	}
	return h != "" && !strings.Contains(h, ".") || slices.Contains(c.namen, h)
}

const keks = "noahdrive"

func (c *containerBetrieb) angemeldet(r *http.Request) bool {
	if c.offen {
		return true
	}
	k, err := r.Cookie(keks)
	return err == nil && subtle.ConstantTimeCompare([]byte(k.Value), []byte(c.sitzung)) == 1
}

func (c *containerBetrieb) hAnmelden(w http.ResponseWriter, r *http.Request) {
	var in struct{ Passwort string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&in) != nil {
		httpErr(w, 400, "Ungültige Anfrage")
		return
	}
	// Versuche laufen nacheinander, falsche kosten Zeit. Das bremst das Durchprobieren.
	c.mu.Lock()
	defer c.mu.Unlock()
	a, b := sha256.Sum256([]byte(strings.TrimSpace(in.Passwort))), sha256.Sum256([]byte(strings.TrimSpace(c.passwort)))
	if subtle.ConstantTimeCompare(a[:], b[:]) != 1 {
		time.Sleep(700 * time.Millisecond)
		httpErr(w, 403, "Das Passwort stimmt nicht.")
		return
	}
	c.setze(w, r, c.sitzung, 365*24*3600)
}

func (c *containerBetrieb) hAbmelden(w http.ResponseWriter, r *http.Request) { c.setze(w, r, "", -1) }

func (c *containerBetrieb) setze(w http.ResponseWriter, r *http.Request, wert string, alter int) {
	http.SetCookie(w, &http.Cookie{Name: keks, Value: wert, Path: "/", MaxAge: alter, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	writeJSON(w, map[string]bool{"ok": true})
}

// ---- Wortwahl ----
// Die Oberfläche spricht vom Stick. Im Container gibt es keinen, dort heißt er Speicher. Ersetzt
// wird nur in den eigenen Texten, nie in Inhalten.

var worte = strings.NewReplacer(
	"Öffne NoahDrive am Rechner mit dem Stick im Browser und lass das Fenster offen.", "Er rechnet in einem Browser: Öffne NoahDrive an einem PC unter http://localhost:8480, melde dich unter „Speicher“ an und lass das Fenster offen.",
	"Die Antwort berechnet der Rechner mit dem Stick. Dort muss NoahDrive im Browser geöffnet bleiben.", "Die Antwort berechnet ein PC, auf dem NoahDrive unter http://localhost:8480 geöffnet und angemeldet ist.",
	"Das Programm auf dem Stick antwortet nicht. Starte es neu", "NoahDrive antwortet nicht. Prüfe, ob der Container läuft,",
	"Der Rechner mit dem Stick antwortet nicht mehr", "Der Browser, der die Antwort berechnet, meldet sich nicht mehr",
	"Lade es an dem Rechner, in dem der Stick steckt.", "Melde dich unter „Speicher“ an, um es zu laden.",
	"Lass NoahDrive geöffnet, bis alles fertig ist.", "Du kannst dieses Fenster schließen, NoahDrive lädt weiter.",
	nurHier, "Melde dich zuerst unter „Speicher“ an",
	"-GB-Stick", " GB",
	"Sticks", "Sticks", "USB-Stick", "USB-Stick",
	"Stick", "Speicher",
)

func wort(s string) string {
	if container.an {
		return worte.Replace(s)
	}
	return s
}

// containerWeb liefert die Oberfläche mit angepasster Wortwahl.
type containerWeb struct{ fs.FS }

func (c containerWeb) Open(name string) (fs.File, error) {
	f, err := c.FS.Open(name)
	if err != nil || strings.Contains(name, "/") || path.Ext(name) != ".js" && path.Ext(name) != ".html" {
		return f, err
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	neu := []byte(worte.Replace(string(b)))
	return &textDatei{bytes.NewReader(neu), textInfo{st, int64(len(neu))}}, nil
}

type textDatei struct {
	*bytes.Reader
	info fs.FileInfo
}

func (t *textDatei) Stat() (fs.FileInfo, error) { return t.info, nil }
func (t *textDatei) Close() error               { return nil }

type textInfo struct {
	fs.FileInfo
	n int64
}

func (t textInfo) Size() int64 { return t.n }
