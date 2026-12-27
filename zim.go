package main

import (
	"bytes"
	"compress/bzip2"
	"compress/zlib"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"
)

// Leser für das ZIM-Format (Kiwix-Archive), siehe https://wiki.openzim.org/wiki/ZIM_file_format

const (
	zimMagic        = 72173914
	maxCluster      = 512 << 20
	maxClusterCache = 96 << 20
)

var errNotFound = errors.New("nicht gefunden")

type Zim struct {
	f        *os.File
	Path     string
	Size     int64
	ID       string
	minor    uint16
	entries  uint32
	clusters uint32
	pathPtr  int64
	titlePtr int64
	clustPtr int64
	mainPage uint32
	mimes    []string
	newNS    bool
	titleOff int64 // Position der Titelliste (u32-Einträge)
	titleN   uint32

	mu        sync.Mutex
	cache     map[uint32][]byte
	order     []uint32
	cacheSize int

	idx titleIndex
}

type Entry struct {
	Index    uint32
	NS       byte
	Path     string
	Title    string
	Mime     string
	redirect bool
	target   uint32
	cluster  uint32
	blob     uint32
}

func (z *Zim) at(off int64, n int) ([]byte, error) {
	if off < 0 || n < 0 || off+int64(n) > z.Size {
		return nil, io.ErrUnexpectedEOF
	}
	b := make([]byte, n)
	_, err := z.f.ReadAt(b, off)
	if err == io.EOF {
		err = nil
	}
	return b, err
}

func (z *Zim) u32(off int64) (uint32, error) {
	b, err := z.at(off, 4)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(b), nil
}

func (z *Zim) u64(off int64) (int64, error) {
	b, err := z.at(off, 8)
	if err != nil {
		return 0, err
	}
	return int64(binary.LittleEndian.Uint64(b)), nil
}

func openZim(path string) (*Zim, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	z := &Zim{f: f, Path: path, cache: map[uint32][]byte{}}
	if err := z.init(); err != nil {
		f.Close()
		return nil, err
	}
	return z, nil
}

func (z *Zim) init() error {
	st, err := z.f.Stat()
	if err != nil {
		return err
	}
	z.Size = st.Size()
	h, err := z.at(0, 80)
	if err != nil || binary.LittleEndian.Uint32(h) != zimMagic {
		return errors.New("keine gültige ZIM-Datei")
	}
	le := binary.LittleEndian
	major := le.Uint16(h[4:])
	if major != 5 && major != 6 {
		return fmt.Errorf("ZIM-Version %d wird nicht unterstützt", major)
	}
	z.minor = le.Uint16(h[6:])
	z.newNS = major == 6 && z.minor >= 1
	z.ID = hex.EncodeToString(h[8:24])
	z.entries = le.Uint32(h[24:])
	z.clusters = le.Uint32(h[28:])
	z.pathPtr = int64(le.Uint64(h[32:]))
	z.titlePtr = int64(le.Uint64(h[40:]))
	z.clustPtr = int64(le.Uint64(h[48:]))
	mimePos := int64(le.Uint64(h[56:]))
	z.mainPage = le.Uint32(h[64:])
	// Die Prüfsumme (16 Byte) ist das Letzte in der Datei: so fallen unvollständige Kopien auf.
	if sum := int64(le.Uint64(h[72:])); sum+16 != z.Size {
		return errors.New("Datei ist unvollständig oder beschädigt")
	}
	n := z.Size - mimePos
	if n > 64<<10 {
		n = 64 << 10
	}
	mb, err := z.at(mimePos, int(n))
	if err != nil {
		return err
	}
	for len(mb) > 0 {
		i := bytes.IndexByte(mb, 0)
		if i <= 0 {
			break
		}
		z.mimes = append(z.mimes, string(mb[:i]))
		mb = mb[i+1:]
	}
	z.titleOff, z.titleN = z.titlePtr, z.entries
	if e, err := z.Find('X', "listing/titleOrdered/v1"); err == nil && !e.redirect {
		if off, size, err := z.rawBlob(e); err == nil {
			z.titleOff, z.titleN = off, uint32(size/4)
		}
	}
	if z.titleOff <= 0 || z.titleOff+int64(z.titleN)*4 > z.Size {
		z.titleN = 0
	}
	return nil
}

