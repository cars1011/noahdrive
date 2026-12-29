package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestAnleitungen(t *testing.T) {
	a := &App{anleitungen: t.TempDir()}
	alle := a.alleAnleitungen()
	n, jeSprache := len(alle), map[string]int{}
	for _, x := range alle {
		jeSprache[x.Sprache]++
	}
	for s, m := range jeSprache {
		if m != 23 || s != "de" && len(a.stichworte(s)) < 80 {
			t.Fatalf("%s: 23 Anleitungen und Stichwörter erwartet, %d und %d gefunden", s, m, len(a.stichworte(s)))
		}
	}
	bilder := map[string]bool{}
	for _, x := range alle {
		if last := x.teile[len(x.teile)-1]; !quellenTitel[last.titel] || len(last.text) < 50 {
			t.Errorf("%s: Quellen fehlen", x.ID)
		}
		for _, z := range strings.Split(string(x.roh), "\n") {
			if !strings.HasPrefix(z, "![") {
				continue
			}
			m := bildRe.FindStringSubmatch(z)
			if m == nil {
				t.Errorf("%s: Bildzeile falsch: %s", x.ID, z)
			} else if _, err := anleitungFS.ReadFile("anleitungen/bilder/" + m[2]); err != nil {
				t.Errorf("%s: %s fehlt", x.ID, m[2])
			} else {
				bilder[m[2]] = true
			}
		}
		for _, p := range x.teile {
			if strings.Contains(p.text, "](") || strings.Contains(p.text, ".svg") {
				t.Errorf("%s: Linkadresse im Text für Suche und Assistent", x.ID)
			}
		}
	}
	if ds, _ := anleitungFS.ReadDir("anleitungen/bilder"); len(ds) != len(bilder) {
		t.Errorf("%d Bilder vorhanden, %d benutzt", len(ds), len(bilder))
	}
	k := a.leseKalender()["de"]
	if len(k.Pflanzen) < 40 {
		t.Fatal("Kalender fehlt")
	}
	for _, p := range k.Pflanzen {
		if len(p.Ernten) == 0 || len(p.Vorziehen)+len(p.Saeen)+len(p.Pflanzen) == 0 || p.Abstand == "" || p.Pflege == "" {
			t.Errorf("%s ist unvollständig", p.Name)
		}
	}
	// Eigene Texte ergänzen und ersetzen die eingebauten.
	os.MkdirAll(filepath.Join(a.anleitungen, "xx"), 0o755)
	os.MkdirAll(filepath.Join(a.anleitungen, "de"), 0o755)
	os.WriteFile(filepath.Join(a.anleitungen, "xx", "10-garden.md"), []byte("# Garden\n## Watering\nWater rarely.\n"), 0o644)
	os.WriteFile(filepath.Join(a.anleitungen, "de", "10-garten.md"), []byte("# Mein Garten\n"), 0o644)
	os.WriteFile(filepath.Join(a.anleitungen, "de", "kalender.json"), []byte(`{"pflanzen":[{"name":"X","ernten":[[0,99]]}]}`), 0o644)
	alle = a.alleAnleitungen()
	if len(alle) != n+1 || !slices.ContainsFunc(alle, func(x anleitung) bool { return x.Titel == "Mein Garten" }) || !slices.ContainsFunc(alle, func(x anleitung) bool { return x.Sprache == "xx" }) {
		t.Errorf("Eigene Anleitungen nicht übernommen: %+v", alle)
	}
	if len(a.leseKalender()["de"].Pflanzen) != len(k.Pflanzen) {
		t.Error("Ein kaputter Kalender muss übergangen werden")
	}
}

