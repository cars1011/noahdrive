package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLadeFilme(t *testing.T) {
	film1, film2 := "\x00\x00\x00\x18ftypmp42"+strings.Repeat("a", 5000), "\x00\x00\x00\x18ftypisom"+strings.Repeat("b", 3000)
	abrufe := map[string]int{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		abrufe[r.URL.Path]++
		switch r.URL.Path {
		case "/1":
			if r.Header.Get("Range") == "" { // bricht einmal in der Mitte ab
				w.Header().Set("Content-Length", "5012")
				w.Write([]byte(film1[:2000]))
				return
			}
			http.ServeContent(w, r, "", time.Now(), strings.NewReader(film1))
		case "/2":
			w.Write([]byte(film2))
		default:
			w.Write([]byte("<html>Seite nicht gefunden</html>"))
		}
	}))
	defer srv.Close()
	dir := filepath.Join(t.TempDir(), "BBK Gebärdensprache")
	l := []film{{"1.mp4", srv.URL + "/1"}, {"2.mp4", srv.URL + "/2"}}
	x := &job{Gesamt: 10}
	set := func(f func(*job)) { f(x) }
	if err := ladeFilme(context.Background(), append(l, film{"3.mp4", srv.URL + "/weg"}), dir, false, set); err == nil || !strings.Contains(err.Error(), "Film 3 von 3") {
		t.Fatal(err)
	}
	if err := ladeFilme(context.Background(), l, dir, false, set); err != nil || abrufe["/1"] != 2 || abrufe["/2"] != 1 {
		t.Fatal(err, abrufe)
	}
	b1, _ := os.ReadFile(filepath.Join(dir, "1.mp4"))
	b2, _ := os.ReadFile(filepath.Join(dir, "2.mp4"))
	if string(b1) != film1 || string(b2) != film2 || x.Fertig != int64(len(film1)+len(film2)) || x.Gesamt != x.Fertig {
		t.Error(len(b1), len(b2), x.Fertig, x.Gesamt)
	}
	if d, _ := os.ReadDir(dir); len(d) != 2 {
		t.Errorf("Reste im Ordner: %v", d)
	}
}

// Jedes Heft und jeder Film der Herausgeber bleibt beim Weitergeben außen vor.
func TestExtrasGeschuetzt(t *testing.T) {
	ids, dateien := map[string]bool{}, map[string]bool{}
	for _, e := range extras {
		if ids[e.ID] || dateien[e.Datei] || e.Groesse == 0 || (e.url == "") != (e.filme != nil) {
			t.Errorf("%s ist doppelt oder unvollständig", e.ID)
		}
		ids[e.ID], dateien[e.Datei] = true, true
		if e.Art == "buch" && weitergebbar("Dateien/Ratgeber/"+e.Datei) {
			t.Errorf("%s ist weitergebbar", e.Datei)
		}
		for _, f := range e.filme {
			if weitergebbar("Dateien/Ratgeber/" + e.Datei + "/" + f.datei) {
				t.Errorf("%s ist weitergebbar", f.datei)
			}
		}
	}
}
