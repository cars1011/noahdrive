package main

import (
	"slices"
	"strings"
)

// Kleine Sprachmodelle nennen manchmal unsinnige Stichwörter. Für die Fragen, bei denen es darauf
// ankommt, stehen Artikel und Suchwörter deshalb fest hier. Die englischen Wörter finden zu einer
// deutschen Frage auch Stellen in englischen Handbüchern.
type thema struct {
	wenn    string // Wortanfänge oder Wortteile in der Frage, umgeschrieben wie in fold
	artikel string // Titel, mit Komma getrennt
	worte   string // Wortstämme für die Bewertung der Abschnitte
	ernst   bool   // Gesundheit und Gefahr: nur die Quelle zeigen, nichts zusammenfassen
}

var themen = []thema{
	{"wasservorrat trinkwasservorrat notvorrat vorraetig bevorrat vorrat notfallvorrat", "Notvorrat", "vorrat liter person", false},
	{"druckverband verband wundversorgung wunde", "Druckverband", "druckverband verbandpaeckchen wundversorg", true},
	{"trinkbar trinkwasser flusswasser regenwasser wasserfilter abkochen entkeim purify drinkable", "Wasseraufbereitung,Trinkwasser,Water purification", "trinkbar trinkwasser abkoch entkeim desinfi purif boil iodine", true},
	{"verbrenn verbrueh brandwunde brandblase", "Verbrennung (Medizin),Verbrühung,Burn", "verbrenn verbrueh brandwund burn", true},
	{"blutung verblut blutet tourniquet bleeding", "Blutung,Druckverband,Tourniquet,Bleeding", "blutung druckverband abbind bleeding tourniquet", true},
	{"bewusstlos ohnmacht ohnmaecht unconscious", "Bewusstlosigkeit,Stabile Seitenlage", "bewusstlos seitenlage unconscious", true},
	{"atmet atmung atemstillstand wiederbeleb reanim herzstillstand herzdruck resuscitat", "Herz-Lungen-Wiederbelebung,Kreislaufstillstand", "wiederbeleb herzdruck beatmung atmung resuscit", true},
	{"knochenbruch gebrochen schiene fractur fraktur fracture", "Knochenbruch,Schienung,Bone fracture", "knochenbruch fraktur ruhigstell fracture splint", true},
	{"unterkuehl erfrier hypotherm frostbite", "Hypothermie,Erfrierung,Hypothermia", "unterkuehl erfrier hypotherm frostbite", true},
	{"hitzschlag sonnenstich heatstroke", "Hitzschlag,Sonnenstich,Heat stroke", "hitzschlag sonnenstich heatstroke", true},
	{"vergift poison", "Vergiftung,Poisoning", "vergift giftnotruf poison", true},
	{"schlangenbiss snakebite", "Schlangenbiss,Snakebite", "schlangenbiss giftschlang snakebite", true},
	{"durchfall diarrh dehydr austrockn", "Durchfall,Dehydratation,Orale Rehydratation", "durchfall dehydr rehydrat diarrh", true},
	{"zecke zeckenbiss zeckenstich tick borreliose", "Zeckenstich,Lyme-Borreliose", "zecke borreliose", true},
	{"schlaganfall apoplex stroke", "Schlaganfall,Stroke", "schlaganfall", true},
	{"herzinfarkt herzanfall", "Herzinfarkt,Myokardinfarkt", "herzinfarkt", true},
	{"wespenstich bienenstich insektenstich hornissenstich", "Insektenstich,Wespengiftallergie", "insektenstich wespe biene", true},
	{"ersticken erstickt verschluckt verschlucken atemnot choking", "Heimlich-Manöver,Bolusgeschehen,Aspiration (Medizin)", "verschluck fremdkoerper ersticken atemnot", true},
	{"allergieschock allergisch anaphyla", "Anaphylaxie", "anaphyla allergische", true},
	{"feuer lagerfeuer anzuenden campfire", "Feuererzeugung,Feuerbohren,Lagerfeuer", "feuer zunder tinder kindling", false},
	{"unterschlupf notunterkunft shelter", "Biwak,Notunterkunft,Shelter", "unterschlupf biwak shelter lean-to", false},
	{"einweck einkoch einmach konservier canning", "Einkochen,Konservierung,Botulismus", "einkoch einweck einmach konservier botulis", true},
	{"solarpanel solarmodul solaranlage solarakku solarzelle photovoltaik wechselrichter laderegler", "Solarmodul,Photovoltaikanlage,Solarladeregler", "solarpanel solarmodul laderegler wechselricht photovolt", true},
	{"stromausfall blackout", "Stromausfall,Power outage", "stromausfall notstrom power outage", false},
	{"hochwasser ueberschwemm flood", "Hochwasser,Überschwemmung,Flood", "hochwasser ueberschwemm flood", false},
	{"erdbeben earthquake", "Erdbeben,Earthquake", "erdbeben earthquake", false},
	{"radioaktiv atomunfall fallout nuclear", "Radioaktiver Niederschlag,Iodblockade", "radioaktiv strahlung fallout", true},
	{"falle fallen schlinge jagen snare", "Falle (Jagd),Schlinge,Trapping", "snare deadfall trap fangjagd falle kastenfalle", false},
	{"schmerz schmerzen kopfschmerz fieber weidenrinde", "Weidenrinde,Schmerz,Fieber", "schmerz", true},
	{"husten erkaeltung halsschmerz heilpflanz heilkraut heilkraeuter naturheilmittel hausmittel", "Husten,Heilpflanze", "husten rachen", true},
	{"seitenlage", "Stabile Seitenlage", "seitenlage bewusstlos", true},
	{"nasenbluten", "Nasenbluten", "nasenbluten", true},
	{"asthma", "Asthma bronchiale", "asthma", true},
	{"schock schocklage kreislaufversagen", "Schock (Medizin)", "schock", true},
	{"veraetz saeure lauge", "Verätzung", "veraetz", true},
	{"sirene sirenen", "Sirene,Warnung der Bevölkerung", "sirene warnung", false},
	{"fettbrand wohnungsbrand zimmerbrand kuechenbrand", "Fettbrand", "fettbrand feuer loeschen", true},
	{"gewitter blitz blitzschlag", "Gewitter,Blitzschutz", "gewitter blitz", true},
	{"stromunfall stromschlag", "Stromunfall", "stromunfall stromschlag", true},
	{"krampfanfall epilep unterzucker sepsis blutvergiftung", "Epileptischer Anfall,Hypoglykämie,Sepsis", "krampfanfall unterzucker blutvergiftung sepsis", true},
	{"kohlenmonoxid", "Kohlenmonoxidvergiftung", "kohlenmonoxid", true},
	{"trage krankentrage behelfstrage", "Trage", "trage bauen stangen decke", true},
	{"krankentransport transportier verletzten rettungsgriff rautek", "Rautek-Rettungsgriff,Trage", "trage tragen transport rettungsgriff", true},
	{"himmelsrichtung kompass polarstern orientier", "Himmelsrichtung,Polarstern", "norden sueden richtung polarstern schatten", false},
	{"uhrzeit sternuhr sonnenuhr", "Sonnenuhr,Sternuhr", "uhrzeit mittag schatten sternuhr", false},
	{"knoten palstek webleinstek schotstek prusik", "Knoten (Knüpfen),Palstek", "knoten seil schlaufe", false},
	{"marmelade konfituere gelee", "Konfitüre", "marmelade gelierprobe zucker", false},
	{"sauerteig brot stockbrot fladenbrot brotbacken", "Brot,Sauerteig", "brot teig sauerteig", false},
	{"lehmofen raketenofen erdlochfeuer kochkiste", "Lehmbackofen,Raketenofen", "ofen lehm ziegel", false},
	{"notgepaeck notfallrucksack fluchtrucksack", "Notgepäck", "rucksack notgepaeck packliste", false},
	{"notsignal rettungssignal", "Alpines Notsignal,SOS", "notsignal zeichen signal", false},
	{"huehner hennen kueken huhn", "Haushuhn,Hühnerhaltung", "huehner henne kueken", false},
	{"kaninchen", "Hauskaninchen", "kaninchen", false},
	{"ziege ziegen", "Hausziege", "ziege", false},
}

