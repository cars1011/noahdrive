package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/encoding/mvt"
	"github.com/paulmach/orb/geojson"
	"github.com/paulmach/orb/maptile"
	"github.com/protomaps/go-pmtiles/pmtiles"
)

// testMap baut eine kleine PMTiles-Karte mit Orten und Landfläche (Zoom 0 bis 11 rund um zwei Punkte).
func testMap(t testing.TB, file string) {
	t.Helper()
	towns := []struct {
		n    string
		p    orb.Point
		rank int
	}{{"München", orb.Point{11.575, 48.137}, 12}, {"Dachau", orb.Point{11.434, 48.26}, 8}, {"Hamburg", orb.Point{9.993, 53.551}, 12}}
	var data bytes.Buffer
	var entries []pmtiles.EntryV3
	for z := uint32(0); z <= 11; z++ {
		seen := map[maptile.Tile]bool{}
		var tiles []maptile.Tile
		for _, x := range towns {
			c := maptile.At(x.p, maptile.Zoom(z))
			if !seen[c] {
				seen[c] = true
				tiles = append(tiles, c)
			}
		}
		var es []pmtiles.EntryV3
		blobs := map[uint64][]byte{}
		for _, c := range tiles {
			fc, earth := geojson.NewFeatureCollection(), geojson.NewFeatureCollection()
			for _, x := range towns {
				if maptile.At(x.p, maptile.Zoom(z)) == c {
					f := geojson.NewFeature(x.p)
					f.Properties = geojson.Properties{"name": x.n, "kind": "locality", "kind_detail": "city", "population_rank": x.rank, "min_zoom": 1}
					fc.Append(f)
				}
			}
			e := geojson.NewFeature(c.Bound().ToPolygon())
			e.Properties = geojson.Properties{"kind": "earth"}
			earth.Append(e)
			ls := mvt.Layers{mvt.NewLayer("earth", earth), mvt.NewLayer("places", fc)}
			ls.ProjectToTile(c)
			b, err := mvt.MarshalGzipped(ls)
			if err != nil {
				t.Fatal(err)
			}
			id := pmtiles.ZxyToID(uint8(z), c.X, c.Y)
			blobs[id] = b
			es = append(es, pmtiles.EntryV3{TileID: id, Length: uint32(len(b)), RunLength: 1})
		}
		for i := range es {
			for j := i + 1; j < len(es); j++ {
				if es[j].TileID < es[i].TileID {
					es[i], es[j] = es[j], es[i]
				}
			}
			es[i].Offset = uint64(data.Len())
			data.Write(blobs[es[i].TileID])
		}
		entries = append(entries, es...)
	}
	root := pmtiles.SerializeEntries(entries, pmtiles.Gzip)
	var meta bytes.Buffer
	g := gzip.NewWriter(&meta)
	g.Write([]byte(`{"vector_layers":[{"id":"earth","fields":{}},{"id":"places","fields":{}}]}`))
	g.Close()
	h := pmtiles.HeaderV3{SpecVersion: 3, RootOffset: 127, RootLength: uint64(len(root)), MetadataLength: uint64(meta.Len()), Clustered: true,
		InternalCompression: pmtiles.Gzip, TileCompression: pmtiles.Gzip, TileType: pmtiles.Mvt, MaxZoom: 11, TileDataLength: uint64(data.Len()),
		AddressedTilesCount: uint64(len(entries)), TileEntriesCount: uint64(len(entries)), TileContentsCount: uint64(len(entries)),
		MinLonE7: 58000000, MinLatE7: 470000000, MaxLonE7: 150000000, MaxLatE7: 550000000, CenterLonE7: 100000000, CenterLatE7: 510000000}
	h.MetadataOffset = h.RootOffset + h.RootLength
	h.LeafDirectoryOffset = h.MetadataOffset + h.MetadataLength
	h.TileDataOffset = h.LeafDirectoryOffset
	out := append(append(append(pmtiles.SerializeHeader(h), root...), meta.Bytes()...), data.Bytes()...)
	if err := os.WriteFile(file, out, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMapExtractAndPlaces(t *testing.T) {
	dir := t.TempDir()
	testMap(t, filepath.Join(dir, "welt.pmtiles"))
	if p := os.Getenv("OG_MAP_OUT"); p != "" {
		testMap(t, p)
	}
	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	defer srv.Close()
	a := &App{root: dir, karten: dir, index: dir, mapSource: srv.URL + "/welt.pmtiles"}
	m := &mapReq{Name: "Bayern", Bereich: [4]float64{8.97, 47.27, 13.85, 50.57}, Zoom: 11}
	src, n, err := a.mapSize(context.Background(), m)
	if err != nil || n <= 0 {
		t.Fatal(n, err)
	}
	pct := -1
	if err := m.extract(context.Background(), src, filepath.Join(dir, "Bayern.pmtiles"), false, &logSink{pct: func(p int) { pct = p }}); err != nil {
		t.Fatal(err)
	}
	if pct != 100 {
		t.Errorf("Fortschritt endet bei %d", pct)
	}
	ps, err := a.places("Bayern.pmtiles")
	if err != nil || len(ps) != 2 {
		t.Fatal(ps, err)
	}
	for _, p := range ps {
		if p.N == "München" && (math.Abs(p.X-11.575) > .01 || math.Abs(p.Y-48.137) > .01 || p.R != 12) {
			t.Error(p)
		}
	}
}

func TestDownloadResumeAndHash(t *testing.T) {
	body := bytes.Repeat([]byte("0123456789abcdef"), 200000)
	sum := fmt.Sprintf("%x", sha256.Sum256(body))
	ranges, cut := []string{}, true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if filepath.Ext(r.URL.Path) == ".meta4" {
			fmt.Fprintf(w, `<?xml version="1.0"?><metalink xmlns="urn:ietf:params:xml:ns:metalink"><file name="a.zim"><size>%d</size><hash type="md5">x</hash><hash type="sha-256">%s</hash></file></metalink>`, len(body), sum)
			return
		}
		ranges = append(ranges, r.Header.Get("Range"))
		if cut { // Verbindung bricht nach der Hälfte ab
			cut = false
			w.Header().Set("Content-Length", fmt.Sprint(len(body)))
			w.Write(body[:len(body)/2])
			return
		}
		http.ServeContent(w, r, "a.zim", time.Time{}, bytes.NewReader(body))
	}))
	defer srv.Close()
	dst := filepath.Join(t.TempDir(), "a.zim")
	x := &job{}
	set := func(f func(*job)) { f(x) }
	if err := download(context.Background(), srv.URL+"/a.zim", dst, set); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dst); !bytes.Equal(b, body) {
		t.Fatal("Inhalt falsch")
	}
	if len(ranges) != 2 || ranges[1] == "" {
		t.Fatal("nicht fortgesetzt", ranges)
	}
	os.Remove(dst)
	os.WriteFile(dst+".part", []byte("falscher Anfang"), 0o644)
	if err := download(context.Background(), srv.URL+"/a.zim", dst, set); err == nil {
		t.Fatal("falsche Prüfsumme nicht erkannt")
	}
	if _, err := os.Stat(dst); err == nil {
		t.Fatal("defekte Datei übernommen")
	}
}

