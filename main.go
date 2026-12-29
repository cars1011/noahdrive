// NoahDrive: Offline-Bibliothek vom USB-Stick, im Browser bedient.
package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed web
var webFS embed.FS

const version = "0.13"

type App struct {
	root, archive, karten, dateien, modelle, abbilder, anleitungen, pakete, index string

	port, contentPort int
	catalogURL        string
	mapSource         string

	mu     sync.Mutex
	zims   map[string]*Zim // nach Pfad
	broken map[string]string
	stamps map[string]string

	lanMu        sync.Mutex
	lan          map[string][]net.Listener
	settings     settings
	app, content http.Handler
	fragen       fragen
	schreiber    schreiber
	auto         auto

	jobs jobs
	quit chan struct{}
}

func findRoot() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	d := filepath.Dir(exe)
	if strings.EqualFold(filepath.Base(d), "Programm") {
		return filepath.Dir(d)
	}
	return d
}

func main() {
	root := flag.String("ordner", "", "Hauptordner (Standard: Ordner des Programms)")
	port := flag.Int("port", 8480, "Port der Oberfläche; der nächste Port wird für Inhalte genutzt")
	noOpen := flag.Bool("ohne-browser", false, "Browser nicht automatisch öffnen")
	catalog := flag.String("katalog", "https://library.kiwix.org/catalog/v2/entries", "Adresse des Kiwix-Katalogs")
	mapsrc := flag.String("kartenquelle", "", "PMTiles-Quelle für Kartenausschnitte (Standard: aktueller Protomaps-Stand)")
	helfen := flag.String("schreiben", "", "Nur intern: Auftrag zum Beschreiben eines USB-Sticks")
	containerAn := flag.Bool("container", os.Getenv("NOAHDRIVE_CONTAINER") == "1", "Betrieb im Container: auf allen Adressen lauschen, verwalten nur mit Passwort")
	gesund := flag.Bool("gesund", false, "Nur prüfen, ob NoahDrive auf diesem Port antwortet")
	flag.Parse()
	if *containerAn {
		*port = portAus("NOAHDRIVE_PORT", *port)
	}
	if *gesund {
		if !antwortet(*port) {
			os.Exit(1)
		}
		return
	}
	if *helfen != "" {
		os.Exit(helferLauf(*helfen))
	}
	if *root == "" {
		*root = findRoot()
	}
	abs, err := filepath.Abs(*root)
	if err != nil {
		fail(err)
	}
	in := filepath.Join(abs, "Inhalte")
	a := &App{
		root: abs, archive: filepath.Join(in, "Archive"), karten: filepath.Join(in, "Karten"),
		dateien: filepath.Join(in, "Dateien"), modelle: filepath.Join(in, "KI-Modelle"), abbilder: filepath.Join(in, "Linux"), anleitungen: filepath.Join(in, "Anleitungen"), pakete: filepath.Join(in, "Paketquellen"), index: filepath.Join(in, "Index"),
		catalogURL: *catalog, mapSource: *mapsrc,
		zims: map[string]*Zim{}, broken: map[string]string{}, stamps: map[string]string{},
		quit: make(chan struct{}), lan: map[string][]net.Listener{},
		fragen: fragen{neu: make(chan struct{}, 1)},
	}
	if *containerAn {
		if err := rechteAblegen(abs); err != nil {
			fail(err)
		}
		if err := container.einrichten(a); err != nil {
			fail(err)
		}
	}
	for _, d := range []string{a.archive, a.karten, a.dateien, a.modelle, a.abbilder, a.anleitungen, a.pakete, a.index} {
		os.MkdirAll(d, 0o755)
	}

	var l1, l2 net.Listener
	if container.an {
		if l1, err = net.Listen("tcp", fmt.Sprintf(":%d", *port)); err == nil {
			l2, err = net.Listen("tcp", fmt.Sprintf(":%d", *port+1))
		}
		if err != nil {
			fail(err)
		}
		a.port, a.contentPort = *port, *port+1
	}
	for p := *port; a.port == 0 && p < *port+40; p += 2 {
		if other := ping(p); other != "" {
			if other == a.root {
				fmt.Println("NoahDrive läuft bereits.")
				if !*noOpen {
					openBrowser(fmt.Sprintf("http://127.0.0.1:%d/", p))
				}
				return
			}
			continue
		}
		if l1, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p)); err != nil {
			continue
		}
		if l2, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p+1)); err != nil {
			l1.Close()
			continue
		}
		a.port, a.contentPort = p, p+1
		break
	}
	if a.port == 0 {
		fail(fmt.Errorf("kein freier Port gefunden: %v", err))
	}
	a.settings = a.loadSettings()
	a.app, a.content = a.appHandler(), a.contentHandler()
	go http.Serve(l1, a.app)
	go http.Serve(l2, a.content)
	ende := make(chan os.Signal, 1)
	signal.Notify(ende, os.Interrupt, syscall.SIGTERM)
	if container.an {
		fmt.Printf("\nNoahDrive %s läuft im Container.\nIm Browser öffnen: http://ADRESSE-DES-GERÄTS:%d (am selben Rechner http://localhost:%d)\nPort %d muss auch freigegeben sein, liefert aber nur Inhalte.\n%s\n", version, a.port, a.port, a.contentPort, container.hinweis)
		go a.scan()
		go a.autoLauf()
		<-ende
		a.jobs.cancelAll()
		time.Sleep(300 * time.Millisecond)
		return
	}
	a.syncLAN()
	go a.watchLAN()
	url := fmt.Sprintf("http://127.0.0.1:%d/", a.port)
	lanText := ""
	for _, ip := range a.lanIPs() {
		lanText += fmt.Sprintf("  Handy und Tablet im selben WLAN:  http://%s:%d/\n\n", ip, a.port)
	}
	fmt.Printf("\n  NoahDrive %s läuft.\n\n  Im Browser öffnen:  %s\n\n%s  Dieses Fenster offen lassen. Zum Beenden schließen oder Strg+C drücken.\n\n", version, url, lanText)
	go a.scan()
	if !*noOpen {
		openBrowser(url)
	}
	select {
	case <-a.quit:
	case <-ende:
	}
	a.jobs.cancelAll()
	time.Sleep(300 * time.Millisecond)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "Fehler:", err)
	if runtime.GOOS == "windows" {
		fmt.Println("Eingabetaste drücken zum Schließen.")
		fmt.Scanln()
	}
	os.Exit(1)
}