// Dieselben Wörter meinen neben diesen hier etwas anderes: "Müll verbrennen", "Zahn abgebrochen".
var ausser = map[string]string{
	"verbrenn":  "muell abfall abfaelle holz papier laub kohle kalorien",
	"husten":    "blut", // kein Fall für Hustentee
	"gebrochen": "zahn zaehne ast fingernagel nagel glas",
}

func (t thema) gilt(w string, woerter []string) bool {
	if !trifft(woerter, w) {
		return false
	}
	for _, x := range strings.Fields(ausser[w]) {
		if slices.ContainsFunc(woerter, func(f string) bool { return strings.HasPrefix(f, x) }) {
			return false
		}
	}
	return true
}

// themaZu liefert Artikel und Suchwörter der Themen, die in der Frage vorkommen.
func themaZu(woerter []string) (artikel, worte []string, ernst bool) {
	for _, t := range themen {
		for _, w := range strings.Fields(t.wenn) {
			if t.gilt(w, woerter) {
				artikel = append(artikel, strings.Split(t.artikel, ",")...)
				worte = append(worte, strings.Fields(t.worte)...)
				ernst = ernst || t.ernst
				break
			}
		}
	}
	return
}

// belegwoerter nennt, was in einer Quelle stehen muss, damit sie zu einer ernsten Frage gehört:
// die Themenwörter und die Wörter der Frage, die das Thema ausgelöst haben.
func belegwoerter(woerter []string) (out []string) {
	for _, t := range themen {
		if !t.ernst {
			continue
		}
		da := false
		for _, w := range strings.Fields(t.wenn) {
			if t.gilt(w, woerter) {
				out, da = append(out, w), true
			}
		}
		if da {
			out = append(out, strings.Fields(t.worte)...)
		}
	}
	return
}

// Kurze Wörter müssen am Wortanfang stehen und fast das ganze Wort sein: "tick" steckt auch in "ticket".
func trifft(woerter []string, w string) bool {
	for _, x := range woerter {
		if len(w) >= 7 && strings.Contains(x, w) || strings.HasPrefix(x, w) && len(x) <= len(w)+min(2, len(w)-3) {
			return true
		}
	}
	return false
}
