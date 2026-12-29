// NoahDrive weitergeben: einen weiteren USB-Stick erstellen oder die Inhalte eines anderen NoahDrive holen.
// Hier steht immer „USB-Stick“, denn im Container wird das Wort „Stick“ sonst durch „Speicher“ ersetzt.
import { h, seite, api, versuch, melde, groesse, status, pruefeAuftraege } from "./app.js";
import { anmeldung } from "./container.js";

const GRUPPEN = { archiv: "Nachschlagewerke", karte: "Karten", modell: "KI-Modelle", linux: "Linux-Systeme", pakete: "Paketquellen", eigene: "Eigene Dateien" };
const RESERVE = 5e7;

// auswahl zeigt alles mit Haken und Summe. Eigenes ist nie von selbst ausgewählt.
function auswahl(posten, beiAenderung) {
  const kaesten = [];
  const stand = () => beiAenderung(gewaehlt());
  const gewaehlt = () => kaesten.filter(([k]) => k.checked).map(([, p]) => p);
  const zeile = p => {
    const k = h("input", { type: "checkbox", checked: !p.privat && !p.gesperrt && !p.da, disabled: p.gesperrt || p.da, onchange: stand });
    kaesten.push([k, p]);
    return h("label", { class: "posten" }, k, h("span", { class: "w" }, p.titel,
      p.privat && h("small", {}, "Nur auswählen, wenn darin nichts Persönliches liegt, zum Beispiel Ausweise oder Arztbriefe."),
      p.gesperrt && h("small", {}, "Dieses Heft darf nur der Herausgeber verteilen. Dort lädt man es kostenlos, in NoahDrive unter „Inhalte laden“."),
      p.da && h("small", {}, "Schon vorhanden")), h("span", { class: "leise zahl" }, groesse(p.groesse)));
  };
  const setze = an => () => { for (const [k, p] of kaesten) if (!k.disabled && !(an && p.privat)) k.checked = an; stand(); };
  const e = h("div", {}, h("div", { class: "zeile" }, h("button", { class: "still", onclick: setze(true) }, "Alles auswählen"), h("button", { class: "still", onclick: setze(false) }, "Nichts auswählen")),
    Object.entries(GRUPPEN).map(([g, t]) => { const l = posten.filter(p => p.gruppe === g); return l.length > 0 && h("fieldset", {}, h("legend", {}, t), l.map(zeile)); }));
  return { e, gewaehlt, stand };
}
const summe = l => l.reduce((s, p) => s + p.groesse, 0);
const passt = (l, frei, fat32) => {
  if (summe(l) + RESERVE > frei) return `Das passt nicht: Ausgewählt sind ${groesse(summe(l))}, frei sind ${groesse(frei)}. Nimm Haken heraus.`;
  const zuGross = fat32 && l.find(p => p.groesste >= 2 ** 32 - 1);
  return zuGross ? `„${zuGross.titel}“ ist größer als 4 GB. Das Format FAT32 speichert so große Dateien nicht. Formatiere den USB-Stick als exFAT oder nimm den Haken heraus.` : "";
};

const exfat = () => h("details", {}, h("summary", {}, "Neuen USB-Stick vorbereiten (als exFAT formatieren)"),
  h("p", {}, h("strong", {}, "Das löscht alles, was darauf ist."), " Viele große USB-Sticks sind schon ab Werk so formatiert, dann überspringst du das."),
  h("ul", {}, h("li", {}, h("strong", {}, "Windows: "), "Im Explorer den USB-Stick mit der rechten Maustaste anklicken, „Formatieren“ wählen, bei Dateisystem „exFAT“ einstellen, „Starten“."),
    h("li", {}, h("strong", {}, "Mac: "), "„Festplattendienstprogramm“ öffnen, links den USB-Stick wählen, „Löschen“ anklicken, Format „ExFAT“ wählen."),
    h("li", {}, h("strong", {}, "Linux: "), "„Laufwerke“ öffnen, den USB-Stick wählen, die Partition formatieren und als Typ „exFAT“ wählen.")));

const starten = () => h("ul", {},
  h("li", {}, h("strong", {}, "Windows: "), "Doppelklick auf „Start Windows.bat“. Warnt Windows, wähle „Weitere Informationen“ und dann „Trotzdem ausführen“."),
  h("li", {}, h("strong", {}, "Mac: "), "Öffne das Programm „Terminal“, tippe ", h("code", {}, "bash"), " und ein Leerzeichen, ziehe „Start Mac.command“ ins Fenster und drücke die Eingabetaste."),
  h("li", {}, h("strong", {}, "Linux: "), "Öffne im Ordner „NoahDrive“ ein Terminal und tippe ", h("code", {}, 'bash "Start Linux.sh"'), "."));

