package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Nachschlagen für den KI-Assistenten: Zu einer Frage passende Abschnitte aus Archiven
// und aus dem Text eigener PDFs finden.

type passage struct {
	Titel string `json:"titel"`
	Werk  string `json:"werk"`
	Text  string `json:"text"`
	Art   string `json:"art"` // archiv, datei oder anleitung
	ID    string `json:"id,omitempty"`
	Pfad  string `json:"pfad"`
	Seite int    `json:"seite,omitempty"`
	punkt float64
	eigen bool // aus einem Archiv in der Sprache der Frage
}

var stop = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`aber alle allem allen aller alles als also am an ander andere auch auf aus bei beim bin bis bist
da damit dann das dass dein deine dem den der des dessen deshalb die dies diese diesem diesen dieser dieses doch dort du durch
ein eine einem einen einer eines er es etwas euch euer fuer gegen gibt habe haben hat hatte hier hin hinter ich ihm ihn ihnen ihr ihre
im in ins ist ja jede jeder jedes jemand kann kannst kein keine koennen koennte machen man mehr mein meine mich mir mit muss musst nach nicht noch nun nur
ob oder ohne sehr sein seine sich sie sind so soll sollte sollten ueber um und uns unser unter viel vom von vor war waren warum was weil welche welcher welches
wenn wer werde werden wie wieder will wir wird wo woher wohin wurde zu zum zur zwischen bitte erklaere erklaer sag sage tun tue mache macht machst mach geht gehen hilft helfen gibt tut baue bauen baut stark starke starken viel viele finde finden erkenne erkennen behandle behandeln jemand soll richtig genau schnell einfach gut beste besten sicher sofort eigentlich ueberhaupt
a about an and are as at be been but by can could did do does for from had has have how i if in into is it its me my no not of on or our
should so some than that the their them then there these they this to was we were what when where which who why will with would you your
का की के को में से है हैं पर ने और या एक यह वह मैं हो तो भी नहीं लिए क्या कैसे कब कहाँ क्यों कितना कितनी कितने करें करूँ करना मेरा मेरी मेरे`) {
		m[w] = true
	}
	return m
}()

var wordRe = regexp.MustCompile(`[\p{L}\p{M}\p{N}]+`) // \p{M}: Vokalzeichen im Hindi gehören zum Wort

