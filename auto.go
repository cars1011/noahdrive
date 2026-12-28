package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	_ "time/tzdata" // Zeitzonen auch ohne Dateien des Systems
)

// Laufende Aktualisierung im Container: In festem Abstand vergleicht NoahDrive alles
// Vorhandene mit dem Angebot im Internet und lädt neuere Fassungen von selbst. Das Alte
// verschwindet wie beim Knopf „Alles aktualisieren“ erst, wenn das Neue geprüft ist.

var autoTage = map[string]int{"aus": 0, "täglich": 1, "wöchentlich": 7, "monatlich": 30}

type autoStand struct {
	Zuletzt time.Time `json:"zuletzt"` // letzte erfolgreiche Suche
	Wieder  time.Time `json:"wieder"`  // nach einem Fehler früher als zum nächsten Termin
	Neu     []string  `json:"neu"`     // zuletzt eingereiht
	Fehler  []string  `json:"fehler"`
}

type auto struct {
	mu    sync.Mutex // schützt stand
	lauf  sync.Mutex // nur eine Suche gleichzeitig
	stand autoStand
	start time.Time
	laden []string // eingereihte Dateien, deren Ausgang noch offen ist
}

func (a *App) autoAbstand() string {
	a.lanMu.Lock()
	defer a.lanMu.Unlock()
	if _, ok := autoTage[a.settings.Auto]; ok {
		return a.settings.Auto
	}
	return autoVorgabe()
}

func autoVorgabe() string {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("NOAHDRIVE_AKTUALISIEREN")))
	v = strings.NewReplacer("ae", "ä", "oe", "ö").Replace(v)
	if _, ok := autoTage[v]; ok {
		return v
	}
	return "täglich"
}

func autoUhrzeit() (h, m int) {
	if t, err := time.Parse("15:04", strings.TrimSpace(os.Getenv("NOAHDRIVE_UHRZEIT"))); err == nil {
		return t.Hour(), t.Minute()
	}
	return 3, 0
}

// autoNaechste nennt den nächsten Termin. War der Rechner zu diesem Zeitpunkt aus, liegt er in der
// Vergangenheit und die Suche startet sofort.
func autoNaechste(s autoStand, start time.Time, tage, h, m int) time.Time {
	termin := func(t time.Time, plus int) time.Time {
		return time.Date(t.Year(), t.Month(), t.Day()+plus, h, m, 0, 0, t.Location())
	}
	if !s.Wieder.IsZero() {
		return s.Wieder
	}
	if s.Zuletzt.IsZero() {
		if t := termin(start, 0); t.After(start) {
			return t
		}
		return termin(start, 1)
	}
	z := s.Zuletzt.In(start.Location())
	if tage == 1 && termin(z, 0).After(z) { // Von Hand gesucht, der Termin kommt heute noch
		return termin(z, 0)
	}
	return termin(z, tage)
}

func (a *App) autoDatei() string { return filepath.Join(a.index, "aktualisierung.json") }

func (a *App) autoTermin() (time.Time, bool) {
	tage := autoTage[a.autoAbstand()]
	h, m := autoUhrzeit()
	a.auto.mu.Lock()
	defer a.auto.mu.Unlock()
	return autoNaechste(a.auto.stand, a.auto.start, tage, h, m), tage > 0
}

func (a *App) autoLauf() {
	a.auto.mu.Lock()
	a.auto.start = time.Now()
	if b, err := os.ReadFile(a.autoDatei()); err == nil {
		json.Unmarshal(b, &a.auto.stand)
	}
	a.auto.mu.Unlock()
	for {
		a.autoAusgang()
		if t, an := a.autoTermin(); an && !time.Now().Before(t) {
			a.autoSuche()
		}
		time.Sleep(20 * time.Second)
	}
}

// autoAusgang merkt sich gescheiterte Downloads. Ein neuer Anlauf setzt sie nach sechs Stunden fort.
func (a *App) autoAusgang() {
	stand := map[string]job{}
	for _, x := range a.jobs.list() {
		stand[x.Datei] = x
	}
	a.auto.mu.Lock()
	defer a.auto.mu.Unlock()
	offen, neu := []string{}, false
	for _, d := range a.auto.laden {
		switch x := stand[d]; {
		case x.running():
			offen = append(offen, d)
		case x.Status == "fehler":
			neu = true
			a.auto.stand.Fehler = append(a.auto.stand.Fehler, x.Titel+": "+x.Fehler)
			a.auto.stand.Wieder = time.Now().Add(6 * time.Hour)
			fmt.Println("  Fehler:", x.Titel+":", x.Fehler)
		}
	}
	a.auto.laden = offen
	if neu {
		b, _ := json.Marshal(a.auto.stand)
		schreibeGanz(a.autoDatei(), b)
	}
}