func ping(port int) string {
	c := http.Client{Timeout: 400 * time.Millisecond}
	r, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/api/ping", port))
	if err != nil {
		return ""
	}
	defer r.Body.Close()
	var v struct{ App, Root string }
	if json.NewDecoder(r.Body).Decode(&v) != nil || v.App != "noahdrive" {
		return ""
	}
	return v.Root
}

func openBrowser(target string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", target)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	default:
		c = exec.Command("xdg-open", target)
	}
	if c.Start() == nil {
		go c.Wait()
	}
}

// isLocal sagt, ob jemand verwalten darf: beim Stick jeder am Rechner selbst, im Container nur,
// wer angemeldet ist. Dort verrät die Adresse nichts, weil Docker Anfragen weiterreicht.
func isLocal(r *http.Request) bool {
	if container.an {
		return container.angemeldet(r)
	}
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// guard weist Anfragen ab, die fremde Webseiten auslösen könnten: Der Host muss eine
// IP-Adresse oder localhost sein (gegen DNS-Rebinding), Änderungen gehen nur von diesem
// Rechner und nur mit einem Kopffeld, das fremde Seiten nicht setzen dürfen.
func guard(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if hh, _, err := net.SplitHostPort(host); err == nil {
			host = hh
		}
		if host != "localhost" && net.ParseIP(strings.Trim(host, "[]")) == nil && !container.kennt(host) {
			http.Error(w, "Unzulässiger Host", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			// Fragen an den Assistenten sind das Einzige, was andere Geräte senden dürfen.
			if !isLocal(r) && r.URL.Path != "/api/fragen" && !(container.an && r.URL.Path == "/api/anmelden") || r.Header.Get("X-NoahDrive") != "1" {
				httpErr(w, http.StatusForbidden, nurHier)
				return
			}
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		// Abschottung von fremden Fenstern: Nur so gibt der Browser der KI mehrere Rechenkerne.
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Cross-Origin-Embedder-Policy", "require-corp")
		w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
		h.ServeHTTP(w, r)
	})
}

// only liefert nur Dateien mit einer Endung aus. Eigene HTML-Dateien dürfen nie unter der
// Adresse der Oberfläche erscheinen, sonst könnten sie den Stick steuern.
func only(ext, mime string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.EqualFold(filepath.Ext(r.URL.Path), ext) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", mime)
		h.ServeHTTP(w, r)
	})
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func (a *App) appHandler() http.Handler {
	m := http.NewServeMux()
	var sub fs.FS
	sub, _ = fs.Sub(webFS, "web")
	if container.an {
		sub = containerWeb{sub}
	}
	static := http.FileServerFS(sub)
	m.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Frame-Options", "DENY")
		static.ServeHTTP(w, r)
	})
	m.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) {
		v := map[string]any{"app": "noahdrive"}
		if isLocal(r) {
			v["root"] = a.root
		}
		writeJSON(w, v)
	})
	m.HandleFunc("GET /api/status", a.hStatus)
	m.HandleFunc("GET /api/bibliothek", a.hLibrary)
	m.HandleFunc("GET /api/suche", a.hSearch)
	m.HandleFunc("GET /api/zufall", a.hRandom)
	m.HandleFunc("GET /api/katalog", a.hCatalog)
	m.HandleFunc("GET /api/karten/orte", a.hPlaces)
	m.HandleFunc("GET /api/auftraege", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, a.jobs.list()) })
	m.HandleFunc("POST /api/katalog/laden", a.hCatalogDownload)
	m.HandleFunc("POST /api/karten/groesse", a.hMapSize)
	m.HandleFunc("POST /api/karten/laden", a.hMapDownload)
	m.HandleFunc("POST /api/auftraege/abbrechen", a.hCancel)
	m.HandleFunc("POST /api/loeschen", a.hDelete)
	if container.an {
		m.HandleFunc("POST /api/anmelden", container.hAnmelden)
		m.HandleFunc("POST /api/abmelden", container.hAbmelden)
		m.HandleFunc("GET /api/auto", a.hAuto)
		m.HandleFunc("POST /api/auto", a.hAutoSetzen)
	} else {
		// Im Container gibt es weder Bildschirm noch USB-Stick, und beenden soll ihn nur Docker.
		m.HandleFunc("POST /api/ordner", a.hOpenFolder)
		m.HandleFunc("POST /api/wlan", a.hLAN)
		m.HandleFunc("GET /api/weitergeben", a.hWeitergebenZiele)
		m.HandleFunc("POST /api/weitergeben", a.hWeitergeben)
		m.HandleFunc("GET /api/schreiben", a.hLaufwerke)
		m.HandleFunc("POST /api/schreiben", a.hSchreiben)
		m.HandleFunc("POST /api/schreiben/helfer", a.hHelfer)
		m.HandleFunc("POST /api/beenden", func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, map[string]bool{"ok": true})
			go func() { time.Sleep(200 * time.Millisecond); close(a.quit) }()
		})
	}
	m.HandleFunc("GET /api/weitergabe", a.hWeitergabe)
	m.HandleFunc("GET /weitergabe/block", a.hBlock)
	m.HandleFunc("GET /weitergabe/NoahDrive.zip", a.hStickPaket)
	m.HandleFunc("POST /api/uebernahme/liste", a.hUebernahmeListe)
	m.HandleFunc("POST /api/uebernahme", a.hUebernehmen)
	m.HandleFunc("GET /api/lesezeichen", a.hBookmarks)
	m.HandleFunc("POST /api/lesezeichen", a.hBookmarkToggle)
	m.HandleFunc("GET /karten/{name}", a.hMapFile)
	m.HandleFunc("GET /api/extras", a.hExtras)
	m.HandleFunc("GET /api/aktualisierungen", a.hUpdates)
	m.HandleFunc("GET /api/anleitungen", a.hAnleitungen)
	m.HandleFunc("GET /api/anleitungen/{sprache}/{id}", a.hAnleitung)
	m.HandleFunc("GET /anleitungsbilder/{name}", a.hAnleitungsbild)
	m.HandleFunc("GET /api/linux", a.hLinux)
	m.HandleFunc("POST /api/linux/laden", a.hLinuxDownload)
	m.HandleFunc("GET /api/pakete", a.hPakete)
	m.HandleFunc("POST /api/pakete/groesse", a.hPaketeGroesse)
	m.HandleFunc("POST /api/pakete/laden", a.hPaketeLaden)
	m.Handle("GET /pakete/", a.paketeHandler())
	m.HandleFunc("POST /api/fragen", a.hAsk)
	m.HandleFunc("GET /api/fragen/{id}", a.hAskState)
	m.HandleFunc("GET /api/fragen/naechste", a.hAskNext)
	m.HandleFunc("POST /api/fragen/antwort", a.hAnswer)
	m.HandleFunc("POST /api/extras/laden", a.hExtraDownload)
	m.HandleFunc("POST /api/nachschlagen", a.hLookup)
	m.HandleFunc("GET /api/stellen", a.hStellen)
	m.HandleFunc("GET /api/texte/offen", a.hTextTodo)
	m.HandleFunc("POST /api/texte", a.hTextSave)
	m.Handle("GET /modelle/", only(".gguf", "application/octet-stream", http.StripPrefix("/modelle", http.FileServer(noDot{http.Dir(a.modelle)}))))
	m.Handle("GET /pdf/", only(".pdf", "application/pdf", http.StripPrefix("/pdf", http.FileServer(noDot{http.Dir(a.dateien)}))))
	ki := filepath.Join(a.root, "Programm", "ki")
	if exe, err := os.Executable(); err == nil {
		if d := filepath.Join(filepath.Dir(exe), "ki"); dirExists(d) {
			ki = d
		}
	}
	m.Handle("GET /ki/", http.StripPrefix("/ki", http.FileServer(http.Dir(ki))))
	return guard(m)
}