export async function weitergebenAnsicht() {
  const lokal = status.lokal && !status.container, direkt = h("div"), fern = h("div");
  seite(h("h1", {}, "NoahDrive weitergeben"),
    h("p", {}, "So bekommt jemand anderes einen eigenen USB-Stick mit dem Programm und den Inhalten, die hier schon liegen. Internet brauchst du dafür nicht."),
    h("p", { class: "leise" }, "Passwörter, Einstellungen und Lesezeichen bleiben hier. Eigene Dateien kommen nur mit, wenn du sie auswählst."),
    lokal && [h("h2", {}, "Der neue USB-Stick steckt in diesem Rechner"), direkt],
    h("h2", {}, lokal ? "Der neue USB-Stick steckt in einem anderen Rechner" : "So geht es"), fern);
  const paket = "NoahDrive.zip";
  fern.replaceChildren(h("div", {}, h("p", {}, "Du lädst hier nur das Programm. Vom neuen USB-Stick gestartet, holt es sich die Inhalte selbst von hier. Beide Geräte müssen dafür im selben Netz sein, und dieses NoahDrive muss weiterlaufen."),
    !status.container && status.lokal && !status.wlanAn && h("div", { class: "hinweis" }, "Die Freigabe ist aus, andere Rechner erreichen dieses NoahDrive nicht. Schalte sie unter ", h("a", { href: "#/stick" }, "„Stick“"), " ein."),
    h("ol", { class: "schritte" },
      h("li", {}, "Öffne diese Seite an dem Rechner, in dem der neue USB-Stick steckt", !status.container && status.lokal && status.wlanAn && status.wlan.length > 0 && [", unter ", h("strong", {}, `http://${status.wlan[0]}:${status.port}/#/weitergeben`)], "."),
      h("li", {}, "Lade das Programm (etwa 100 MB):", h("div", { class: "zeile" }, h("a", { class: "knopf haupt", href: "/weitergabe/" + paket, download: paket }, "Programm herunterladen"))),
      h("li", {}, "Entpacke die Datei. Kopiere den ganzen Ordner „NoahDrive“ auf den USB-Stick.", exfat()),
      h("li", {}, "Öffne auf dem USB-Stick den Ordner „NoahDrive“ und starte ihn:", starten()),
      h("li", {}, "Der Browser öffnet das neue NoahDrive. Klicke dort auf „Von einem anderen NoahDrive holen“ und wähle die Inhalte aus. Die Adresse ", !["localhost", "127.0.0.1"].includes(location.hostname) && h("strong", {}, location.origin), " steht schon da.")),
    h("p", { class: "leise" }, "Über WLAN dauern 100 GB mehrere Stunden, mit Netzwerkkabel geht es schneller. Unterbrechen darfst du jederzeit, es geht an derselben Stelle weiter.")));
  if (!lokal) return;

  const posten = await api("weitergabe");
  let ziel = null;
  const laufwerke = h("div"), info = h("p", { role: "status" }), los = h("button", { class: "haupt" }, "USB-Stick erstellen");
  const wahl = auswahl(posten, l => {
    const f = ziel && !ziel.schon && passt(l, ziel.frei, ziel.fat32);
    info.textContent = !ziel ? `Ausgewählt: ${groesse(summe(l))} und das Programm. Wähle oben den USB-Stick.` : f || `Ausgewählt: ${groesse(summe(l))} und das Programm. Auf „${ziel.name}“ sind ${groesse(ziel.frei)} frei.`;
    los.disabled = !ziel || !!f;
  });
  const lies = async () => {
    ziel = null;
    const l = await api("weitergeben");
    laufwerke.replaceChildren(l.length ? h("fieldset", {}, h("legend", {}, "Welcher USB-Stick?"), l.map(v => h("label", { class: "posten" },
      h("input", { type: "radio", name: "ziel", onchange: () => { ziel = v; wahl.stand(); } }),
      h("span", { class: "w" }, v.name, h("small", {}, [`${groesse(v.frei)} frei`, v.fat32 ? "FAT32, keine Dateien ab 4 GB" : v.format, !v.wechsler && "fest eingebaut oder externe Festplatte", v.schon && "NoahDrive ist schon darauf und wird aktualisiert"].filter(Boolean).join(", "))))))
      : h("p", {}, "Kein zweiter USB-Stick gefunden. Stecke einen an, warte kurz und lies neu ein."),
      h("button", { onclick: versuch(lies) }, "Neu einlesen"));
    wahl.stand();
  };
  los.addEventListener("click", versuch(async () => {
    los.disabled = true;
    try { await api("weitergeben", { ziel: ziel.pfad, auswahl: wahl.gewaehlt().map(p => p.id) }); } finally { los.disabled = false; }
    pruefeAuftraege(); melde("Der USB-Stick wird geschrieben und danach geprüft. Den Fortschritt siehst du oben.");
  }));
  direkt.append(h("p", {}, "Was schon auf dem USB-Stick liegt, bleibt erhalten. NoahDrive kommt in einen eigenen Ordner."), exfat(), laufwerke,
    h("h3", {}, "Was soll mit?"), wahl.e, h("br"), info, h("div", { class: "zeile" }, los),
    h("p", { class: "leise" }, "Ziehe den USB-Stick erst ab, wenn oben „fertig und geprüft“ steht und du ihn ausgeworfen hast. Ein abgebrochener Lauf geht beim nächsten Mal dort weiter."),
    h("details", {}, h("summary", {}, "So startet der Empfänger den USB-Stick"), h("p", {}, "Den Ordner „NoahDrive“ auf dem USB-Stick öffnen. Dann:"), starten()));
  await lies();
}

