package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Paketquellen großer Linux-Distributionen auf den Stick spiegeln. Ein Rechner mit Linux
// installiert daraus später Programme ohne Internet, direkt vom Stick oder über das Netz.

type pqTeil struct {
	Art         string   `json:"art"` // apt, rpm oder pacman
	Dir         string   `json:"dir"`
	Basis       []string `json:"basis"`
	Unter       string   `json:"unter,omitempty"` // Ordner mit repodata, wenn er nicht die Wurzel ist
	Suiten      []string `json:"suiten,omitempty"`
	Komponenten []string `json:"komponenten,omitempty"`
	Installer   bool     `json:"installer,omitempty"` // auch die Bausteine des Debian-Installers
}

// pqStand liegt als noahdrive.json im Ordner der Quelle. So lässt sie sich auch Jahre später
// aktualisieren, wenn das Angebot unten längst eine neuere Ausgabe nennt.
type pqStand struct {
	ID       string    `json:"id"`
	Ordner   string    `json:"ordner"`
	Titel    string    `json:"titel"`
	Codename string    `json:"codename"`
	Teile    []pqTeil  `json:"teile"`
	Fertig   bool      `json:"fertig"`
	Zeit     time.Time `json:"zeit"`
	Groesse  int64     `json:"groesse"`
	Pakete   int       `json:"pakete"`
	Fehlend  int       `json:"fehlend,omitempty"`
}

type pqAngebot struct {
	ID, Titel, Text string
	finde           func(ctx context.Context) (pqStand, error)
}

const (
	fau    = "https://ftp.fau.de/"
	pqInfo = "noahdrive.json"
)

var errMitten = errors.New("Der Server stellt seine Paketliste gerade um. Versuche es in einer Stunde erneut.")

var pqAngebote = []pqAngebot{
	{"debian", "Debian", "Alle Pakete der aktuellen stabilen Ausgabe. Auch für die kleine Debian-Ausgabe, die ihre Programme erst bei der Installation holt.", findeDebian},
	{"ubuntu", "Ubuntu", "Alle Pakete der aktuellen Ausgabe mit langer Pflege. Auch für Lubuntu, Kubuntu und Xubuntu.", findeUbuntu(false)},
	{"ubuntu-kern", "Ubuntu, nur Grundbestand", "Nur, was Ubuntu selbst pflegt (main und restricted). Viele Programme fehlen, dafür ist es viel kleiner.", findeUbuntu(true)},
	{"mint", "Linux Mint", "Die Pakete von Mint und die von Ubuntu, auf denen Mint aufbaut.", findeMint},
	{"fedora", "Fedora", "Alle freien Pakete der aktuellen Ausgabe samt Aktualisierungen.", findeFedora},
	{"opensuse", "openSUSE Leap", "Alle freien Pakete der aktuellen Ausgabe.", findeSuse},
	{"arch", "Arch Linux", "Alle Pakete. Arch kennt keine Ausgaben, der Stand gilt für den Tag des Ladens.", func(context.Context) (pqStand, error) {
		return pqStand{Ordner: "arch", Titel: "Arch Linux", Codename: "arch", Teile: []pqTeil{{Art: "pacman", Dir: "arch",
			Basis: []string{fau + "archlinux/", "https://geo.mirror.pkgbuild.com/"}, Komponenten: []string{"core", "extra", "multilib"}}}}, nil
	}},
}

var feldRe = regexp.MustCompile(`(?m)^(Codename|Version): (\S+)`)

func releaseFelder(ctx context.Context, u string) (codename, version string, err error) {
	c, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	r, err := get(c, u, map[string]string{"Range": "bytes=0-1999"})
	if err != nil {
		return "", "", err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 && r.StatusCode != 206 {
		return "", "", fehlt{r.StatusCode}
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 2000))
	for _, m := range feldRe.FindAllStringSubmatch(string(b), -1) {
		if m[1] == "Codename" {
			codename = m[2]
		} else {
			version = m[2]
		}
	}
	if err == nil && !regexp.MustCompile(`^[a-z]+$`).MatchString(codename) {
		err = errors.New("Beim Anbieter ist keine passende Ausgabe zu finden")
	}
	return codename, version, err
}

// ausEinem probiert mehrere Server der Reihe nach.
func ausEinem[T any](basis []string, f func(string) (T, error)) (x T, err error) {
	for _, b := range basis {
		y, e := f(b)
		if e == nil {
			return y, nil
		}
		if err == nil || istWeg(err) { // der erste echte Fehler sagt am meisten
			err = e
		}
	}
	return
}

