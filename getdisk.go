package main

import (
	"encoding/json"
	"strconv"
	"strings"
)

// Auswertung der Laufwerksliste von Windows. Sie steht für sich, damit die Tests sie überall prüfen.

type winDisk struct {
	Nummer                 int
	Name, Serie, Bus       string
	Groesse                int64
	Boot, System, NurLesen bool
	Laufwerke, Namen       []string
}

func leseGetDisk(b []byte, pfad, guid string) ([]laufwerk, error) {
	var v []winDisk
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	out := []laufwerk{}
	for _, d := range v {
		if d.Bus != "USB" || d.Groesse == 0 {
			continue // Kartenleser ohne Karte
		}
		l := laufwerk{ID: strconv.Itoa(d.Nummer), Name: strings.TrimSpace(d.Name), Groesse: d.Groesse, Inhalt: []string{}, serie: strings.TrimSpace(d.Serie)}
		for _, n := range d.Namen {
			if n != "" {
				l.Inhalt = append(l.Inhalt, n)
			}
		}
		if d.NurLesen {
			l.Sperre = sperreLesen
		}
		if d.Boot || d.System {
			l.Sperre = sperreSystem
		}
		for _, w := range d.Laufwerke {
			if strings.EqualFold(w, pfad) || guid != "" && strings.EqualFold(w, guid) {
				l.Sperre = sperreNoah
			}
		}
		l.pruefe()
		out = append(out, l)
	}
	return out, nil
}
