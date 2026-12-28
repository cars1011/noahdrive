// Linux-Images laden und auf einen anderen USB-Stick schreiben.
import { h, seite, api, versuch, melde, groesse, zahl, status, fat32Hinweis, pruefeAuftraege } from "./app.js";
import { anmeldung } from "./container.js";

const reiterLinux = an => h("nav", { class: "reiter", "aria-label": "Linux" }, [["", status.container ? "Systeme" : "Stick erstellen", "#/linux"], ["pakete", "Paketquellen", "#/linux/pakete"]].map(([k, t, l]) => h("a", { href: l, "aria-current": k === an ? "page" : null }, t)));

export async function linuxAnsicht(teil) {
  if (!status.lokal && status.container) return void seite(h("h1", {}, "Linux"), anmeldung());
  if (!status.lokal) return void seite(h("h1", {}, "Nur am Gerät mit dem Stick"), h("p", {}, "Linux-Sticks erstellst du an dem Rechner, in dem der Stick steckt."));
  if (teil === "pakete") return paketquellen();
  const live = h("div", {}, h("p", { class: "leise" }, "Aktuelle Fassungen werden gesucht …")), nur = h("div"), brenner = h("div");
  seite(h("h1", {}, "Linux"), reiterLinux(""), fat32Hinweis(),
    status.container ? h("p", {}, "Im Container lädt NoahDrive die Systeme nur und hält sie aktuell. Auf einen USB-Stick schreibst du sie mit NoahDrive vom USB-Stick oder einem anderen Programm. Die Dateien liegen im Ordner „Inhalte/Linux“.") : h("p", {}, "Mit einem startfähigen USB-Stick bringst du einen Rechner ohne Windows oder macOS wieder zum Laufen. Lade zuerst ein System und schreibe es dann auf einen zweiten Stick."),
    h("h2", {}, status.container ? "System laden" : "1. System laden"),
    h("h3", {}, "Livesystem und Installation"), h("p", { class: "leise" }, "Startet direkt vom Stick, ohne am Rechner etwas zu ändern. Gefällt es dir, installierst du es von dort."), live,
    h("h3", {}, "Nur Installation"), nur,
    h("p", { class: "leise klein" }, "Für PCs und Laptops mit Intel oder AMD, auch für ältere Macs mit Intel. Nicht für Macs mit Apple-Chip. NoahDrive prüft jede Datei mit der Prüfsumme des Servers, von dem sie kommt. Eigene Images (.iso, .img) kannst du in den Ordner „Inhalte/Linux“ kopieren."),
    !status.container && [h("h2", { id: "schreiben" }, "2. Startfähigen Stick erstellen"), brenner]);
  if (!status.container) male(brenner);
  try {
    const l = await api("linux");
    const liste = l => h("ul", { class: "liste" }, l.map(x => h("li", {}, h("div", { class: "w" }, h("strong", {}, x.titel), h("p", {}, x.text),
      h("p", {}, x.fehler || `${x.datei}, von ${x.quelle}`)), x.groesse > 0 && h("span", { class: "zahl" }, groesse(x.groesse)),
      x.da ? h("span", { class: "leise" }, "Auf dem Stick") : !x.fehler && h("button", { onclick: versuch(async e => {
        const k = e.currentTarget; k.disabled = true;
        try { await api("linux/laden", { id: x.id, ersetzt: x.alt || "" }); pruefeAuftraege(); } catch (f) { k.disabled = false; throw f; }
      }) }, x.alt ? "Neuere Fassung laden" : "Laden"))));
    live.replaceChildren(liste(l.filter(x => x.live))); nur.replaceChildren(liste(l.filter(x => !x.live)));
  } catch (e) { live.replaceChildren(h("div", { class: "hinweis" }, e.message)); }
}

