package main

import (
	"os"

	"golang.org/x/sys/unix"
)

func isFAT32(dir string) bool {
	var s unix.Statfs_t
	return unix.Statfs(dir, &s) == nil && s.Type == 0x4d44
}

// ohnePuffer verwirft, was noch im Arbeitsspeicher liegt, damit die Kontrolle wirklich vom Stick liest.
func ohnePuffer(f *os.File) { unix.Fadvise(int(f.Fd()), 0, 0, unix.FADV_DONTNEED) }

// volumes nennt eingehängte Laufwerke, auf die sich NoahDrive kopieren lässt.
func volumes(noah string) []volumen {
	b, _ := os.ReadFile("/proc/self/mounts")
	return leseMounts(string(b), func(p string) bool { return gleichesLaufwerk(p, noah) })
}

func gleichesLaufwerk(x, y string) bool {
	var a, b unix.Stat_t
	return unix.Stat(x, &a) != nil || unix.Stat(y, &b) != nil || a.Dev == b.Dev
}
