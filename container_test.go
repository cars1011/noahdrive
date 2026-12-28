package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func imContainer(t *testing.T) *App {
	t.Helper()
	t.Setenv("NOAHDRIVE_PASSWORT", "")
	dir := t.TempDir()
	in := filepath.Join(dir, "Inhalte")
	a := &App{root: dir, archive: filepath.Join(in, "Archive"), karten: filepath.Join(in, "Karten"), dateien: filepath.Join(in, "Dateien"), modelle: filepath.Join(in, "KI-Modelle"),
		abbilder: filepath.Join(in, "Linux"), anleitungen: filepath.Join(in, "Anleitungen"), pakete: filepath.Join(in, "Paketquellen"), index: filepath.Join(in, "Index"),
		zims: map[string]*Zim{}, broken: map[string]string{}, stamps: map[string]string{}, fragen: fragen{neu: make(chan struct{}, 1)}, port: 8480, contentPort: 8481}
	for _, d := range []string{a.archive, a.karten, a.dateien, a.modelle, a.abbilder, a.index} {
		os.MkdirAll(d, 0o755)
	}
	t.Cleanup(func() { container.an, container.namen, container.passwort, container.sitzung = false, nil, "", "" })
	if err := container.einrichten(a); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestContainerZugang(t *testing.T) {
	a := imContainer(t)
	h := a.appHandler()
	ruf := func(methode, pfad, host, keks, text string) (*http.Response, string) {
		r := httptest.NewRequest(methode, "http://"+host+pfad, strings.NewReader(text))
		r.RemoteAddr = "127.0.0.1:5000" // Auch Anfragen von hier brauchen das Passwort
		r.Header.Set("X-NoahDrive", "1")
		if keks != "" {
			r.AddCookie(&http.Cookie{Name: "noahdrive", Value: keks})
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		b, _ := io.ReadAll(w.Result().Body)
		return w.Result(), string(b)
	}
	const pi = "raspberrypi.local:8480"
	if r, b := ruf("GET", "/api/status", pi, "", ""); r.StatusCode != 200 || !strings.Contains(b, `"lokal":false`) || strings.Contains(b, a.root) {
		t.Error("Status ohne Anmeldung:", b)
	}
	for _, p := range []string{"/api/loeschen", "/api/auto", "/api/katalog/laden", "/api/texte", "/api/abmelden"} {
		if r, _ := ruf("POST", p, pi, "", "{}"); r.StatusCode != 403 {
			t.Error(p, "ohne Anmeldung:", r.StatusCode)
		}
	}
	if r, _ := ruf("GET", "/api/status", "boese.example:8480", "", ""); r.StatusCode != 403 {
		t.Error("fremder Name erlaubt")
	}
	if r, _ := ruf("POST", "/api/anmelden", pi, "", `{"passwort":"falsch"}`); r.StatusCode != 403 || len(r.Cookies()) > 0 {
		t.Error("falsches Passwort angenommen")
	}
	r, _ := ruf("POST", "/api/anmelden", pi, "", `{"passwort":"`+container.passwort+`"}`)
	if r.StatusCode != 200 || len(r.Cookies()) != 1 || !r.Cookies()[0].HttpOnly || r.Cookies()[0].SameSite != http.SameSiteStrictMode {
		t.Fatal("Anmeldung", r.StatusCode, r.Cookies())
	}
	k := r.Cookies()[0].Value
	if _, b := ruf("GET", "/api/status", pi, k, ""); !strings.Contains(b, `"lokal":true`) {
		t.Error("angemeldet:", b)
	}
	if r, _ := ruf("POST", "/api/auto", pi, k, `{"abstand":"wöchentlich"}`); r.StatusCode != 200 || a.autoAbstand() != "wöchentlich" {
		t.Error("Abstand nicht gesetzt")
	}
	for _, p := range []string{"/api/beenden", "/api/schreiben", "/api/ordner", "/api/schreiben/helfer"} {
		if r, _ := ruf("POST", p, pi, k, "{}"); r.StatusCode != 405 && r.StatusCode != 404 {
			t.Error(p, "im Container erreichbar:", r.StatusCode)
		}
	}
	// Das erzeugte Passwort bleibt nach einem Neustart gleich, ein neues meldet alle ab.
	alt := container.passwort
	if err := container.einrichten(a); err != nil || container.passwort != alt || container.sitzung != k {
		t.Error("Zugang nach Neustart verändert", err)
	}
	t.Setenv("NOAHDRIVE_PASSWORT", "ganz-neues-Passwort")
	if err := container.einrichten(a); err != nil || container.sitzung == k {
		t.Error("alte Anmeldung gilt nach neuem Passwort weiter", err)
	}
	t.Setenv("NOAHDRIVE_PASSWORT", "kurz")
	if container.einrichten(a) == nil {
		t.Error("kurzes Passwort angenommen")
	}
}

func TestAutoTermin(t *testing.T) {
	ort := time.FixedZone("x", 3600)
	z := func(s string) time.Time { x, _ := time.ParseInLocation("2006-01-02 15:04", s, ort); return x }
	for _, f := range []struct {
		stand autoStand
		start string
		tage  int
		soll  string
	}{
		{autoStand{}, "2026-12-28 10:00", 1, "2026-12-29 03:00"},
		{autoStand{}, "2026-12-28 01:00", 7, "2026-12-28 03:00"},
		{autoStand{Zuletzt: z("2026-12-28 03:00")}, "2026-12-28 10:00", 1, "2026-12-29 03:00"},
		{autoStand{Zuletzt: z("2026-12-01 03:00")}, "2026-12-28 10:00", 7, "2026-12-08 03:00"},                                // überfällig, also sofort
		{autoStand{Zuletzt: z("2026-12-27 03:00"), Wieder: z("2026-12-28 04:00")}, "2026-12-28 10:00", 1, "2026-12-28 04:00"}, // gescheitert
		{autoStand{Zuletzt: z("2026-12-28 03:00").UTC()}, "2026-12-28 10:00", 30, "2027-01-27 03:00"},
	} {
		if g := autoNaechste(f.stand, z(f.start), f.tage, 3, 0); !g.Equal(z(f.soll)) {
			t.Errorf("%+v: %v statt %s", f.stand, g, f.soll)
		}
	}
}

func TestAutoErneuertKarte(t *testing.T) {
	a := imContainer(t)
	welt := filepath.Join(t.TempDir(), "welt.pmtiles")
	testMap(t, welt)
	srv := httptest.NewServer(http.FileServer(http.Dir(filepath.Dir(welt))))
	defer srv.Close()
	a.mapSource = srv.URL + "/welt.pmtiles"
	karte := filepath.Join(a.karten, "Bayern.pmtiles")
	testMap(t, karte)
	alt := time.Now().AddDate(0, 0, -90)
	os.Chtimes(karte, alt, alt)
	neu, fehler, err := a.autoEinreihen(context.Background())
	if err != nil || len(fehler) > 0 || len(neu) != 1 {
		t.Fatal(neu, fehler, err)
	}
	for i := 0; i < 100; i++ {
		if st, err := os.Stat(karte); err == nil && time.Since(st.ModTime()) < time.Hour {
			if n, _, _ := a.autoEinreihen(context.Background()); len(n) > 0 {
				t.Error("frische Karte wird erneut geladen")
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("Karte nicht erneuert", a.jobs.list())
}

func TestContainerOhnePasswort(t *testing.T) {
	a := imContainer(t)
	t.Setenv("NOAHDRIVE_OHNE_PASSWORT", "ja")
	if err := container.einrichten(a); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { container.offen = false })
	ruf := func(host string, kopf bool) int {
		r := httptest.NewRequest("POST", "http://"+host+"/api/auto", strings.NewReader(`{"abstand":"aus"}`))
		if kopf {
			r.Header.Set("X-NoahDrive", "1")
		}
		w := httptest.NewRecorder()
		a.appHandler().ServeHTTP(w, r)
		return w.Code
	}
	if c := ruf("192.168.1.5:8480", true); c != 200 {
		t.Error("ohne Passwort abgelehnt:", c)
	}
	// Fremde Webseiten dürfen auch dann nichts ändern.
	if ruf("192.168.1.5:8480", false) != 403 || ruf("boese.example:8480", true) != 403 {
		t.Error("fremde Webseite kann verwalten")
	}
	t.Setenv("NOAHDRIVE_OHNE_PASSWORT", "nein")
	if err := container.einrichten(a); err != nil || ruf("192.168.1.5:8480", true) != 403 {
		t.Error("nein schaltet das Passwort ab", err)
	}
}

func TestInhaltePortLeitetWeiter(t *testing.T) {
	a := imContainer(t)
	for host, soll := range map[string]string{"raspberrypi.local:8481": "http://raspberrypi.local:8480/", "[::1]:8481": "http://[::1]:8480/"} {
		w := httptest.NewRecorder()
		a.contentHandler().ServeHTTP(w, httptest.NewRequest("GET", "http://"+host+"/", nil))
		if w.Code != 302 || w.Header().Get("Location") != soll {
			t.Error(host, w.Code, w.Header().Get("Location"))
		}
	}
}
