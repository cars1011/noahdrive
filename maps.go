package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/encoding/mvt"
	"github.com/paulmach/orb/maptile"
	"github.com/protomaps/go-pmtiles/pmtiles"
)

var mapRe = regexp.MustCompile(`^[^/\\.][^/\\]*\.pmtiles$`)

func (a *App) hMapFile(w http.ResponseWriter, r *http.Request) {
	n := r.PathValue("name")
	if !mapRe.MatchString(n) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeFile(w, r, filepath.Join(a.karten, n))
}

type mapReq struct {
	Name     string
	Bereich  [4]float64 // West, Süd, Ost, Nord
	Zoom     int
	Ersetzen bool
}

func (m *mapReq) check() error {
	b := m.Bereich
	if !(b[0] >= -180 && b[2] <= 180 && b[0] < b[2] && b[1] >= -85.06 && b[3] <= 85.06 && b[1] < b[3]) {
		return errors.New("Der Kartenausschnitt ist ungültig")
	}
	if m.Zoom < 4 || m.Zoom > 15 {
		return errors.New("Die Detailstufe muss zwischen 4 und 15 liegen")
	}
	return nil
}

// source sucht den neuesten Tagesstand der Protomaps-Weltkarte. Vorgehalten wird etwa eine Woche.
func (a *App) source(ctx context.Context) (string, error) {
	if a.mapSource != "" {
		return a.mapSource, nil
	}
	var lastErr error
	for i := 0; i < 8; i++ {
		u := "https://build.protomaps.com/" + time.Now().UTC().AddDate(0, 0, -i).Format("20060102") + ".pmtiles"
		c, cancel := context.WithTimeout(ctx, 20*time.Second)
		r, err := get(c, u, map[string]string{"Range": "bytes=0-6"})
		if err == nil {
			b, _ := io.ReadAll(io.LimitReader(r.Body, 7))
			r.Body.Close()
			cancel()
			if r.StatusCode == 206 && string(b) == "PMTiles" {
				return u, nil
			}
			lastErr = fmt.Errorf("Code %d", r.StatusCode)
			continue
		}
		cancel()
		return "", errors.New("Karten laden braucht Internet. Verbinde den Rechner und versuche es erneut.")
	}
	return "", fmt.Errorf("Die Kartenquelle ist gerade nicht erreichbar (%v). Versuche es später erneut.", lastErr)
}

// logSink liest Größe und Fortschritt aus den Meldungen der PMTiles-Bibliothek.
type logSink struct {
	mu   sync.Mutex
	text []byte
	pct  func(int)
}

var pctRe = regexp.MustCompile(`(\d+)%`)

func (l *logSink) Write(b []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if m := pctRe.FindSubmatch(b); m != nil && l.pct != nil {
		n, _ := strconv.Atoi(string(m[1]))
		l.pct(n)
	} else if len(l.text) < 64<<10 {
		l.text = append(l.text, b...)
	}
	return len(b), nil
}

func (m *mapReq) extract(ctx context.Context, src, dst string, dry bool, sink *logSink) error {
	bbox := fmt.Sprintf("%f,%f,%f,%f", m.Bereich[0], m.Bereich[1], m.Bereich[2], m.Bereich[3])
	return pmtiles.Extract(ctx, log.New(sink, "", 0), "", src, -1, int8(m.Zoom), "", bbox, dst, 4, 0.05, dry)
}

var sizeRe = regexp.MustCompile(`archive size of ([\d.]+) ([kKMGT]?B)`)

func (a *App) mapSize(ctx context.Context, m *mapReq) (string, int64, error) {
	src, err := a.source(ctx)
	if err != nil {
		return "", 0, err
	}
	s := &logSink{}
	if err := m.extract(ctx, src, "", true, s); err != nil {
		return "", 0, fmt.Errorf("Größe nicht ermittelbar: %w", err)
	}
	g := sizeRe.FindSubmatch(s.text)
	if g == nil {
		return "", 0, errors.New("Größe nicht ermittelbar")
	}
	f, _ := strconv.ParseFloat(string(g[1]), 64)
	f *= map[string]float64{"B": 1, "KB": 1e3, "MB": 1e6, "GB": 1e9, "TB": 1e12}[strings.ToUpper(string(g[2]))]
	return src, int64(f), nil
}

func (a *App) hMapSize(w http.ResponseWriter, r *http.Request) {
	var m mapReq
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		httpErr(w, 400, "Ungültige Anfrage")
		return
	}
	if err := m.check(); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	_, n, err := a.mapSize(r.Context(), &m)
	if err != nil {
		httpErr(w, 502, err.Error())
		return
	}
	writeJSON(w, map[string]int64{"groesse": n})
}

var badName = regexp.MustCompile(`[^\p{L}\p{N} _-]+`)