func TestKalenderFragen(t *testing.T) {
	a := &App{anleitungen: t.TempDir()}
	jan := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	for _, f := range []struct{ frage, will, nicht string }{
		{"Wann säe ich Möhren?", "Möhren: draußen säen Anfang März bis Mitte Juli", "Gurken"},
		{"Wann pflanzt man Tomaten?", "Tomaten: drinnen vorziehen", "Kürbis"},
		{"Was kann ich jetzt im Garten ernten?", "Im Januar:", "Tomaten"},
		{"Was kann ich im Mai pflanzen?", "Draußen pflanzen: Blumenkohl", ""},
		{"Wann ist die Ernte von Kartoffeln?", "Kartoffeln:", "Tomaten"},
		{"Wer war Napoleon?", "", ""},
		{"Was geschah im Mai 1945?", "", ""},
	} {
		p := a.kalenderStellen(f.frage, jan)
		if f.will == "" {
			if len(p) > 0 {
				t.Errorf("%s: unerwartet %q", f.frage, p[0].Text)
			}
			continue
		}
		if len(p) != 1 || !strings.Contains(p[0].Text, f.will) || f.nicht != "" && strings.Contains(p[0].Text, f.nicht) {
			t.Errorf("%s: %+v", f.frage, p)
		}
	}
}

func TestDirekteAntwort(t *testing.T) {
	a := &App{anleitungen: t.TempDir(), archive: t.TempDir(), dateien: t.TempDir(), index: t.TempDir()}
	for _, f := range []struct {
		frage, titel string
		ernst        bool
	}{
		{"Wie wecke ich Bohnen ein?", "zweimal einkochen", true},
		{"Wie mache ich Flusswasser trinkbar?", "trinkbar machen", true},
		{"Hilft Weidenrinde gegen Schmerzen?", "Weidenrinde", true},
		{"Wie lege ich einen Druckverband an?", "Druckverband", true},
		{"Wie stoppe ich eine starke Blutung?", "Blutung", true},
		{"Was tue ich bei einer Verbrennung?", "Verbrennung", true},
		{"Jemand ist bewusstlos, was tun?", "Bewusstlos", true},
		{"Wie schiene ich einen Knochenbruch?", "Knochenbruch", true},
		{"Wie baue ich eine Trage?", "Trage bauen", true},
		{"Wie knüpfe ich einen Palstek?", "Knoten", false},
		{"Wie setze ich Sauerteig an?", "Sauerteig", false},
		{"Wie bestimme ich die Uhrzeit ohne Uhr?", "Uhrzeit", false},
		{"Was hilft gegen Husten?", "Husten", true},
		{"Was tun bei Nasenbluten?", "Nasenbluten", true},
		{"Wie schließe ich ein Solarpanel an?", "Richtig anschließen", true},
		{"Wie viel Wasser soll ich für den Notfall vorrätig haben?", "Wie viel Wasser", false},
		{"Wann säe ich Möhren?", "Aussaat- und Erntekalender", false},
		{"Wer erfand die Photovoltaik?", "", false},
		{"Wie viele Kaninchen leben in Australien?", "", false},
	} {
		d := a.direkt(f.frage, "")
		if f.titel == "" {
			if len(d.Stellen) > 0 {
				t.Errorf("%s: unerwartet %q", f.frage, d.Stellen[0].Titel)
			}
		} else if len(d.Stellen) == 0 || !strings.Contains(d.Stellen[0].Titel, f.titel) || d.Ernst != f.ernst {
			t.Errorf("%s: %+v", f.frage, d)
		}
	}
}

func TestNomen(t *testing.T) {
	if n := nomen("Wie stoppe ich eine starke Blutung?", []string{"stoppe", "blutung"}); len(n) != 1 || n[0] != "blutung" {
		t.Error(n)
	}
}

func TestUnpassendeArtikel(t *testing.T) {
	if wortImTitel("himmelblaue prunkwinde", "himmel") || !wortImTitel("himmel (planetologie)", "himmel") || !wortImTitel("verbrennungen", "verbrennung") {
		t.Error("Titelvergleich")
	}
	if !begriffsklaerung([]string{"Zisterne steht für:", "Wasserspeicher"}) || begriffsklaerung([]string{"Eine Zisterne ist ein unterirdischer Sammelbehälter für Regenwasser.", "Bauarten"}) {
		t.Error("Begriffsklärung")
	}
}