func (z *Zim) Close() { z.f.Close() }

func parseDirent(b []byte, z *Zim, i uint32) (*Entry, int, bool) {
	if len(b) < 16 {
		return nil, 0, false
	}
	le := binary.LittleEndian
	m := le.Uint16(b)
	e := &Entry{Index: i, NS: b[3]}
	p := 16
	if m == 0xffff {
		e.redirect, e.target, p = true, le.Uint32(b[8:]), 12
	} else {
		e.cluster, e.blob = le.Uint32(b[8:]), le.Uint32(b[12:])
		if int(m) < len(z.mimes) {
			e.Mime = z.mimes[m]
		}
	}
	j := bytes.IndexByte(b[p:], 0)
	if j < 0 {
		return nil, 0, false
	}
	e.Path = string(b[p : p+j])
	p += j + 1
	k := bytes.IndexByte(b[p:], 0)
	if k < 0 {
		return nil, 0, false
	}
	e.Title = string(b[p : p+k])
	if e.Title == "" {
		e.Title = e.Path
	}
	return e, p + k + 1 + int(b[2]), true
}

func (z *Zim) Entry(i uint32) (*Entry, error) {
	if i >= z.entries {
		return nil, errNotFound
	}
	off, err := z.u64(z.pathPtr + int64(i)*8)
	if err != nil {
		return nil, err
	}
	for n := 512; n <= 64<<10; n *= 8 {
		m := n
		if off < 0 || off >= z.Size {
			return nil, io.ErrUnexpectedEOF
		}
		if off+int64(m) > z.Size {
			m = int(z.Size - off)
		}
		b, err := z.at(off, m)
		if err != nil {
			return nil, err
		}
		if e, _, ok := parseDirent(b, z, i); ok {
			return e, nil
		}
	}
	return nil, errors.New("beschädigter Eintrag")
}

func cmpNS(ns byte, s string, ns2 byte, s2 string) int {
	if ns != ns2 {
		return int(ns) - int(ns2)
	}
	return strings.Compare(s, s2)
}