async function paketquellen() {
  const [d, auf] = await Promise.all([api("pakete"), api("auftraege")]), laeuft = o => auf.some(a => a.datei === "pakete:" + o && ["wartet", "liest", "laedt", "prueft"].includes(a.status)), datum = z => new Date(z).toLocaleDateString("de-DE");
  const lade = x => versuch(async e => {
    const k = e.currentTarget; k.disabled = true;
    try { await api("pakete/laden", x); pruefeAuftraege(); melde("Das kann viele Stunden dauern. Du kannst jederzeit anhalten und später weiterladen."); } catch (f) { k.disabled = false; throw f; }
  });
  const code = t => h("pre", {}, h("code", {}, t));
  const nutzen = p => {
    const netz = status.wlan?.length ? `http://${status.wlan[0]}:${status.port}` : `http://ADRESSE:${status.port}`, u = `${netz}/pakete/${p.ordner}`;
    return h("details", {}, h("summary", {}, "So benutzt du diese Quelle"),
      h("p", {}, h("strong", {}, "Der Stick steckt im Linux-Rechner: "), `Öffne auf dem Stick den Ordner „Inhalte/Paketquellen/${p.ordner}“, darin ein Terminal, und tippe:`), code("sudo sh einrichten.sh"),
      h("p", {}, h("strong", {}, "Der Stick steckt in einem anderen Rechner im selben Netz: "), "NoahDrive muss dort laufen, mit eingeschalteter Freigabe. Tippe am Linux-Rechner:"), code(`wget ${u}/einrichten.sh\nsudo sh einrichten.sh ${u}`),
      h("p", {}, "Danach installierst du Programme wie gewohnt. Das Skript merkt sich die alten Einstellungen. So stellst du sie wieder her:"), code("sudo sh einrichten.sh zurueck"),
      p.id === "debian" && [h("p", {}, h("strong", {}, "Debian ganz ohne Internet installieren: "), "Starte die kleine Debian-Ausgabe. Wähle beim Spiegelserver „Von Hand eingeben“ und trage ein:"), code(`Rechner:      ${netz.slice(7)}\nVerzeichnis:  /pakete/${p.ordner}/debian/\nProxy:        leer lassen`)],
      p.id === "arch" && [h("p", {}, h("strong", {}, "Arch ganz ohne Internet installieren: "), "Starte das Arch-Image und richte das Netz ein. Dann:"), code(`curl -O ${u}/einrichten.sh\nsh einrichten.sh ${u}\npacstrap -K /mnt base linux linux-firmware`)]);
  };
  const vorhanden = new Set(d.da.map(p => p.id));
  const zeile = o => {
    const info = h("p", { role: "status" });
    const mess = h("button", { onclick: async () => {
      mess.disabled = true; info.textContent = "Die Paketlisten werden gelesen, das dauert bis zu einer Minute …";
      try {
        const g = await api("pakete/groesse", { id: o.id });
        info.textContent = `${g.titel}: ${zahl(g.pakete)} Pakete, ${groesse(g.groesse)}. Frei sind ${groesse(g.frei)}.`;
        mess.replaceWith(h("button", { class: "haupt", disabled: g.laden > g.frei, onclick: lade({ id: o.id }) }, g.laden > g.frei ? "Zu wenig Platz" : "Laden"));
      } catch (e) { info.textContent = e.message; mess.disabled = false; }
    } }, "Größe ermitteln");
    return h("li", {}, h("div", { class: "w" }, h("strong", {}, o.titel), h("p", {}, o.text), info), mess);
  };
  seite(h("h1", {}, "Linux"), reiterLinux("pakete"),
    h("p", {}, "Linux holt seine Programme aus Paketquellen im Internet. Hier lädst du eine ganze Quelle auf den Stick. Später installierst du daraus auf beliebig vielen Rechnern Programme, ohne Internet."),
    h("p", { class: "leise" }, "Das sind sehr große Mengen, meist 100 bis 250 GB. Nimm dafür am besten eine externe SSD, formatiert als exFAT. NoahDrive prüft jedes Paket mit der Prüfsumme aus der Paketliste, und der Linux-Rechner prüft zusätzlich die Unterschrift des Herstellers."),
    d.da.length > 0 && [h("h2", {}, "Auf dem Stick"), h("ul", { class: "liste" }, d.da.map(p => h("li", {}, h("div", { class: "w" }, h("strong", {}, p.titel),
      h("p", {}, p.fertig ? `${zahl(p.pakete)} Pakete, ${groesse(p.groesse)}, Stand ${datum(p.zeit)}${p.fehlend ? `. ${zahl(p.fehlend)} Pakete fehlten auf dem Server` : ""}` : laeuft(p.ordner) ? "Wird gerade geladen." : "Noch nicht vollständig. Was schon da ist, bleibt erhalten."), p.fertig && nutzen(p)),
      !laeuft(p.ordner) && h("button", { onclick: lade({ ordner: p.ordner }) }, p.fertig ? "Aktualisieren" : "Weiterladen"))))],
    h("h2", {}, "Neue Quelle laden"), h("ul", { class: "liste" }, d.angebot.filter(o => !vorhanden.has(o.id)).map(zeile)),
    h("p", { class: "leise klein", style: "margin-top:18px" }, "Nur für Rechner mit Intel oder AMD (64 Bit). Bei Ubuntu lässt NoahDrive überholte Kernel weg. Löschen kannst du eine Quelle unter „Stick“."));
}

