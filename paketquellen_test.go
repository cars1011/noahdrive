package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestSauber(t *testing.T) {
	for _, p := range []string{"../x", "/etc/passwd", "a/../../b", "a\\b", "", ".."} {
		if _, ok := sauber(p); ok {
			t.Errorf("%q durchgelassen", p)
		}
	}
	if p, ok := sauber("pool/main/a/a_1%3a2+b~c.deb"); !ok || p != "pool/main/a/a_1%3a2+b~c.deb" {
		t.Error(p)
	}
}

func TestAlteKernel(t *testing.T) {
	p := func(suite, name string) debPaket { return debPaket{name, suite, pqDatei{name + suite, 1, ""}} }
	l := ohneAlteKernel([]debPaket{
		p("noble", "linux-image-6.8.0-31-generic"), p("noble-updates", "linux-image-6.8.0-40-generic"), p("noble-updates", "linux-image-6.8.0-100-generic"),
		p("noble-updates", "linux-image-6.11.0-9-generic"), p("noble-updates", "linux-image-6.8.0-99-lowlatency"), p("noble-updates", "linux-image-generic"), p("noble-updates", "vim"), p("noble-updates", "vim")})
	if len(l) != 6 {
		t.Errorf("%+v", l)
	}
	for _, x := range l {
		if x.pfad == "linux-image-6.8.0-40-genericnoble-updates" {
			t.Error("überholter Kernel blieb")
		}
	}
}

func TestEinrichtenIstShell(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip()
	}
	for _, s := range []pqStand{
		{ID: "debian", Ordner: "debian-13", Titel: "Debian 13", Codename: "trixie", Teile: []pqTeil{{Art: "apt", Dir: "debian", Suiten: []string{"trixie"}, Komponenten: []string{"main"}}}},
		{ID: "fedora", Ordner: "fedora-45", Titel: "Fedora 45", Codename: "45", Teile: []pqTeil{{Art: "rpm", Dir: "fedora"}}},
		{ID: "opensuse", Ordner: "opensuse-16.1", Titel: "openSUSE", Codename: "16.1", Teile: []pqTeil{{Art: "rpm", Dir: "oss"}}},
		{ID: "arch", Ordner: "arch", Titel: "Arch", Codename: "arch", Teile: []pqTeil{{Art: "pacman", Dir: "arch"}}},
	} {
		f := filepath.Join(t.TempDir(), "e.sh")
		os.WriteFile(f, []byte(einrichten(s)), 0o644)
		if b, err := exec.Command(sh, "-n", f).CombinedOutput(); err != nil {
			t.Errorf("%s: %s", s.ID, b)
		}
	}
}

// Mit NETZ=1 gegen die echten Server: Größen aller Quellen.
func TestEchteQuellen(t *testing.T) {
	if os.Getenv("NETZ") == "" {
		t.Skip("braucht Internet")
	}
	for _, o := range pqAngebote {
		t.Run(o.ID, func(t *testing.T) {
			t.Parallel()
			ctx, c := context.WithTimeout(context.Background(), 5*time.Minute)
			defer c()
			s, err := o.aktuell(ctx)
			if err != nil {
				t.Fatal(err)
			}
			for _, teil := range s.Teile {
				g, err := leseTeil(ctx, teil)
				if err != nil {
					t.Errorf("%s %s: %v", s.Titel, teil.Dir, err)
					continue
				}
				gross := map[string]bool{}
				for _, p := range g.pakete {
					gross[p.pfad] = true
				}
				t.Logf("%s (%s) %s: %s, %d Pakete, %d Verzeichnisdateien, z. B. %s", s.Titel, s.Codename, teil.Dir, human(g.summe()), len(g.pakete), len(g.verzeichnis), g.pakete[0].pfad)
			}
		})
	}
}
