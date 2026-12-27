package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/bzip2"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"hash"
	"io"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"
)

// Verzeichnisse der Paketquellen lesen: apt (Debian, Ubuntu, Mint), rpm-md (Fedora, openSUSE)
// und pacman (Arch). Aus allen wird dieselbe einfache Liste: Pfad, Größe, Prüfsumme.

// pqDatei ist eine Datei der Quelle. Pfade gelten ab der Wurzel des Teils.
type pqDatei struct {
	pfad  string
	n     int64
	summe string // hex, SHA-256 oder SHA-512
}

// pqIndex ist der gelesene Stand eines Teils.
type pqIndex struct {
	verzeichnis []pqInhalt // Verzeichnisdateien, die schon geladen und geprüft sind
	pakete      []pqDatei
}

type pqInhalt struct {
	pfad string
	b    []byte
}

func neueSumme(s string) hash.Hash {
	if len(s) == 128 {
		return sha512.New()
	}
	return sha256.New()
}

func stimmt(b []byte, summe string) bool {
	h := neueSumme(summe)
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil)) == strings.ToLower(summe)
}

// sauber verhindert, dass ein Verzeichnis Dateien außerhalb des Zielordners anlegt.
func sauber(p string) (string, bool) {
	if p == "" || strings.ContainsAny(p, "\\\x00\n") || strings.HasPrefix(p, "/") {
		return "", false
	}
	c := path.Clean(p)
	return c, c != "." && c != ".." && !strings.HasPrefix(c, "../")
}

type fehlt struct{ code int }

func (f fehlt) Error() string { return fmt.Sprintf("Der Server antwortet mit Code %d", f.code) }

func istWeg(err error) bool {
	var f fehlt
	return errors.As(err, &f) && (f.code == 404 || f.code == 410)
}

// holeKlein lädt eine Verzeichnisdatei in den Speicher.
func holeKlein(ctx context.Context, u string) ([]byte, error) {
	var last error
	for i := range 3 {
		if i > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(i) * 2 * time.Second):
			}
		}
		b, err := func() ([]byte, error) {
			c, cancel := context.WithTimeout(ctx, 10*time.Minute)
			defer cancel()
			r, err := get(c, u, nil)
			if err != nil {
				return nil, err
			}
			defer r.Body.Close()
			if r.StatusCode != 200 {
				return nil, fehlt{r.StatusCode}
			}
			b, err := io.ReadAll(io.LimitReader(r.Body, 512<<20))
			if err == nil && r.ContentLength > 0 && int64(len(b)) != r.ContentLength {
				err = io.ErrUnexpectedEOF
			}
			return b, err
		}()
		if err == nil {
			return b, nil
		}
		if last = err; istWeg(err) || ctx.Err() != nil {
			break
		}
	}
	return nil, last
}

func auspacken(name string, b []byte) (io.Reader, error) {
	r := bytes.NewReader(b)
	switch path.Ext(name) {
	case ".xz":
		return xz.NewReader(bufio.NewReader(r))
	case ".gz":
		return gzip.NewReader(r)
	case ".bz2":
		return bzip2.NewReader(r), nil
	case ".zst":
		z, err := zstd.NewReader(r, zstd.WithDecoderMaxMemory(1<<30), zstd.WithDecoderMaxWindow(256<<20))
		if err != nil {
			return nil, err
		}
		return z.IOReadCloser(), nil
	}
	return r, nil
}

// ---- apt ----

var (
	releaseZeile = regexp.MustCompile(`^ ([0-9a-f]{64})\s+(\d+)\s+(\S+)$`)
	// Von jeder Verzeichnisdatei reichen die gepackten Fassungen. Übersetzungen nur für die Sprachen von NoahDrive.
	aptDatei = regexp.MustCompile(`^(binary-amd64/Packages\.(xz|gz)|binary-amd64/Release|i18n/Translation-(en|de|tr|ar|uk|fr|hi|zh|zh_CN|es)\.(xz|bz2|gz)|dep11/Components-amd64\.yml\.(xz|gz)|dep11/icons-(48x48|64x64)\.tar\.gz|cnf/Commands-amd64\.(xz|gz))$`)
	aptInst  = regexp.MustCompile(`^debian-installer/binary-amd64/(Packages\.(xz|gz)|Release)$`)
	kernelRe = regexp.MustCompile(`^(linux-.*?)-(\d+\.\d+)\.(\d+)-(\d+)(-.*)?$`)
)

