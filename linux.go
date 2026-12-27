package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Installationsmedien für Linux. Welche Fassung aktuell ist, steht nicht im Programm, sondern
// wird beim Anbieter nachgesehen: Der Stick kann Jahre alt sein.

type linuxSystem struct {
	ID, Titel, Text string
	live            bool     // startet ohne Installation vom Stick
	basis           []string // Verzeichnisse, das bevorzugte zuerst
	versionen       bool     // Unterverzeichnis je Version
	lts             bool     // nur Ubuntu-Fassungen mit langer Pflege (gerades Jahr, April)
	unter           string   // Verzeichnis unterhalb der Version
	summen          string
	muster          *regexp.Regexp
}

var linuxSysteme = []linuxSystem{
	{ID: "mint", live: true, Titel: "Linux Mint", Text: "Leicht für Umsteiger von Windows. Die beste Wahl, wenn du unsicher bist.",
		basis: []string{"https://ftp.fau.de/mint/iso/stable/", "https://mirrors.edge.kernel.org/linuxmint/stable/"}, versionen: true, summen: "sha256sum.txt",
		muster: regexp.MustCompile(`^linuxmint-[\d.]+-cinnamon-64bit\.iso$`)},
	{ID: "mint-xfce", live: true, Titel: "Linux Mint Xfce", Text: "Die sparsame Ausgabe für ältere Rechner.",
		basis: []string{"https://ftp.fau.de/mint/iso/stable/", "https://mirrors.edge.kernel.org/linuxmint/stable/"}, versionen: true, summen: "sha256sum.txt",
		muster: regexp.MustCompile(`^linuxmint-[\d.]+-xfce-64bit\.iso$`)},
	{ID: "ubuntu", live: true, Titel: "Ubuntu Desktop", Text: "Weit verbreitet, mehrere Jahre Aktualisierungen. Für neuere Rechner.",
		basis: []string{"https://releases.ubuntu.com/"}, versionen: true, lts: true, summen: "SHA256SUMS",
		muster: regexp.MustCompile(`^ubuntu-[\d.]+-desktop-amd64\.iso$`)},
	{ID: "lubuntu", live: true, Titel: "Lubuntu", Text: "Ubuntu mit sparsamer Oberfläche.",
		basis: []string{"https://cdimage.ubuntu.com/lubuntu/releases/"}, versionen: true, lts: true, unter: "release/", summen: "SHA256SUMS",
		muster: regexp.MustCompile(`^lubuntu-[\d.]+-desktop-amd64\.iso$`)},
	{ID: "debian-live", live: true, Titel: "Debian mit Xfce", Text: "Sehr beständig. Lässt sich auch ohne Internet installieren.",
		basis: []string{"https://cdimage.debian.org/debian-cd/current-live/amd64/iso-hybrid/", "https://ftp.fau.de/debian-cd/current-live/amd64/iso-hybrid/"}, summen: "SHA256SUMS",
		muster: regexp.MustCompile(`^debian-live-[\d.]+-amd64-xfce\.iso$`)},
	{ID: "fedora", live: true, Titel: "Fedora Workstation", Text: "Sehr aktuelle Programme, gut für neue Geräte. Braucht jedes Jahr eine neue Ausgabe.",
		basis: []string{"https://ftp.fau.de/fedora/linux/releases/", "https://dl.fedoraproject.org/pub/fedora/linux/releases/"}, versionen: true, unter: "Workstation/x86_64/iso/",
		muster: regexp.MustCompile(`^Fedora-Workstation-Live-[\d.-]+x86_64\.iso$`)},
	{ID: "debian-netz", Titel: "Debian, kleine Ausgabe", Text: "Nur der Installer. Alles Weitere holt er bei der Installation aus dem Internet oder aus der Debian-Paketquelle von NoahDrive.",
		basis: []string{"https://cdimage.debian.org/debian-cd/current/amd64/iso-cd/", "https://ftp.fau.de/debian-cd/current/amd64/iso-cd/"}, summen: "SHA256SUMS",
		muster: regexp.MustCompile(`^debian-[\d.]+-amd64-netinst\.iso$`)},
	{ID: "arch", Titel: "Arch Linux", Text: "Für Erfahrene. Startet in eine Textkonsole, von dort installierst du von Hand. Braucht Internet oder die Paketquelle auf dem Stick.",
		basis: []string{"https://ftp.fau.de/archlinux/iso/latest/", "https://geo.mirror.pkgbuild.com/iso/latest/"}, summen: "sha256sums.txt",
		muster: regexp.MustCompile(`^archlinux-\d{4}\.\d\d\.\d\d-x86_64\.iso$`)},
}

