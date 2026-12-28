package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Freigabe im lokalen Netz: NoahDrive lauscht zusätzlich auf den privaten Adressen des
// Rechners, damit Handys und Tablets mitlesen können. Öffentliche Adressen bleiben zu.

type settings struct {
	WlanAus bool   `json:"wlanAus"`
	Auto    string `json:"auto,omitempty"` // nur im Container: Abstand der Aktualisierung, siehe auto.go
}

func (a *App) settingsFile() string {
	return filepath.Join(filepath.Dir(a.archive), "einstellungen.json")
}

func (a *App) loadSettings() (s settings) {
	if b, err := os.ReadFile(a.settingsFile()); err == nil {
		json.Unmarshal(b, &s)
	}
	return
}

// saveSettings erwartet, dass lanMu gehalten wird.
func (a *App) saveSettings() error {
	b, _ := json.Marshal(a.settings)
	return os.WriteFile(a.settingsFile(), b, 0o644)
}

func privateIPs() []string {
	out := []string{}
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		n := strings.ToLower(i.Name)
		skip := i.Flags&net.FlagUp == 0
		// Interne Netze von Docker und virtuellen Maschinen erreicht kein Handy.
		for _, p := range []string{"docker", "br-", "veth", "virbr", "vmnet", "vboxnet", "vethernet", "virtualbox", "vmware"} {
			skip = skip || strings.HasPrefix(n, p)
		}
		if skip {
			continue
		}
		addrs, _ := i.Addrs()
		for _, ad := range addrs {
			if ipn, ok := ad.(*net.IPNet); ok && ipn.IP.To4() != nil && ipn.IP.IsPrivate() {
				out = append(out, ipn.IP.String())
			}
		}
	}
	return out
}

// syncLAN gleicht die offenen Adressen mit dem aktuellen Netz ab.
func (a *App) syncLAN() {
	a.lanMu.Lock()
	defer a.lanMu.Unlock()
	want := []string{}
	if !a.settings.WlanAus {
		want = privateIPs()
	}
	for ip, ls := range a.lan {
		if !slices.Contains(want, ip) {
			for _, l := range ls {
				l.Close()
			}
			delete(a.lan, ip)
		}
	}
	for _, ip := range want {
		if a.lan[ip] != nil {
			continue
		}
		l1, err := net.Listen("tcp", fmt.Sprintf("%s:%d", ip, a.port))
		if err != nil {
			continue
		}
		l2, err := net.Listen("tcp", fmt.Sprintf("%s:%d", ip, a.contentPort))
		if err != nil {
			l1.Close()
			continue
		}
		go http.Serve(l1, a.app)
		go http.Serve(l2, a.content)
		a.lan[ip] = []net.Listener{l1, l2}
	}
}

func (a *App) watchLAN() {
	for {
		time.Sleep(8 * time.Second)
		a.syncLAN()
	}
}

func (a *App) lanIPs() []string {
	a.lanMu.Lock()
	defer a.lanMu.Unlock()
	out := []string{}
	for ip := range a.lan {
		out = append(out, ip)
	}
	slices.Sort(out)
	return out
}

func (a *App) hLAN(w http.ResponseWriter, r *http.Request) {
	var in struct{ An bool }
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		httpErr(w, 400, "Ungültige Anfrage")
		return
	}
	a.lanMu.Lock()
	a.settings.WlanAus = !in.An
	a.saveSettings()
	a.lanMu.Unlock()
	a.syncLAN()
	writeJSON(w, map[string]any{"wlan": a.lanIPs()})
}
