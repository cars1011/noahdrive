package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

func laufwerke(noah string) ([]laufwerk, error) {
	b, err := exec.Command("lsblk", "-J", "-b", "-o", "PATH,TYPE,TRAN,MODEL,VENDOR,SERIAL,LABEL,MOUNTPOINT,MAJ:MIN,SIZE,RO").Output()
	if err != nil {
		return nil, err
	}
	var st unix.Stat_t
	nr := ""
	if unix.Stat(noah, &st) == nil {
		nr = fmt.Sprintf("%d:%d", unix.Major(st.Dev), unix.Minor(st.Dev))
	}
	return leseLsblk(b, noah, nr)
}

// mitRechten startet dieses Programm mit Administratorrechten und wartet auf sein Ende.
func mitRechten(args ...string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if os.Geteuid() == 0 {
		return exec.Command(exe, args...).Run()
	}
	pk, err := exec.LookPath("pkexec")
	if err != nil {
		return errors.New("auf diesem System fehlt pkexec, starte NoahDrive dafür mit sudo")
	}
	// Vom Stick darf root manchmal nicht lesen oder ausführen. Eine Kopie im Temp-Ordner geht immer.
	dir, err := os.MkdirTemp("", "noahdrive")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	kopie := filepath.Join(dir, "noahdrive-schreiben")
	if err := kopiere(exe, kopie); err != nil {
		return err
	}
	return exec.Command(pk, append([]string{kopie}, args...)...).Run()
}

func kopiere(von, nach string) error {
	a, err := os.Open(von)
	if err != nil {
		return err
	}
	defer a.Close()
	b, err := os.OpenFile(nach, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(b, a); err != nil {
		b.Close()
		return err
	}
	return b.Close()
}

// bereite hängt alle Bereiche des Sticks aus und liefert den exklusiven Zugriff.
func bereite(l laufwerk) (func(bool) (geraet, error), func(), error) {
	b, err := exec.Command("lsblk", "-J", "-b", "-o", "PATH,MOUNTPOINT", l.ID).Output()
	if err != nil {
		return nil, nil, err
	}
	var v struct{ Blockdevices []blk }
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, nil, err
	}
	var geh func(x blk) error
	geh = func(x blk) error {
		for _, c := range x.Children {
			if err := geh(c); err != nil {
				return err
			}
		}
		if x.Mountpoint != "" {
			if out, err := exec.Command("umount", "--all-targets", x.Path).CombinedOutput(); err != nil {
				return errors.New(strings.TrimSpace(string(out)))
			}
		}
		return nil
	}
	for _, d := range v.Blockdevices {
		if err := geh(d); err != nil {
			return nil, nil, err
		}
	}
	return func(schreiben bool) (geraet, error) {
			// O_EXCL schlägt fehl, solange irgendetwas den Stick eingehängt hat.
			f, err := os.OpenFile(l.ID, os.O_RDWR|unix.O_EXCL, 0)
			// Nach dem Aushängen oder Schreiben liest das System den Stick oft noch kurz.
			for i := 0; i < 25 && errors.Is(err, unix.EBUSY); i++ {
				time.Sleep(200 * time.Millisecond)
				f, err = os.OpenFile(l.ID, os.O_RDWR|unix.O_EXCL, 0)
			}
			if err != nil {
				return nil, err
			}
			if !schreiben {
				unix.IoctlSetInt(int(f.Fd()), unix.BLKFLSBUF, 0) // vom Stick lesen, nicht aus dem Speicher
			}
			return f, nil
		}, func() {
			if f, err := os.Open(l.ID); err == nil {
				unix.IoctlSetInt(int(f.Fd()), unix.BLKRRPART, 0)
				f.Close()
			}
		}, nil
}