// Übersetzungen haben dieselben Abschnitte und Bilder wie der deutsche Text, sonst zeigen Stichwörter
// und Gruppen ins Leere.
func TestUebersetzungen(t *testing.T) {
	a := &App{anleitungen: t.TempDir()}
	de := map[string]anleitung{}
	bilder := func(x anleitung) (out []string) {
		for _, z := range strings.Split(string(x.roh), "\n") {
			if m := bildRe.FindStringSubmatch(z); m != nil {
				out = append(out, m[2])
			}
		}
		return
	}
	for _, x := range a.alleAnleitungen() {
		if x.Sprache == "de" {
			de[x.ID] = x
		}
	}
	for _, x := range a.alleAnleitungen() {
		if d := de[x.ID]; len(d.teile) != len(x.teile) || !slices.Equal(bilder(d), bilder(x)) {
			t.Errorf("%s/%s weicht vom deutschen Aufbau ab", x.Sprache, x.ID)
		}
	}
}

func TestFremdsprachigeFragen(t *testing.T) {
	a := &App{anleitungen: t.TempDir(), archive: t.TempDir(), dateien: t.TempDir(), index: t.TempDir()}
	for _, z := range strings.Split(strings.TrimSpace(fremdeFragen), "\n") {
		f := strings.Split(z, "|")
		d := a.direkt(f[2], "")
		got := ""
		if len(d.Stellen) > 0 {
			got = d.Stellen[0].Pfad + "/" + strconv.Itoa(d.Stellen[0].Seite)
			if d.Stellen[0].ID != f[0] {
				got = d.Stellen[0].ID + ":" + got
			}
		}
		if got != f[1] {
			t.Errorf("%s: %q statt %q", f[2], got, f[1])
		}
	}
}