var (
	debianBasis = []string{fau + "debian/", "https://deb.debian.org/debian/"}
	ubuntuBasis = []string{fau + "ubuntu/", "https://archive.ubuntu.com/ubuntu/"}
	mintBasis   = []string{fau + "mint/packages/", "https://packages.linuxmint.com/"}
	fedoraBasis = []string{fau + "fedora/linux/", "https://dl.fedoraproject.org/pub/fedora/linux/"}
	suseBasis   = []string{fau + "opensuse/", "https://download.opensuse.org/"}
)

func findeDebian(ctx context.Context) (pqStand, error) {
	type fund struct{ code, version string }
	f, err := ausEinem(debianBasis, func(b string) (fund, error) {
		c, v, err := releaseFelder(ctx, b+"dists/stable/Release")
		return fund{c, v}, err
	})
	if err != nil {
		return pqStand{}, err
	}
	n, _, _ := strings.Cut(f.version, ".")
	komp := []string{"main", "contrib", "non-free", "non-free-firmware"}
	return pqStand{Ordner: "debian-" + n, Titel: "Debian " + n, Codename: f.code, Teile: []pqTeil{
		{Art: "apt", Dir: "debian", Basis: debianBasis, Suiten: []string{f.code, f.code + "-updates"}, Komponenten: komp, Installer: true},
		{Art: "apt", Dir: "debian-security", Basis: []string{"https://deb.debian.org/debian-security/", "https://security.debian.org/debian-security/"}, Suiten: []string{f.code + "-security"}, Komponenten: komp},
	}}, nil
}

func ubuntuTeil(code string, kern bool) pqTeil {
	k := []string{"main", "restricted", "universe", "multiverse"}
	if kern {
		k = k[:2]
	}
	return pqTeil{Art: "apt", Dir: "ubuntu", Basis: ubuntuBasis, Suiten: []string{code, code + "-updates", code + "-security"}, Komponenten: k}
}

var metaRe = regexp.MustCompile(`(?s)Dist: ([a-z]+)\nName:[^\n]*\nVersion: (\d\d\.\d\d)[^\n]*\n.*?Supported: 1`)

