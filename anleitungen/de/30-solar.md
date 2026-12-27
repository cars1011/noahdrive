# Solarpanel anschließen
> Ein Panel liefert Spannung, sobald Licht darauf fällt, und lässt sich nicht abschalten. Akkus können bei einem Kurzschluss hunderte Ampere liefern, schmelzen Werkzeug und lösen Brände aus. Arbeite hier nur an Kleinspannung (12 oder 24 Volt). Alles am Hausnetz mit 230 Volt gehört in die Hände einer Elektrofachkraft.

## Was du brauchst
- Solarpanel, zum Beispiel 100 Watt mit etwa 18 bis 20 Volt Arbeitsspannung für einen 12-Volt-Akku.
- Laderegler. MPPT-Regler holen mehr heraus, PWM-Regler sind billiger. Ein Panel nie direkt an den Akku anschließen, er wird überladen.
- Akku. LiFePO4 hält lange und ist gut nutzbar, Bleiakkus sind billiger und schwerer, nutze sie nur etwa zur Hälfte.
- Sicherung und passender Halter, Kupferkabel, Kabelschuhe, Multimeter.

Prüfe am Panel die Leerlaufspannung (Voc). Sie muss unter der Höchstspannung des Reglers liegen, mit Reserve: Bei Kälte steigt sie, rechne mit etwa 20 Prozent mehr. Steht auf dem Regler „75/15“, sind das 75 Volt und 15 Ampere.

## Richtig anschließen, Schritt für Schritt
![1 Zuerst den Akku, 2 dann die Verbraucher, 3 zuletzt das Panel. Die Sicherung sitzt in der Plusleitung direkt am Akku](so-schaltung.svg)
1. Decke das Panel mit einer lichtdichten Decke ab. Lege Ringe und Uhr ab, nimm isoliertes Werkzeug.
2. Montiere den Regler senkrecht auf nicht brennbarem Untergrund nahe am Akku, aber nicht direkt darüber. Lass 10 cm Luft über und unter ihm.
3. Setze die Sicherung in die Plusleitung direkt am Akku, aber lass sie noch herausgenommen.
4. Prüfe mit dem Multimeter, was Plus und was Minus ist. Verpolen zerstört den Regler.
5. Zuerst den Akku an den Regler anschließen, dann die Sicherung einsetzen. Der Regler erkennt jetzt, ob es 12 oder 24 Volt sind.
6. Danach die Verbraucher am Lastausgang des Reglers.
7. Zuletzt das Panel anschließen, Plus an Plus, Minus an Minus. Dann die Abdeckung abnehmen.

Abbauen in umgekehrter Reihenfolge: zuerst das Panel, dann die Verbraucher, zuletzt der Akku. Steckverbindungen am Panel nie trennen, während Strom fließt, sonst entsteht ein Lichtbogen.

Diese Reihenfolge ist bei den meisten Reglern gleich. Sagt die Anleitung deines Geräts etwas anderes, gilt die Anleitung.

## Sicherung und Kabel
Die Sicherung schützt das Kabel. Ihr Wert liegt über dem höchsten Betriebsstrom und unter dem, was das Kabel verträgt. Beispiele von Victron für den Akkuanschluss: 10-Ampere-Regler 15 bis 20 A, 15-Ampere-Regler 20 bis 25 A, 20-Ampere-Regler 25 bis 30 A. Ein Wechselrichter braucht ein eigenes dickes Kabel mit eigener Sicherung direkt am Akku.

Faustregel für Kabel bis 5 m Länge: Strom in Ampere geteilt durch 3 ergibt den Querschnitt in Quadratmillimetern. 15 A brauchen also 5 mm², nimm das nächstgrößere, 6 mm².

Genauer: Querschnitt = 2 × Länge × Strom ÷ (56 × erlaubter Spannungsverlust). Bei 5 m Länge, 15 A und 0,3 Volt Verlust: 2 × 5 × 15 ÷ (56 × 0,3) = 9 mm², also 10 mm².

## Wie groß muss es sein
1. Verbrauch pro Tag ausrechnen: Watt mal Stunden. Laptop 40 W × 3 h, Licht 10 W × 5 h, Handy 15 Wh und Radio 15 Wh sind zusammen 200 Wattstunden.
2. Panel: Im Sommer bringt ein gut ausgerichtetes 100-Watt-Panel in Deutschland an einem guten Tag grob 300 bis 500 Wattstunden, im Dezember oft nur 30 bis 80. Für den Winter plane ein Mehrfaches ein.
3. Akku: Wattstunden = Volt × Amperestunden. Ein LiFePO4-Akku mit 12,8 V und 50 Ah speichert 640 Wh, das reicht hier für etwa zwei bis drei Tage.

