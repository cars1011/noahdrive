package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// Auswertung der Laufwerksliste von Linux. Sie steht für sich, damit die Tests sie überall prüfen.

type blk struct {
	Path, Type, Tran, Model, Vendor, Serial, Label, Mountpoint string
	Nr                                                         string `json:"maj:min"`
	Size                                                       json.Number
	Ro                                                         any
	Children                                                   []blk
}

func leseLsblk(b []byte, noah, nr string) ([]laufwerk, error) {
	var v struct{ Blockdevices []blk }
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	out := []laufwerk{}
	for _, d := range v.Blockdevices {
		if d.Type != "disk" || d.Tran != "usb" {
			continue
		}
		size, _ := d.Size.Int64()
		if size == 0 {
			continue // Kartenleser ohne Karte
		}
		l := laufwerk{ID: d.Path, Name: strings.Join(strings.Fields(d.Vendor+" "+d.Model), " "), Groesse: size, Inhalt: []string{}, serie: d.Serial}
		if s := fmt.Sprint(d.Ro); s == "true" || s == "1" {
			l.Sperre = sperreLesen
		}
		var geh func(x blk)
		geh = func(x blk) {
			if x.Label != "" {
				l.Inhalt = append(l.Inhalt, x.Label)
			}
			m := x.Mountpoint
			if x.Nr == nr || m != "" && m != "/" && (noah == m || strings.HasPrefix(noah, m+"/")) {
				l.Sperre = sperreNoah
			} else if m != "" && l.Sperre != sperreNoah && !strings.HasPrefix(m, "/media/") && !strings.HasPrefix(m, "/run/media/") && !strings.HasPrefix(m, "/mnt") {
				l.Sperre = sperreSystem
			}
			for _, c := range x.Children {
				geh(c)
			}
		}
		geh(d)
		l.pruefe()
		out = append(out, l)
	}
	return out, nil
}

// leseMounts sucht in /proc/self/mounts nach Laufwerken, auf die sich NoahDrive kopieren lässt.
func leseMounts(s string, tabu func(string) bool) []volumen {
	out, da := []volumen{}, map[string]bool{}
	for z := range strings.Lines(s) {
		f := strings.Fields(z)
		if len(f) < 4 || !slices.Contains([]string{"exfat", "vfat", "ntfs", "ntfs3", "fuseblk", "ext2", "ext3", "ext4", "btrfs", "f2fs", "xfs", "hfsplus"}, f[2]) || !slices.Contains(strings.Split(f[3], ","), "rw") {
			continue
		}
		p := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`).Replace(f[1])
		if !strings.HasPrefix(p, "/media/") && !strings.HasPrefix(p, "/run/media/") && p != "/mnt" && !strings.HasPrefix(p, "/mnt/") || da[p] || tabu(p) {
			continue
		}
		da[p] = true
		out = append(out, volumen{Pfad: p, Name: filepath.Base(p), Format: f[2], Wechsler: true})
	}
	return out
}