func (z *Zim) Find(ns byte, path string) (*Entry, error) {
	lo, hi := uint32(0), z.entries
	for lo < hi {
		mid := lo + (hi-lo)/2
		e, err := z.Entry(mid)
		if err != nil {
			return nil, err
		}
		c := cmpNS(e.NS, e.Path, ns, path)
		if c == 0 {
			return e, nil
		}
		if c < 0 {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return nil, errNotFound
}

func (z *Zim) Resolve(e *Entry) (*Entry, error) {
	for n := 0; e.redirect; n++ {
		if n > 20 {
			return nil, errors.New("Weiterleitungsschleife")
		}
		var err error
		if e, err = z.Entry(e.target); err != nil {
			return nil, err
		}
	}
	return e, nil
}

// URLPath ist der Pfad, unter dem ein Eintrag ausgeliefert wird. Alte Archive
// verlinken über den Namensraum hinweg (../I/bild.jpg), darum bleibt er dort sichtbar.
func (z *Zim) URLPath(e *Entry) string {
	if z.newNS {
		return e.Path
	}
	return string(e.NS) + "/" + e.Path
}

func (z *Zim) Lookup(p string) (*Entry, error) {
	if z.newNS {
		return z.Find('C', p)
	}
	if len(p) > 2 && p[1] == '/' {
		if e, err := z.Find(p[0], p[2:]); err == nil {
			return e, nil
		}
	}
	return z.Find('A', p)
}

func (z *Zim) Main() (*Entry, error) {
	if e, err := z.Find('W', "mainPage"); err == nil {
		return z.Resolve(e)
	}
	e, err := z.Entry(z.mainPage)
	if err != nil {
		return nil, err
	}
	return z.Resolve(e)
}

func (z *Zim) Meta(name string) string {
	e, err := z.Find('M', name)
	if err != nil {
		return ""
	}
	b, err := z.Bytes(e)
	if err != nil || len(b) > 8192 {
		return ""
	}
	return string(b)
}

func (z *Zim) clusterRange(c uint32) (start, end int64, err error) {
	if c >= z.clusters {
		return 0, 0, errNotFound
	}
	if start, err = z.u64(z.clustPtr + int64(c)*8); err != nil {
		return
	}
	// Das Ende dient nur als obere Grenze. Offsets sind meist, aber nicht sicher, aufsteigend.
	end = z.Size - 16
	if c+1 < z.clusters {
		if n, e := z.u64(z.clustPtr + int64(c+1)*8); e == nil && n > start {
			end = n
		}
	}
	if start < 0 || start >= end || end > z.Size {
		err = io.ErrUnexpectedEOF
	}
	return
}

// rawBlob liefert Position und Länge eines unkomprimiert gespeicherten Eintrags.
var errCompressed = errors.New("komprimiert")

func (z *Zim) rawBlob(e *Entry) (off, size int64, err error) {
	start, end, err := z.clusterRange(e.cluster)
	if err != nil {
		return 0, 0, err
	}
	ib, err := z.at(start, 1)
	if err != nil {
		return 0, 0, err
	}
	if ib[0]&0xf > 1 {
		return 0, 0, errCompressed
	}
	w := int64(4)
	if ib[0]&0x10 != 0 {
		w = 8
	}
	get := func(i int64) (int64, error) {
		if w == 8 {
			return z.u64(start + 1 + i*8)
		}
		v, err := z.u32(start + 1 + i*4)
		return int64(v), err
	}
	first, err := get(0)
	if err != nil {
		return 0, 0, err
	}
	if int64(e.blob)+1 >= first/w {
		return 0, 0, errNotFound
	}
	a, err := get(int64(e.blob))
	if err != nil {
		return 0, 0, err
	}
	b, err := get(int64(e.blob) + 1)
	if err != nil {
		return 0, 0, err
	}
	if a < 0 || b < a || start+1+b > end {
		return 0, 0, io.ErrUnexpectedEOF
	}
	return start + 1 + a, b - a, nil
}

func (z *Zim) cluster(c uint32) ([]byte, error) {
	z.mu.Lock()
	if b, ok := z.cache[c]; ok {
		for i, o := range z.order {
			if o == c {
				z.order = append(append(z.order[:i:i], z.order[i+1:]...), c)
				break
			}
		}
		z.mu.Unlock()
		return b, nil
	}
	z.mu.Unlock()
	start, end, err := z.clusterRange(c)
	if err != nil {
		return nil, err
	}
	ib, err := z.at(start, 1)
	if err != nil {
		return nil, err
	}
	src := io.NewSectionReader(z.f, start+1, end-start-1)
	var r io.Reader
	switch ib[0] & 0xf {
	case 2:
		r, err = zlib.NewReader(src)
	case 3:
		r = bzip2.NewReader(src)
	case 4:
		r, err = xz.ReaderConfig{SingleStream: true}.NewReader(src)
	case 5:
		var d *zstd.Decoder
		// Nur ein Frame: dahinter können Bytes anderer Bereiche liegen.
		d, err = zstd.NewReader(src, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(maxCluster))
		if err == nil {
			defer d.Close()
			r = d
		}
	default:
		return nil, fmt.Errorf("unbekannte Kompression %d", ib[0]&0xf)
	}
	if err != nil {
		return nil, err
	}
	w := 4
	if ib[0]&0x10 != 0 {
		w = 8
	}
	// Erst die Offset-Tabelle lesen, dann genau so viel, wie sie ankündigt.
	head := make([]byte, w)
	if _, err = io.ReadFull(r, head); err != nil {
		return nil, err
	}
	first := offAt(head, w, 0)
	if first < int64(w) || first > maxCluster {
		return nil, errors.New("beschädigter Block")
	}
	table := make([]byte, first)
	copy(table, head)
	if _, err = io.ReadFull(r, table[w:]); err != nil {
		return nil, err
	}
	total := offAt(table, w, int(first)/w-1)
	if total < first || total > maxCluster {
		return nil, errors.New("beschädigter Block")
	}
	b := make([]byte, total)
	copy(b, table)
	if _, err = io.ReadFull(r, b[first:]); err != nil {
		return nil, err
	}
	if ib[0]&0x10 != 0 {
		b = append(b, 8)
	} else {
		b = append(b, 4)
	}
	z.mu.Lock()
	if _, ok := z.cache[c]; !ok {
		z.cache[c] = b
		z.order = append(z.order, c)
		z.cacheSize += len(b)
		for z.cacheSize > maxClusterCache && len(z.order) > 1 {
			z.cacheSize -= len(z.cache[z.order[0]])
			delete(z.cache, z.order[0])
			z.order = z.order[1:]
		}
	}
	z.mu.Unlock()
	return b, nil
}

func offAt(b []byte, w, i int) int64 {
	if w == 8 {
		return int64(binary.LittleEndian.Uint64(b[i*8:]))
	}
	return int64(binary.LittleEndian.Uint32(b[i*4:]))
}

// Reader liefert den Inhalt eines (aufgelösten) Eintrags mit wahlfreiem Zugriff.
func (z *Zim) Reader(e *Entry) (io.ReadSeeker, int64, error) {
	off, size, err := z.rawBlob(e)
	if err == nil {
		return io.NewSectionReader(z.f, off, size), size, nil
	}
	if err != errCompressed {
		return nil, 0, err
	}
	b, err := z.cluster(e.cluster)
	if err != nil {
		return nil, 0, err
	}
	w := int(b[len(b)-1])
	b = b[:len(b)-1]
	n := int(offAt(b, w, 0))/w - 1
	if int(e.blob) >= n {
		return nil, 0, errNotFound
	}
	a, c := offAt(b, w, int(e.blob)), offAt(b, w, int(e.blob)+1)
	if a < 0 || c < a || c > int64(len(b)) {
		return nil, 0, io.ErrUnexpectedEOF
	}
	return bytes.NewReader(b[a:c]), c - a, nil
}

func (z *Zim) Bytes(e *Entry) ([]byte, error) {
	e, err := z.Resolve(e)
	if err != nil {
		return nil, err
	}
	r, n, err := z.Reader(e)
	if err != nil {
		return nil, err
	}
	if n > maxCluster {
		return nil, errors.New("Eintrag zu groß")
	}
	return io.ReadAll(r)
}

func (z *Zim) titleEntry(i uint32) (*Entry, error) {
	n, err := z.u32(z.titleOff + int64(i)*4)
	if err != nil {
		return nil, err
	}
	return z.Entry(n)
}

func (z *Zim) contentNS() byte {
	if z.newNS {
		return 'C'
	}
	return 'A'
}

// PrefixSearch findet Titel, die mit s beginnen (Groß-/Kleinschreibung in den üblichen Varianten).
func (z *Zim) PrefixSearch(s string, limit int) []*Entry {
	var out []*Entry
	seen := map[uint32]bool{}
	ns := z.contentNS()
	for _, v := range caseVariants(s) {
		i := uint32(sort.Search(int(z.titleN), func(i int) bool {
			e, err := z.titleEntry(uint32(i))
			return err != nil || cmpNS(e.NS, e.Title, ns, v) >= 0
		}))
		for n := 0; i < z.titleN && n < limit; i, n = i+1, n+1 {
			e, err := z.titleEntry(i)
			if err != nil || e.NS != ns || !strings.HasPrefix(e.Title, v) {
				break
			}
			if !seen[e.Index] {
				seen[e.Index] = true
				out = append(out, e)
			}
		}
	}
	return out
}

func caseVariants(s string) []string {
	s = strings.TrimSpace(s)
	up := func(w string) string {
		r := []rune(w)
		if len(r) == 0 {
			return w
		}
		return strings.ToUpper(string(r[:1])) + string(r[1:])
	}
	words := strings.Fields(strings.ToLower(s))
	for i := range words {
		words[i] = up(words[i])
	}
	var out []string
	for _, v := range []string{s, up(s), up(strings.ToLower(s)), strings.Join(words, " "), strings.ToLower(s), strings.ToUpper(s)} {
		dup := v == ""
		for _, o := range out {
			dup = dup || o == v
		}
		if !dup {
			out = append(out, v)
		}
	}
	return out
}
