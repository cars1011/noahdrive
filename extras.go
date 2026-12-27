package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
)

// extra ist ein fester Inhalt außerhalb des Kiwix-Katalogs: KI-Modelle und Handbücher.
// Handbücher der DGUV und des BBK sind urheberrechtlich geschützt. Sie liegen deshalb nicht
// bei, sondern werden auf Wunsch beim Herausgeber geladen.
type extra struct {
	ID      string `json:"id"`
	Art     string `json:"art"` // modell oder buch
	Titel   string `json:"titel"`
	Text    string `json:"text"`
	Datei   string `json:"datei"`
	Groesse int64  `json:"groesse"`
	Da      bool   `json:"da"`
	url     string
	sum     string // leer, wenn der Herausgeber die Datei ohne neue Adresse aktualisiert
}

var extras = []extra{
	{ID: "ki-gut", Art: "modell", Titel: "KI-Assistent: Qwen3.5 2B", Text: "Bessere Antworten. Braucht etwa 3 GB freien Arbeitsspeicher.",
		Datei: "Qwen3.5-2B-Q4_K_M.gguf", Groesse: 1280835840, sum: "aaf42c8b7c3cab2bf3d69c355048d4a0ee9973d48f16c731c0520ee914699223",
		url: "https://huggingface.co/unsloth/Qwen3.5-2B-GGUF/resolve/f6d5376be1edb4d416d56da11e5397a961aca8ae/Qwen3.5-2B-Q4_K_M.gguf"},
	{ID: "ki-stark", Art: "modell", Titel: "KI-Assistent: Qwen3.5 4B", Text: "Die besten Antworten. Für neuere Rechner mit mindestens 16 GB Arbeitsspeicher.",
		Datei: "Qwen3.5-4B-Q4_K_M.gguf", Groesse: 2740937888, sum: "00fe7986ff5f6b463e62455821146049db6f9313603938a70800d1fb69ef11a4",
		url: "https://huggingface.co/unsloth/Qwen3.5-4B-GGUF/resolve/e87f176479d0855a907a41277aca2f8ee7a09523/Qwen3.5-4B-Q4_K_M.gguf"},
	{ID: "ki-klein", Art: "modell", Titel: "KI-Assistent: Qwen3.5 0.8B", Text: "Schneller und kleiner, macht aber mehr Fehler. Für ältere Rechner.",
		Datei: "Qwen3.5-0.8B-Q4_K_M.gguf", Groesse: 532517120, sum: "bd258782e35f7f458f8aced1adc053e6e92e89bc735ba3be89d38a06121dc517",
		url: "https://huggingface.co/unsloth/Qwen3.5-0.8B-GGUF/resolve/6ab461498e2023f6e3c1baea90a8f0fe38ab64d0/Qwen3.5-0.8B-Q4_K_M.gguf"},
	{ID: "dguv-handbuch", Art: "buch", Titel: "Handbuch zur Ersten Hilfe", Text: "DGUV Information 204-007, 120 Seiten, deutsch",
		Datei: "Erste-Hilfe-Handbuch (DGUV 204-007).pdf", Groesse: 4553068, url: "https://publikationen.dguv.de/widgets/pdf/download/article/826"},
	{ID: "dguv-anleitung", Art: "buch", Titel: "Anleitung zur Ersten Hilfe", Text: "DGUV Information 204-006, Kurzfassung, deutsch",
		Datei: "Erste Hilfe kurz (DGUV 204-006).pdf", Groesse: 2319417, url: "https://publikationen.dguv.de/widgets/pdf/download/article/698"},
	{ID: "bbk-ratgeber", Art: "buch", Titel: "Vorsorgen für Krisen und Katastrophen", Text: "Ratgeber des Bundesamts für Bevölkerungsschutz, deutsch",
		Datei: "BBK Vorsorgen für Krisen und Katastrophen.pdf", Groesse: 7807979, url: "https://www.bbk.bund.de/SharedDocs/Downloads/DE/Mediathek/Publikationen/Buergerinformationen/Ratgeber/BBK-Vorsorgen-fuer-Krisen-und-Katastrophen.pdf?__blob=publicationFile"},
	{ID: "bbk-checkliste", Art: "buch", Titel: "Checklisten zur Vorsorge", Text: "Bundesamt für Bevölkerungsschutz, deutsch",
		Datei: "BBK Checklisten.pdf", Groesse: 402089, url: "https://www.bbk.bund.de/SharedDocs/Downloads/DE/Mediathek/Publikationen/Buergerinformationen/Ratgeber/Checklisten-zur-Vorsorge-Krisen-und-Katastrophen.pdf?__blob=publicationFile"},
}

func (a *App) extraPath(e extra) string {
	if e.Art == "modell" {
		return filepath.Join(a.modelle, e.Datei)
	}
	return filepath.Join(a.dateien, "Ratgeber", e.Datei)
}

func (a *App) hExtras(w http.ResponseWriter, r *http.Request) {
	out := []extra{}
	for _, e := range extras {
		_, err := os.Stat(a.extraPath(e))
		e.Da = err == nil
		out = append(out, e)
	}
	writeJSON(w, out)
}

func (a *App) hExtraDownload(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID       string
		Ersetzen bool
	}
	json.NewDecoder(r.Body).Decode(&in)
	for _, e := range extras {
		if e.ID != in.ID {
			continue
		}
		dst := a.extraPath(e)
		if _, err := os.Stat(dst); err == nil && !in.Ersetzen {
			httpErr(w, 409, "Diese Datei ist schon auf dem Stick")
			return
		}
		if err := a.space(e.Groesse); err != nil {
			httpErr(w, 409, err.Error())
			return
		}
		os.MkdirAll(filepath.Dir(dst), 0o755)
		err := a.jobs.start(e.Titel, e.Datei, e.Groesse, func(ctx context.Context, set func(func(*job))) error {
			if e.sum == "" {
				return downloadPDF(ctx, e.url, dst, set)
			}
			return fetchVerified(ctx, []string{e.url}, e.sum, e.Groesse, dst, set)
		})
		if err != nil {
			httpErr(w, 409, err.Error())
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
		return
	}
	httpErr(w, 404, "Unbekannter Inhalt")
}
