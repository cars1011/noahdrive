package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

func powershell(skript string, env ...string) ([]byte, error) {
	c := exec.Command(filepath.Join(os.Getenv("SystemRoot"), `System32\WindowsPowerShell\v1.0\powershell.exe`), "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command",
		"$ErrorActionPreference='Stop';[Console]::OutputEncoding=[Text.Encoding]::UTF8;"+skript)
	c.Env = append(os.Environ(), env...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	b, err := c.Output()
	var x *exec.ExitError
	if errors.As(err, &x) && len(x.Stderr) > 0 {
		err = errors.New(clip(strings.TrimSpace(string(x.Stderr)), 300))
	}
	return b, err
}

const winListe = `$a=@(Get-Disk | Where-Object { $_.BusType -eq 'USB' } | ForEach-Object {
$d=$_; $b=@(); $n=@(); $s=$false
foreach($p in @(Get-Partition -DiskNumber $d.Number -ErrorAction SilentlyContinue)){
 if($p.IsBoot -or $p.IsSystem){$s=$true}
 foreach($w in @($p.AccessPaths)){ if($w){$b+=[string]$w} }
 $v=$p | Get-Volume -ErrorAction SilentlyContinue
 if($v){ $n+=(([string]$v.DriveLetter).Trim([char]0)+' '+[string]$v.FileSystemLabel).Trim() } }
[pscustomobject]@{Nummer=[int]$d.Number;Name=[string]$d.FriendlyName;Serie=[string]$d.SerialNumber;Bus=[string]$d.BusType;Groesse=[int64]$d.Size;Boot=[bool]$d.IsBoot;System=[bool]($d.IsSystem -or $s);NurLesen=[bool]$d.IsReadOnly;Laufwerke=@($b);Namen=@($n)} })
ConvertTo-Json -InputObject $a -Depth 4 -Compress`

func laufwerke(noah string) ([]laufwerk, error) {
	b, err := powershell(winListe)
	if err != nil {
		return nil, err
	}
	// Auf welchem Laufwerk NoahDrive liegt, nennt Windows am sichersten über die Kennung des Volumes.
	wurzel := make([]uint16, 512)
	p, err := windows.UTF16PtrFromString(noah)
	if err != nil {
		return nil, err
	}
	if err := windows.GetVolumePathName(p, &wurzel[0], uint32(len(wurzel))); err != nil {
		return nil, err
	}
	pfad := windows.UTF16ToString(wurzel)
	guid := make([]uint16, 128)
	windows.GetVolumeNameForVolumeMountPoint(&wurzel[0], &guid[0], uint32(len(guid)))
	return leseGetDisk(b, pfad, windows.UTF16ToString(guid))
}