func TestZim(t *testing.T) {
	p := os.Getenv("OG_ZIM")
	if p == "" {
		t.Skip("OG_ZIM nicht gesetzt")
	}
	z, err := openZim(p)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	first := func(q string) string {
		if r := z.Search(q, 5); len(r) > 0 {
			return r[0].Path
		}
		return ""
	}
	if g := first("erste h"); g != "Erste_Hilfe" {
		t.Error("Präfixsuche:", g)
	}
	start := time.Now()
	z.EnsureIndex(t.TempDir())
	t.Log("Index:", len(z.idx.ids), time.Since(start))
	for q, w := range map[string]string{"hilfe": "Erste_Hilfe", "uebung": "Übung", "filter wasser": "Wasser_&_Filter", "aufbereitung": "Trinkwasseraufbereitung", "h2o": "Trinkwasseraufbereitung", "Artikel 59999": "Artikel_59999"} {
		if g := first(q); g != w {
			t.Errorf("Suche %q: %q statt %q", q, g, w)
		}
	}
	e, err := z.Lookup("v.mp4")
	if err != nil {
		t.Fatal(err)
	}
	r, n, err := z.Reader(e)
	if err != nil || n != 10000 {
		t.Fatal(n, err)
	}
	b, _ := io.ReadAll(r)
	if len(b) != 10000 {
		t.Error(len(b))
	}
	// Abgeschnittene Datei muss auffallen, beschädigte darf nicht abstürzen.
	raw, _ := os.ReadFile(p)
	bad := filepath.Join(t.TempDir(), "x.zim")
	os.WriteFile(bad, raw[:len(raw)-100], 0o644)
	if _, err := openZim(bad); err == nil {
		t.Error("abgeschnittene Datei akzeptiert")
	}
	for s := 0; s < 40; s++ {
		c := bytes.Clone(raw)
		for i := 80 + s*7; i < len(c)-16; i += 997 + s*13 {
			c[i] ^= byte(s + 1)
		}
		os.WriteFile(bad, c, 0o644)
		if z, err := openZim(bad); err == nil {
			z.info()
			z.Search("hilfe", 5)
			z.buildIndex()
			for i := uint32(0); i < z.entries; i += 5000 {
				if e, err := z.Entry(i); err == nil {
					z.Bytes(e)
				}
			}
			z.Close()
		}
	}
}