type linuxImage struct {
	ID      string `json:"id"`
	Titel   string `json:"titel"`
	Text    string `json:"text"`
	Live    bool   `json:"live"`
	Datei   string `json:"datei"`
	Groesse int64  `json:"groesse"`
	Quelle  string `json:"quelle"`
	Da      bool   `json:"da"`
	Alt     string `json:"alt,omitempty"` // ältere Fassung auf dem Stick
	Fehler  string `json:"fehler,omitempty"`
	url     string
	sum     string
	stand   time.Time
}

var (
	hrefVersion = regexp.MustCompile(`href="(?:\./)?(\d+(?:\.\d+)*)/"`)
	sumBSD      = regexp.MustCompile(`(?m)^SHA256 \((\S+)\) = ([0-9a-fA-F]{64})\s*$`) // so schreibt Fedora seine Prüfsummen
	summenListe = regexp.MustCompile(`href="([A-Za-z0-9._-]+-CHECKSUM)"`)
	sumLine     = regexp.MustCompile(`(?m)^([0-9a-fA-F]{64})\s+\*?(?:\./)?(\S+)\s*$`)
	verRe       = regexp.MustCompile(`\d+(?:\.\d+)*`)
	numRe       = regexp.MustCompile(`\d+`)
	ltsRe       = regexp.MustCompile(`^(\d\d)\.04$`)
	linuxMu     sync.Mutex
	linuxCache  = map[string]linuxImage{}
)

// neuer vergleicht die Versionen in zwei Namen: 22.10 ist neuer als 22.9.
func neuer(a, b string) bool {
	x, y := numRe.FindAllString(verRe.FindString(a), -1), numRe.FindAllString(verRe.FindString(b), -1)
	for i := 0; i < len(x) && i < len(y); i++ {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			return m > n
		}
	}
	return len(x) > len(y)
}

