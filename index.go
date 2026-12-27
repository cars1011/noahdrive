package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"
)

// Titelindex: alle Artikeltitel in vereinfachter Schreibung hintereinander, durch
// Zeilenumbruch getrennt. So findet die Suche Wörter an jeder Stelle im Titel.

const idxMagic = "NDIDX002"

type titleIndex struct {
	mu    sync.RWMutex
	ready bool
	busy  bool
	ids   []uint32
	off   []uint32
	text  []byte
}

var folder = strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss", "é", "e", "è", "e", "ê", "e", "á", "a", "à", "a", "â", "a", "ó", "o", "ò", "o", "ô", "o", "í", "i", "î", "i", "ú", "u", "û", "u", "ç", "c", "ñ", "n", "å", "a", "ø", "o", "\n", " ", "_", " ", "-", " ", "–", " ")

func fold(s string) string { return folder.Replace(strings.ToLower(s)) }

func (z *Zim) IndexReady() bool {
	z.idx.mu.RLock()
	defer z.idx.mu.RUnlock()
	return z.idx.ready
}

// EnsureIndex lädt den Index vom Stick oder baut ihn einmalig auf.
func (z *Zim) EnsureIndex(dir string) {
	z.idx.mu.Lock()
	if z.idx.ready || z.idx.busy {
		z.idx.mu.Unlock()
		return
	}
	z.idx.busy = true
	z.idx.mu.Unlock()
	file := filepath.Join(dir, z.ID+".idx")
	ids, off, text, err := loadIndex(file, z.entries)
	if err != nil {
		ids, off, text, err = z.buildIndex()
		if err == nil {
			saveIndex(file, ids, off, text) // schreibgeschützter Stick: dann eben nur im Speicher
		}
	}
	z.idx.mu.Lock()
	defer z.idx.mu.Unlock()
	z.idx.busy = false
	if err == nil {
		z.idx.ids, z.idx.off, z.idx.text, z.idx.ready = ids, off, text, true
	}
}

func (z *Zim) buildIndex() (ids, off []uint32, text []byte, err error) {
	want := make([]uint64, z.entries/64+1)
	rd := bufio.NewReaderSize(io.NewSectionReader(z.f, z.titleOff, int64(z.titleN)*4), 1<<20)
	var b4 [4]byte
	for i := uint32(0); i < z.titleN; i++ {
		if _, err = io.ReadFull(rd, b4[:]); err != nil {
			return
		}
		if n := binary.LittleEndian.Uint32(b4[:]); n < z.entries {
			want[n/64] |= 1 << (n % 64)
		}
	}
	ns := z.contentNS()
	ptr := bufio.NewReaderSize(io.NewSectionReader(z.f, z.pathPtr, int64(z.entries)*8), 1<<20)
	// Verzeichniseinträge liegen fast immer hintereinander: in großen Stücken lesen.
	var win []byte
	var winOff int64
	const winSize = 4 << 20
	for i := uint32(0); i < z.entries; i++ {
		var b8 [8]byte
		if _, err = io.ReadFull(ptr, b8[:]); err != nil {
			return
		}
		if want[i/64]&(1<<(i%64)) == 0 {
			continue
		}
		p := int64(binary.LittleEndian.Uint64(b8[:]))
		var e *Entry
		ok := false
		if p >= winOff && p < winOff+int64(len(win)) {
			e, _, ok = parseDirent(win[p-winOff:], z, i)
		}
		if !ok {
			n := int64(winSize)
			if p < 0 || p >= z.Size {
				continue
			}
			if p+n > z.Size {
				n = z.Size - p
			}
			if win, err = z.at(p, int(n)); err != nil {
				return
			}
			winOff = p
			if e, _, ok = parseDirent(win, z, i); !ok {
				continue
			}
		}
		if e.NS != ns || !utf8.ValidString(e.Title) || uint64(len(text)) > 3<<30 {
			continue
		}
		ids = append(ids, i)
		off = append(off, uint32(len(text)))
		text = append(append(text, fold(e.Title)...), '\n')
	}
	return
}