// Ein falscher Vorschlag des Modells darf nicht als Quelle durchgehen.
func TestBelegt(t *testing.T) {
	qt := terms("Wie mache ich Flusswasser trinkbar?")
	artikel, worte, _ := themaZu(qt)
	if !contains(artikel, "Wasseraufbereitung") {
		t.Fatalf("Thema Trinkwasser nicht erkannt: %v", artikel)
	}
	eigene := worte
	for _, w := range qt {
		eigene = append(eigene, stem(w))
	}
	alle := append(append([]string{}, eigene...), "flussaeur", "chemi")
	if belegt("Flusssäure ist eine farblose, hochgiftige Flüssigkeit.", "flussaeure", eigene, alle) {
		t.Error("Flusssäure gilt als Beleg für Flusswasser")
	}
	if !belegt("Purify the water by boiling it.", "", eigene, alle) {
		t.Error("Englische Handbuchstelle wird nicht gefunden")
	}
	if a, _, _ := themaZu(terms("Was kostet ein Ticket?")); len(a) > 0 {
		t.Errorf("Ticket ist keine Zecke: %v", a)
	}
}

func TestLinuxAuswahl(t *testing.T) {
	list := "aa" + strings.Repeat("0", 62) + " *ubuntu-26.04-desktop-amd64.iso\nbb" + strings.Repeat("0", 62) + " *ubuntu-26.04.1-desktop-amd64.iso\ncc" + strings.Repeat("0", 62) + "  ubuntu-26.04.1-live-server-amd64.iso\n"
	f, s := pick(list, linuxSysteme[2].muster)
	if f != "ubuntu-26.04.1-desktop-amd64.iso" || !strings.HasPrefix(s, "bb") {
		t.Error(f, s)
	}
	v := versionsIn(`<a href="22.3/"><a href="27/"><a href="22.10/"><a href="../">`, false)
	if strings.Join(v, " ") != "27 22.10 22.3" {
		t.Error(v)
	}
	v = versionsIn(`href="24.04/" href="24.04.4/" href="26.04/" href="26.10/" href="27.04/"`, true)
	if strings.Join(v, " ") != "26.04 24.04" {
		t.Error(v)
	}
}

