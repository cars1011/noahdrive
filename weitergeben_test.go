package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func wTestApp(t *testing.T) *App {
	r := t.TempDir()
	in := filepath.Join(r, "Inhalte")
	a := &App{root: r, archive: filepath.Join(in, "Archive"), karten: filepath.Join(in, "Karten"), dateien: filepath.Join(in, "Dateien"),
		modelle: filepath.Join(in, "KI-Modelle"), abbilder: filepath.Join(in, "Linux"), anleitungen: filepath.Join(in, "Anleitungen"),
		pakete: filepath.Join(in, "Paketquellen"), index: filepath.Join(in, "Index"), zims: map[string]*Zim{}, broken: map[string]string{}, stamps: map[string]string{}}
	for _, d := range []string{a.archive, a.karten, a.dateien, a.modelle, a.abbilder, a.anleitungen, a.pakete, a.index} {
		os.MkdirAll(d, 0o755)
	}
	return a
}

func lege(t *testing.T, p string, b []byte) {
	t.Helper()
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func wQuelle(t *testing.T) *App {
	a := wTestApp(t)
	in := a.inhalte()
	gross := bytes.Repeat([]byte("NoahDrive "), 2*wBlock/10+77)
	lege(t, filepath.Join(a.karten, "Bayern.pmtiles"), gross)
	lege(t, filepath.Join(a.abbilder, "mint.iso"), []byte("iso"))
	lege(t, filepath.Join(a.abbilder, "mint.iso.sha256"), []byte("summe"))
	lege(t, filepath.Join(a.dateien, "Arztbrief.txt"), []byte("privat"))
	lege(t, filepath.Join(a.dateien, ".geheim", "x.txt"), []byte("geheim"))
	lege(t, filepath.Join(a.dateien, "Ratgeber", "BBK Checklisten.pdf"), []byte("bbk"))
	lege(t, filepath.Join(a.dateien, "Ratgeber", freieHandbuecher[0]), []byte("fm"))
	for _, n := range []string{"zugang.json", "lesezeichen.json", "einstellungen.json", "Index/pdf-text.json"} {
		lege(t, filepath.Join(in, n), []byte("{}"))
	}
	lege(t, filepath.Join(a.root, "Programm", "linux-x64"), []byte("programm"))
	lege(t, filepath.Join(a.root, "Lizenzen", "GPL.txt"), []byte("gpl"))
	lege(t, filepath.Join(a.root, "Start Linux.sh"), []byte("#!"))
	return a
}

func TestWeitergebbar(t *testing.T) {
	for p, soll := range map[string]bool{
		"Karten/Bayern.pmtiles": true, "Dateien/Notfall/a.pdf": true, "Paketquellen/arch/core/x.pkg": true,
		"zugang.json": false, "Archive": false, "Archive/../zugang.json": false, "../x": false, "/etc/passwd": false, "Index/pdf-text.json": false,
		"Dateien/.geheim/x": false, "Dateien//x": false, `Dateien\..\zugang.json`: false, "Archive/x.zim.part": false,
		"Dateien/Ratgeber/BBK Checklisten.pdf": false, "Dateien/Ratgeber/bbk checklisten.PDF": false, "": false,
	} {
		if weitergebbar(p) != soll {
			t.Errorf("%q: %v", p, !soll)
		}
	}
	if s := sichererName("a:b/c. /d?.txt"); s != "a_b/c_/d_.txt" {
		t.Error(s)
	}
}

func TestStickKopie(t *testing.T) {
	a, ziel := wQuelle(t), filepath.Join(t.TempDir(), "NoahDrive")
	var ids []string
	for _, p := range a.weitergabe() {
		if !p.Privat {
			ids = append(ids, p.ID) // auch das gesperrte Heft, das darf nichts bewirken
		}
	}
	kopiere := func(ctx context.Context, auswahl []string) error {
		l, _, err := a.plane(ziel, auswahl)
		if err != nil {
			t.Fatal(err)
		}
		return kopiereAlles(ctx, ziel, l, func(f func(*job)) { f(&job{}) })
	}
	ctx, halt := context.WithCancel(context.Background())
	halt()
	if kopiere(ctx, ids) == nil {
		t.Fatal("Abbruch wirkt nicht")
	}
	if err := kopiere(context.Background(), ids); err != nil {
		t.Fatal(err)
	}
	var da []string
	filepath.WalkDir(ziel, func(p string, d os.DirEntry, err error) error {
		if !d.IsDir() {
			r, _ := filepath.Rel(ziel, p)
			da = append(da, filepath.ToSlash(r))
		}
		return nil
	})
	slices.Sort(da)
	soll := []string{"Inhalte/Dateien/Ratgeber/" + freieHandbuecher[0], "Inhalte/Karten/Bayern.pmtiles", "Inhalte/Linux/mint.iso", "Inhalte/Linux/mint.iso.sha256", "Lizenzen/GPL.txt", "Programm/linux-x64", "Start Linux.sh"}
	if !slices.Equal(da, soll) {
		t.Fatalf("%q", da)
	}
	x, _ := os.ReadFile(filepath.Join(a.karten, "Bayern.pmtiles"))
	y, _ := os.ReadFile(filepath.Join(ziel, "Inhalte/Karten/Bayern.pmtiles"))
	if !bytes.Equal(x, y) {
		t.Fatal("Inhalt verschieden")
	}
	if st, _ := os.Stat(filepath.Join(ziel, "Programm/linux-x64")); st.Mode()&0o100 == 0 {
		t.Error("nicht ausführbar")
	}
	// Eigene Dateien nur auf Wunsch, und die des Empfängers bleiben.
	lege(t, filepath.Join(ziel, "Inhalte/Dateien/Arztbrief.txt"), []byte("vom Empfänger"))
	if err := kopiere(context.Background(), []string{"Dateien"}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(ziel, "Inhalte/Dateien/Arztbrief.txt")); string(b) != "vom Empfänger" {
		t.Error("überschrieben")
	}
	if l, _, _ := a.plane(ziel, ids); len(l) != 4 {
		t.Errorf("beim zweiten Mal %d statt nur der Programmdateien", len(l))
	}
}

func TestStickUebernahme(t *testing.T) {
	q, z := wQuelle(t), wTestApp(t)
	q.port = 8480
	m := http.NewServeMux()
	bloecke, stoerung := 0, 0
	m.HandleFunc("/api/weitergabe", q.hWeitergabe)
	m.HandleFunc("/weitergabe/block", func(w http.ResponseWriter, r *http.Request) {
		if bloecke++; bloecke == stoerung { // ein verfälschter Block
			w.Header().Set("X-Pruefsumme", "00")
			w.Write([]byte("Müll"))
			return
		}
		q.hBlock(w, r)
	})
	m.HandleFunc("/weitergabe/NoahDrive.zip", q.hStickPaket)
	s := httptest.NewServer(m)
	defer s.Close()
	l, err := z.angebot(context.Background(), s.URL)
	if err != nil {
		t.Fatal(err)
	}
	hole := func(ctx context.Context, id string) error {
		i := slices.IndexFunc(l, func(p posten) bool { return p.ID == id })
		if i < 0 {
			t.Fatalf("%s fehlt in %v", id, l)
		}
		return z.uebernimm(ctx, s.URL, l[i], func(f func(*job)) { f(&job{}) })
	}
	karte := "Karten/Bayern.pmtiles"
	voll := filepath.Join(z.karten, "Bayern.pmtiles")
	st, _ := os.Stat(filepath.Join(q.karten, "Bayern.pmtiles"))
	halb := voll + "." + strconv.FormatInt(st.ModTime().Unix(), 16) + ".part"
	x, _ := os.ReadFile(filepath.Join(q.karten, "Bayern.pmtiles"))
	lege(t, halb, x[:wBlock+5]) // hier brach der letzte Versuch ab
	lege(t, voll+".1.part", []byte("alt"))
	stoerung = 1
	if err := hole(context.Background(), karte); err != nil {
		t.Fatal(err)
	}
	if bloecke != 3 { // einer war fertig, zwei fehlen, einer davon kam erst falsch an
		t.Errorf("%d Blöcke", bloecke)
	}
	y, _ := os.ReadFile(voll)
	if rest, _ := filepath.Glob(filepath.Join(z.karten, "*.part")); !bytes.Equal(x, y) || len(rest) > 0 {
		t.Error("falscher Inhalt oder Reste", rest)
	}
	if err := hole(context.Background(), "Dateien"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(z.dateien, "Ratgeber", "BBK Checklisten.pdf")); err == nil {
		t.Error("geschütztes Heft übertragen")
	}
	// Die Quelle ändert sich während der Übertragung.
	if _, err := holeBlock(context.Background(), s.URL, teil{karte, st.Size(), st.ModTime().Unix() - 9}, 0); err == nil || !strings.Contains(err.Error(), "ersetzt") {
		t.Error(err)
	}
	for _, p := range []string{"zugang.json", "Dateien/../zugang.json", "Dateien/Ratgeber/BBK Checklisten.pdf", "Index/pdf-text.json"} {
		r, _ := http.Get(s.URL + "/weitergabe/block?nr=0&stand=0&pfad=" + strings.ReplaceAll(p, " ", "%20"))
		if r.StatusCode != 404 {
			t.Error(p, r.StatusCode)
		}
	}
	// Das Paket trägt die Adresse in sich.
	r, _ := http.Get(s.URL + "/weitergabe/NoahDrive.zip")
	b, _ := io.ReadAll(r.Body)
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	gefunden := false
	for _, f := range zr.File {
		if f.Name == "NoahDrive/Inhalte/"+herkunft {
			d, _ := f.Open()
			var h struct{ Adresse string }
			json.NewDecoder(d).Decode(&h)
			gefunden = strings.HasPrefix(h.Adresse, "http://")
		}
		if f.Name == "NoahDrive/Programm/linux-x64" && f.Mode()&0o111 == 0 {
			t.Error("im Paket nicht ausführbar")
		}
	}
	if !gefunden {
		t.Error("Adresse fehlt")
	}
}

func TestMounts(t *testing.T) {
	l := leseMounts("/dev/sda2 / ext4 rw 0 0\n/dev/sdb1 /media/k/MEIN\\040STICK exfat rw,nosuid 0 0\n/dev/sdc1 /run/media/k/ZU vfat ro 0 0\ntmpfs /mnt/x tmpfs rw 0 0\n/dev/sdd1 /mnt/noah exfat rw 0 0\n", func(p string) bool { return p == "/mnt/noah" })
	if len(l) != 1 || l[0].Pfad != "/media/k/MEIN STICK" {
		t.Error(l)
	}
	for in, soll := range map[string]string{"pi:8480": "http://pi:8480", " 192.168.1.2 ": "http://192.168.1.2:8480", "https://noah.example/#/x": "https://noah.example", "http://pi:9/#/stick": "http://pi:9", "ftp://x": "", "": ""} {
		if g, _ := nachbarAdresse(in); g != soll {
			t.Errorf("%q: %q", in, g)
		}
	}
}
