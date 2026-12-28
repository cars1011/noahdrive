package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

const eigenerBenutzer = 65532

// rechteAblegen läuft als Erstes im Container. Er startet als root, macht den Ordner „Inhalte“
// beschreibbar und gibt die Rechte dann für immer ab. Einen eigenen Ordner benutzt NoahDrive als
// dessen Besitzer. Gehört er root, etwa weil Docker ihn angelegt hat, bekommt „Inhalte“ einen
// eigenen Benutzer. Außerhalb von „Inhalte“ ändert sich nichts.
func rechteAblegen(ordner string) error {
	if os.Getuid() != 0 {
		return nil // mit --user gestartet
	}
	// Ohne Root-Rechte auf dem Rechner (rootless Docker, Podman) ist root im Container der normale Benutzer.
	if b, err := os.ReadFile("/proc/self/uid_map"); err == nil && strings.Join(strings.Fields(string(b)), " ") != "0 0 4294967295" {
		return nil
	}
	in := filepath.Join(ordner, "Inhalte")
	uid, gid := besitzer(in)
	if uid <= 0 {
		uid, gid = besitzer(ordner)
	}
	if uid <= 0 {
		uid, gid = eigenerBenutzer, eigenerBenutzer
	}
	if err := os.MkdirAll(in, 0o755); err != nil {
		return nichtBeschreibbar(ordner, err)
	}
	if err := uebergib(in, uid, gid); err != nil {
		// Manche Dateisysteme wie exFAT kennen keine Besitzer, und mit cap_drop darf root es nicht.
		// Dann geht es als root weiter, sonst wäre der Ordner gar nicht nutzbar.
		fmt.Fprintf(os.Stderr, "Hinweis: Der Besitzer von %s lässt sich nicht ändern (%v). NoahDrive läuft als root weiter.\n", in, err)
		return nil
	}
	if err := syscall.Setgroups([]int{gid}); err != nil {
		return keinWechsel(err)
	}
	if err := syscall.Setgid(gid); err != nil {
		return keinWechsel(err)
	}
	if err := syscall.Setuid(uid); err != nil {
		return keinWechsel(err)
	}
	return nil
}

func keinWechsel(err error) error {
	return fmt.Errorf("NoahDrive kann die Root-Rechte nicht abgeben (%v).\nDer Container braucht dafür: cap_add: [CHOWN, DAC_OVERRIDE, SETGID, SETUID]. Die aktuelle compose.yaml enthält das schon.", err)
}

func besitzer(p string) (uid, gid int) {
	st, err := os.Stat(p)
	if err != nil {
		return -1, -1
	}
	s := st.Sys().(*syscall.Stat_t)
	return int(s.Uid), int(s.Gid)
}

// uebergib ändert nur, was root oder dem eigenen Benutzer von NoahDrive gehört, und folgt keinen Verweisen.
func uebergib(ordner string, uid, gid int) error {
	return filepath.WalkDir(ordner, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		i, err := d.Info()
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if u := int(i.Sys().(*syscall.Stat_t).Uid); u == uid || u != 0 && u != eigenerBenutzer {
			return nil
		}
		return os.Lchown(p, uid, gid)
	})
}
