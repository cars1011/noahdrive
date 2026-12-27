package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

// mitRechten startet dieses Programm über die Sicherheitsabfrage von Windows. Der Pfad geht als
// Umgebungsvariable hinein, damit Sonderzeichen darin nichts auslösen.
func mitRechten(args ...string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	_, err = powershell(`$p=Start-Process -FilePath $env:NOAH_EXE -ArgumentList $env:NOAH_ARG -Verb RunAs -WindowStyle Hidden -Wait -PassThru; exit $p.ExitCode`,
		"NOAH_EXE="+exe, "NOAH_ARG="+strings.Join(args, " "))
	return err
}

type winGeraet struct{ *os.File }

func (g winGeraet) Sync() error {
	if err := g.File.Sync(); err != nil && !errors.Is(err, windows.ERROR_INVALID_FUNCTION) {
		return err
	}
	return nil
}

func bereite(l laufwerk) (func(bool) (geraet, error), func(), error) {
	n, err := strconv.Atoi(l.ID)
	if err != nil || n < 0 {
		return nil, nil, errors.New("ungültiges Laufwerk")
	}
	// Erst die Aufteilung entfernen: Windows verweigert sonst das Schreiben in eingehängte Bereiche.
	c := exec.Command(filepath.Join(os.Getenv("SystemRoot"), `System32\diskpart.exe`))
	c.Stdin = strings.NewReader("select disk " + strconv.Itoa(n) + "\r\nclean\r\nexit\r\n")
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if out, err := c.CombinedOutput(); err != nil {
		return nil, nil, errors.New("diskpart: " + clip(strings.TrimSpace(string(out)), 300))
	}
	return func(schreiben bool) (geraet, error) {
		art := os.O_RDONLY
		if schreiben {
			art = os.O_RDWR
		}
		f, err := os.OpenFile(`\\.\PhysicalDrive`+strconv.Itoa(n), art, 0)
		if err != nil {
			return nil, err
		}
		return winGeraet{f}, nil
	}, func() { powershell("Update-HostStorageCache") }, nil
}
