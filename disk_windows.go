package main

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

func freeSpace(dir string) uint64 {
	p, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return 0
	}
	var free uint64
	if windows.GetDiskFreeSpaceEx(p, &free, nil, nil) != nil {
		return 0
	}
	return free
}

func isFAT32(dir string) bool {
	p, err := windows.UTF16PtrFromString(filepath.VolumeName(dir) + `\`)
	if err != nil {
		return false
	}
	var fs [32]uint16
	if windows.GetVolumeInformation(p, nil, 0, nil, nil, nil, &fs[0], uint32(len(fs))) != nil {
		return false
	}
	return windows.UTF16ToString(fs[:]) == "FAT32"
}

// ohnePuffer gibt es unter Windows nicht nachträglich. Bei großen Mengen liest die Kontrolle trotzdem vom Stick.
func ohnePuffer(*os.File) {}

// volumes nennt Laufwerke, auf die sich NoahDrive kopieren lässt.
func volumes(noah string) []volumen {
	out := []volumen{}
	system := strings.ToUpper(os.Getenv("SystemDrive"))
	hier := strings.ToUpper(filepath.VolumeName(noah))
	maske, _ := windows.GetLogicalDrives()
	for i := range 26 {
		l := string(rune('A'+i)) + ":"
		if maske&(1<<i) == 0 || l == system || l == hier {
			continue
		}
		p, err := windows.UTF16PtrFromString(l + `\`)
		if err != nil {
			continue
		}
		art := windows.GetDriveType(p)
		var name, format [261]uint16
		var merkmale uint32
		if art != windows.DRIVE_REMOVABLE && art != windows.DRIVE_FIXED || windows.GetVolumeInformation(p, &name[0], uint32(len(name)), nil, nil, &merkmale, &format[0], uint32(len(format))) != nil || merkmale&windows.FILE_READ_ONLY_VOLUME != 0 {
			continue
		}
		out = append(out, volumen{Pfad: l + `\`, Name: strings.TrimSpace(windows.UTF16ToString(name[:]) + " (" + l + ")"), Format: windows.UTF16ToString(format[:]), Wechsler: art == windows.DRIVE_REMOVABLE})
	}
	return out
}