func (a *App) autoSuche() {
	if !a.auto.lauf.TryLock() {
		return
	}
	defer a.auto.lauf.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	jetzt := time.Now()
	neu, fehler, err := a.autoEinreihen(ctx)
	a.auto.mu.Lock()
	s := &a.auto.stand
	if err != nil {
		s.Fehler, s.Wieder = []string{wort(err.Error())}, jetzt.Add(time.Hour)
	} else {
		s.Zuletzt, s.Wieder, s.Neu, s.Fehler = jetzt, time.Time{}, neu, fehler
	}
	b, _ := json.Marshal(s)
	a.auto.mu.Unlock()
	schreibeGanz(a.autoDatei(), b)
	fmt.Printf("%s  Aktualisierung: %d neue Fassungen, %d Fehler", jetzt.Format("2006-01-02 15:04"), len(neu), len(fehler))
	if err != nil {
		fmt.Printf(" (%s)", wort(err.Error()))
	}
	fmt.Println()
	for _, x := range neu {
		fmt.Println("  lädt:", x)
	}
	for _, x := range fehler {
		fmt.Println("  Fehler:", x)
	}
}

func (a *App) autoEinreihen(ctx context.Context) (neu, fehler []string, err error) {
	neu, fehler = []string{}, []string{}
	a.jobs.aufraeumen()
	l, err := a.updates(ctx)
	if err != nil {
		return
	}
	for _, x := range l {
		datei := x.Datei
		if x.Art == "pakete" {
			datei = "pakete:" + x.ID
		}
		if a.jobs.active(datei) {
			continue
		}
		if x.Art == "archiv" {
			// Beide Fassungen da, etwa nach einem Stromausfall: Die alte kann weg.
			if _, err := os.Stat(filepath.Join(a.archive, x.Datei)); err == nil {
				if supersedes(x.Datei, x.Alt) {
					a.removeArchive(x.Alt)
				}
				continue
			}
		}
		if err := a.aktualisiere(ctx, x); err != nil {
			fehler = append(fehler, x.Titel+": "+wort(err.Error()))
			continue
		}
		neu = append(neu, x.Titel)
		a.auto.mu.Lock()
		a.auto.laden = append(a.auto.laden, datei)
		a.auto.mu.Unlock()
	}
	return neu, fehler, nil
}

func (a *App) aktualisiere(ctx context.Context, x updateItem) error {
	switch x.Art {
	case "archiv":
		return a.ladeArchiv(ctx, x.Sprache, x.ID, x.Alt)
	case "karte":
		if x.Bereich == nil {
			return errors.New("Kartenausschnitt unbekannt")
		}
		return a.ladeKarte(mapReq{Name: strings.TrimSuffix(x.Datei, ".pmtiles"), Bereich: *x.Bereich, Zoom: x.Zoom, Ersetzen: true})
	case "buch":
		return a.ladeExtra(x.ID, true)
	case "linux":
		return a.ladeLinux(ctx, x.ID, x.Alt)
	case "pakete":
		return a.ladePakete(ctx, "", x.ID)
	}
	return errors.New("Unbekannter Inhalt")
}

// aufraeumen nimmt erledigte Aufträge aus der Liste, sonst wächst sie über Monate.
func (j *jobs) aufraeumen() {
	j.mu.Lock()
	defer j.mu.Unlock()
	keep := j.all[:0]
	for _, x := range j.all {
		if x.Status != "fertig" {
			keep = append(keep, x)
		}
	}
	j.all = keep
}

func (a *App) hAuto(w http.ResponseWriter, r *http.Request) {
	if !isLocal(r) {
		httpErr(w, 403, nurHier)
		return
	}
	v := map[string]any{"abstand": a.autoAbstand()}
	if t, an := a.autoTermin(); an {
		v["naechste"] = t
	}
	a.auto.mu.Lock()
	defer a.auto.mu.Unlock()
	if !a.auto.stand.Zuletzt.IsZero() {
		v["zuletzt"] = a.auto.stand.Zuletzt
	}
	v["neu"], v["fehler"] = a.auto.stand.Neu, a.auto.stand.Fehler
	writeJSON(w, v)
}

func (a *App) hAutoSetzen(w http.ResponseWriter, r *http.Request) {
	var in struct{ Abstand string }
	json.NewDecoder(r.Body).Decode(&in)
	if _, ok := autoTage[in.Abstand]; !ok {
		httpErr(w, 400, "Ungültige Anfrage")
		return
	}
	a.lanMu.Lock()
	a.settings.Auto = in.Abstand
	err := a.saveSettings()
	a.lanMu.Unlock()
	if err != nil {
		httpErr(w, 500, "Auf den Stick kann nicht geschrieben werden")
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}