func (a *App) hMapDownload(w http.ResponseWriter, r *http.Request) {
	var m mapReq
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		httpErr(w, 400, "Ungültige Anfrage")
		return
	}
	m.Name = strings.TrimSpace(badName.ReplaceAllString(m.Name, ""))
	if m.Name == "" || len(m.Name) > 80 {
		httpErr(w, 400, "Gib der Karte einen Namen")
		return
	}
	if err := m.check(); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	file := m.Name + ".pmtiles"
	dst := filepath.Join(a.karten, file)
	if _, err := os.Stat(dst); err == nil && !m.Ersetzen {
		httpErr(w, 409, "Eine Karte mit diesem Namen gibt es schon")
		return
	}
	err := a.jobs.start("Karte: "+m.Name, file, 0, func(ctx context.Context, set func(func(*job))) error {
		src, size, err := a.mapSize(ctx, &m)
		if err != nil {
			return err
		}
		if err := a.space(size); err != nil {
			return err
		}
		set(func(x *job) { x.Gesamt = size })
		sink := &logSink{pct: func(p int) { set(func(x *job) { x.Fertig = size * int64(p) / 100 }) }}
		part := dst + ".part"
		if err := m.extract(ctx, src, part, false, sink); err != nil {
			os.Remove(part) // Kartenausschnitte lassen sich nicht fortsetzen
			return err
		}
		return os.Rename(part, dst)
	})
	if err != nil {
		httpErr(w, 409, err.Error())
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// ---- Ortssuche ----
// Die Orte stehen in den Kartenkacheln selbst. Sie werden einmal ausgelesen und neben
// den anderen Indexdateien gespeichert.

type place struct {
	N string  `json:"n"`
	X float64 `json:"x"`
	Y float64 `json:"y"`
	R int     `json:"r"` // Rang nach Einwohnerzahl, größer ist wichtiger
}

var (
	placesMu    sync.Mutex
	placesCache = map[string][]place{}
)

const placeZoom = 11

func (a *App) places(name string) ([]place, error) {
	placesMu.Lock()
	defer placesMu.Unlock()
	file := filepath.Join(a.karten, name)
	st, err := os.Stat(file)
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("%s|%d|%d", name, st.Size(), st.ModTime().Unix())
	if p, ok := placesCache[key]; ok {
		return p, nil
	}
	type cached struct {
		Key  string
		Orte []place
	}
	cf := filepath.Join(a.index, name+".orte.json")
	var c cached
	if b, err := os.ReadFile(cf); err == nil && json.Unmarshal(b, &c) == nil && c.Key == key {
		placesCache[key] = c.Orte
		return c.Orte, nil
	}
	ps, err := readPlaces(file)
	if err != nil {
		return nil, err
	}
	if b, err := json.Marshal(cached{key, ps}); err == nil {
		os.WriteFile(cf, b, 0o644)
	}
	placesCache[key] = ps
	return ps, nil
}

func readPlaces(file string) ([]place, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	at := func(off, n uint64) ([]byte, error) {
		if n > 256<<20 {
			return nil, errors.New("beschädigte Karte")
		}
		b := make([]byte, n)
		_, err := f.ReadAt(b, int64(off))
		return b, err
	}
	hb, err := at(0, pmtiles.HeaderV3LenBytes)
	if err != nil {
		return nil, err
	}
	h, err := pmtiles.DeserializeHeader(hb)
	if err != nil {
		return nil, err
	}
	out := []place{}
	if h.TileType != pmtiles.Mvt {
		return out, nil
	}
	zoom := uint8(placeZoom)
	if h.MaxZoom < zoom {
		zoom = h.MaxZoom
	}
	lo, hi := pmtiles.ZxyToID(zoom, 0, 0), pmtiles.ZxyToID(zoom+1, 0, 0)
	seen := map[string]bool{}
	tile := func(e pmtiles.EntryV3) {
		id := e.TileID
		if e.RunLength == 0 || id < lo || id >= hi {
			return
		}
		b, err := at(h.TileDataOffset+e.Offset, uint64(e.Length))
		if err != nil {
			return
		}
		if h.TileCompression == pmtiles.Gzip {
			g, err := gzip.NewReader(bytes.NewReader(b))
			if err != nil {
				return
			}
			if b, err = io.ReadAll(io.LimitReader(g, 64<<20)); err != nil {
				return
			}
		}
		ls, err := mvt.Unmarshal(b)
		if err != nil {
			return
		}
		z, x, y := pmtiles.IDToZxy(id)
		for _, l := range ls {
			if l.Name != "places" {
				continue
			}
			l.ProjectToWGS84(maptile.New(x, y, maptile.Zoom(z)))
			for _, ft := range l.Features {
				p, ok := ft.Geometry.(orb.Point)
				n, _ := ft.Properties["name:de"].(string)
				if n == "" {
					n, _ = ft.Properties["name"].(string)
				}
				if !ok || n == "" {
					continue
				}
				k := fmt.Sprintf("%s|%.2f|%.2f", n, p[0], p[1])
				if seen[k] {
					continue
				}
				seen[k] = true
				r, _ := ft.Properties["population_rank"].(float64)
				out = append(out, place{n, p[0], p[1], int(r)})
			}
		}
	}
	err = pmtiles.IterateEntries(h, at, tile)
	return out, err
}

func (a *App) hPlaces(w http.ResponseWriter, r *http.Request) {
	name, q := r.URL.Query().Get("karte"), strings.TrimSpace(fold(r.URL.Query().Get("q")))
	out := []place{}
	if !mapRe.MatchString(name) || q == "" {
		writeJSON(w, out)
		return
	}
	ps, err := a.places(name)
	if err != nil {
		httpErr(w, 500, "Die Karte lässt sich nicht lesen: "+err.Error())
		return
	}
	for _, p := range ps {
		if strings.Contains(" "+fold(p.N), " "+q) {
			out = append(out, p)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := fold(out[i].N) == q, fold(out[j].N) == q
		if a != b {
			return a
		}
		return out[i].R > out[j].R
	})
	if len(out) > 12 {
		out = out[:12]
	}
	writeJSON(w, out)
}