// ubuntuLTS nennt die gepflegten Ausgaben, die neueste zuletzt.
func ubuntuLTS(ctx context.Context) ([][]string, error) {
	t, err := fetchText(ctx, "https://changelogs.ubuntu.com/meta-release-lts")
	if err != nil {
		return nil, err
	}
	out := [][]string{}
	for _, b := range strings.Split(t, "\n\n") {
		if m := metaRe.FindStringSubmatch(b); m != nil {
			out = append(out, m)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("Beim Anbieter ist keine passende Ausgabe zu finden")
	}
	return out, nil
}

func findeUbuntu(kern bool) func(context.Context) (pqStand, error) {
	return func(ctx context.Context) (pqStand, error) {
		l, err := ubuntuLTS(ctx)
		if err != nil {
			return pqStand{}, err
		}
		m := l[len(l)-1]
		s := pqStand{Ordner: "ubuntu-" + m[2], Titel: "Ubuntu " + m[2] + " LTS", Codename: m[1], Teile: []pqTeil{ubuntuTeil(m[1], kern)}}
		if kern {
			s.Ordner += "-kern"
			s.Titel += ", Grundbestand"
		}
		return s, nil
	}
}

var ordnerRe = regexp.MustCompile(`href="(?:\./)?([a-z]+)/"`)

func findeMint(ctx context.Context) (pqStand, error) {
	iso := linuxSysteme[0]
	version, err := ausEinem(iso.basis, func(b string) (string, error) {
		t, err := fetchText(ctx, b)
		if v := versionsIn(t, false); err == nil && len(v) > 0 {
			return v[0], nil
		}
		return "", cmpErr(err, errors.New("Beim Anbieter ist keine passende Ausgabe zu finden"))
	})
	if err != nil {
		return pqStand{}, err
	}
	// Welcher Codename zu dieser Version gehört, steht nur in den Quellen selbst.
	code, err := ausEinem(mintBasis, func(b string) (string, error) {
		t, err := fetchText(ctx, b+"dists/")
		if err != nil {
			return "", err
		}
		var mu sync.Mutex
		var wg sync.WaitGroup
		var code string
		sem := make(chan struct{}, 8)
		for _, m := range ordnerRe.FindAllStringSubmatch(t, -1) {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				if c, v, err := releaseFelder(ctx, b+"dists/"+m[1]+"/Release"); err == nil && v == version && c == m[1] {
					mu.Lock()
					code = c
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		if code == "" {
			return "", errors.New("Zu Linux Mint " + version + " sind keine Paketquellen zu finden")
		}
		return code, nil
	})
	if err != nil {
		return pqStand{}, err
	}
	l, err := ubuntuLTS(ctx)
	if err != nil {
		return pqStand{}, err
	}
	ub := l[len(l)-1][1]
	// Mint 22 baut auf Ubuntu 24.04 auf. Ab Mint 27 trägt die Ausgabe die Jahreszahl nach der Ubuntu-Ausgabe.
	if strings.HasPrefix(version, "22") {
		ub = "noble"
	}
	return pqStand{Ordner: "mint-" + version, Titel: "Linux Mint " + version, Codename: code, Teile: []pqTeil{
		{Art: "apt", Dir: "mint", Basis: mintBasis, Suiten: []string{code}, Komponenten: []string{"main", "upstream", "import", "backport"}},
		ubuntuTeil(ub, false)}}, nil
}

func cmpErr(a, b error) error {
	if a != nil {
		return a
	}
	return b
}

func findeFedora(ctx context.Context) (pqStand, error) {
	v, err := ausEinem(fedoraBasis, func(b string) (string, error) {
		t, err := fetchText(ctx, b+"releases/")
		if err != nil {
			return "", err
		}
		for _, v := range versionsIn(t, false) {
			if _, err := fetchText(ctx, b+"releases/"+v+"/Everything/x86_64/os/repodata/repomd.xml"); err == nil {
				return v, nil
			}
		}
		return "", errors.New("Beim Anbieter ist keine passende Ausgabe zu finden")
	})
	if err != nil {
		return pqStand{}, err
	}
	unter := func(s string) (o []string) {
		for _, b := range fedoraBasis {
			o = append(o, b+s)
		}
		return
	}
	return pqStand{Ordner: "fedora-" + v, Titel: "Fedora " + v, Codename: v, Teile: []pqTeil{
		{Art: "rpm", Dir: "fedora", Basis: unter("releases/" + v + "/Everything/x86_64/os/")},
		{Art: "rpm", Dir: "updates", Basis: unter("updates/" + v + "/Everything/x86_64/")}}}, nil
}

func findeSuse(ctx context.Context) (pqStand, error) {
	v, err := ausEinem(suseBasis, func(b string) (string, error) {
		t, err := fetchText(ctx, b+"distribution/leap/")
		if err != nil {
			return "", err
		}
		for _, v := range versionsIn(t, false) {
			if _, err := fetchText(ctx, b+"distribution/leap/"+v+"/repo/oss/x86_64/repodata/repomd.xml"); err == nil {
				return v, nil
			}
		}
		return "", errors.New("Beim Anbieter ist keine passende Ausgabe zu finden")
	})
	if err != nil {
		return pqStand{}, err
	}
	var basis []string
	for _, b := range suseBasis {
		basis = append(basis, b+"distribution/leap/"+v+"/repo/oss/")
	}
	return pqStand{Ordner: "opensuse-" + v, Titel: "openSUSE Leap " + v, Codename: v, Teile: []pqTeil{{Art: "rpm", Dir: "oss", Basis: basis, Unter: "x86_64/"}}}, nil
}

// ---- Spiegeln ----

// aufPlatte: Windows und exFAT erlauben keinen Doppelpunkt, Arch benutzt ihn in Dateinamen.
func aufPlatte(p string) string { return strings.ReplaceAll(p, ":", "%3A") }

func pqURL(p string) string {
	t := strings.Split(p, "/")
	for i := range t {
		t[i] = url.PathEscape(t[i])
	}
	return strings.Join(t, "/")
}

type pqGelesen struct {
	basis string
	pqIndex
}

func leseTeil(ctx context.Context, t pqTeil) (g pqGelesen, err error) {
	return ausEinem(t.Basis, func(b string) (pqGelesen, error) {
		var x pqIndex
		var err error
		for range 2 { // Wurde die Liste mitten im Lesen erneuert, hilft ein zweiter Anlauf.
			switch t.Art {
			case "apt":
				x, err = leseApt(ctx, b, t)
			case "rpm":
				x, err = leseRpm(ctx, b, t.Unter)
			case "pacman":
				x, err = lesePacman(ctx, b, t)
			default:
				err = errors.New("Unbekannte Art von Paketquelle")
			}
			if !errors.Is(err, errMitten) {
				break
			}
		}
		return pqGelesen{b, x}, err
	})
}

func (g pqGelesen) summe() (n int64) {
	for _, v := range g.verzeichnis {
		n += int64(len(v.b))
	}
	for _, p := range g.pakete {
		n += p.n
	}
	return
}

func groesseVon(p string) int64 {
	if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
		return st.Size()
	}
	return -1
}

func (a *App) pqLesen(ordner string) (pqStand, error) {
	var s pqStand
	b, err := os.ReadFile(filepath.Join(a.pakete, ordner, pqInfo))
	if err == nil {
		err = json.Unmarshal(b, &s)
	}
	if err == nil && s.Ordner != ordner {
		err = errors.New("Ungültige Angaben zur Paketquelle")
	}
	for _, t := range s.Teile {
		if err == nil && !pqOrdnerRe.MatchString(t.Dir) {
			err = errors.New("Ungültige Angaben zur Paketquelle")
		}
	}
	if err == nil && len(s.Teile) == 0 {
		err = errors.New("Ungültige Angaben zur Paketquelle")
	}
	return s, err
}

func (a *App) pqSchreiben(s pqStand) error {
	b, _ := json.MarshalIndent(s, "", "  ")
	return schreibeGanz(filepath.Join(a.pakete, s.Ordner, pqInfo), b)
}

// schreibeGanz ersetzt eine Datei erst, wenn die neue vollständig ist.
func schreibeGanz(p string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p+".part", b, 0o644); err != nil {
		return err
	}
	return os.Rename(p+".part", p)
}

var pqOrdnerRe = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*$`)

// spiegeln lädt, was fehlt, tauscht dann die Verzeichnisse aus und löscht zuletzt Überholtes.
// Bis zum Austausch bleibt der alte Stand vollständig benutzbar.
func (a *App) spiegeln(ctx context.Context, s pqStand, set func(func(*job))) error {
	wurzel := filepath.Join(a.pakete, s.Ordner)
	alt, altErr := a.pqLesen(s.Ordner)
	if err := os.MkdirAll(wurzel, 0o755); err != nil {
		return err
	}
	if altErr != nil {
		s.Fertig = false
		if err := a.pqSchreiben(s); err != nil {
			return err
		}
	} else {
		s.Fertig, s.Zeit, s.Groesse, s.Pakete = alt.Fertig, alt.Zeit, alt.Groesse, alt.Pakete
	}
	set(func(x *job) { x.Status = "liest" })
	var gelesen []pqGelesen
	var gesamt, offen int64
	pakete := 0
	type auftrag struct {
		pqDatei
		basis, ziel string
	}
	var laden []auftrag
	for _, t := range s.Teile {
		g, err := leseTeil(ctx, t)
		if err != nil {
			return fmt.Errorf("%s (%s): %w", s.Titel, t.Dir, err)
		}
		gelesen = append(gelesen, g)
		gesamt += g.summe()
		pakete += len(g.pakete)
		for _, p := range g.pakete {
			ziel := filepath.Join(wurzel, t.Dir, filepath.FromSlash(aufPlatte(p.pfad)))
			if groesseVon(ziel) != p.n {
				laden = append(laden, auftrag{p, g.basis, ziel})
				offen += p.n + 64<<10 // so viel Platz geht je Datei im Schnitt verloren
			}
		}
	}
	if err := a.space(offen); err != nil {
		return err
	}
	set(func(x *job) {
		x.Status, x.Gesamt, x.Fertig = "laedt", gesamt, gesamt
		for _, l := range laden {
			x.Fertig -= l.n
		}
	})

	ctx, stopp := context.WithCancelCause(ctx)
	defer stopp(nil)
	ch := make(chan auftrag)
	var wg sync.WaitGroup
	var fehlend atomic.Int64
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for l := range ch {
				err := holePaket(ctx, l.basis+pqURL(l.pfad), l.pqDatei, l.ziel, func(n int64) { set(func(x *job) { x.Fertig += n }) })
				if istWeg(err) {
					// Einzelne Lücken kommen auf Spiegeln vor. Viele bedeuten, dass etwas nicht stimmt.
					if fehlend.Add(1) > int64(max(5, pakete/1000)) {
						stopp(errMitten)
					}
				} else if err != nil {
					stopp(err)
				}
			}
		}()
	}
verteilen:
	for _, l := range laden {
		select {
		case ch <- l:
		case <-ctx.Done():
			break verteilen
		}
	}
	close(ch)
	wg.Wait()
	if err := context.Cause(ctx); err != nil {
		return err
	}

	// Ab hier geht es schnell: Verzeichnisse austauschen, Unterschriebenes zuletzt.
	set(func(x *job) { x.Status = "prueft" })
	soll := map[string]bool{}
	for i, t := range s.Teile {
		v := gelesen[i].verzeichnis
		slices.Reverse(v)
		for _, d := range v {
			p := filepath.Join(wurzel, t.Dir, filepath.FromSlash(aufPlatte(d.pfad)))
			soll[p] = true
			if da, err := os.ReadFile(p); err == nil && bytes.Equal(da, d.b) {
				continue // schont den Stick
			}
			if err := schreibeGanz(p, d.b); err != nil {
				return err
			}
		}
		for _, d := range gelesen[i].pakete {
			soll[filepath.Join(wurzel, t.Dir, filepath.FromSlash(aufPlatte(d.pfad)))] = true
		}
	}
	for _, t := range s.Teile {
		filepath.WalkDir(filepath.Join(wurzel, t.Dir), func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && !soll[p] {
				os.Remove(p)
			}
			return nil
		})
	}
	if err := schreibeGanz(filepath.Join(wurzel, "einrichten.sh"), []byte(einrichten(s))); err != nil {
		return err
	}
	s.Fertig, s.Zeit, s.Groesse, s.Pakete, s.Fehlend = true, time.Now(), gesamt, pakete, int(fehlend.Load())
	return a.pqSchreiben(s)
}

// Viele kleine Dateien: Verbindungen offen halten, statt für jede neu anzuklopfen.
var pqClient = &http.Client{Transport: func() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.MaxIdleConnsPerHost = 8
	t.ResponseHeaderTimeout = time.Minute
	return t
}()}

func holePaket(ctx context.Context, u string, d pqDatei, ziel string, mehr func(int64)) error {
	if err := os.MkdirAll(filepath.Dir(ziel), 0o755); err != nil {
		return err
	}
	var last error
	for i := range 4 {
		if i > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(i*i) * 2 * time.Second):
			}
		}
		n, err := einPaket(ctx, u, d, ziel, mehr)
		if err == nil {
			return nil
		}
		mehr(-n)
		if last = err; istWeg(err) || ctx.Err() != nil || errors.As(err, new(*fs.PathError)) {
			break
		}
	}
	return last
}

func einPaket(ctx context.Context, u string, d pqDatei, ziel string, mehr func(int64)) (n int64, err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	// Bricht die Verbindung still ab, soll der Auftrag nicht ewig hängen.
	wache := time.AfterFunc(2*time.Minute, cancel)
	defer wache.Stop()
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", userAgent)
	r, err := pqClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return 0, fehlt{r.StatusCode}
	}
	part := ziel + ".part"
	f, err := os.Create(part)
	if err != nil {
		return 0, err
	}
	defer func() {
		if err != nil {
			f.Close()
			os.Remove(part)
		}
	}()
	h, b := neueSumme(d.summe), make([]byte, 128<<10)
	for {
		m, rerr := r.Body.Read(b)
		if m > 0 {
			wache.Reset(2 * time.Minute)
			if n+int64(m) > d.n {
				return n, errMitten
			}
			h.Write(b[:m])
			if _, err := f.Write(b[:m]); err != nil {
				return n, err
			}
			n += int64(m)
			mehr(int64(m))
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return n, rerr
		}
	}
	if n != d.n || !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), d.summe) {
		return n, errMitten
	}
	if err := f.Close(); err != nil {
		return n, err
	}
	return n, os.Rename(part, ziel)
}

// ---- Oberfläche ----

var (
	pqMu    sync.Mutex
	pqCache = map[string]pqStand{}
	pqAlter = map[string]time.Time{}
)

func (o pqAngebot) aktuell(ctx context.Context) (pqStand, error) {
	pqMu.Lock()
	s, ok := pqCache[o.ID]
	frisch := time.Since(pqAlter[o.ID]) < time.Hour
	pqMu.Unlock()
	if ok && frisch {
		return s, nil
	}
	s, err := o.finde(ctx)
	if err != nil {
		return s, err
	}
	s.ID = o.ID
	pqMu.Lock()
	pqCache[o.ID], pqAlter[o.ID] = s, time.Now()
	pqMu.Unlock()
	return s, nil
}

func (a *App) paketquellen() []pqStand {
	out := []pqStand{}
	ds, _ := os.ReadDir(a.pakete)
	for _, d := range ds {
		if d.IsDir() && pqOrdnerRe.MatchString(d.Name()) {
			if s, err := a.pqLesen(d.Name()); err == nil {
				out = append(out, s)
			}
		}
	}
	return out
}

func (a *App) hPakete(w http.ResponseWriter, r *http.Request) {
	type zeile struct {
		ID    string `json:"id"`
		Titel string `json:"titel"`
		Text  string `json:"text"`
	}
	l := []zeile{}
	for _, o := range pqAngebote {
		l = append(l, zeile{o.ID, o.Titel, o.Text})
	}
	writeJSON(w, map[string]any{"angebot": l, "da": a.paketquellen(), "frei": freeSpace(a.root)})
}

// pqWahl findet zu einer Anfrage die Quelle: eine vorhandene (ordner) oder eine aus dem Angebot (id).
func (a *App) pqWahl(ctx context.Context, id, ordner string) (pqStand, error) {
	if ordner != "" {
		if !pqOrdnerRe.MatchString(ordner) {
			return pqStand{}, errors.New("Unbekannte Paketquelle")
		}
		return a.pqLesen(ordner)
	}
	for _, o := range pqAngebote {
		if o.ID == id {
			return o.aktuell(ctx)
		}
	}
	return pqStand{}, errors.New("Unbekannte Paketquelle")
}

func (a *App) hPaketeGroesse(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID, Ordner string }
	json.NewDecoder(r.Body).Decode(&in)
	s, err := a.pqWahl(r.Context(), in.ID, in.Ordner)
	if err != nil {
		httpErr(w, 502, friendly(err))
		return
	}
	var gesamt, offen int64
	n := 0
	for _, t := range s.Teile {
		g, err := leseTeil(r.Context(), t)
		if err != nil {
			httpErr(w, 502, fmt.Sprintf("%s (%s): %s", s.Titel, t.Dir, friendly(err)))
			return
		}
		gesamt += g.summe()
		n += len(g.pakete)
		for _, p := range g.pakete {
			if groesseVon(filepath.Join(a.pakete, s.Ordner, t.Dir, filepath.FromSlash(aufPlatte(p.pfad)))) != p.n {
				offen += p.n
			}
		}
	}
	writeJSON(w, map[string]any{"titel": s.Titel, "ordner": s.Ordner, "groesse": gesamt, "laden": offen, "pakete": n, "frei": freeSpace(a.root)})
}

func (a *App) hPaketeLaden(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID, Ordner string }
	json.NewDecoder(r.Body).Decode(&in)
	antworte(w, a.ladePakete(r.Context(), in.ID, in.Ordner))
}

func (a *App) ladePakete(ctx context.Context, id, ordner string) error {
	s, err := a.pqWahl(ctx, id, ordner)
	if err != nil {
		return &httpFehler{502, friendly(err)}
	}
	return konflikt(a.jobs.start("Paketquelle: "+s.Titel, "pakete:"+s.Ordner, 0, func(ctx context.Context, set func(func(*job))) error {
		return a.spiegeln(ctx, s, set)
	}))
}

func (a *App) paketeLoeschen(ordner string) error {
	if !pqOrdnerRe.MatchString(ordner) {
		return errors.New("Unbekannte Paketquelle")
	}
	if a.jobs.active("pakete:" + ordner) {
		return errors.New("Diese Paketquelle wird gerade geladen. Brich das zuerst ab.")
	}
	if _, err := a.pqLesen(ordner); err != nil {
		return errors.New("Unbekannte Paketquelle")
	}
	return os.RemoveAll(filepath.Join(a.pakete, ordner))
}

// paketeHandler liefert die Quellen an apt, dnf, zypper und pacman aus, auch an andere Rechner im Netz.
func (a *App) paketeHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := sauber(strings.TrimPrefix(r.URL.Path, "/pakete/"))
		if !ok || slices.ContainsFunc(strings.Split(p, "/"), func(t string) bool { return strings.HasPrefix(t, ".") }) || strings.HasSuffix(p, ".part") {
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(filepath.Join(a.pakete, filepath.FromSlash(aufPlatte(p))))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil || !st.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		// Nie als Webseite ausliefern: Fremde Inhalte dürfen die Oberfläche nicht steuern.
		w.Header().Set("Content-Type", "application/octet-stream")
		http.ServeContent(w, r, path.Base(p), st.ModTime(), f)
	})
}

// ---- Einrichten auf dem Zielrechner ----

// einrichten erzeugt das Skript, das einen Linux-Rechner auf diese Quelle umstellt und wieder zurück.
func einrichten(s pqStand) string {
	art := s.Teile[0].Art
	b := &strings.Builder{}
	w := bufio.NewWriter(b)
	fmt.Fprintf(w, `#!/bin/sh
# NoahDrive: %s ohne Internet als Installationsquelle benutzen.
#   Vom Stick:      sudo sh einrichten.sh
#   Über das Netz:  sudo sh einrichten.sh http://ADRESSE:8480/pakete/%s
#   Rückgängig:     sudo sh einrichten.sh zurueck
set -e
SOLL=%q
TITEL=%q
MERK=/var/lib/noahdrive
[ "$(id -u)" = 0 ] || { echo "Bitte mit sudo starten: sudo sh einrichten.sh"; exit 1; }
`, s.Titel, s.Ordner, s.Codename, s.Titel)
	dirs, neu, frisch := "", "", ""
	switch art {
	case "apt":
		dirs, neu, frisch = "/etc/apt/sources.list /etc/apt/sources.list.d", "/etc/apt/sources.list.d/noahdrive.sources", "apt-get update"
	case "rpm":
		if s.ID == "opensuse" {
			dirs, neu, frisch = "/etc/zypp/repos.d", "/etc/zypp/repos.d/noahdrive.repo", "zypper --gpg-auto-import-keys refresh"
		} else {
			// Neuere Fedora-Ausgaben lesen zusätzlich /usr/share/dnf5/repos.d. Die zweite Datei schaltet das ab.
			dirs, neu, frisch = "/etc/yum.repos.d", "/etc/yum.repos.d/noahdrive.repo /etc/dnf/libdnf5.conf.d/99-noahdrive.conf", "dnf makecache --refresh"
		}
	case "pacman":
		dirs, neu, frisch = "/etc/pacman.d/mirrorlist", "/etc/pacman.d/mirrorlist", "pacman -Syy"
	}
	fmt.Fprintf(w, `zurueck() {
  [ -f "$MERK/quellen.tar" ] || { echo "Es ist nichts umgestellt."; return 0; }
  rm -f %s
  tar -xpf "$MERK/quellen.tar" -C /
  rm -f "$MERK/quellen.tar"
  if mountpoint -q "$MERK/quelle" 2>/dev/null; then umount "$MERK/quelle"; fi
}
if [ "$1" = zurueck ]; then zurueck; echo "Die alten Paketquellen gelten wieder."; exit 0; fi
`, neu)
	if art == "pacman" {
		fmt.Fprint(w, `ID=; [ -r /etc/os-release ] && . /etc/os-release
IST=$ID
`)
	} else if art == "rpm" {
		fmt.Fprint(w, `VERSION_ID=; [ -r /etc/os-release ] && . /etc/os-release
IST=$VERSION_ID
`)
	} else {
		fmt.Fprint(w, `VERSION_CODENAME=; UBUNTU_CODENAME=; [ -r /etc/os-release ] && . /etc/os-release
IST=$VERSION_CODENAME
`)
	}
	fmt.Fprintf(w, `if [ "$IST" != "$SOLL" ] && [ "$2" != trotzdem ]; then
  echo "Diese Quelle passt zu $SOLL, auf diesem Rechner läuft ${IST:-etwas anderes}. Ich ändere nichts."; exit 1
fi
[ "$(uname -m)" = x86_64 ] || { echo "Diese Quelle ist für Rechner mit Intel oder AMD (64 Bit)."; exit 1; }
mkdir -p "$MERK/quelle"
case "$1" in
  http://*|https://*) ORT=${1%%/} ;;
  *) # Der Umweg über einen festen Ort erspart Ärger mit Leerzeichen und Zugriffsrechten.
    HIER=$(cd "$(dirname "$0")" && pwd)
    [ -f "$HIER/%s" ] || { echo "Starte das Skript aus dem Ordner auf dem Stick oder nenne die Adresse."; exit 1; }
    mountpoint -q "$MERK/quelle" && umount "$MERK/quelle"
    mount --bind "$HIER" "$MERK/quelle"
    ORT=file://$MERK/quelle ;;
