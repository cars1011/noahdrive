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
	Notruf  bool      `json:"notruf"` // Lebensgefahr: 112 steht groß darüber
	Ernst   bool      `json:"ernst"`  // Gesundheit oder Gefahr: Es gibt keine Zusammenfassung dazu
	Stellen []passage `json:"stellen"`
	Sprache string    `json:"sprache"` // in dieser Sprache wurde gefragt
	Liest   bool      `json:"liest"`   // Handbücher werden noch eingelesen, später gibt es vielleicht mehr
}

func (a *App) hStellen(w http.ResponseWriter, r *http.Request) {
	if q := r.URL.Query(); q.Get("nur") == "sprache" {
		// Ohne Nachschlagen antwortet nur das Modell, aber nicht, wenn ein Leben in Gefahr ist.
		d := a.direkt(clip(q.Get("frage"), 2000), q.Get("sprache"))
		if !d.Notruf && !slices.ContainsFunc(d.Stellen, passage.lebensmuede) {
			d = direkteAntwort{Stellen: []passage{}, Sprache: d.Sprache}
		}
		writeJSON(w, d)
		return
	}
	writeJSON(w, a.direkt(clip(r.URL.Query().Get("frage"), 2000), r.URL.Query().Get("sprache")))
}

func (a *App) direkt(frage, gewaehlt string) direkteAntwort {
	out := direkteAntwort{Stellen: []passage{}, Sprache: frageSprache(frage, gewaehlt)}
	ps := a.stichwortStellen(frage, gewaehlt)
	// Wer nicht mehr leben will, bekommt nie etwas anderes zu sehen, wie auch immer gefragt wurde.
	if l := a.lebensmuedeStelle(frage, out.Sprache); len(l) > 0 {
		out.Stellen, out.Ernst, out.Sprache = l, true, l[0].ID
		if j := slices.IndexFunc(ps, passage.lebensgefahr); j >= 0 { // etwa schon Tabletten genommen
			out.Stellen, out.Notruf = append(out.Stellen, ps[j]), true
		}
		return out
	}
	if wissensfrage.MatchString(fold(frage)) {
		return out
	}
	if len(ps) > 0 {
		out.Stellen, out.Ernst, out.Notruf = ps[:min(2, len(ps))], ernsteAnleitung(ps[0].Pfad), ps[0].lebensgefahr()
		return out
	}
	woerter := frageWoerter(frage, out.Sprache)
	artikel, _, ernst := themaZu(woerter)
	var nur func(passage) bool
	if out.Ernst = ernst; ernst {
		out.Liest = len(a.offeneTexte()) > 0
		nur = a.gehoertZu(belegwoerter(woerter), artikel)
	}
	ps = a.lookupNur(frage, out.Sprache, nil, 9000, nur)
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
		out.Notruf = len(out.Stellen) > 0 && out.Stellen[0].lebensgefahr()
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
var wissensfrage = regexp.MustCompile(`^\W*(wer|wie viele|wann wurde|wo|woher|who|how many|quien(es)? (es|era|fue|invento|descubrio|escribio)|qui (est|etait|fut|a (invente|decouvert|ecrit)))\b|\bkimdir|^\W*kim(di| icat| buldu| yazdi)\b|^\W*хто (так|був|була|є|винайшов|відкрив|написав)|^\W*من (هو|هي|كان|كانت|اخترع|اكتشف|كتب) |कौन (था|थे|थी|है|हैं)|किसने|是谁|谁是|谁发明|谁写|谁发现`)

// "Wer war Gandhi?" und "Was ist ein Vulkan?" beantwortet der Anfang des gleichnamigen Artikels.
var erklaerfrage = regexp.MustCompile(`^\W*(wer (ist|war|sind|waren)|was (ist|sind|war|bedeutet)|who (is|was|are|were)|what (is|are|was)|que (es|son|fue)|quien(es)? (es|era|fue)|qui (est|etait|fut)|qu ?['’]?est ce (que|qu))\b|\b(kimdir|kimdi|nedir)\b|хто так|що таке|хто (був|була)|^\W*(من|ما) (هو|هي|كان|كانت) |(कौन|क्या) (था|थे|थी|है|हैं)|是谁|谁是|什么是|是什么`)

func rang(p passage) int {
	if p.Art == "archiv" {
		return 1
	}
	return 0
}

// Abschnitte, bei denen jede Minute zählt.
var lebensgefahr = map[string][]int{"01-erste-hilfe": {2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 20, 21}, "04-gefahren": {5, 6}, "02-rettung": {10, 11, 12},
	"41-geburt-baby": {1, 4, 5, 6, 7, 8, 10}, "42-medikamente-pflege": {4, 5, 6}}

func (p passage) lebensgefahr() bool {
	return p.Art == "anleitung" && slices.Contains(lebensgefahr[p.Pfad], p.Seite)
}

func (p passage) lebensmuede() bool { return p.Pfad == "04-gefahren" && p.Seite == 13 }

func (p passage) ort() string { return p.ID + "/" + p.Pfad + "/" + string(rune('0'+p.Seite)) }

// gedeckt: Mehr als die Hälfte der Wörter aus der Frage kommt im Abschnitt vor, und zwar am Anfang
// eines Wortes: Läuse sind keine Blattläuse. Ein einzelnes Wort irgendwo im Text ist Zufall, dann
// muss es in der Überschrift stehen. Lieber nichts zeigen als etwas Unpassendes.
func gedeckt(woerter []string, p passage) bool {
	n, kopf := 0, false
	titel, f := " "+strings.Join(wordRe.FindAllString(fold(p.Titel), -1), " "), " "+strings.Join(wordRe.FindAllString(fold(p.Text), -1), " ")
	for _, w := range woerter {
		s := " " + stem(w)
		if strings.Contains(titel, s) {
			n++
			kopf = kopf || len(s) > 5 || strings.HasPrefix(titel, s) // "Haus" macht aus "Feuer im Haus" keinen Bauplan
		} else if strings.Contains(f, s) {
			n++
		}
	}
	return n*2 > len(woerter) && (kopf || n >= 3)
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
