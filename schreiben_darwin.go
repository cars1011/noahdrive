package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/sys/unix"
)

// plist ruft diskutil auf und wandelt die Ausgabe mit Bordmitteln in JSON um.
func plist(v any, args ...string) error {
	b, err := exec.Command("/usr/sbin/diskutil", args...).Output()
	if err != nil {
		return err
	}
	c := exec.Command("/usr/bin/plutil", "-convert", "json", "-o", "-", "-")
	c.Stdin = bytes.NewReader(b)
	if b, err = c.Output(); err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

type macInfo struct {
	BusProtocol, MediaName, IORegistryEntryName, VirtualOrPhysical, ParentWholeDisk string
	TotalSize, Size                                                                 int64
	Internal, WritableMedia, WholeDisk                                              bool
	APFSPhysicalStores                                                              []struct{ APFSPhysicalStore string }
}

var ganzeRe = regexp.MustCompile(`^(?:/dev/)?r?(disk\d+)`)

func ganze(dev string) string {
	if m := ganzeRe.FindStringSubmatch(dev); m != nil {
		return m[1]
	}
	return ""
}

// platteVon nennt die Laufwerke, auf denen ein Ordner liegt, auch hinter APFS.
func platteVon(dir string) (map[string]bool, error) {
	var s unix.Statfs_t
	if err := unix.Statfs(dir, &s); err != nil {
		return nil, err
	}
	dev := unix.ByteSliceToString(s.Mntfromname[:])
	out := map[string]bool{}
	if g := ganze(dev); g != "" {
		out[g] = true
	}
	var i macInfo
	if err := plist(&i, "info", "-plist", dev); err != nil {
		return nil, err
	}
	if g := ganze(i.ParentWholeDisk); g != "" {
		out[g] = true
	}
	for _, x := range i.APFSPhysicalStores {
		if g := ganze(x.APFSPhysicalStore); g != "" {
			out[g] = true
		}
	}
	if len(out) == 0 {
		return nil, errors.New("Das Laufwerk von NoahDrive ist nicht erkennbar")
	}
	return out, nil
}

func laufwerke(noah string) ([]laufwerk, error) {
	eigene, err := platteVon(noah)
	if err != nil {
		return nil, err
	}
	system, err := platteVon("/")
	if err != nil {
		return nil, err
	}
	var v struct {
		AllDisksAndPartitions []struct {
			DeviceIdentifier, VolumeName string
			Size                         int64
			Partitions                   []struct{ VolumeName string }
		}
	}
	if err := plist(&v, "list", "-plist", "external", "physical"); err != nil {
		return nil, err
	}
	out := []laufwerk{}
	for _, d := range v.AllDisksAndPartitions {
		var i macInfo
		if plist(&i, "info", "-plist", d.DeviceIdentifier) != nil || i.BusProtocol != "USB" || i.Internal || !i.WholeDisk || d.Size == 0 {
			continue
		}
		l := laufwerk{ID: d.DeviceIdentifier, Name: strings.TrimSpace(i.MediaName), Groesse: d.Size, Inhalt: []string{}, serie: i.IORegistryEntryName}
		if d.VolumeName != "" {
			l.Inhalt = append(l.Inhalt, d.VolumeName)
		}
		for _, p := range d.Partitions {
			if p.VolumeName != "" {
				l.Inhalt = append(l.Inhalt, p.VolumeName)
			}
		}
		switch {
		case eigene[d.DeviceIdentifier]:
			l.Sperre = sperreNoah
		case system[d.DeviceIdentifier]:
			l.Sperre = sperreSystem
		case !i.WritableMedia:
			l.Sperre = sperreLesen
		}
		l.pruefe()
		out = append(out, l)
	}
	return out, nil
}

// mitRechten startet dieses Programm über die Passwortabfrage von macOS.
func mitRechten(args ...string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return err
	}
	return exec.Command("/usr/bin/osascript", append([]string{
		"-e", "on run argv",
		"-e", "set c to \"\"",
		"-e", "repeat with a in argv",
		"-e", "set c to c & quoted form of (contents of a) & \" \"",
		"-e", "end repeat",
		"-e", "do shell script c with prompt \"NoahDrive möchte ein Linux-Image auf den gewählten USB-Stick schreiben.\" with administrator privileges",
		"-e", "end run", exe}, args...)...).Run()
}

func bereite(l laufwerk) (func(bool) (geraet, error), func(), error) {
	if ganze(l.ID) != l.ID {
		return nil, nil, errors.New("ungültiges Laufwerk")
	}
	aus := func() error {
		if out, err := exec.Command("/usr/sbin/diskutil", "unmountDisk", "force", l.ID).CombinedOutput(); err != nil {
			return errors.New(strings.TrimSpace(string(out)))
		}
		return nil
	}
	if err := aus(); err != nil {
		return nil, nil, err
	}
	return func(schreiben bool) (geraet, error) {
		if !schreiben {
			aus() // macOS hängt den fertigen Stick womöglich sofort wieder ein
			return os.Open("/dev/r" + l.ID)
		}
		return os.OpenFile("/dev/r"+l.ID, os.O_RDWR, 0)
	}, func() { exec.Command("/usr/sbin/diskutil", "eject", l.ID).Run() }, nil
}