async function male(ziel) {
  const neu = h("button", { onclick: () => male(ziel) }, "Sticks neu einlesen");
  let d;
  try { d = await api("schreiben"); } catch (e) { ziel.replaceChildren(h("div", { class: "hinweis" }, e.message), neu); return; }
  if (!d.images.length) { ziel.replaceChildren(h("p", {}, "Lade zuerst oben ein System. Danach erstellst du hier den Stick, entweder als Livesystem oder nur zur Installation."), h("button", { onclick: () => male(ziel) }, "Neu einlesen")); return; }
  let stick = null;
  const image = h("select", { "aria-label": "Image" }, d.images.map(i => h("option", { value: i.name }, `${i.name} (${groesse(i.groesse)})`)));
  const ungeprueft = h("p", { class: "leise klein" }), ja = h("input", { type: "checkbox", onchange: () => stand() }), jaText = h("span"), frage = h("label", { class: "posten" }, ja, jaText);
  const los = h("button", { class: "haupt" }, "Stick löschen und beschreiben");
  const wahl = () => d.images.find(i => i.name === image.value);
  const stand = () => {
    frage.hidden = !stick; los.disabled = !stick || !ja.checked;
    ungeprueft.textContent = wahl().geprueft ? "" : "Zu diesem Image kennt NoahDrive keine Prüfsumme. Ob es unbeschädigt ist, musst du selbst wissen.";
  };
  image.addEventListener("change", stand);
  const beschreibung = l => [groesse(l.groesse), l.inhalt.length ? "enthält " + l.inhalt.map(x => `„${x}“`).join(", ") : "ohne Namen"].join(", ");
  const liste = d.laufwerke.length ? h("fieldset", {}, h("legend", {}, "Welcher Stick?"), d.laufwerke.map(l => h("label", { class: "posten" },
    h("input", { type: "radio", name: "stick", disabled: !!l.sperre, onchange: () => { stick = l; ja.checked = false; jaText.textContent = `Alles auf „${l.name}“ (${beschreibung(l)}) darf gelöscht werden.`; stand(); } }),
    h("span", { class: "w" }, l.name, h("small", {}, beschreibung(l))), l.sperre && h("span", { class: "leise" }, "Gesperrt: " + l.sperre))))
    : h("p", {}, "Kein USB-Stick gefunden. Stecke einen zweiten Stick an und lies neu ein.");
  los.addEventListener("click", versuch(async () => {
    los.disabled = true;
    try { await api("schreiben", { datei: image.value, geraet: stick.id, kennung: stick.kennung, loeschen: ja.checked }); }
    catch (e) { await male(ziel); throw e; }
    ja.checked = false; pruefeAuftraege();
    melde("Gib im Fenster deines Systems das Schreiben frei. Den Fortschritt siehst du unten.");
  }));
  ziel.replaceChildren(h("div", { class: "hinweis" }, "Der gewählte Stick wird vollständig gelöscht. Diese Funktion ist neu und unter Windows und macOS noch nicht getestet. Ziehe andere USB-Laufwerke mit wichtigen Daten vorher ab."),
    h("div", { class: "zeile" }, h("label", {}, "Image ", image), neu), ungeprueft, liste, frage, h("div", { class: "zeile" }, los),
    h("details", { class: "klein" }, h("summary", {}, "So startest du danach vom Stick"),
      h("ol", {}, h("li", {}, "Sichere die Daten auf dem Rechner. Eine Installation löscht sie."), h("li", {}, "Stecke den Linux-Stick ein und starte den Rechner neu."),
        h("li", {}, "Drücke beim Einschalten mehrmals die Taste für das Startmenü, je nach Hersteller F12, F9, F8, F11 oder Esc. Am Mac mit Intel hältst du die Wahltaste (⌥)."),
        h("li", {}, "Wähle den USB-Stick. Ein Livesystem startet dann zum Ausprobieren und ändert nichts am Rechner. Zum Installieren öffnest du dort das Symbol „Installieren“ auf dem Schreibtisch."))));
  stand();
}
