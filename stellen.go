package main

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
)

// Kleine Sprachmodelle verdrehen Anweisungen, manchmal ins Gegenteil. Wo eine Quelle auf dem Stick
// die Frage direkt beantwortet, zeigt NoahDrive deshalb deren Wortlaut, sofort und ohne Modell.

type direkteAntwort struct {
	Ernst   bool      `json:"ernst"` // Gesundheit oder Gefahr: Es gibt keine Zusammenfassung dazu
	Stellen []passage `json:"stellen"`
	Liest   bool      `json:"liest"` // Handbücher werden noch eingelesen, später gibt es vielleicht mehr
}

func (a *App) hStellen(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, a.direkt(clip(r.URL.Query().Get("frage"), 2000), r.URL.Query().Get("sprache")))
}

func (a *App) direkt(frage, gewaehlt string) direkteAntwort {
	out := direkteAntwort{Stellen: []passage{}}
	if wissensfrage.MatchString(fold(frage)) {
		return out
	}
	if ps := a.stichwortStellen(frage, gewaehlt); len(ps) > 0 {
		out.Stellen, out.Ernst = ps, ernsteAnleitung(ps[0].Pfad)
		return out
	}
	woerter := frageWoerter(frage)
	artikel, _, ernst := themaZu(woerter)
	var nur func(passage) bool
	if out.Ernst = ernst; ernst {
		out.Liest = len(a.offeneTexte()) > 0
		nur = a.gehoertZu(belegwoerter(woerter), artikel)
	}
	ps := a.lookupNur(frage, nil, 9000, nur)
	if len(ps) == 0 {
		return out
	}
	if ernst {
		// Ein Handbuch sagt, was zu tun ist, das Lexikon erklärt.
		slices.SortStableFunc(ps, func(x, y passage) int { return rang(x) - rang(y) })
	}
	if ps[0].Art == "anleitung" {
		if len(artikel) == 0 && ps[0].Pfad != "kalender" && !gedeckt(woerter, ps[0]) {
			return out
		}
		texte := map[string]string{}
		for _, x := range a.alleAnleitungen() {
			for i, t := range x.teile {
				texte[passage{ID: x.Sprache, Pfad: x.ID, Seite: i}.ort()] = t.text
			}
		}
		da := map[string]bool{}
		for _, p := range ps {
			if p.Art != "anleitung" || da[p.ort()] || len(out.Stellen) > 0 && ps[0].Pfad == "kalender" || len(out.Stellen) == 2 {
				continue
			}
			da[p.ort()] = true
			if t := texte[p.ort()]; t != "" {
				p.Text = t // der ganze Abschnitt, nicht nur das Stück für das Modell
			}
			out.Stellen = append(out.Stellen, p)
		}
		return out
	}
	if !ernst {
		return out
	}
	englischeFrage := englisch(frage)
	for _, p := range ps {
		if len(out.Stellen) < 2 && englisch(p.Text) == englischeFrage {
			out.Stellen = append(out.Stellen, p)
		}
	}
	if len(out.Stellen) == 0 { // lieber eine fremdsprachige Quelle als keine
		out.Stellen = ps[:min(2, len(ps))]
	}
	return out
}

// gehoertZu lässt bei Gesundheit und Gefahr nur Stellen durch, die nachweislich vom Thema handeln:
// Anleitungen mit dem Thema in der Überschrift, die fest zugeordneten Artikel und Handbuchseiten,
// auf denen das Thema mehrfach vorkommt. Eine falsche Stelle wäre hier schlimmer als keine.
func (a *App) gehoertZu(belege, artikel []string) func(passage) bool {
	titel := map[string]string{}
	for _, x := range a.alleAnleitungen() {
		titel[x.Sprache+"/"+x.ID] = x.Titel
	}
	return func(p passage) bool {
		switch p.Art {
		case "anleitung":
			return treffer(titel[p.ID+"/"+p.Pfad]+" "+p.Titel, belege) > 0
		case "archiv":
			return slices.ContainsFunc(artikel, func(t string) bool { return grundtitel(t) == grundtitel(p.Titel) })
		}
		return haeufig(p.Text, belege) >= 2
	}
}

func grundtitel(t string) string {
	return stem(strings.TrimSpace(strings.SplitN(fold(t), "(", 2)[0]))
}

// "Wer erfand die Photovoltaik?" oder "Wie viele Kaninchen leben in Australien?" fragt nicht nach einer Anleitung.
var wissensfrage = regexp.MustCompile(`^\W*(wer|wie viele|wann wurde|wo|woher|who|how many)\b`)

func rang(p passage) int {
	if p.Art == "archiv" {
		return 1
	}
	return 0
}

func (p passage) ort() string { return p.ID + "/" + p.Pfad + "/" + string(rune('0'+p.Seite)) }

// gedeckt: Mehr als die Hälfte der Wörter aus der Frage kommt im Abschnitt vor.
func gedeckt(woerter []string, p passage) bool {
	n, f := 0, fold(p.Titel+" "+p.Text)
	for _, w := range woerter {
		if strings.Contains(f, stem(w)) {
			n++
		}
	}
	return n*2 > len(woerter)
}

func englisch(s string) bool {
	en, de := 0, 0
	for _, w := range wordRe.FindAllString(strings.ToLower(s), -1) {
		if slices.Contains([]string{"the", "and", "of", "to", "is", "how", "what", "do", "with", "for"}, w) {
			en++
		} else if slices.Contains([]string{"der", "die", "das", "und", "ist", "wie", "was", "ich", "eine", "mit", "bei"}, w) {
			de++
		}
	}
	return en > de
}