Diese Ertragswerte sind Schätzungen, sie schwanken stark mit Ort und Wetter.

## Aufstellen
![Links Winter: etwa 65 Grad. Rechts Sommer: etwa 25 Grad](so-winkel.svg)
Richte das Panel nach Süden aus, im Sommer etwa 30 Grad geneigt, im Winter 60 Grad oder steiler. Schon wenig Schatten auf einer Ecke kann mehr als die Hälfte des Ertrags kosten. Sichere es gegen Wind.

## Akku sicher betreiben
![In Reihe: Die Spannung addiert sich](so-reihe.svg)
![Parallel: Die Kapazität addiert sich](so-parallel.svg)
- Nicht verpolen, nie kurzschließen, Pole abdecken.
- Bleiakkus geben beim Laden Knallgas ab: Raum lüften, keine Funken, keine offene Flamme.
- LiFePO4-Akkus nicht unter 5 °C laden, außer der Akku ist dafür gebaut.
- Aufgeblähte, heiße oder beschädigte Akkus nicht weiter benutzen und ins Freie bringen, wenn das gefahrlos geht.
- Mehrere Akkus nur zusammenschalten, wenn sie gleich alt, gleich groß und gleich voll sind. In Reihe addiert sich die Spannung, parallel die Kapazität.

## Panel mit Powerstation
Das ist der einfachste Weg: Laderegler, Akku und Wechselrichter stecken schon im Gerät. Prüfe nur, ob Spannung und Stecker des Panels zum Solareingang passen. Die Leerlaufspannung darf den angegebenen Höchstwert nie überschreiten.

## Balkonkraftwerk
In Deutschland darf der Wechselrichter höchstens 800 Watt einspeisen. Es gehört an eine feste Steckdose, nie an eine Mehrfachsteckdose, und muss im Marktstammdatenregister angemeldet werden. Bis 960 Watt Modulleistung ist ein Schukostecker zulässig.

Wichtig für die Vorsorge: Bei Stromausfall schaltet ein Balkonkraftwerk ab und liefert nichts, auch wenn die Sonne scheint. Nur Geräte mit eigener Notstromsteckdose arbeiten dann weiter. Speise nie selbst Strom in die Hausleitung ein, das kann Menschen töten, die am Netz arbeiten.

## Wenn nichts geladen wird
1. Spannung am Panel in der Sonne messen. Etwa Leerlaufspannung ist in Ordnung, nahe null heißt Kabel, Stecker oder Panel defekt.
2. Spannung am Akku messen und die Sicherung prüfen.
3. Polung und feste Klemmen prüfen, Schatten und Schmutz beseitigen.

## Quellen
- [Victron: Handbuch BlueSolar MPPT, Installation](https://www.victronenergy.com/media/pg/Manual_BlueSolar_MPPT_75-10_up_to_100-20/de/installation.html) und [Gleichstromverkabelung](https://www.victronenergy.com/media/pg/The_Wiring_Unlimited_book/de/dc-wiring.html)
- [Verbraucherzentrale: Steckersolar](https://www.verbraucherzentrale.de/wissen/energie/erneuerbare-energien/steckersolar-solarstrom-vom-balkon-direkt-in-die-steckdose-44715)
- [co2online: PV-Ertrag](https://www.co2online.de/modernisieren-und-bauen/photovoltaik/pv-ertrag/), [EcoFlow: Ertrag je Monat](https://www.ecoflow.com/de/blog/pv-ertrag-tabelle) und [Fraunhofer ISE: Fakten zur Photovoltaik](https://www.ise.fraunhofer.de/content/dam/ise/de/documents/publications/studies/aktuelle-fakten-zur-photovoltaik-in-deutschland.pdf): Ertrag, Neigung, Schatten
- [Victron: Lithium-Akkus, Betrieb](https://www.victronenergy.com/media/pg/Lithium_Battery_Smart/de/operation.html): Laden erst ab 5 °C
- Ohne öffentliche Quelle, bitte selbst prüfen: Neigung im Winter, Faustregel für den Kabelquerschnitt, Bleiakkus.
