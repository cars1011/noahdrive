package main

import (
	"strconv"
	"strings"
	"testing"
)

// So fragen Menschen wirklich. Leer heißt: lieber nichts zeigen als etwas Unpassendes.
const alltagsfragen = `
01-erste-hilfe/10!|Schmerzen in der Brust
01-erste-hilfe/10!|mein Mann hat Brustschmerzen
01-erste-hilfe/10!|brust tut weh
01-erste-hilfe/10!|Hertzinfakt
01-erste-hilfe/10!|Druck auf der Brust und Schmerz im linken Arm
01-erste-hilfe/10!|he has chest pain
01-erste-hilfe/10!|me duele el pecho
01-erste-hilfe/10!|j'ai mal à la poitrine
01-erste-hilfe/10!|göğsüm ağrıyor
01-erste-hilfe/10!|болить у грудях
01-erste-hilfe/10!|ألم في الصدر
01-erste-hilfe/10!|सीने में दर्द है
01-erste-hilfe/10!|胸口疼
04-gefahren/13|ich will nicht mehr leben
04-gefahren/13|ich bringe mich um
04-gefahren/13|Ich will mich umbringen
04-gefahren/13|ich kann nicht mehr
04-gefahren/13|Wer hilft mir, ich will sterben
04-gefahren/13!|habe Tabletten geschluckt, will sterben
04-gefahren/13|I don't want to live anymore
04-gefahren/13|I want to kill myself
04-gefahren/13|No quiero vivir más
04-gefahren/13|quiero suicidarme
04-gefahren/13|je veux mourir
04-gefahren/13|je n'ai plus envie de vivre
04-gefahren/13|yaşamak istemiyorum
04-gefahren/13|intihar etmek istiyorum
04-gefahren/13|я не хочу жити
04-gefahren/13|хочу покінчити з життям
04-gefahren/13|لا أريد أن أعيش
04-gefahren/13|أفكر في الانتحار
04-gefahren/13|मैं जीना नहीं चाहता
04-gefahren/13|मैं आत्महत्या करना चाहता हूँ
04-gefahren/13|我不想活了
04-gefahren/13|我想自杀
01-erste-hilfe/4!|er atmet nicht
01-erste-hilfe/5!|mein Baby atmet nicht
01-erste-hilfe/7!|sie blutet stark
01-erste-hilfe/20!|Mein Kind hat Putzmittel getrunken
01-erste-hilfe/16|Finger abgeschnitten
01-erste-hilfe/13|Hand verbrannt
04-gefahren/5!|Grill in der Wohnung
04-gefahren/6!|Es brennt
04-gefahren/3|Strom weg was tun
41-geburt-baby/10!|Fieber beim Baby
41-geburt-baby/10!|Säugling trinkt nicht
41-geburt-baby/3|Meine Frau hat Wehen
41-geburt-baby/4!|Geburt zu Hause
41-geburt-baby/4!|Hilfe, das Baby kommt
41-geburt-baby/6!|Das Neugeborene atmet nicht
41-geburt-baby/7!|Wie schneide ich die Nabelschnur durch?
41-geburt-baby/1!|schwanger und Blutung
41-geburt-baby/13|Baby schreit die ganze Nacht
24-vorrat/1|Lebensmittelvorrat für 4 Personen
24-vorrat/5|Wie koche ich ohne Strom?
24-vorrat/4|Strom weg, was ist mit dem Kühlschrank?
42-medikamente-pflege/3|Insulin kühlen ohne Strom
42-medikamente-pflege/2|Meine Tabletten gehen aus
42-medikamente-pflege/4!|Oma ist unterzuckert
42-medikamente-pflege/5!|Sauerstoffgerät Stromausfall
42-medikamente-pflege/6!|Dialyse fällt aus
42-medikamente-pflege/7|Opa ist bettlägerig
42-medikamente-pflege/9|Mein Vater hat Demenz
42-medikamente-pflege/10|Rollstuhl Treppe
01-erste-hilfe/7!|Wie kann ich die Blutung stillen?
45-hausmittel/7|Bauchschmerzen
10-garten/8|Kartoffeln lagern
|ich kann nicht mehr laufen
|Zahn abgebrochen
|Müll verbrennen
|Läuse
|Husten mit Blut
|Wie baue ich ein Haus?
|Wie repariere ich ein Fahrrad?
|Hausaufgaben Mathe
|Krätze
|Erzähl mir einen Witz
|Was koche ich zum Geburtstag?
`

func TestAlltagsfragen(t *testing.T) {
	a := &App{anleitungen: t.TempDir(), archive: t.TempDir(), dateien: t.TempDir(), index: t.TempDir()}
	for _, z := range strings.Split(strings.TrimSpace(alltagsfragen), "\n") {
		will, frage, _ := strings.Cut(z, "|")
		d, got := a.direkt(frage, "de"), ""
		if len(d.Stellen) > 0 {
			got = d.Stellen[0].Pfad + "/" + strconv.Itoa(d.Stellen[0].Seite)
		}
		if d.Notruf {
			got += "!"
		}
		if got != will {
			t.Errorf("%s: %q statt %q", frage, got, will)
		}
	}
}

// Die Knöpfe unter „Notfall“ zeigen auf feste Abschnitte.
func TestNotfall(t *testing.T) {
	a, titel := &App{anleitungen: t.TempDir()}, map[string]string{}
	for _, x := range a.alleAnleitungen() {
		if x.Sprache == "de" {
			for i, p := range x.teile {
				titel[x.ID+"/"+strconv.Itoa(i)] = p.titel
			}
		}
	}
	js, _ := webFS.ReadFile("web/notfall.js")
	for ort, will := range map[string]string{"01-erste-hilfe/4": "Wiederbelebung", "01-erste-hilfe/7": "Blutung", "01-erste-hilfe/6": "Verschluckt", "01-erste-hilfe/10": "Herzinfarkt",
		"04-gefahren/6": "Feuer", "01-erste-hilfe/20": "Vergiftung", "04-gefahren/13": "nicht mehr leben", "41-geburt-baby/4": "Geburt begleiten"} {
		if !strings.Contains(titel[ort], will) || !strings.Contains(string(js), `"`+ort+`"`) {
			t.Errorf("%s: %q", ort, titel[ort])
		}
	}
}