type debPaket struct {
	name, quelle string // quelle: Suite, aus der es kommt
	pqDatei
}

func leseApt(ctx context.Context, basis string, t pqTeil) (pqIndex, error) {
	var x pqIndex
	var alle []debPaket
	for _, suite := range t.Suiten {
		d := "dists/" + suite + "/"
		release, err := holeKlein(ctx, basis+d+"Release")
		if err != nil {
			return x, err
		}
		x.verzeichnis = append(x.verzeichnis, pqInhalt{d + "Release", release})
		// Die Unterschriften prüft das Zielsystem mit seinem eigenen Schlüssel.
		for _, n := range []string{"InRelease", "Release.gpg"} {
			b, err := holeKlein(ctx, basis+d+n)
			if err != nil {
				if istWeg(err) {
					continue
				}
				return x, err
			}
			x.verzeichnis = append(x.verzeichnis, pqInhalt{d + n, b})
		}
		gefunden := map[string]bool{}
		for _, z := range strings.Split(string(release), "\n") {
			m := releaseZeile.FindStringSubmatch(strings.TrimRight(z, "\r"))
			if m == nil {
				continue
			}
			komp, rest := "", ""
			for _, k := range t.Komponenten {
				if r, ok := strings.CutPrefix(m[3], k+"/"); ok {
					komp, rest = k, r
				}
			}
			if komp == "" || !aptDatei.MatchString(rest) && !(t.Installer && aptInst.MatchString(rest)) {
				continue
			}
			b, err := holeKlein(ctx, basis+d+m[3])
			if istWeg(err) && !strings.Contains(rest, "/Packages.") {
				continue // manche Spiegel führen Dateien auf, die es nicht gibt
			}
			if err != nil {
				return x, err
			}
			if !stimmt(b, m[1]) {
				return x, errMitten
			}
			x.verzeichnis = append(x.verzeichnis, pqInhalt{d + m[3], b}, pqInhalt{d + path.Dir(m[3]) + "/by-hash/SHA256/" + m[1], b})
			stamm := komp + "/" + path.Dir(rest)
			if !strings.Contains(rest, "/Packages.") || gefunden[stamm] {
				continue
			}
			gefunden[stamm] = true
			r, err := auspacken(m[3], b)
			if err != nil {
				return x, err
			}
			if alle, err = lesePackages(r, suite, alle); err != nil {
				return x, err
			}
		}
		for _, k := range t.Komponenten {
			if !gefunden[k+"/binary-amd64"] {
				return x, fmt.Errorf("Der Bereich „%s“ fehlt in der Quelle %s", k, suite)
			}
		}
	}
	x.pakete = ohneAlteKernel(alle)
	return x, nil
}

func lesePackages(r io.Reader, suite string, out []debPaket) ([]debPaket, error) {
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 1<<20), 32<<20)
	p := debPaket{quelle: suite}
	ende := func() error {
		if p.pfad == "" {
			return nil
		}
		c, ok := sauber(p.pfad)
		if !ok || len(p.summe) != 64 || p.n <= 0 {
			return errors.New("Das Paketverzeichnis hat ein unerwartetes Format")
		}
		p.pfad = c
		out = append(out, p)
		return nil
	}
	for s.Scan() {
		z := s.Text()
		if z == "" {
			if err := ende(); err != nil {
				return out, err
			}
			p = debPaket{quelle: suite}
			continue
		}
		k, v, ok := strings.Cut(z, ": ")
		if !ok {
			continue
		}
		switch k {
		case "Package":
			p.name = v
		case "Filename":
			p.pfad = v
		case "Size":
			p.n, _ = strconv.ParseInt(v, 10, 64)
		case "SHA256":
			p.summe = v
		}
	}
	if err := s.Err(); err != nil {
		return out, err
	}
	return out, ende()
}