func fetchText(ctx context.Context, u string) (string, error) {
	r, err := get(ctx, u, nil)
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return "", fmt.Errorf("Der Server antwortet mit Code %d", r.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	return string(b), err
}

// pick sucht in einer Prüfsummenliste die neueste passende Datei.
func pick(list string, muster *regexp.Regexp) (file, sum string) {
	list = sumBSD.ReplaceAllString(list, "$2  $1")
	for _, m := range sumLine.FindAllStringSubmatch(list, -1) {
		if muster.MatchString(m[2]) && (file == "" || neuer(m[2], file)) {
			file, sum = m[2], strings.ToLower(m[1])
		}
	}
	return
}

func versionsIn(page string, lts bool) []string {
	var out []string
	for _, m := range hrefVersion.FindAllStringSubmatch(page, -1) {
		if lts {
			y := ltsRe.FindStringSubmatch(m[1])
			if y == nil {
				continue
			}
			if n, _ := strconv.Atoi(y[1]); n%2 != 0 {
				continue
			}
		}
		if !contains(out, m[1]) {
			out = append(out, m[1])
		}
	}
	sort.Slice(out, func(i, j int) bool { return neuer(out[i], out[j]) })
	return out
}

// resolve ermittelt Datei, Adresse und Prüfsumme der aktuellen Fassung.
func (s linuxSystem) resolve(ctx context.Context) (linuxImage, error) {
	linuxMu.Lock()
	c, ok := linuxCache[s.ID]
	linuxMu.Unlock()
	if ok && time.Since(c.stand) < time.Hour {
		return c, nil
	}
	var last error
	for _, b := range s.basis {
		dirs := []string{b}
		if s.versionen {
			page, err := fetchText(ctx, b)
			if err != nil {
				last = err
				continue
			}
			dirs = nil
			for _, v := range versionsIn(page, s.lts) {
				dirs = append(dirs, b+v+"/"+s.unter)
			}
		}
		for i, d := range dirs {
			if i > 3 {
				break
			}
			summen := s.summen
			if summen == "" { // der Name der Liste enthält die Version, also im Verzeichnis nachsehen
				page, err := fetchText(ctx, d)
				m := summenListe.FindStringSubmatch(page)
				if err != nil || m == nil {
					last = err
					continue
				}
				summen = m[1]
			}
			list, err := fetchText(ctx, d+summen)
			if err != nil {
				last = err
				continue
			}
			file, sum := pick(list, s.muster)
			if file == "" {
				continue // etwa eine angekündigte Fassung, die noch nicht erschienen ist
			}
			x := linuxImage{ID: s.ID, Titel: s.Titel, Text: s.Text, Live: s.live, Datei: file, url: d + file, sum: sum, stand: time.Now()}
			if u, err := url.Parse(d); err == nil {
				x.Quelle = u.Host
			}
			if x.Groesse, err = remoteSize(ctx, x.url); err != nil {
				last = err
				continue
			}
			linuxMu.Lock()
			linuxCache[s.ID] = x
			linuxMu.Unlock()
			return x, nil
		}
	}
	if last == nil {
		last = errors.New("Beim Anbieter ist keine passende Datei zu finden. Vielleicht hat er seine Seite umgebaut.")
	}
	return linuxImage{ID: s.ID, Titel: s.Titel, Text: s.Text, Live: s.live}, last
}

func remoteSize(ctx context.Context, u string) (int64, error) {
	r, err := get(ctx, u, map[string]string{"Range": "bytes=0-0"})
	if err != nil {
		return 0, err
	}
	defer r.Body.Close()
	if r.StatusCode == 206 {
		cr := r.Header.Get("Content-Range")
		if n, err := strconv.ParseInt(cr[strings.LastIndexByte(cr, '/')+1:], 10, 64); err == nil {
			return n, nil
		}
	}
	if r.StatusCode == 200 && r.ContentLength > 0 {
		return r.ContentLength, nil
	}
	return 0, fmt.Errorf("Der Server antwortet mit Code %d", r.StatusCode)
}

// images nennt die Abbilder auf dem Stick, auch selbst hineinkopierte.
func (a *App) images() []fileInfo {
	return append(listDir(a.abbilder, ".iso"), listDir(a.abbilder, ".img")...)
}

func (a *App) linuxList(ctx context.Context) []linuxImage {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	out := make([]linuxImage, len(linuxSysteme))
	var wg sync.WaitGroup
	for i, s := range linuxSysteme {
		wg.Add(1)
		go func() {
			defer wg.Done()
			x, err := s.resolve(ctx)
			if err != nil {
				x.Fehler = friendly(err)
			}
			out[i] = x
		}()
	}
	wg.Wait()
	have := a.images()
	for i, s := range linuxSysteme {
		for _, f := range have {
			if !s.muster.MatchString(f.Name) {
				continue
			}
			if f.Name == out[i].Datei {
				out[i].Da = true
			} else if out[i].Datei != "" && neuer(out[i].Datei, f.Name) {
				out[i].Alt = f.Name
			}
		}
	}
	return out
}

func (a *App) hLinux(w http.ResponseWriter, r *http.Request) {
	if !isLocal(r) {
		httpErr(w, 403, "Nur am Gerät mit dem Stick möglich")
		return
	}
	writeJSON(w, a.linuxList(r.Context()))
}

func (a *App) hLinuxDownload(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID, Ersetzt string }
	json.NewDecoder(r.Body).Decode(&in)
	for _, s := range linuxSysteme {
		if s.ID != in.ID {
			continue
		}
		x, err := s.resolve(r.Context())
		if err != nil {
			httpErr(w, 502, friendly(err))
			return
		}
		dst := filepath.Join(a.abbilder, x.Datei)
		if _, err := os.Stat(dst); err == nil {
			httpErr(w, 409, "Dieses Image ist schon auf dem Stick")
			return
		}
		if err := a.space(x.Groesse - partSize(dst)); err != nil {
			httpErr(w, 409, err.Error())
			return
		}
		err = a.jobs.start(x.Titel, x.Datei, x.Groesse, func(ctx context.Context, set func(func(*job))) error {
			if err := a.space(x.Groesse - partSize(dst)); err != nil {
				return err
			}
			// Die Prüfsumme bleibt neben dem Image liegen: Beim Schreiben fällt so auch auf, wenn der Stick altert.
			if err := os.WriteFile(dst+".sha256", []byte(x.sum+"  "+x.Datei+"\n"), 0o644); err != nil {
				return fmt.Errorf("Auf den Stick kann nicht geschrieben werden: %w", err)
			}
			if err := fetchVerified(ctx, []string{x.url}, x.sum, x.Groesse, dst, set); err != nil {
				return err
			}
			if in.Ersetzt == filepath.Base(in.Ersetzt) && s.muster.MatchString(in.Ersetzt) && neuer(x.Datei, in.Ersetzt) {
				os.Remove(filepath.Join(a.abbilder, in.Ersetzt))
				os.Remove(filepath.Join(a.abbilder, in.Ersetzt+".sha256"))
			}
			return nil
		})
		if err != nil {
			httpErr(w, 409, err.Error())
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
		return
	}
	httpErr(w, 404, "Unbekanntes System")
}

// storedSum liest die beim Laden abgelegte Prüfsumme.
func storedSum(p string) string {
	b, err := os.ReadFile(p + ".sha256")
	if err != nil {
		return ""
	}
	if m := sumLine.FindStringSubmatch(string(b)); m != nil {
		return strings.ToLower(m[1])
	}
	return ""
}
