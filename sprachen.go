package main

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// Fragen in anderen Sprachen als Deutsch. Übersetzte Anleitungen haben dieselben Abschnitte wie die
// deutschen. Welche Wörter zu welchem Abschnitt führen, steht je Sprache in stichworte.txt:
//
//	01-erste-hilfe/7 bleeding|blood
//
// Das ist einfach genug, um es zu prüfen, und zeigt nie eine erfundene Antwort.

var spracheWoerter = map[string][]string{
	"de": {"der", "die", "das", "und", "ist", "wie", "was", "ich", "ein", "eine", "einen", "einem", "mit", "bei", "tun", "fuer", "gegen", "man", "wann", "nicht", "zu"},
	"en": {"the", "and", "of", "to", "is", "how", "what", "do", "does", "with", "for", "my", "when", "can", "not", "a", "are", "without", "he", "she", "her", "his", "has", "i", "it", "someone", "there"},
	"es": {"el", "la", "los", "las", "que", "como", "una", "un", "para", "con", "si", "por", "mi", "cuando", "es", "hacer", "hago", "sin", "de", "del", "se"},
	"fr": {"le", "la", "les", "que", "comment", "une", "un", "pour", "avec", "si", "mon", "ma", "quand", "est", "faire", "je", "sans", "de", "des", "du", "en", "cas", "faut", "il", "elle", "a", "mal", "au"},
	"tr": {"ne", "nasil", "icin", "bir", "ve", "ile", "mi", "mu", "yapmaliyim", "yapilir", "nedir", "zaman", "var", "olmadan", "durumunda", "yaparim", "gerekir"},
}

// frageSprache erkennt die Schrift oder zählt häufige kleine Wörter. Im Zweifel gilt die in der
// Oberfläche gewählte Sprache, sonst Deutsch.
func frageSprache(frage, gewaehlt string) string {
	schrift := map[string]int{}
	for _, r := range frage {
		switch {
		case unicode.Is(unicode.Han, r):
			schrift["zh"]++
		case unicode.Is(unicode.Arabic, r):
			schrift["ar"]++
		case unicode.Is(unicode.Devanagari, r):
			schrift["hi"]++
		case unicode.Is(unicode.Cyrillic, r):
			schrift["uk"]++
		}
	}
	for s, n := range schrift {
		if n >= 2 {
			return s
		}
	}
	if strings.ContainsAny(frage, "ığşİĞŞ") {
		return "tr"
	}
	if strings.ContainsAny(frage, "¿¡ñ") {
		return "es"
	}
	best, punkte := cmp.Or(gewaehlt, "de"), 0
	for _, s := range []string{"de", "en", "es", "fr", "tr"} {
		n := 0
		for _, w := range wordRe.FindAllString(schlicht(frage), -1) {
			if slices.Contains(spracheWoerter[s], w) {
				n++
			}
		}
		if n > punkte {
			best, punkte = s, n
		}
	}
	return best
}

var ohneAkzent = strings.NewReplacer("ı", "i", "i̇", "i", "ş", "s", "ğ", "g", "ë", "e", "ï", "i", "œ", "oe", "’", "'", "أ", "ا", "إ", "ا", "آ", "ا", "ى", "ي", "ة", "ه",
	"ँ", "ं", "\u0958", "क", "\u0959", "ख", "\u095A", "ग", "\u095B", "ज", "\u095C", "ड", "\u095D", "ढ", "\u095E", "फ")

func schlicht(s string) string {
	return strings.Map(func(r rune) rune { // arabische Kurzvokale und den Punkt unter Hindi-Buchstaben lassen viele weg
		if r >= 0x064B && r <= 0x0652 || r == 0x093C {
			return -1
		}
		return r
	}, ohneAkzent.Replace(fold(s)))
}

type stichwort struct {
	anleitung string
	teil      int
	woerter   []string
}

func (a *App) stichworte(sprache string) []stichwort {
	for _, f := range a.anleitungOrte() {
		b, ok := leseText(f, sprache+"/stichworte.txt")
		if !ok {
			continue
		}
		out := []stichwort{}
		for _, z := range strings.Split(string(b), "\n") {
			ort, woerter, _ := strings.Cut(strings.TrimSpace(z), " ")
			id, teil, ok := strings.Cut(ort, "/")
			n := 0
			for _, c := range teil {
				n = n*10 + int(c-'0')
			}
			if !ok || woerter == "" || n < 0 || n > 99 {
				continue
			}
			s := stichwort{anleitung: id, teil: n}
			for _, w := range strings.Split(woerter, "|") {
				if w = strings.TrimSpace(schlicht(w)); w != "" {
					s.woerter = append(s.woerter, w)
				}
			}
			out = append(out, s)
		}
		return out
	}
	return nil
}

// stichwortStellen liefert höchstens zwei Abschnitte. Das längste gefundene Stichwort gewinnt.
func (a *App) stichwortStellen(frage, gewaehlt string) []passage {
	sprache := frageSprache(frage, gewaehlt)
	liste := a.stichworte(sprache)
	if sprache == "de" || len(liste) == 0 {
		return nil
	}
	f := " " + strings.Join(wordRe.FindAllString(schlicht(frage), -1), " ") + " "
	punkte := map[*stichwort]int{}
	treffer := []*stichwort{}
	for i := range liste {
		s := &liste[i]
		for _, w := range s.woerter {
			if stichwortTrifft(f, w, sprache) {
				punkte[s] += len([]rune(w)) + 2
			}
		}
		if punkte[s] > 0 {
			treffer = append(treffer, s)
		}
	}
	slices.SortStableFunc(treffer, func(x, y *stichwort) int { return punkte[y] - punkte[x] })
	out := []passage{}
	for _, s := range treffer {
		if len(out) == 2 || len(out) == 1 && punkte[s]*2 < punkte[treffer[0]] {
			break
		}
		for _, x := range a.alleAnleitungen() {
			if x.Sprache == sprache && x.ID == s.anleitung && s.teil < len(x.teile) && x.teile[s.teil].text != "" {
				t := x.teile[s.teil]
				titel := t.titel
				if titel == "" {
					titel = x.Titel
				}
				out = append(out, passage{Titel: titel, Werk: x.Titel, Text: t.text, Art: "anleitung", ID: sprache, Pfad: x.ID, Seite: s.teil, punkt: float64(punkte[s])})
			}
		}
	}
	return out
}

// Lange Stichwörter gelten auch als Wortanfang, kurze nur als ganzes Wort: "tick" steckt auch in
// "ticket". Ein Stern am Ende erlaubt den Wortanfang trotzdem.
// "broke+leg" verlangt beide Wörter, egal was dazwischen steht.
func stichwortTrifft(frage, w, sprache string) bool {
	if x, y, ok := strings.Cut(w, "+"); ok {
		return stichwortTrifft(frage, x, sprache) && stichwortTrifft(frage, y, sprache)
	}
	if sprache == "zh" || sprache == "ar" {
		return strings.Contains(frage, w) // Chinesisch trennt keine Wörter, Arabisch hängt Artikel und Bindewörter vorn an
	}
	if v, ok := strings.CutSuffix(w, "*"); ok {
		return strings.Contains(frage, " "+v)
	}
	if len([]rune(w)) <= 4 {
		return strings.Contains(frage, " "+w+" ") || strings.Contains(frage, " "+w+"s ")
	}
	return strings.Contains(frage, " "+w)
}

func ernsteAnleitung(id string) bool {
	return slices.ContainsFunc([]string{"01-", "02-", "04-", "05-", "20-", "30-", "40-", "45-"}, func(p string) bool { return strings.HasPrefix(id, p) })
}