// ohneAlteKernel entfernt doppelte Einträge und überholte Kernel. Ubuntu hebt in seinen
// Aktualisierungen jede Kernelfassung auf; das wäre ein Drittel der ganzen Quelle. Je
// Kernelreihe und Ausführung bleibt die neueste, auf die auch die Sammelpakete verweisen.
func ohneAlteKernel(l []debPaket) []pqDatei {
	type fassung struct{ a, b int }
	neueste := map[string]fassung{}
	lies := func(p debPaket) (string, fassung, bool) {
		m := kernelRe.FindStringSubmatch(p.name)
		if m == nil {
			return "", fassung{}, false
		}
		a, _ := strconv.Atoi(m[3])
		b, _ := strconv.Atoi(m[4])
		return m[1] + "|" + m[2] + "|" + m[5], fassung{a, b}, true
	}
	groesser := func(x, y fassung) bool { return x.a > y.a || x.a == y.a && x.b > y.b }
	for _, p := range l {
		if k, f, ok := lies(p); ok {
			if n, da := neueste[k]; !da || groesser(f, n) {
				neueste[k] = f
			}
		}
	}
	da := map[string]bool{}
	out := []pqDatei{}
	for _, p := range l {
		if k, f, ok := lies(p); ok && f != neueste[k] && strings.Contains(p.quelle, "-") {
			continue
		}
		if !da[p.pfad] {
			da[p.pfad] = true
			out = append(out, p.pqDatei)
		}
	}
	return out
}

// ---- rpm-md ----

type rpmSumme struct {
	Art  string `xml:"type,attr"`
	Wert string `xml:",chardata"`
}

type rpmOrt struct {
	Href string `xml:"href,attr"`
}

func leseRpm(ctx context.Context, basis, unter string) (pqIndex, error) {
	var x pqIndex
	b, err := holeKlein(ctx, basis+unter+"repodata/repomd.xml")
	if err != nil {
		return x, err
	}
	var md struct {
		Data []struct {
			Art      string   `xml:"type,attr"`
			Checksum rpmSumme `xml:"checksum"`
			Location rpmOrt   `xml:"location"`
		} `xml:"data"`
	}
	if err := xml.Unmarshal(b, &md); err != nil {
		return x, errors.New("Das Paketverzeichnis hat ein unerwartetes Format")
	}
	x.verzeichnis = append(x.verzeichnis, pqInhalt{unter + "repodata/repomd.xml", b})
	for _, n := range []string{"repodata/repomd.xml.asc", "repodata/repomd.xml.key"} {
		if b, err := holeKlein(ctx, basis+unter+n); err == nil {
			x.verzeichnis = append(x.verzeichnis, pqInhalt{unter + n, b})
		} else if !istWeg(err) {
			return x, err
		}
	}
	primary := false
	for _, d := range md.Data {
		if strings.HasSuffix(d.Art, "_db") {
			continue // alte Zweitfassung, die heute niemand mehr liest
		}
		p, ok := sauber(unter + d.Location.Href)
		if !ok || len(d.Checksum.Wert) != 64 && len(d.Checksum.Wert) != 128 {
			return x, errors.New("Das Paketverzeichnis hat ein unerwartetes Format")
		}
		b, err := holeKlein(ctx, basis+pqURL(p))
		if istWeg(err) {
			return x, errMitten
		}
		if err != nil {
			return x, err
		}
		if !stimmt(b, d.Checksum.Wert) {
			return x, errMitten
		}
		x.verzeichnis = append(x.verzeichnis, pqInhalt{p, b})
		if d.Art == "primary" {
			primary = true
			r, err := auspacken(p, b)
			if err != nil {
				return x, err
			}
			if x.pakete, err = lesePrimary(r, unter); err != nil {
				return x, err
			}
		}
	}
	if !primary {
		return x, errors.New("In der Quelle fehlt die Paketliste")
	}
	return x, nil
}