export async function uebernehmenAnsicht() {
  if (!status.lokal) return void seite(h("h1", {}, "Inhalte holen"), status.container ? anmeldung() : h("p", {}, "Das geht nur an dem Rechner, in dem der USB-Stick steckt."));
  const adresse = h("input", { type: "text", inputmode: "url", id: "adresse", required: true, autocapitalize: "off", spellcheck: "false", placeholder: "192.168.178.20:8480", value: status.herkunft || "" });
  const los = h("button", { class: "haupt" }, "Verbinden"), ziel = h("div");
  const verbinde = async () => {
    los.disabled = true; ziel.replaceChildren(h("p", { class: "leise", role: "status" }, "Das andere NoahDrive wird gesucht …"));
    try {
      const d = await api("uebernahme/liste", { adresse: adresse.value }), info = h("p", { role: "status" }), hole = h("button", { class: "haupt" }, "Inhalte holen");
      const wahl = auswahl(d.posten, l => {
        const f = passt(l, d.frei, d.fat32);
        info.textContent = !l.length ? "Nichts ausgewählt." : f || `Ausgewählt: ${groesse(summe(l))}. Frei sind ${groesse(d.frei)}.`; hole.disabled = !l.length || !!f;
      });
      hole.addEventListener("click", versuch(async () => {
        hole.disabled = true;
        try { await api("uebernahme", { adresse: d.adresse, auswahl: wahl.gewaehlt().map(p => p.id) }); } catch (e) { hole.disabled = false; throw e; }
        pruefeAuftraege(); melde("Die Inhalte werden geholt. Den Fortschritt siehst du oben.");
      }));
      ziel.replaceChildren(h("h2", {}, "Was möchtest du holen?"), d.posten.length ? h("div", {}, wahl.e, h("br"), info, h("div", { class: "zeile" }, hole),
        h("p", { class: "leise" }, "Lass beide NoahDrive laufen, bis alles fertig ist. Bricht etwas ab, komm hierher zurück und starte noch einmal, es geht dann an derselben Stelle weiter.")) : h("p", {}, "Dort liegt noch nichts, was du holen kannst."));
      wahl.stand();
    } catch (e) { ziel.replaceChildren(h("div", { class: "hinweis", role: "alert" }, e.message)); }
    los.disabled = false;
  };
  seite(h("h1", {}, "Inhalte von einem anderen NoahDrive holen"),
    h("p", {}, "Läuft im selben Netz ein NoahDrive mit Inhalten, holst du sie von dort, ohne Internet. Die Adresse ist dieselbe, unter der du es sonst im Browser öffnest, zum Beispiel http://192.168.178.20:8480."),
    h("form", { onsubmit: e => { e.preventDefault(); verbinde(); } }, h("div", { class: "zeile" }, h("label", { for: "adresse" }, "Adresse"), adresse, los)), ziel);
  if (status.herkunft) await verbinde();
}