func terms(s string) []string {
	out, seen := []string{}, map[string]bool{}
	for _, w := range wordRe.FindAllString(fold(s), -1) {
		if len(w) > 2 && !stop[w] && !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	return out
}

// stem kürzt häufige Endungen, damit "verbrennungen" auch "verbrennung" findet.
func stem(w string) string {
	for _, e := range []string{"ungen", "ern", "en", "er", "es", "e", "n", "s"} {
		if strings.HasSuffix(w, e) && len(w)-len(e) >= 4 {
			if e == "ungen" {
				return w[:len(w)-2]
			}
			return w[:len(w)-len(e)]
		}
	}
	return w
}

// articleText liefert die lesbaren Absätze eines Artikels, ohne Tabellen und Navigation.
func articleText(b []byte) []string {
	doc, err := html.Parse(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	var out []string
	var text func(n *html.Node, sb *strings.Builder)
	text = func(n *html.Node, sb *strings.Builder) {
		if n.Type == html.TextNode {
			sb.WriteString(n.Data)
		}
		if n.Type == html.ElementNode {
			switch n.DataAtom {
			case atom.Script, atom.Style, atom.Sup, atom.Table, atom.Math:
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			text(c, sb)
		}
	}
	var walk func(n *html.Node)
	done := false // Ab Literatur, Einzelnachweisen und Weblinks folgt kein Wissen mehr
	walk = func(n *html.Node) {
		if done {
			return
		}
		if n.Type == html.ElementNode {
			switch n.DataAtom {
			case atom.Script, atom.Style, atom.Table, atom.Nav, atom.Footer, atom.Head, atom.Figure:
				return
			case atom.H2, atom.Summary:
				var sb strings.Builder
				text(n, &sb)
				switch strings.TrimSpace(fold(sb.String())) {
				case "bibliografia", "referencias", "enlaces externos", "vease tambien", "notes et references", "references", "bibliographie", "liens externes", "voir aussi", "kaynakca", "dis baglantilar", "ayrica bakiniz", "примітки", "посилання", "література", "джерела", "див. також", "مراجع", "المراجع", "وصلات خارجية", "انظر أيضا", "انظر أيضًا", "सन्दर्भ", "संदर्भ", "बाहरी कड़ियाँ", "इन्हें भी देखें", "参考文献", "參考文獻", "外部链接", "外部連結", "参见", "參見",
					"literatur", "einzelnachweise", "weblinks", "siehe auch", "quellen", "external links", "see also", "further reading", "notes":
					done = true
				}
				if n.DataAtom == atom.H2 {
					return
				}
			case atom.P, atom.Li, atom.Dd:
				var sb strings.Builder
				text(n, &sb)
				if s := strings.Join(strings.Fields(sb.String()), " "); len(s) > 40 && !strings.HasPrefix(s, "↑") {
					out = append(out, s)
				}
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return out
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	s = strings.ToValidUTF8(s[:n], "")
	if i := strings.LastIndexAny(s, ".!? "); i > n/2 {
		s = s[:i+1]
	}
	return strings.TrimSpace(s) + " …"
}

func pages(s string, n int) []string {
	var out []string
	cur := ""
	for _, c := range chunk(strings.Split(s, "\n")) {
		if cur != "" && len(cur)+len(c) > n {
			out = append(out, cur)
			cur = ""
		}
		cur = strings.TrimSpace(cur + "\n" + c)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// split teilt lange Absätze an Satzgrenzen, damit nichts verloren geht.
// satzende: "Das 2. Verbandpäckchen" endet nicht nach der Zahl.
func satzende(s string) bool {
	c := s[len(s)-1]
	return strings.IndexByte(".!?:;", c) >= 0 && !(c == '.' && len(s) > 1 && s[len(s)-2] >= '0' && s[len(s)-2] <= '9')
}

func split(ps []string, n int) []string {
	var out []string
	for _, p := range ps {
		for len(p) > n {
			cut := n / 2
			for i := n; i > n/2; i-- {
				if p[i-1] == ' ' && (i < 3 || satzende(p[:i-1]) || strings.HasPrefix(p[i:], "→") || strings.HasPrefix(p[i:], "•")) {
					cut = i
					break
				}
			}
			if cut == n/2 {
				if i := strings.LastIndexByte(p[:n], ' '); i > 0 {
					cut = i + 1
				} else {
					for cut > 0 && !utf8.RuneStart(p[cut]) {
						cut--
					}
				}
			}
			out = append(out, strings.TrimSpace(p[:cut]))
			p = p[cut:]
		}
		out = append(out, p)
	}
	return out
}

// chunk fasst kurze Absätze zu Abschnitten von rund 600 Zeichen zusammen.
func chunk(ps []string) []string {
	var out []string
	cur := ""
	for _, p := range split(ps, 700) {
		if cur != "" && len(cur)+len(p) > 700 {
			out = append(out, cur)
			cur = ""
		}
		if cur != "" {
			cur += "\n"
		}
		cur += p
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func overlap(text string, stems []string, weight map[string]float64) float64 {
	f := " " + fold(text)
	s := 0.0
	for _, t := range stems {
		if n := strings.Count(f, t); n > 0 {
			w := weight[t]
			if w == 0 {
				w = 1
			}
			s += w * (1 + math.Log(float64(n)))
		}
	}
	return s
}

// lookup sucht zu Titelvorschlägen und Frage die besten Abschnitte.
// Trennbare Verben verlieren sonst ihren Sinn: "Wie wecke ich Bohnen ein?" fände den Wecker.
var einkochRe = regexp.MustCompile(`\b(weck|koch|mach)[a-z]*\b.*\bein\b`)

func frageWoerter(frage, sprache string) []string {
	qt := ohneFuellwoerter(terms(frage), sprache)
	if m := einkochRe.FindStringSubmatch(fold(frage)); m != nil {
		qt = slices.DeleteFunc(qt, func(w string) bool { return strings.HasPrefix(w, m[1]) })
		qt = append(qt, "einkochen")
	}
	return qt
}

// So heißen die Sprachen in den Angaben der Archive.
var archivSprache = map[string]string{"de": "deu", "en": "eng", "es": "spa", "fr": "fra", "tr": "tur", "uk": "ukr", "ar": "ara", "hi": "hin", "zh": "zho"}

func (a *App) lookup(frage, gewaehlt string, titel []string, max int) []passage {
	return a.lookupNur(frage, frageSprache(frage, gewaehlt), titel, max, nil)
}

// wortImTitel vergleicht ganze Wörter: Zu "Himmel" gehört "Himmel (Planetologie)", nicht "Himmelblaue Prunkwinde".
func wortImTitel(titel, wort string) bool {
	return slices.ContainsFunc(wordRe.FindAllString(titel, -1), func(t string) bool { return stem(t) == stem(wort) })
}

var klaerungRe = regexp.MustCompile(`(?i)(steht für|bezeichnet|bezeichnen|ist der (name|titel|familienname|ortsname)|sind folgende|may refer to|can refer to|refers to)[^.]*:$`)

// begriffsklaerung erkennt Seiten, die nur auf andere Artikel verweisen. Sie beantworten keine Frage.
func begriffsklaerung(absaetze []string) bool {
	for _, p := range absaetze[:min(2, len(absaetze))] {
		if len(p) < 200 && klaerungRe.MatchString(strings.TrimSpace(p)) {
			return true
		}
	}
	return false
}

// haeufig zählt, wie oft die Wörter insgesamt vorkommen.
func haeufig(text string, worte []string) int {
	n, f := 0, fold(text)
	for _, w := range worte {
		n += strings.Count(f, w)
	}
	return n
}

// nomen lässt von den Wörtern der Frage nur die großgeschriebenen übrig, damit "stoppe" nicht den
// Familiennamen Stoppe findet. Wer alles klein schreibt, bekommt alle Wörter.
func nomen(frage string, qt []string) []string {
	gross := map[string]bool{}
	for i, w := range wordRe.FindAllString(frage, -1) {
		if c, _ := utf8.DecodeRuneInString(w); i > 0 && unicode.IsUpper(c) {
			gross[fold(w)] = true
		}
	}
	out := slices.DeleteFunc(slices.Clone(qt), func(w string) bool { return !gross[w] })
	if len(out) == 0 {
		return qt
	}
	return out
}

// lookupNur berücksichtigt nur Stellen, die nur zulässt. Der Rest zählt auch beim Vergleich nicht mit.
func (a *App) lookupNur(frage, sprache string, titel []string, max int, nur func(passage) bool) []passage {
	qt := frageWoerter(frage, sprache)
	stems := []string{}
	for _, t := range qt {
		stems = append(stems, stem(t))
	}
	frageStaemme := slices.Clone(stems)
	titel = slices.DeleteFunc(slices.Clone(titel), func(t string) bool { return len(terms(t)) == 0 })
	artikel, worte, _ := themaZu(qt)
	for _, s := range worte {
		if !contains(stems, s) {
			stems = append(stems, s)
		}
	}
	// Was bis hier steht, stammt aus der Frage. Die Vorschläge des Modells zählen weniger.
	eigene := append([]string{}, stems...)
	titel = append(artikel, titel...)
	for _, t := range titel {
		for _, w := range terms(t) {
			if s := stem(w); !contains(stems, s) {
				stems = append(stems, s)
			}
		}
	}
	genaue := a.kalenderStellen(frage, time.Now())
	if len(stems) == 0 {
		return append([]passage{}, genaue...)
	}
	all := a.anleitungStellen(sprache, frageStaemme, eigene, stems)
	if len(artikel) == 0 {
		// Ohne festes Thema genügt ein zufällig gleiches Wort nicht, sonst kämen zu Personen Knoten heraus.
		erklaer := erklaerfrage.MatchString(fold(frage))
		all = slices.DeleteFunc(all, func(p passage) bool {
			kopf, ganz := treffer(p.Titel, frageStaemme) > 0, gedeckt(qt, p)
			return !kopf && !ganz || erklaer && !(kopf && ganz) // Robert Koch hat nichts mit Einkochen zu tun
		})
	}
	queries := append([]string{}, titel...)
	if len(qt) > 1 {
		queries = append(queries, strings.Join(qt, " "))
	}
	// Einzelne Wörter der Frage, die längsten zuerst: Sie tragen meist das Thema.
	namen := nomen(frage, qt)
	long := slices.Clone(namen)
	sort.SliceStable(long, func(i, j int) bool { return len(long[i]) > len(long[j]) })
	for i, w := range long {
		if i < 3 {
			queries = append(queries, w)
		}
	}
	// Fragt jemand, wer oder was etwas ist, zählt der Artikel, der genau so heißt.
	begriff := ""
	if erklaerfrage.MatchString(fold(frage)) {
		begriff = strings.Join(namen, " ")
		if sprache == "zh" {
			begriff = namen[0] // dahinter stehen nur Teile davon
		}
		queries = append([]string{begriff}, queries...)
		titel = append([]string{begriff}, titel...)
	}
	einleitung := map[string]string{}
	haupt := map[string]int{} // 1 bis 4: gleicher Name, dann ganz gleicher Titel, dann Archiv in der Sprache der Frage
	for _, z := range a.scan() {
		used, werk := map[string]bool{}, z.Meta("Title")
		eigeneSprache := strings.Contains(z.Meta("Language"), archivSprache[sprache])
		for qi, q := range queries {
			grenze := 4 + len(artikel)
			if qi >= len(titel) {
				grenze += 3 // Platz für die Wörter der Frage selbst, auch wenn die Vorschläge alles belegen
			}
			if len(used) >= grenze {
				continue
			}
			// Mehr Treffer ansehen, als wir brauchen: Vorn stehen oft Zusammensetzungen wie "Diabeteskoma".
			genommen := 0
			for _, e := range z.Search(q, 12) {
				if genommen == 2 {
					break
				}
				if used[e.Path] || !strings.HasPrefix(e.Mime, "text/html") {
					continue
				}
				// Bei Einzelwörtern nur nehmen, was dem Stichwort wirklich entspricht.
				ft := fold(e.Title)
				if len(ft) > 3*len(fold(q))+12 || !wortImTitel(ft, strings.Fields(fold(q) + " -")[0]) {
					continue
				}
				used[e.Path] = true
				genommen++
				b, err := z.Bytes(e)
				if err != nil || len(b) > 8<<20 {
					continue
				}
				// Heißt der Artikel wie ein Wort der Frage, geht es fast sicher um ihn.
				about, name := 0.0, strings.TrimSpace(strings.SplitN(ft, "(", 2)[0])
				for _, w := range namen {
					if stem(name) == stem(w) {
						about = 4
					} else if about == 0 && strings.HasPrefix(name, w+" ") {
						about = 3 // "Diabetes mellitus" zur Frage nach Diabetes
					}
				}
				if qi == 0 && begriff != "" && name == begriff {
					n := 1
					if ft == begriff {
						n++
					}
					if eigeneSprache {
						n += 2
					}
					haupt[z.ID+z.URLPath(e)] = n
				}
				genau := stem(name) == stem(strings.TrimSpace(strings.SplitN(fold(q), "(", 2)[0]))
				absaetze := articleText(b)
				if begriffsklaerung(absaetze) {
					continue
				}
				for i, c := range chunk(absaetze) {
					p := passage{Titel: e.Title, Werk: werk, Text: c, Art: "archiv", ID: z.ID, Pfad: z.URLPath(e), eigen: eigeneSprache}
					p.punkt = overlap(c, stems, nil)
					if i == 0 {
						p.punkt += 1
					}
					if qi < len(titel) {
						p.punkt += 1.5 / float64(1+qi)
					}
					p.punkt += about
					if !eigeneSprache {
						p.punkt -= 3
					}
					// Feuermal beginnt wie Feuer, handelt aber von etwas anderem: Dann muss mehr übereinstimmen.
					if i == 0 && haupt[p.ID+p.Pfad] > 0 {
						einleitung[p.ID+p.Pfad] = c // Betonungszeichen im Namen dürfen sie nicht verdrängen
						all = append(all, p)
						continue
					}
					if !belegt(c, ft, eigene, stems) || !genau && about == 0 && treffer(c, eigene) < min(2, len(eigene)) {
						continue
					}
					all = append(all, p)
				}
			}
		}
	}
	for _, t := range a.texts() {
		for i, s := range t.Seiten {
			// Handbuchseiten bleiben am Stück: Oben steht das Symptom, unten, was zu tun ist.
			for _, c := range pages(s, 2000) {
				o := overlap(c, stems, nil)
				if !belegt(c, "", eigene, stems) || treffer(c, eigene) < min(2, len(eigene)) && (len(artikel) == 0 || haeufig(c, worte) < 2) || o < 1.5 || (len(stems) > 2 && o < 2.5) {
					continue
				}
				all = append(all, passage{Titel: strings.TrimSuffix(filepath.Base(t.Pfad), filepath.Ext(t.Pfad)), Werk: "Eigene Dateien", Text: c, Art: "datei", Pfad: t.Pfad, Seite: i + 1, punkt: o})
			}
		}
	}
	// Das Modell schlägt auch Fremdes vor, etwa Bluthochdruck bei einer Frage nach Diabetes.
	// Sobald es Stellen mit den Wörtern der Frage gibt, zählen nur diese.
	eigen := func(p passage) bool { return treffer(p.Titel+" "+p.Text, frageStaemme) > 0 }
	if len(artikel) == 0 && slices.ContainsFunc(all, eigen) {
		all = slices.DeleteFunc(all, func(p passage) bool { return !eigen(p) })
	}
	if nur != nil {
		all = slices.DeleteFunc(all, func(p passage) bool { return !nur(p) })
	}
	if len(haupt) > 0 {
		beste := slices.Max(slices.Collect(maps.Values(haupt)))
		// Ein fremdsprachiges Archiv verdrängt keine Stelle aus einem in der Sprache der Frage.
		if beste < 3 && slices.ContainsFunc(all, func(p passage) bool { return p.eigen }) {
			clear(haupt)
		} else {
			all = slices.DeleteFunc(all, func(p passage) bool { return p.Art == "archiv" && haupt[p.ID+p.Pfad] < beste })
			for i, p := range all {
				if haupt[p.ID+p.Pfad] > 0 && einleitung[p.ID+p.Pfad] == p.Text {
					all[i].punkt += 20 // die Einleitung sagt, wer oder was es ist
				}
			}
		}
	}
	// Seltene Wörter zählen mehr als solche, die überall stehen.
	weight := map[string]float64{}
	for _, s := range stems {
		n := 0
		for _, p := range all {
			if strings.Contains(fold(p.Text), s) {
				n++
			}
		}
		weight[s] = math.Log(1 + float64(len(all)+1)/float64(n+1))
	}
	for i := range all {
		// Bei Notfällen und praktischen Themen zählt, was zu tun ist, nicht die Geschichte dazu.
		if len(artikel) > 0 {
			all[i].punkt += 1.5 * float64(min(3, treffer(all[i].Text, handeln)))
		}
		if all[i].Art == "anleitung" {
			all[i].punkt += 3 // geprüft, in der Sprache der Frage und auf das Tun ausgerichtet
			if len(artikel) > 0 {
				all[i].punkt += 3
			}
		}
		if all[i].Art == "datei" {
			all[i].punkt += 1.5 // Handbücher sagen, was zu tun ist; Lexika erklären eher
			if len(artikel) > 0 {
				all[i].punkt += 3
			}
		}
		base := all[i].punkt - overlap(all[i].Text, stems, nil)
		all[i].punkt = base + overlap(all[i].Text, stems, weight)/(1+float64(len(all[i].Text))/5000)
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].punkt > all[j].punkt })
	grenze := 0.5
	if len(all) > 0 && all[0].Art == "anleitung" {
		grenze = 0.6 // Die Anleitung reicht meist. Mehr Auszüge verwirren kleine Modelle.
	}
	out, per, seen, total := append([]passage{}, genaue...), map[string]int{}, map[string]bool{}, 0
	for _, p := range genaue {
		total += len(p.Text)
	}
	for _, p := range all {
		k := p.ID + p.Pfad
		if p.Art == "archiv" {
			k = "archiv " + fold(p.Titel) // Wikipedia und WikiMed enthalten dieselben Artikel
		}
		key := clip(p.Text, 120)
		if p.punkt < all[0].punkt*grenze && haupt[p.ID+p.Pfad] == 0 || per[k] >= 3 || (per[k] >= 2 && p.Art != "datei") || seen[key] || (len(out) > 0 && total+len(p.Text) > max) || len(out) >= 5 {
			continue
		}
		per[k]++
		seen[key] = true
		total += len(p.Text)
		out = append(out, p)
	}
	return out
}

// Wortstämme, an denen man Anleitungen erkennt.
var handeln = strings.Fields("sofort massnahme behandlung kuehl notruf ersthelf vermeid lagern druecken anlegen")

func treffer(text string, stems []string) int {
	f, n := " "+fold(text), 0
	for _, s := range stems {
		if strings.Contains(f, s) {
			n++
		}
	}
	return n
}

// belegt prüft, ob ein Abschnitt wirklich zur Frage gehört. Schlägt das Modell einen falschen Artikel vor,
// etwa Flusssäure zu Flusswasser, kommt darin kein Wort der Frage vor. Sonst müssen mindestens zwei
// andere Stichwörter als der eigene Titel darin stehen.
func belegt(text, titel string, eigene, alle []string) bool {
	f, n := " "+fold(text), 0
	for _, s := range eigene {
		if strings.Contains(f, s) {
			return true
		}
	}
	for _, s := range alle {
		if !strings.Contains(titel, s) && strings.Contains(f, s) {
			n++
		}
	}
	return n >= 2
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func (a *App) hLookup(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Frage   string
		Sprache string
		Titel   []string
		Zeichen int
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in) != nil {
		httpErr(w, 400, "Ungültige Anfrage")
		return
	}
	if len(in.Titel) > 5 {
		in.Titel = in.Titel[:5]
	}
	if in.Zeichen < 500 || in.Zeichen > 20000 {
		in.Zeichen = 3500
	}
	writeJSON(w, a.lookup(clip(in.Frage, 2000), in.Sprache, in.Titel, in.Zeichen))
}

// ---- Text aus PDFs ----
// Der Browser liest die PDFs mit pdf.js und legt den Text hier ab. So lassen sich auch
// Handbücher durchsuchen, ohne sie jedes Mal neu zu öffnen.

type pdfText struct {
	Pfad    string
	Stempel string
	Seiten  []string
}

var (
	textMu    sync.Mutex
	textCache map[string]pdfText
)

func (a *App) stamp(rel string) string {
	st, err := os.Stat(filepath.Join(a.dateien, filepath.FromSlash(rel)))
	if err != nil {
		return ""
	}
	return strconv.FormatInt(st.Size(), 10) + "-" + strconv.FormatInt(st.ModTime().Truncate(2*time.Second).Unix(), 10)
}

func (a *App) texts() []pdfText {
	textMu.Lock()
	defer textMu.Unlock()
	if textCache == nil {
		textCache = map[string]pdfText{}
		if b, err := os.ReadFile(filepath.Join(a.index, "pdf-text.json")); err == nil {
			json.Unmarshal(b, &textCache)
		}
	}
	out := []pdfText{}
	for _, f := range a.files() {
		if t, ok := textCache[f.Pfad]; ok && t.Stempel == a.stamp(f.Pfad) {
			out = append(out, t)
		}
	}
	return out
}

// hTextTodo nennt die PDFs, deren Text noch fehlt.
func (a *App) hTextTodo(w http.ResponseWriter, r *http.Request) { writeJSON(w, a.offeneTexte()) }

// offeneTexte nennt PDFs, deren Text der Browser noch nicht eingelesen hat.
func (a *App) offeneTexte() []string {
	have := map[string]bool{}
	for _, t := range a.texts() {
		have[t.Pfad] = true
	}
	todo := []string{}
	for _, f := range a.files() {
		if strings.EqualFold(filepath.Ext(f.Name), ".pdf") && f.Groesse < 200<<20 && !have[f.Pfad] {
			todo = append(todo, f.Pfad)
		}
	}
	return todo
}

func (a *App) hTextSave(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Pfad   string
		Seiten []string
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<20)).Decode(&in) != nil {
		httpErr(w, 400, "Ungültige Anfrage")
		return
	}
	known := false
	files := map[string]bool{}
	for _, f := range a.files() {
		files[f.Pfad] = true
		known = known || f.Pfad == in.Pfad
	}
	if !known {
		httpErr(w, 404, "Datei nicht gefunden")
		return
	}
	a.texts()
	textMu.Lock()
	defer textMu.Unlock()
	textCache[in.Pfad] = pdfText{in.Pfad, a.stamp(in.Pfad), in.Seiten}
	for k := range textCache {
		if !files[k] {
			delete(textCache, k)
		}
	}
	b, _ := json.Marshal(textCache)
	file := filepath.Join(a.index, "pdf-text.json")
	if os.WriteFile(file+".tmp", b, 0o644) == nil {
		os.Rename(file+".tmp", file)
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// searchTexts findet Seiten eigener PDFs, auf denen alle Suchwörter stehen.
func (a *App) searchTexts(q string, limit int) []searchHit {
	out := []searchHit{}
	words := strings.Fields(fold(q))
	for _, t := range a.texts() {
		n := 0
		for i, s := range t.Seiten {
			f, ok := fold(s), true
			for _, w := range words {
				ok = ok && strings.Contains(f, w)
			}
			if ok && n < 3 && len(out) < limit {
				n++
				out = append(out, searchHit{Titel: filepath.Base(t.Pfad) + ", Seite " + strconv.Itoa(i+1), Pfad: t.Pfad, Seite: i + 1})
			}
		}
	}
	return out
}