func TestLaufwerke(t *testing.T) {
	js := `{"blockdevices":[
	{"path":"/dev/sda","type":"disk","tran":"sata","model":"SSD","size":500000000000,"ro":false,"maj:min":"8:0","mountpoint":null,"children":[{"path":"/dev/sda1","type":"part","maj:min":"8:1","mountpoint":"/"}]},
	{"path":"/dev/sdb","type":"disk","tran":"usb","model":"Noah","size":"64000000000","ro":"0","maj:min":"8:16","mountpoint":null,"children":[{"path":"/dev/sdb1","type":"part","maj:min":"8:17","label":"NOAH","mountpoint":"/media/k/NOAH"}]},
	{"path":"/dev/sdc","type":"disk","tran":"usb","vendor":"SanDisk ","model":"Ultra","serial":"1","size":16000000000,"ro":false,"maj:min":"8:32","mountpoint":null,"children":[{"path":"/dev/sdc1","type":"part","maj:min":"8:33","label":"FOTOS","mountpoint":"/media/k/FOTOS"}]},
	{"path":"/dev/sdd","type":"disk","tran":"usb","model":"Boot","size":32000000000,"ro":false,"maj:min":"8:48","mountpoint":null,"children":[{"path":"/dev/sdd1","type":"part","maj:min":"8:49","mountpoint":"/boot"}]},
	{"path":"/dev/sde","type":"disk","tran":"usb","model":"Archiv","size":4000000000000,"ro":false,"maj:min":"8:64","mountpoint":null},
	{"path":"/dev/sdf","type":"disk","tran":"usb","model":"Leser","size":0,"ro":false,"maj:min":"8:80","mountpoint":null}]}`
	want := map[string]string{"/dev/sdb": sperreNoah, "/dev/sdc": "", "/dev/sdd": sperreSystem, "/dev/sde": sperreGross}
	for _, noah := range [][2]string{{"/media/k/NOAH/NoahDrive", "9:9"}, {"/woanders", "8:17"}} { // über Pfad und über Gerätenummer
		l, err := leseLsblk([]byte(js), noah[0], noah[1])
		if err != nil || len(l) != len(want) {
			t.Fatal(err, l)
		}
		for _, x := range l {
			if x.Sperre != want[x.ID] {
				t.Errorf("%s: %q statt %q", x.ID, x.Sperre, want[x.ID])
			}
		}
		if _, err := waehle(l, "/dev/sdc", l[1].Kennung, 1e9); err != nil {
			t.Error(err)
		}
		for _, f := range []struct {
			id, k string
			n     int64
		}{{"/dev/sdb", l[0].Kennung, 1e9}, {"/dev/sdc", "falsch", 1e9}, {"/dev/sdc", "", 1e9}, {"/dev/sdc", l[1].Kennung, 17e9}, {"/dev/sda", "", 1}} {
			if _, err := waehle(l, f.id, f.k, f.n); err == nil {
				t.Error("nicht abgelehnt:", f)
			}
		}
	}
	win := `[{"Nummer":1,"Name":"SanDisk Ultra","Serie":"4C","Bus":"USB","Groesse":16000000000,"Boot":false,"System":false,"NurLesen":false,"Laufwerke":["E:\\","\\\\?\\Volume{a}\\"],"Namen":["E FOTOS"]},
	{"Nummer":2,"Name":"Noah","Serie":"5C","Bus":"USB","Groesse":64000000000,"Boot":false,"System":false,"NurLesen":false,"Laufwerke":["F:\\","\\\\?\\Volume{b}\\"],"Namen":["F NOAH"]},
	{"Nummer":3,"Name":"ToGo","Serie":"6C","Bus":"USB","Groesse":64000000000,"Boot":true,"System":false,"NurLesen":false,"Laufwerke":[],"Namen":[]}]`
	for _, p := range [][2]string{{`f:\`, ""}, {`X:\`, `\\?\Volume{b}\`}} {
		l, err := leseGetDisk([]byte(win), p[0], p[1])
		if err != nil || len(l) != 3 || l[0].Sperre != "" || l[1].Sperre != sperreNoah || l[2].Sperre != sperreSystem {
			t.Error(err, l)
		}
	}
}

type scheibe struct {
	*os.File
	kaputt int64 // an dieser Stelle wird beim Schreiben ein Byte verfälscht
}

func (s scheibe) WriteAt(b []byte, off int64) (int, error) {
	if s.kaputt >= off && s.kaputt < off+int64(len(b)) {
		b = append([]byte{}, b...)
		b[s.kaputt-off] ^= 1
	}
	return s.File.WriteAt(b, off)
}

func TestUebertrage(t *testing.T) {
	dir := t.TempDir()
	img := make([]byte, 9<<20+777)
	for i := range img {
		img[i] = byte(i * 7 >> 3)
	}
	sum := sha256.Sum256(img)
	const platz = 16 << 20
	lauf := func(kaputt int64, want string, melde func(string, int64) error) ([]byte, error) {
		p := filepath.Join(dir, "ziel")
		os.WriteFile(p, bytes.Repeat([]byte{0xEE}, platz), 0o600)
		err := uebertrage(bytes.NewReader(img), int64(len(img)), platz, want, func(bool) (geraet, error) {
			f, err := os.OpenFile(p, os.O_RDWR, 0)
			return scheibe{f, kaputt}, err
		}, melde)
		b, _ := os.ReadFile(p)
		return b, err
	}
	ok := func(string, int64) error { return nil }
	b, err := lauf(-1, hex.EncodeToString(sum[:]), ok)
	if err != nil || len(b) != platz || !bytes.Equal(b[:len(img)], img) {
		t.Fatal("Inhalt stimmt nicht:", err)
	}
	if bytes.Contains(b[platz-1<<20:], []byte{0xEE}) {
		t.Error("Das Ende des Sticks wurde nicht geleert")
	}
	if _, err := lauf(5<<20, "", ok); err == nil || !strings.Contains(err.Error(), "Kontrolle") {
		t.Error("Verfälschtes Schreiben nicht erkannt:", err)
	}
	if b, err := lauf(-1, strings.Repeat("0", 64), ok); err == nil || b[0] != 0 || !bytes.Equal(b[:4096], make([]byte, 4096)) {
		t.Error("Beschädigtes Image nicht abgelehnt:", err)
	}
	if _, err := lauf(-1, "", func(p string, n int64) error { return errors.New("halt") }); err == nil {
		t.Error("Anhalten wirkt nicht")
	}
}