func saveIndex(file string, ids, off []uint32, text []byte) error {
	tmp := file + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	w := bufio.NewWriterSize(f, 1<<20)
	w.WriteString(idxMagic)
	binary.Write(w, binary.LittleEndian, []uint32{uint32(len(ids)), uint32(len(text))})
	binary.Write(w, binary.LittleEndian, ids)
	binary.Write(w, binary.LittleEndian, off)
	w.Write(text)
	err = w.Flush()
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, file)
}

func loadIndex(file string, entries uint32) (ids, off []uint32, text []byte, err error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return
	}
	bad := io.ErrUnexpectedEOF
	if len(b) < 16 || string(b[:8]) != idxMagic {
		return nil, nil, nil, bad
	}
	n, t := int(binary.LittleEndian.Uint32(b[8:])), int(binary.LittleEndian.Uint32(b[12:]))
	if n > int(entries) || len(b) != 16+8*n+t {
		return nil, nil, nil, bad
	}
	ids, off = make([]uint32, n), make([]uint32, n)
	for i := range ids {
		ids[i] = binary.LittleEndian.Uint32(b[16+4*i:])
		off[i] = binary.LittleEndian.Uint32(b[16+4*n+4*i:])
		if ids[i] >= entries || int(off[i]) >= t || (i > 0 && off[i] <= off[i-1]) {
			return nil, nil, nil, bad
		}
	}
	return ids, off, b[16+8*n:], nil
}

type hit struct {
	id    uint32
	score int
}

// Search durchsucht die Titel nach allen Wörtern der Anfrage.
func (z *Zim) Search(q string, limit int) []*Entry {
	out := []*Entry{}
	seen := map[string]bool{}
	add := func(e *Entry) {
		r, err := z.Resolve(e)
		if err != nil || seen[r.Path] || len(out) >= limit {
			return
		}
		seen[r.Path] = true
		c := *r
		c.Title = e.Title
		out = append(out, &c)
	}
	fq := strings.TrimSpace(fold(q))
	words := strings.Fields(fq)
	if len(words) == 0 {
		return out
	}
	z.idx.mu.RLock()
	defer z.idx.mu.RUnlock()
	if !z.idx.ready {
		es := z.PrefixSearch(q, limit*3)
		sort.SliceStable(es, func(i, j int) bool { return len(es[i].Title) < len(es[j].Title) })
		for _, e := range es {
			add(e)
		}
		return out
	}
	var hits []hit
	needle := []byte(words[0])
	for _, w := range words {
		if len(w) > len(needle) {
			needle = []byte(w)
		}
	}
	t, off := z.idx.text, z.idx.off
	for pos := 0; pos < len(t) && len(hits) < 200000; {
		i := bytes.Index(t[pos:], needle)
		if i < 0 {
			break
		}
		p := pos + i
		l := sort.Search(len(off), func(k int) bool { return int(off[k]) > p }) - 1
		end := len(t)
		if l+1 < len(off) {
			end = int(off[l+1])
		}
		line := t[off[l] : end-1]
		pos = end
		if s, ok := score(string(line), fq, words); ok {
			hits = append(hits, hit{z.idx.ids[l], s})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score < hits[j].score })
	// Unter gleich guten Treffern gewinnt die Schreibweise der Anfrage (Köln vor Koeln).
	lq := strings.ToLower(strings.TrimSpace(q))
	for i := 0; i < len(hits) && len(out) < limit; {
		var same, first []*Entry
		s := hits[i].score
		for n := 0; i < len(hits) && hits[i].score == s && n < 200; i, n = i+1, n+1 {
			e, err := z.Entry(hits[i].id)
			if err != nil {
				continue
			}
			if strings.Contains(strings.ToLower(e.Title), lq) {
				first = append(first, e)
			} else {
				same = append(same, e)
			}
		}
		for _, e := range append(first, same...) {
			add(e)
		}
	}
	return out
}

// score: kleiner ist besser. Exakt, dann Titelanfang, dann Wortanfang, dann irgendwo.
func score(line, q string, words []string) (int, bool) {
	if line == q {
		return 0, true
	}
	s := len(line)
	padded := " " + strings.NewReplacer("(", " ", ",", " ", "\"", " ").Replace(line)
	for _, w := range words {
		if !strings.Contains(line, w) {
			return 0, false
		}
		if !strings.Contains(padded, " "+w) {
			s += 2000
		}
	}
	if !strings.HasPrefix(line, q) {
		s += 1000
	}
	return s, true
}
