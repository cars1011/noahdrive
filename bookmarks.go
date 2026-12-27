package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

// Lesezeichen liegen auf dem Stick, damit sie an jedem Rechner da sind.

type bookmark struct {
	ID    string `json:"id"`
	Pfad  string `json:"pfad"`
	Titel string `json:"titel"`
}

var bmMu sync.Mutex

func (a *App) bmFile() string { return filepath.Join(filepath.Dir(a.archive), "lesezeichen.json") }

func (a *App) readBookmarks() []bookmark {
	out := []bookmark{}
	if b, err := os.ReadFile(a.bmFile()); err == nil {
		json.Unmarshal(b, &out)
	}
	return out
}

func (a *App) hBookmarks(w http.ResponseWriter, r *http.Request) {
	bmMu.Lock()
	defer bmMu.Unlock()
	writeJSON(w, a.readBookmarks())
}

// hBookmarkToggle setzt ein Lesezeichen oder entfernt es, wenn es schon da ist.
func (a *App) hBookmarkToggle(w http.ResponseWriter, r *http.Request) {
	var in bookmark
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in) != nil || in.ID == "" {
		httpErr(w, 400, "Ungültige Anfrage")
		return
	}
	bmMu.Lock()
	defer bmMu.Unlock()
	all, out := a.readBookmarks(), []bookmark{}
	for _, b := range all {
		if b.ID != in.ID || b.Pfad != in.Pfad {
			out = append(out, b)
		}
	}
	if len(out) == len(all) {
		out = append(out, in)
	}
	b, _ := json.MarshalIndent(out, "", " ")
	tmp := a.bmFile() + ".tmp"
	err := os.WriteFile(tmp, b, 0o644)
	if err == nil {
		err = os.Rename(tmp, a.bmFile())
	}
	if err != nil {
		httpErr(w, 500, "Auf den Stick kann nicht geschrieben werden")
		return
	}
	writeJSON(w, out)
}