func (a *App) hStatus(w http.ResponseWriter, r *http.Request) {
	v := map[string]any{"version": version, "contentPort": a.contentPort, "port": a.port, "lokal": isLocal(r),
		"frei": freeSpace(a.root), "fat32": isFAT32(a.root), "wlan": a.lanIPs(), "wlanAn": !a.settings.WlanAus, "assistent": a.fragen.bereit()}
	if container.an {
		v["ohnePasswort"] = container.offen
		v["container"], v["contentPort"] = true, portAus("NOAHDRIVE_INHALT_PORT", a.contentPort)
	}
	if isLocal(r) {
		v["ordner"], v["herkunft"] = a.root, a.herkunftsAdresse()
	}
	writeJSON(w, v)
}

func (a *App) hOpenFolder(w http.ResponseWriter, r *http.Request) {
	openBrowser(a.dateien)
	writeJSON(w, map[string]string{"ordner": a.dateien})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func httpErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"fehler": wort(msg)})
}

// httpFehler ist ein Fehler mit dem passenden Code für den Browser.
type httpFehler struct {
	code int
	text string
}

func (e *httpFehler) Error() string { return e.text }

func konflikt(err error) error {
	if err != nil {
		return &httpFehler{409, err.Error()}
	}
	return nil
}

func antworte(w http.ResponseWriter, err error) {
	var he *httpFehler
	switch {
	case err == nil:
		writeJSON(w, map[string]bool{"ok": true})
	case errors.As(err, &he):
		httpErr(w, he.code, he.text)
	default:
		httpErr(w, 500, err.Error())
	}
}