const fremdeFragen = `
en|01-erste-hilfe/7|How do I stop heavy bleeding?
en|01-erste-hilfe/4|What do I do if someone is not breathing?
en|01-erste-hilfe/13|How do I treat a burn?
en|01-erste-hilfe/6|My baby is choking, what can I do?
en|05-wasser/2|How do I make river water safe to drink?
en|45-hausmittel/6|What helps with diarrhea?
en|20-einwecken/4|How can I can beans?
en|08-orientierung/2|How do I find north without a compass?
en|30-solar/2|How do I connect a solar panel?
en|04-gefahren/6|What to do with a grease fire?
en|41-geburt-baby/4|How do I deliver a baby at home?
en|41-geburt-baby/10|My baby is not drinking
en|24-vorrat/5|How can I cook without electricity?
en|42-medikamente-pflege/3|How do I keep insulin cool?
en|42-medikamente-pflege/6|What if dialysis is cancelled?
es|41-geburt-baby/4|¿Cómo ayudo en un parto en casa?
es|24-vorrat/5|¿Cómo cocino sin electricidad?
es|42-medikamente-pflege/10|¿Cómo subo una silla de ruedas por la escalera?
fr|41-geburt-baby/4|Comment aider à un accouchement à la maison ?
fr|24-vorrat/5|Comment cuisiner sans électricité ?
fr|42-medikamente-pflege/3|Comment garder l'insuline au frais ?
tr|41-geburt-baby/4|Evde doğum nasıl yapılır?
tr|24-vorrat/5|Elektrik olmadan nasıl yemek pişiririm?
tr|42-medikamente-pflege/3|İnsülin nasıl soğuk tutulur?
uk|41-geburt-baby/4|Як прийняти пологи вдома?
uk|24-vorrat/5|Як готувати без світла?
uk|42-medikamente-pflege/3|Як тримати інсулін у холоді?
ar|41-geburt-baby/4|كيف أساعد في الولادة في البيت؟
ar|24-vorrat/5|كيف أطبخ بلا كهرباء؟
ar|42-medikamente-pflege/3|كيف أبرد الأنسولين؟
hi|41-geburt-baby/4|घर पर प्रसव में कैसे मदद करूँ?
hi|24-vorrat/5|बिना बिजली खाना कैसे पकाऊँ?
hi|42-medikamente-pflege/3|इंसुलिन ठंडा कैसे रखूँ?
zh|41-geburt-baby/4|在家生孩子怎么办？
zh|24-vorrat/5|停电了怎么做饭？
zh|42-medikamente-pflege/3|胰岛素怎么保冷？
en||What is the capital of France?
en||How much is a train ticket to Jamaica?
en||How does a car engine work?
en||What is the history of the Roman Empire?
es|01-erste-hilfe/7|¿Cómo paro una hemorragia fuerte?
es|01-erste-hilfe/4|¿Qué hago si alguien no respira?
es|01-erste-hilfe/13|¿Qué hago con una quemadura?
es|01-erste-hilfe/6|Mi hijo se ha atragantado, ¿qué hago?
es|05-wasser/2|¿Cómo hago potable el agua de río?
es|45-hausmittel/6|¿Qué ayuda contra la diarrea?
es|08-orientierung/2|¿Cómo encuentro el norte sin brújula?
es|30-solar/2|¿Cómo conecto una placa solar?
es|04-gefahren/6|¿Qué hago con aceite ardiendo?
es|20-einwecken/4|¿Cómo hago conservas de judías?
es||¿Cuál es la capital de Francia?
es||¿Quién es el presidente de la empresa?
fr|01-erste-hilfe/7|Comment arrêter une forte hémorragie ?
fr|01-erste-hilfe/4|Que faire si quelqu'un ne respire plus ?
fr|01-erste-hilfe/13|Que faire en cas de brûlure ?
fr|01-erste-hilfe/6|Mon enfant s'étouffe, que faire ?
fr|05-wasser/2|Comment rendre l'eau de rivière potable ?
fr|45-hausmittel/6|Qu'est-ce qui aide contre la diarrhée ?
fr|08-orientierung/2|Comment trouver le nord sans boussole ?
fr|30-solar/2|Comment brancher un panneau solaire ?
fr|04-gefahren/6|Comment éteindre de l'huile en feu ?
fr|09-knoten/2|Comment faire un nœud de chaise ?
fr||Quelle est la capitale de l'Espagne ?
fr||Qui a écrit Les Misérables ?
tr|01-erste-hilfe/7|Şiddetli kanamayı nasıl durdururum?
tr|01-erste-hilfe/4|Biri nefes almıyorsa ne yapmalıyım?
tr|01-erste-hilfe/13|Yanıkta ne yapmalıyım?
tr|01-erste-hilfe/6|Çocuğumun boğazına bir şey kaçtı, ne yapayım?
tr|05-wasser/2|Nehir suyunu nasıl içilebilir hale getiririm?
tr|45-hausmittel/6|İshale ne iyi gelir?
tr|08-orientierung/2|Pusula olmadan kuzeyi nasıl bulurum?
tr|30-solar/2|Güneş paneli nasıl bağlanır?
tr|04-gefahren/6|Yanan yağı nasıl söndürürüm?
tr|20-einwecken/4|Fasulye konservesi nasıl yapılır?
tr||Fransa'nın başkenti neresi?
tr||Türkiye'nin en yüksek dağı hangisi?
uk|01-erste-hilfe/7|Як зупинити сильну кровотечу?
uk|01-erste-hilfe/4|Що робити, якщо людина не дихає?
uk|01-erste-hilfe/13|Що робити при опіку?
uk|01-erste-hilfe/6|Дитина подавилася, що робити?
uk|01-erste-hilfe/8|Як накласти турнікет?
uk|05-wasser/2|Як зробити річкову воду питною?
uk|45-hausmittel/6|Що допомагає від діареї?
uk|08-orientierung/2|Як знайти північ без компаса?
uk|30-solar/2|Як підключити сонячну панель?
uk|04-gefahren/6|Як загасити палаючу олію?
uk|04-gefahren/3|Що робити, коли зникло світло?
uk||Яка столиця Франції?
uk||Хто написав «Кобзар»?
ar|01-erste-hilfe/7|كيف أوقف نزيفًا شديدًا؟
ar|01-erste-hilfe/4|ماذا أفعل إذا كان الشخص لا يتنفس؟
ar|01-erste-hilfe/13|ماذا أفعل عند الحروق؟
ar|01-erste-hilfe/6|طفلي يختنق، ماذا أفعل؟
ar|05-wasser/2|كيف أجعل ماء النهر صالحًا للشرب؟
ar|45-hausmittel/6|ما الذي يساعد ضد الإسهال؟
ar|08-orientierung/2|كيف أعرف الشمال دون بوصلة؟
ar|30-solar/2|كيف أوصل لوحًا شمسيًا؟
ar|04-gefahren/6|كيف أطفئ زيتًا مشتعلًا؟
ar|04-gefahren/8|ماذا أفعل عند حدوث زلزال؟
ar||ما هي عاصمة فرنسا؟
ar||من هو رئيس الشركة؟
ar||كم سعر السيارة؟
hi|01-erste-hilfe/7|तेज़ ख़ून बहना कैसे रोकूँ?
hi|01-erste-hilfe/7|बहुत खून बह रहा है
hi|01-erste-hilfe/4|व्यक्ति साँस नहीं ले रहा, क्या करूँ?
hi|01-erste-hilfe/4|आदमी सांस नहीं ले रहा
hi|01-erste-hilfe/13|हाथ जल गया, क्या करूँ?
hi|01-erste-hilfe/6|बच्चे का दम घुट रहा है
hi|01-erste-hilfe/20|बच्चे ने ज़हर पी लिया
hi|05-wasser/2|नदी का पानी पीने लायक़ कैसे बनाएँ?
hi|45-hausmittel/6|दस्त में क्या करें?
hi|08-orientierung/2|बिना कंपास उत्तर दिशा कैसे पता करें?
hi|08b-unterwegs/9|साँप ने काट लिया
hi|30-solar/2|सोलर पैनल कैसे जोड़ें?
hi|04-gefahren/6|जलता तेल कैसे बुझाएँ?
hi|04-gefahren/8|भूकंप में क्या करें?
hi|20-einwecken/4|सब्ज़ियाँ डिब्बाबंद कैसे करें?
hi|09-knoten/1|कौन सी गाँठ किस काम की है?
hi||फ़्रांस की राजधानी क्या है?
hi||दस्ताने कहाँ मिलते हैं?
hi||गाड़ी की कीमत कितनी है?
zh|01-erste-hilfe/7|怎样止住大出血？
zh|01-erste-hilfe/4|有人没有呼吸怎么办？
zh|01-erste-hilfe/5|婴儿没有呼吸怎么办？
zh|01-erste-hilfe/13|烫伤了怎么办？
zh|01-erste-hilfe/6|孩子噎住了怎么办？
zh|04-gefahren/5|煤气中毒怎么办？
zh|08b-unterwegs/9|被蛇咬了怎么办？
zh|05-wasser/2|怎样把河水变成饮用水？
zh|45-hausmittel/6|拉肚子怎么办？
zh|08-orientierung/2|没有指南针怎样辨别方向？
zh|30-solar/2|怎样连接太阳能板？
zh|04-gefahren/6|油锅着火怎么办？
zh|04-gefahren/8|地震时怎么办？
zh|20-einwecken/4|怎样做蔬菜罐头？
zh|09-knoten/1|哪种绳结用来做什么？
zh||法国的首都是哪里？
zh||这辆汽车多少钱？
zh||公司的总裁是谁？
hi|01-erste-hilfe/7|खून कैसे रोकें
hi|01-erste-hilfe/17|नाक से खून आ रहा है
hi|01-erste-hilfe/13|जले का इलाज
hi|01-erste-hilfe/14|मेरे बेटे की हड्डी टूट गई
hi|05-wasser/2|गंदे पानी को पीने लायक कैसे बनाएं
hi|04-gefahren/6|घर में आग लग गई है
hi|01-erste-hilfe/2|आदमी बेहोश पड़ा है
hi|01-erste-hilfe/10|सीने में बहुत दर्द है
hi|45-hausmittel/1|बच्चे को तेज बुखार है
hi|01-erste-hilfe/21|करंट लगने पर क्या करें
zh|01-erste-hilfe/7|血止不住怎么办
zh|01-erste-hilfe/13|手被烧了怎么办
zh|01-erste-hilfe/14|腿断了怎么办
zh|05-wasser/2|脏水怎么能喝
zh|01-erste-hilfe/10|胸口很疼
zh|01-erste-hilfe/2|他晕过去了
ar|01-erste-hilfe/7|كيف أوقف الدم؟
ar|01-erste-hilfe/14|انكسرت ساقه ماذا أفعل
ar|01-erste-hilfe/2|شخص فاقد الوعي
uk|01-erste-hilfe/7|Як зупинити кров?
tr|01-erste-hilfe/7|Kan nasıl durdurulur?
es|01-erste-hilfe/7|¿Cómo paro la sangre?
fr|01-erste-hilfe/7|Comment arrêter le sang ?
en|01-erste-hilfe/7|How do I stop the blood?
en|01-erste-hilfe/14|She broke her leg
es|01-erste-hilfe/14|Se rompió la pierna
fr|01-erste-hilfe/14|Il s'est cassé la jambe
tr|01-erste-hilfe/14|Bacağı kırıldı
uk|01-erste-hilfe/14|Він зламав ногу
`