// lesePrimary: openSUSE verweist mit ../noarch/ aus dem Unterordner heraus, deshalb zählt der ganze Weg.
func lesePrimary(r io.Reader, unter string) ([]pqDatei, error) {
	out, da := []pqDatei{}, map[string]bool{}
	d := xml.NewDecoder(bufio.NewReaderSize(r, 1<<20))
	for {
		t, err := d.Token()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		s, ok := t.(xml.StartElement)
		if !ok || s.Name.Local != "package" {
			continue
		}
		var p struct {
			Checksum rpmSumme `xml:"checksum"`
			Size     struct {
				Package int64 `xml:"package,attr"`
			} `xml:"size"`
			Location rpmOrt `xml:"location"`
		}
		if err := d.DecodeElement(&p, &s); err != nil {
			return nil, err
		}
		c, ok := sauber(unter + p.Location.Href)
		if !ok || p.Size.Package <= 0 || len(p.Checksum.Wert) != 64 && len(p.Checksum.Wert) != 128 {
			return nil, errors.New("Das Paketverzeichnis hat ein unerwartetes Format")
		}
		if !da[c] {
			da[c] = true
			out = append(out, pqDatei{c, p.Size.Package, p.Checksum.Wert})
		}
	}
}

// ---- pacman ----

func lesePacman(ctx context.Context, basis string, t pqTeil) (pqIndex, error) {
	var x pqIndex
	for _, k := range t.Komponenten {
		d := k + "/os/x86_64/"
		b, err := holeKlein(ctx, basis+d+k+".db")
		if err != nil {
			return x, err
		}
		x.verzeichnis = append(x.verzeichnis, pqInhalt{d + k + ".db", b})
		if s, err := holeKlein(ctx, basis+d+k+".db.sig"); err == nil {
			x.verzeichnis = append(x.verzeichnis, pqInhalt{d + k + ".db.sig", s})
		} else if !istWeg(err) {
			return x, err
		}
		l, sig, err := leseDB(b, d)
		if err != nil {
			return x, err
		}
		x.pakete = append(x.pakete, l...)
		x.verzeichnis = append(x.verzeichnis, sig...)
	}
	return x, nil
}

// leseDB liefert die Pakete und ihre Unterschriften. pacman verlangt neben jedem Paket
// eine .sig-Datei. Ihr Inhalt steht schon im Verzeichnis und muss nicht einzeln geladen werden.
func leseDB(b []byte, dir string) ([]pqDatei, []pqInhalt, error) {
	name := ".gz"
	switch {
	case bytes.HasPrefix(b, []byte{0x28, 0xb5, 0x2f, 0xfd}):
		name = ".zst"
	case bytes.HasPrefix(b, []byte{0xfd, '7', 'z'}):
		name = ".xz"
	}
	r, err := auspacken(name, b)
	if err != nil {
		return nil, nil, err
	}
	out, sig := []pqDatei{}, []pqInhalt{}
	for tr := tar.NewReader(r); ; {
		h, err := tr.Next()
		if err == io.EOF {
			return out, sig, nil
		}
		if err != nil {
			return nil, nil, err
		}
		if path.Base(h.Name) != "desc" {
			continue
		}
		desc, err := io.ReadAll(io.LimitReader(tr, 4<<20))
		if err != nil {
			return nil, nil, err
		}
		f := map[string]string{}
		z := strings.Split(string(desc), "\n")
		for i := 0; i+1 < len(z); i++ {
			if strings.HasPrefix(z[i], "%") && strings.HasSuffix(z[i], "%") {
				f[z[i]] = z[i+1]
			}
		}
		n, _ := strconv.ParseInt(f["%CSIZE%"], 10, 64)
		c, ok := sauber(f["%FILENAME%"])
		if !ok || strings.Contains(c, "/") || n <= 0 || len(f["%SHA256SUM%"]) != 64 {
			return nil, nil, errors.New("Das Paketverzeichnis hat ein unerwartetes Format")
		}
		out = append(out, pqDatei{dir + c, n, f["%SHA256SUM%"]})
		if u, err := base64.StdEncoding.DecodeString(f["%PGPSIG%"]); err == nil && len(u) > 0 {
			sig = append(sig, pqInhalt{dir + c + ".sig", u})
		}
	}
}
