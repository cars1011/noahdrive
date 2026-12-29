package main

import (
	"os"

	"golang.org/x/sys/unix"
)

func isFAT32(dir string) bool {
	var s unix.Statfs_t
	return unix.Statfs(dir, &s) == nil && unix.ByteSliceToString(s.Fstypename[:]) == "msdos"
}

// ohnePuffer umgeht den Arbeitsspeicher, damit die Kontrolle wirklich vom Stick liest.
func ohnePuffer(f *os.File) { unix.FcntlInt(f.Fd(), unix.F_NOCACHE, 1) }

// volumes nennt eingehängte Laufwerke, auf die sich NoahDrive kopieren lässt.
func volumes(noah string) []volumen {
	var hier unix.Stat_t
	if unix.Stat(noah, &hier) != nil {
		return nil
	}
	out := []volumen{}
	ds, _ := os.ReadDir("/Volumes")
	for _, d := range ds {
		p := "/Volumes/" + d.Name()
		var st unix.Stat_t
		var fs unix.Statfs_t
		if !d.IsDir() || unix.Stat(p, &st) != nil || st.Dev == hier.Dev || unix.Statfs(p, &fs) != nil {
			continue
		}
		// Schreibgeschützt sind zum Beispiel geöffnete DMG-Dateien, nicht lokal sind Netzlaufwerke.
		if fs.Flags&unix.MNT_RDONLY != 0 || fs.Flags&unix.MNT_LOCAL == 0 || unix.ByteSliceToString(fs.Mntonname[:]) != p {
			continue
		}
		out = append(out, volumen{Pfad: p, Name: d.Name(), Format: unix.ByteSliceToString(fs.Fstypename[:]), Wechsler: true})
	}
	return out
}
