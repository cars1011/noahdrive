package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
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
	Etwa    bool   `json:"etwa"` // der Herausgeber nennt keine genaue Größe
	Da      bool   `json:"da"`
	url     string
	sum     string // leer, wenn der Herausgeber die Datei ohne neue Adresse aktualisiert
	filme   []film // statt url: mehrere Dateien, Datei ist dann ihr Ordner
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
	{ID: "bbk-ratgeber-leicht", Art: "buch", Titel: "BBK-Ratgeber in Leichter Sprache", Text: "Vorsorgen für Krisen und Katastrophen, 60 Seiten, kurze Sätze und viele Bilder",
		Datei: "BBK Ratgeber Leichte Sprache.pdf", Groesse: 9894918, url: "https://www.bbk.bund.de/SharedDocs/Downloads/DE/Leichte-Sprache/ratgeber-leichte-sprache_download.pdf?__blob=publicationFile"},
	{ID: "bbk-ratgeber-dgs", Art: "buch", Titel: "BBK-Ratgeber in Gebärdensprache", Text: "12 Filme in Deutscher Gebärdensprache", Etwa: true,
		Datei: "BBK Gebärdensprache", Groesse: 2e9, filme: dgsFilme},
	{ID: "bbk-ratgeber-en", Art: "buch", Titel: "BBK-Ratgeber auf Englisch (English)", Text: "Vorsorgen für Krisen und Katastrophen, 40 Seiten",
		Datei: "BBK Ratgeber Englisch.pdf", Groesse: 6087475, url: "https://www.bbk.bund.de/SharedDocs/Downloads/DE/Mediathek/Publikationen/Buergerinformationen/Ratgeber/Fremdsprachen/ratgeber-englisch_download.pdf?__blob=publicationFile"},
	{ID: "bbk-ratgeber-fr", Art: "buch", Titel: "BBK-Ratgeber auf Französisch (Français)", Text: "Vorsorgen für Krisen und Katastrophen, 40 Seiten",
		Datei: "BBK Ratgeber Französisch.pdf", Groesse: 5585472, url: "https://www.bbk.bund.de/SharedDocs/Downloads/DE/Mediathek/Publikationen/Buergerinformationen/Ratgeber/Fremdsprachen/ratgeber-franzoesisch_download.pdf?__blob=publicationFile"},
	{ID: "bbk-ratgeber-es", Art: "buch", Titel: "BBK-Ratgeber auf Spanisch (Español)", Text: "Vorsorgen für Krisen und Katastrophen, 40 Seiten",
		Datei: "BBK Ratgeber Spanisch.pdf", Groesse: 5871709, url: "https://www.bbk.bund.de/SharedDocs/Downloads/DE/Mediathek/Publikationen/Buergerinformationen/Ratgeber/Fremdsprachen/ratgeber-spanisch_donwload.pdf?__blob=publicationFile"}, // „donwload“ heißt die Datei beim BBK wirklich
	{ID: "bbk-ratgeber-tr", Art: "buch", Titel: "BBK-Ratgeber auf Türkisch (Türkçe)", Text: "Vorsorgen für Krisen und Katastrophen, 40 Seiten",
		Datei: "BBK Ratgeber Türkisch.pdf", Groesse: 5503915, url: "https://www.bbk.bund.de/SharedDocs/Downloads/DE/Mediathek/Publikationen/Buergerinformationen/Ratgeber/Fremdsprachen/ratgeber-tuerkisch_download.pdf?__blob=publicationFile"},
	{ID: "bbk-ratgeber-uk", Art: "buch", Titel: "BBK-Ratgeber auf Ukrainisch (Українська)", Text: "Vorsorgen für Krisen und Katastrophen, 40 Seiten",
		Datei: "BBK Ratgeber Ukrainisch.pdf", Groesse: 5780906, url: "https://www.bbk.bund.de/SharedDocs/Downloads/DE/Mediathek/Publikationen/Buergerinformationen/Ratgeber/Fremdsprachen/ratgeber-ukrainisch_download.pdf?__blob=publicationFile"},
	{ID: "bbk-ratgeber-ar", Art: "buch", Titel: "BBK-Ratgeber auf Arabisch (العربية)", Text: "Vorsorgen für Krisen und Katastrophen, 40 Seiten",
		Datei: "BBK Ratgeber Arabisch.pdf", Groesse: 5965704, url: "https://www.bbk.bund.de/SharedDocs/Downloads/DE/Mediathek/Publikationen/Buergerinformationen/Ratgeber/Fremdsprachen/ratgeber-arabisch_download.pdf?__blob=publicationFile"},
	{ID: "bbk-ratgeber-ru", Art: "buch", Titel: "BBK-Ratgeber auf Russisch (Русский)", Text: "Vorsorgen für Krisen und Katastrophen, 40 Seiten",
		Datei: "BBK Ratgeber Russisch.pdf", Groesse: 5712385, url: "https://www.bbk.bund.de/SharedDocs/Downloads/DE/Mediathek/Publikationen/Buergerinformationen/Ratgeber/Fremdsprachen/ratgeber-russisch_download.pdf?__blob=publicationFile"},
	{ID: "bbk-ratgeber-pl", Art: "buch", Titel: "BBK-Ratgeber auf Polnisch (Polski)", Text: "Vorsorgen für Krisen und Katastrophen, 40 Seiten",
		Datei: "BBK Ratgeber Polnisch.pdf", Groesse: 5931485, url: "https://www.bbk.bund.de/SharedDocs/Downloads/DE/Mediathek/Publikationen/Buergerinformationen/Ratgeber/Fremdsprachen/ratgeber-polnisch_download.pdf?__blob=publicationFile"},
}