func TestFrageWoerter(t *testing.T) {
	for _, x := range [][3]string{{"en", "Who was Alexander von Humboldt?", "alexander humboldt"}, {"de", "Was war die Pest?", "pest"}, {"hi", "महात्मा गांधी कौन थे?", "महात्मा गांधी"}, {"tr", "Atatürk kimdir?", "atatuerk"}, {"es", "¿Quién fue Simón Bolívar?", "simon bolivar"},
		{"fr", "Qu'est-ce qu'un volcan ?", "volcan"}, {"uk", "Хто такий Тарас Шевченко?", "тарас шевченко"}, {"ar", "ما هو البركان؟", "البركان"}, {"zh", "孔子是谁？", "孔子"}, {"zh", "圣雄甘地是谁？", "圣雄甘地 圣雄 雄甘 甘地"}} {
		if got := strings.Join(frageWoerter(x[1], x[0]), " "); got != x[2] {
			t.Errorf("%s: %q statt %q", x[1], got, x[2])
		}
		if s := frageSprache(x[1], ""); s != x[0] || !erklaerfrage.MatchString(fold(x[1])) {
			t.Errorf("%s: Sprache %s oder nicht als Erklärfrage erkannt", x[1], s)
		}
	}
	// Zu einer Person gehören keine Abschnitte über Knoten.
	a := &App{anleitungen: t.TempDir(), archive: t.TempDir(), dateien: t.TempDir(), index: t.TempDir()}
	for _, f := range []string{"महात्मा गांधी कौन थे?", "Wer war Alexander von Humboldt?", "Wer war Robert Koch?", "Atatürk kimdir?", "من هو صلاح الدين الأيوبي؟", "孔子是谁？"} {
		if ps := a.lookup(f, "", nil, 3800); len(ps) > 0 {
			t.Errorf("%s: %s", f, ps[0].Titel)
		}
	}
}
