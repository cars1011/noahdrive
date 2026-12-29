package main

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Fragen in anderen Sprachen als Deutsch. Übersetzte Anleitungen haben dieselben Abschnitte wie die
// deutschen. Welche Wörter zu welchem Abschnitt führen, steht je Sprache in stichworte.txt:
//
//	01-erste-hilfe/7 bleeding|blood
//
// Auf Deutsch stehen dort nur Notfälle in Alltagssprache, den Rest erledigen themen.go und die Suche.
// Das ist einfach genug, um es zu prüfen, und zeigt nie eine erfundene Antwort.

var spracheWoerter = map[string][]string{
	"de": {"der", "die", "das", "und", "ist", "wie", "was", "ich", "ein", "eine", "einen", "einem", "mit", "bei", "tun", "fuer", "gegen", "man", "wann", "nicht", "zu", "wer", "war", "warum", "wo", "welche", "es", "er", "sie", "im", "am", "auf", "den", "dem", "mein", "meine", "mir", "mich", "hat", "kann", "will", "kein", "keine", "brennt"},
	"en": {"the", "and", "of", "to", "is", "how", "what", "do", "does", "with", "for", "my", "when", "can", "not", "a", "are", "without", "he", "she", "her", "his", "has", "i", "it", "someone", "there", "who", "was", "were", "where", "why", "which", "in", "by"},
	"es": {"el", "la", "los", "las", "que", "como", "una", "un", "para", "con", "si", "por", "mi", "cuando", "es", "hacer", "hago", "sin", "de", "del", "se", "no", "me", "yo", "quiero", "quiere", "tengo", "tiene", "mas"},
	"fr": {"le", "la", "les", "que", "comment", "une", "un", "pour", "avec", "si", "mon", "ma", "quand", "est", "faire", "je", "sans", "de", "des", "du", "en", "cas", "faut", "il", "elle", "a", "mal", "au"},
	"tr": {"ne", "nasil", "icin", "bir", "ve", "ile", "mi", "mu", "yapmaliyim", "yapilir", "nedir", "zaman", "var", "olmadan", "durumunda", "yaparim", "gerekir", "kim", "kimdir", "kimdi", "hangi", "neden", "nerede", "ben", "istiyorum", "istemiyorum", "cok"},
}

// Füllwörter, die nichts über das Thema sagen. Sie gelten nur in ihrer Sprache: "hay" ist auf
// Spanisch "es gibt", auf Englisch Heu. Deutsch, Englisch und Hindi stehen zum Teil schon in stop.
var fuellwoerter = func() map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for s, liste := range map[string]string{
		"de": `lange sich haelt halten`,
		"en": `long time`,
		"es": `el la los las lo un una unos unas que quien quienes como cual cuales cuando cuanto cuanta cuantos cuantas donde porque por para con sin de del al en es son era eran fue fueron ser esta estan hay si no se me te mi mis tu tus su sus y o hacer hago hace hacen puedo puede debo tengo tiene significa explica explicame sobre entre muy mas`,
		"fr": `le la les un une des du de que qui quoi quel quelle quels quelles comment combien quand ou pourquoi pour avec sans dans sur est sont etait etaient fut etre ce cette ces cela se si ne pas je tu il elle on nous vous ils elles mon ma mes ton ta tes son sa ses et au aux en faire fait fais faut peut puis dois signifie explique expliquez moi entre plus tres`,
		"tr": `ne nasil neden nicin niye nerede nereye nereden hangi hangisi kim kimdir kimdi kac kadar bir bu su o ve ile icin mi mi mu mudur midir da de ki var yok nedir ne zaman oldu olur olan olarak yapmaliyim yapilir yaparim yapar gerekir gerek ben benim bana sen anlat acikla hakkinda en cok daha`,
		"uk": `що хто як який яка яке які коли де куди звідки чому навіщо скільки чи і й та а але або у в на з із зі до від для про при без під над за по не є був була було були бути це цей ця ці той та те ті мій моя моє мені мене я ти він вона воно вони ми ви робити зробити можна треба потрібно такий така таке такі поясни розкажи дуже`,
		"ar": `ما ماذا من هو هي هم كيف متى أين لماذا كم أي هل في على إلى عن مع بلا دون بدون كان كانت هذا هذه ذلك تلك التي الذي و أو أن إن إذا لا لم لن قد كل بين بعد قبل عند أنا لي يمكن يمكنني يجب أفعل اشرح`,
		"hi": `कौन था थे थी हूँ हैं है हो हुआ हुई हुए किस किसे किसने किसका किसकी क्या कहा कहां जब तब जो वह वे यह ये इस उस इन उन ने को से में पर का के की और या एक भी ही तो नहीं मत लिए साथ बारे बताओ बताइए बताएं समझाओ करना करते करता करती करें किया गया गई जाता जाती जाते चाहिए सकता सकते सकती मैं मुझे हम आप अपने बहुत क्यों कैसे कैसा कितने कितना कब`,
	} {
		out[s] = map[string]bool{}
		for _, w := range strings.Fields(liste) {
			out[s][schlicht(w)] = true
		}
	}
	return out
}()