// Die Filme zum BBK-Ratgeber, einzeln verlinkt auf
// https://www.bbk.bund.de/DE/Service/Gebaerdensprache/DGS-Videos-Ratgeber/dgs-videos-ratgeber_node.html
var dgsFilme = []film{
	{"BBK Gebärdensprache 01 Vorsorgen.mp4", dgsOrt + "01_BB25BBK_Ratgeber_gsv_2026.mp4"},
	{"BBK Gebärdensprache 02 Wenn der Alltag unterbrochen ist.mp4", dgsOrt + "02_BB25BBK_Ratgeber_gsv_2026.mp4"},
	{"BBK Gebärdensprache 05 Warnungen.mp4", dgsOrt + "05_BB25BBK_Ratgeber_gsv_2026.mp4"},
	{"BBK Gebärdensprache 07 Informationen in der Krise.mp4", dgsOrt + "07_BB25BBK_Ratgeber_gsv_2026.mp4"},
	{"BBK Gebärdensprache 08 Ängste und Sorgen 1.mp4", dgsOrt + "08_BB25BBK_Ratgeber_gsv_2026.mp4"},
	{"BBK Gebärdensprache 09 Ängste und Sorgen 2.mp4", dgsOrt + "09_BB25BBK_Ratgeber_gsv_2026.mp4"},
	{"BBK Gebärdensprache 10 Medizinische Notfälle.mp4", dgsOrt + "10_BB25BBK_Ratgeber_gsv_2026.mp4"},
	{"BBK Gebärdensprache 11 Kochen und heizen ohne Strom.mp4", dgsOrt + "11_BB25BBK_Ratgeber_gsv_2026.mp4"},
	{"BBK Gebärdensprache 12 Wenn es brennt.mp4", dgsOrt + "12_BB25BBK_Ratgeber_gsv_2026.mp4"},
	{"BBK Gebärdensprache 15 Schutz finden 1.mp4", dgsOrt + "15_BB25BBK_Ratgeber_gsv_2026.mp4"},
	{"BBK Gebärdensprache 16 Schutz finden 2.mp4", dgsOrt + "16_BB25BBK_Ratgeber_gsv_2026.mp4"},
	{"BBK Gebärdensprache 17 Checkliste.mp4", dgsOrt + "17_BB25BBK_Ratgeber_gsv_2026.mp4"},
}

const dgsOrt = "https://multimedia.gsb.bund.de/BBK/Video/Gebaerdensprache/Ratgeber-neu/"

type film struct{ datei, url string }

func (a *App) extraPath(e extra) string {
	if e.Art == "modell" {
		return filepath.Join(a.modelle, e.Datei)
	}
	return filepath.Join(a.dateien, "Ratgeber", e.Datei)
}