esac
if [ ! -f "$MERK/quellen.tar" ]; then
  VORHANDEN=
  for d in %s; do [ -e "$d" ] && VORHANDEN="$VORHANDEN ${d#/}"; done
  tar -cpf "$MERK/quellen.tar" -C / ${VORHANDEN:-etc/hostname}
fi
`, pqInfo, dirs)
	switch art {
	case "apt":
		fmt.Fprint(w, `rm -f /etc/apt/sources.list /etc/apt/sources.list.d/*.list /etc/apt/sources.list.d/*.sources
mkdir -p /etc/apt/sources.list.d
schluessel() { for k in "$@"; do [ -f "$k" ] && { echo "Signed-By: $k"; return 0; }; done; return 0; }
{
`)
		for _, t := range s.Teile {
			key := map[string]string{
				"debian":          "/usr/share/keyrings/debian-archive-keyring.pgp /usr/share/keyrings/debian-archive-keyring.gpg",
				"debian-security": "/usr/share/keyrings/debian-archive-keyring.pgp /usr/share/keyrings/debian-archive-keyring.gpg",
				"ubuntu":          "/usr/share/keyrings/ubuntu-archive-keyring.gpg",
				"mint":            "/usr/share/keyrings/linuxmint-keyring.gpg /etc/apt/trusted.gpg.d/linuxmint-keyring.gpg",
			}[t.Dir]
			fmt.Fprintf(w, `echo "Types: deb"; echo "URIs: $ORT/%s"; echo "Suites: %s"; echo "Components: %s"
echo "Architectures: amd64"; echo "Check-Valid-Until: no"; schluessel %s; echo
`, t.Dir, strings.Join(t.Suiten, " "), strings.Join(t.Komponenten, " "), key)
		}
		fmt.Fprintf(w, "} > %s\n", neu)
	case "rpm":
		ziel := strings.Fields(neu)
		fmt.Fprintf(w, "mkdir -p %s\nrm -f %s/*.repo\n", dirs, dirs)
		if len(ziel) > 1 {
			fmt.Fprintf(w, `if [ -d /etc/dnf/libdnf5.conf.d ]; then printf '[main]\nreposdir=%s\n' > %s; fi
KEY=/etc/pki/rpm-gpg/RPM-GPG-KEY-fedora-%s-x86_64
[ -f "$KEY" ] || KEY=/usr/share/pki/rpm-gpg/RPM-GPG-KEY-fedora-%s-x86_64
`, dirs, ziel[1], s.Codename, s.Codename)
		}
		fmt.Fprint(w, "{\n")
		for _, t := range s.Teile {
			key := ""
			if s.ID != "opensuse" {
				key = `echo "gpgkey=file://$KEY"`
			} else {
				key = `echo "autorefresh=0"`
			}
			fmt.Fprintf(w, `echo "[noahdrive-%s]"; echo "name=NoahDrive %s"; echo "baseurl=$ORT/%s/%s"; echo "enabled=1"; echo "gpgcheck=1"; %s; echo
`, t.Dir, t.Dir, t.Dir, t.Unter, key)
		}
		fmt.Fprintf(w, "} > %s\n", ziel[0])
	case "pacman":
		fmt.Fprintf(w, `if [ "${ORT#file:}" != "$ORT" ]; then
  # Auf dem Stick steht in Dateinamen %%3A statt eines Doppelpunkts. Verweise geben pacman die richtigen Namen.
  rm -rf "$MERK/arch"; cd "$MERK/quelle/arch"
  find . -type d | while read -r d; do mkdir -p "$MERK/arch/$d"; done
  find . -type f ! -name '*.part' | while read -r f; do ln -s "$MERK/quelle/arch/${f#./}" "$MERK/arch/$(echo "${f#./}" | sed 's/%%3A/:/g')"; done
  cd /; ORT=file://$MERK/arch
else ORT=$ORT/arch; fi
echo "Server = $ORT/\$repo/os/\$arch" > %s
`, neu)
	}
	fmt.Fprintf(w, `%s || { zurueck; echo "Das Einrichten hat nicht geklappt. Die alten Paketquellen gelten wieder."; exit 1; }
echo "Fertig. Programme kommen jetzt von $TITEL. Rückgängig machen: sudo sh einrichten.sh zurueck"
`, frisch)
	w.Flush()
	return b.String()
}

func stand(t time.Time) string { return t.Format("2006-01-02") }

// pqUpdates nennt Quellen, die älter als zwei Wochen sind.
func (a *App) pqUpdates() (out []updateItem) {
	for _, s := range a.paketquellen() {
		if s.Fertig && time.Since(s.Zeit) > 14*24*time.Hour {
			out = append(out, updateItem{Art: "pakete", Titel: "Paketquelle: " + s.Titel, Alt: s.Ordner, Datei: s.Ordner, Stand: stand(s.Zeit), Neu: stand(time.Now()), ID: s.Ordner})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Datei < out[j].Datei })
	return
}