// Chinesisch trennt keine Wörter. An diesen Fragewörtern lässt sich die Frage dennoch zerlegen.
var chinesischeFueller = regexp.MustCompile(`为什么|是什么|什么|怎么办|怎么样|怎么|怎样|如何|哪里|哪儿|哪些|哪个|多少|多久|多长|几个|可以|能不能|需要|应该|告诉我|请问|解释|介绍|时候|是谁|谁是|谁|是|的|了|吗|呢|吧|我|你|他|她|它|在|和|与|有|会|能|要|把|被|就|都|很|请`)

// ohneFuellwoerter lässt die Wörter übrig, um die es in der Frage geht.
func ohneFuellwoerter(woerter []string, sprache string) []string {
	if sprache != "zh" {
		if rest := slices.DeleteFunc(slices.Clone(woerter), func(w string) bool { return fuellwoerter[sprache][schlicht(w)] }); len(rest) > 0 {
			return rest
		}
		return woerter
	}
	out := []string{} // bleibt leer, wenn nur Fragewörter da sind
	neu := func(w string) {
		if !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	for _, w := range woerter {
		for _, teil := range strings.Fields(chinesischeFueller.ReplaceAllString(w, " ")) {
			r := []rune(teil)
			if len(r) > 1 {
				neu(teil)
			}
			for i := 0; len(r) > 2 && i+2 <= len(r); i++ { // auch Teile finden: 圣雄甘地 enthält 甘地
				neu(string(r[i : i+2]))
			}
		}
	}
	return out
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
				if w = strings.TrimSpace(strings.ReplaceAll(schlicht(w), "'", " ")); w != "" {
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
	return a.stichwortStellenIn(frage, frageSprache(frage, gewaehlt))
}

// lebensmuedeStelle sucht in allen Sprachen: Wird eine kurze Frage der falschen Sprache zugeordnet,
// darf das hier nicht ins Leere führen.
func (a *App) lebensmuedeStelle(frage, sprache string) []passage {
	for _, s := range []string{sprache, "de", "en", "es", "fr", "tr", "uk", "ar", "hi", "zh"} {
		for _, p := range a.stichwortStellenIn(frage, s) {
			if p.lebensmuede() {
				return []passage{p}
			}
		}
	}
	return nil
}

func (a *App) stichwortStellenIn(frage, sprache string) []passage {
	liste := a.stichworte(sprache)
	if len(liste) == 0 {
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
		// Suizidgedanken und Lebensgefahr bleiben immer dabei, direkt() wählt aus.
		wichtig := passage{Pfad: s.anleitung, Seite: s.teil, Art: "anleitung"}
		if !wichtig.lebensmuede() && !wichtig.lebensgefahr() && (len(out) >= 2 || len(out) == 1 && punkte[s]*2 < punkte[treffer[0]]) {
			continue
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
	if v, ok := strings.CutSuffix(w, "$"); ok { // steht am Ende der Frage
		return strings.HasSuffix(frage, " "+v+" ")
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
	return slices.ContainsFunc([]string{"01-", "02-", "04-", "05-", "20-", "24-", "30-", "40-", "41-", "42-", "45-"}, func(p string) bool { return strings.HasPrefix(id, p) })
}