func (a *App) extraDa(e extra) bool {
	for _, f := range e.filme {
		if _, err := os.Stat(filepath.Join(a.extraPath(e), f.datei)); err != nil {
			return false
		}
	}
	_, err := os.Stat(a.extraPath(e))
	return err == nil
}

func (a *App) hExtras(w http.ResponseWriter, r *http.Request) {
	out := []extra{}
	for _, e := range extras {
		e.Da = a.extraDa(e)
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
	antworte(w, a.ladeExtra(in.ID, in.Ersetzen))
}

func (a *App) ladeExtra(id string, ersetzen bool) error {
	for _, e := range extras {
		if e.ID != id {
			continue
		}
		dst := a.extraPath(e)
		if a.extraDa(e) && !ersetzen {
			return &httpFehler{409, "Diese Datei ist schon auf dem Stick"}
		}
		if err := a.space(e.Groesse); err != nil {
			return &httpFehler{409, err.Error()}
		}
		os.MkdirAll(filepath.Dir(dst), 0o755)
		return konflikt(a.jobs.start(e.Titel, e.Datei, e.Groesse, func(ctx context.Context, set func(func(*job))) error {
			if e.filme != nil {
				return ladeFilme(ctx, e.filme, dst, ersetzen, set)
			}
			if e.sum == "" {
				return downloadPDF(ctx, e.url, dst, set)
			}
			return fetchVerified(ctx, []string{e.url}, e.sum, e.Groesse, dst, set)
		}))
	}
	return &httpFehler{404, "Unbekannter Inhalt"}
}

// ladeFilme lädt alle Filme eines Pakets nacheinander. Fertige Filme bleiben nach einem Abbruch liegen.
func ladeFilme(ctx context.Context, filme []film, ordner string, ersetzen bool, set func(func(*job))) error {
	if err := os.MkdirAll(ordner, 0o755); err != nil {
		return fmt.Errorf("Auf den Stick kann nicht geschrieben werden: %w", err)
	}
	var fertig int64
	for i, f := range filme {
		dst := filepath.Join(ordner, f.datei)
		if st, err := os.Stat(dst); err == nil && !ersetzen {
			fertig += st.Size()
			continue
		}
		n, err := ladeFilm(ctx, f.url, dst, func(n int64) {
			// Die Gesamtgröße ist geschätzt und wächst mit, falls die Filme größer sind.
			set(func(x *job) { x.Fertig, x.Gesamt = fertig+n, max(x.Gesamt, fertig+n) })
		})
		if err != nil {
			return fmt.Errorf("Film %d von %d: %w", i+1, len(filme), err)
		}
		fertig += n
	}
	set(func(x *job) { x.Fertig, x.Gesamt = fertig, fertig })
	return nil
}

func ladeFilm(ctx context.Context, u, dst string, stand func(int64)) (int64, error) {
	part := filepath.Join(filepath.Dir(dst), "."+filepath.Base(dst)+".part") // Punkt am Anfang: erscheint nicht unter „Dateien“
	f, err := os.Create(part)
	if err != nil {
		return 0, fmt.Errorf("Auf den Stick kann nicht geschrieben werden: %w", err)
	}
	defer os.Remove(part)
	defer f.Close()
	var have int64
	buf, last := make([]byte, 1<<20), time.Now()
	for fails := 0; ; {
		n, complete, err := fetchPart(ctx, u, f, &have, buf, func() {
			if time.Since(last) > 200*time.Millisecond {
				last = time.Now()
				stand(have)
			}
		})
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		if complete {
			break
		}
		if n > 0 {
			fails = 0
		}
		if fails++; fails > 5 {
			return 0, err
		}
		select {
		case <-time.After(time.Duration(fails) * time.Second):
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	kopf := make([]byte, 8)
	if _, err := f.ReadAt(kopf, 0); err != nil || string(kopf[4:]) != "ftyp" {
		return 0, errors.New("Der Herausgeber hat keinen Film geliefert. Versuche es später erneut.")
	}
	if err := f.Sync(); err != nil {
		return 0, err
	}
	f.Close()
	return have, os.Rename(part, dst)
}
