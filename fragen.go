package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Handys können das Sprachmodell nicht selbst rechnen: Ihr Browser verweigert das über eine
// WLAN-Adresse. Ihre Fragen beantwortet deshalb der Browser am Rechner mit dem Stick.

type frage struct {
	ID           string          `json:"id"`
	Frage        string          `json:"frage"`
	Fruehere     string          `json:"fruehere"`
	Sprache      string          `json:"sprache"`
	Nachschlagen bool            `json:"nachschlagen"`
	Text         string          `json:"text"`
	Stand        string          `json:"stand"`
	Fehler       string          `json:"fehler"`
	Quellen      json.RawMessage `json:"quellen"`
	Fertig       bool            `json:"fertig"`
	vergeben     bool
	zeit         time.Time
}

type fragen struct {
	mu      sync.Mutex
	all     []*frage
	neu     chan struct{}
	zuletzt time.Time // letzte Meldung eines Browsers am Rechner
}

func (f *fragen) bereit() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return time.Since(f.zuletzt) < 40*time.Second
}

func (a *App) hAsk(w http.ResponseWriter, r *http.Request) {
	var in frage
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&in) != nil || strings.TrimSpace(in.Frage) == "" {
		httpErr(w, 400, "Ungültige Frage")
		return
	}
	if !a.fragen.bereit() {
		httpErr(w, 503, "Der Assistent ist nicht bereit. Öffne NoahDrive am Rechner mit dem Stick im Browser und lass das Fenster offen.")
		return
	}
	f := &a.fragen
	f.mu.Lock()
	defer f.mu.Unlock()
	open, keep := 0, f.all[:0]
	for _, x := range f.all {
		if time.Since(x.zeit) < 15*time.Minute {
			keep = append(keep, x)
			if !x.Fertig {
				open++
			}
		}
	}
	f.all = keep
	if open >= 5 {
		httpErr(w, 429, "Es warten schon mehrere Fragen. Versuche es gleich noch einmal.")
		return
	}
	b := make([]byte, 12)
	rand.Read(b)
	x := &frage{ID: hex.EncodeToString(b), Frage: clip(in.Frage, 2000), Fruehere: clip(in.Fruehere, 300), Nachschlagen: in.Nachschlagen, Sprache: clip(in.Sprache, 10), Quellen: json.RawMessage("[]"), zeit: time.Now()}
	f.all = append(f.all, x)
	select {
	case f.neu <- struct{}{}:
	default:
	}
	writeJSON(w, map[string]string{"id": x.ID})
}

func (a *App) hAskState(w http.ResponseWriter, r *http.Request) {
	a.fragen.mu.Lock()
	defer a.fragen.mu.Unlock()
	for _, x := range a.fragen.all {
		if x.ID == r.PathValue("id") {
			if !x.Fertig && time.Since(a.fragen.zuletzt) > 3*time.Minute {
				x.Fertig, x.Fehler = true, "Der Rechner mit dem Stick antwortet nicht mehr."
			}
			writeJSON(w, x)
			return
		}
	}
	httpErr(w, 404, "Frage nicht gefunden")
}

// hAskNext gibt dem Browser am Rechner die nächste Frage oder wartet kurz auf eine.
func (a *App) hAskNext(w http.ResponseWriter, r *http.Request) {
	if !isLocal(r) {
		httpErr(w, 403, "Nur am Gerät mit dem Stick möglich")
		return
	}
	f := &a.fragen
	deadline := time.After(20 * time.Second)
	for {
		f.mu.Lock()
		f.zuletzt = time.Now()
		for _, x := range f.all {
			if !x.vergeben && !x.Fertig {
				x.vergeben = true
				c := *x
				f.mu.Unlock()
				writeJSON(w, c)
				return
			}
		}
		f.mu.Unlock()
		select {
		case <-f.neu:
		case <-deadline:
			writeJSON(w, map[string]string{})
			return
		case <-r.Context().Done():
			return
		}
	}
}

func (a *App) hAnswer(w http.ResponseWriter, r *http.Request) {
	var in frage
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10)).Decode(&in) != nil {
		httpErr(w, 400, "Ungültige Anfrage")
		return
	}
	f := &a.fragen
	f.mu.Lock()
	defer f.mu.Unlock()
	f.zuletzt = time.Now()
	for _, x := range f.all {
		if x.ID == in.ID {
			x.Text, x.Stand, x.Fehler, x.Fertig = in.Text, in.Stand, in.Fehler, in.Fertig
			if len(in.Quellen) > 0 {
				x.Quellen = in.Quellen
			}
		}
	}
	writeJSON(w, map[string]bool{"ok": true})
}
