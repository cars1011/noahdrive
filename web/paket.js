// Fertige Zusammenstellungen: ein Klick lädt Nachschlagewerke, Handbücher und KI-Modell.
import { autoBereich } from "./container.js";
import { h, seite, api, versuch, melde, groesse, status, reiter, fat32Hinweis, pruefeAuftraege, VARIANTE } from "./app.js";

// [Sprache im Katalog, Kürzel in Archivnamen, Anzeige]
const SPRACHEN = [["deu", "de", "Deutsch"], ["eng", "en", "Englisch"], ["fra", "fr", "Französisch"], ["spa", "es", "Spanisch"], ["ita", "it", "Italienisch"], ["por", "pt", "Portugiesisch"], ["nld", "nl", "Niederländisch"], ["pol", "pl", "Polnisch"], ["ukr", "uk", "Ukrainisch"], ["rus", "ru", "Russisch"], ["tur", "tr", "Türkisch"], ["ara", "ar", "Arabisch"], ["fas", "fa", "Persisch"]];
const S = "gewählte Sprache", E = "eng";
// [Kennung, Gruppe, Titel, Erklärung, Sprache, Name im Kiwix-Katalog (xx = Sprachkürzel), Variante] oder [Kennung, Gruppe, null, null, "extra"]
const G = { wp: "Wikipedia", med: "Medizin", hilfe: "Erste Hilfe und Vorsorge", amtlich: "Vorsorge-Ratgeber des Bundes: Leichte Sprache, Gebärdensprache, andere Sprachen", garten: "Garten, Tiere und Vorräte", technik: "Strom, Technik und Reparatur", mehr: "Weiteres Wissen", ki: "KI-Assistent" };
const POSTEN = [
  ["wp-mini", G.wp, "Wikipedia, nur Einleitungen", "Alle Artikel, jeweils der erste Abschnitt", S, "wikipedia_xx_all", "mini"],
  ["wp-top", G.wp, "Beste Artikel der Wikipedia", "Eine Auswahl, vollständig und mit Bildern", S, "wikipedia_xx_top", "maxi"],
  ["wp-text", G.wp, "Komplette Wikipedia, ohne Bilder", "Alle Artikel in voller Länge", S, "wikipedia_xx_all", "nopic"],
  ["wp-voll", G.wp, "Komplette Wikipedia, mit Bildern", "Alle Artikel in voller Länge", S, "wikipedia_xx_all", "maxi"],
  ["med", G.med, "WikiMed", "Medizinische Artikel der Wikipedia", S, "wikipedia_xx_medicine", "maxi"],
  ["med-en", G.med, "WikiMed Englisch", "Die größte Ausgabe mit den meisten Artikeln", E, "wikipedia_en_medicine", "maxi"],
  ["milmed", G.med, "Military Medicine", "Medizin-Handbücher des US-Militärs, englisch", E, "irp.fas.org_en_military-medicine", ""],
  ["dguv-handbuch", G.hilfe, null, null, "extra"],
  ["dguv-anleitung", G.hilfe, null, null, "extra"],
  ["bbk-ratgeber", G.hilfe, null, null, "extra"],
  ["bbk-checkliste", G.hilfe, null, null, "extra"],
  ...["leicht", "dgs", "en", "fr", "es", "tr", "uk", "ar", "ru", "pl"].map(k => ["bbk-ratgeber-" + k, G.amtlich, null, null, "extra"]),
  ["katastrophe", G.hilfe, "Post Disaster Resource Library", "Über 100 Handbücher zu Medizin, Wasser, Nahrung und Unterkunft, englisch", E, "zimgit-post-disaster_en", ""],
  ["ready", G.hilfe, "Ready.gov", "Katastrophenvorsorge der US-Behörde FEMA, englisch", E, "ready.gov_en_all", ""],
  ["draussen", G.hilfe, "The Great Outdoors", "Fragen und Antworten zu Wandern, Camping und Überleben draußen, englisch", E, "outdoors.stackexchange.com_en_all", ""],
  ["knoten", G.hilfe, "Library of Knots", "Knoten und Leitern mit Bildern, englisch", E, "zimgit-knots_en", ""],
  ["einwecken", G.garten, "USDA Guide to Home Canning", "Sicher einwecken, Leitfaden des US-Landwirtschaftsministeriums, englisch", E, "usda-2015_en", ""],
  ["kochen", G.garten, "Food for Preppers", "Haltbar machen und zubereiten, englisch", E, "zimgit-food-preparation_en", ""],
  ["pflanzen", G.garten, "Gardenology", "Garten- und Pflanzenlexikon, englisch", E, "gardenology.org_en_all", ""],
  ["garten", G.garten, "Gardening Q&A", "Fragen und Antworten zum Gärtnern, englisch", E, "gardening.stackexchange.com_en_all", ""],
  ["landwirt", G.garten, "Bücher zur Landwirtschaft", "Project Gutenberg: Ackerbau und Viehzucht, ältere Werke, englisch", E, "gutenberg_en_lcc-s", ""],
  ["cd3wd", G.garten, "CD3WD", "Über 900 technische Schriften, auch zu Tierhaltung und Anbau, englisch", E, "cd3wdproject.org_en_all", ""],
  ["energie", G.technik, "energypedia", "Solarstrom und andere erneuerbare Energie, englisch", E, "energypedia_en_all", "maxi"],
  ["lowtech", G.technik, "Low-tech Magazine", "Einfache Technik zum Nachbauen, mehrsprachig", E, "solar.lowtechmagazine.com_mul_all", ""],
  ["appropedia", G.technik, "Appropedia", "Selbstbau und nachhaltiges Leben, englisch", E, "appropedia_en_all", "maxi"],
  ["heimwerken", G.technik, "Home Improvement Q&A", "Fragen und Antworten zu Haus und Elektrik, englisch", E, "diy.stackexchange.com_en_all", ""],
  ["ifixit", G.technik, "iFixit", "Reparaturanleitungen", S, "ifixit_xx_all", ""],
  ["buecher", G.mehr, "Wikibooks", "Lehr- und Fachbücher", S, "wikibooks_xx_all", "maxi"],
  ["reise", G.mehr, "Wikivoyage", "Reiseführer", S, "wikivoyage_xx_all", "maxi"],
  ["ki-klein", G.ki, null, null, "extra"],
  ["ki-gut", G.ki, null, null, "extra"],
  ["ki-stark", G.ki, null, null, "extra"],
];
const BUECHER = ["dguv-handbuch", "dguv-anleitung", "bbk-ratgeber", "bbk-checkliste"];
const KERN = ["med", "katastrophe", "einwecken", "pflanzen", "knoten", ...BUECHER];
const PRAXIS = ["med-en", "milmed", "draussen", "kochen", "garten", "cd3wd", "energie", "lowtech", "appropedia"];
const PAKETE = [
  [16, ["wp-mini", "wp-top", "ki-klein", ...KERN]],
  [32, ["wp-text", "ki-gut", ...KERN]],
  [64, ["wp-voll", "ki-gut", ...KERN, "med-en", "milmed", "draussen", "cd3wd"]],
  [128, ["wp-voll", "ki-gut", "ki-stark", ...KERN, ...PRAXIS, "ready", "landwirt", "heimwerken", "ifixit", "buecher", "reise"]],
];
let sprache = "deu";

export async function paketAnsicht() {
  const ziel = h("div", {}, h("p", { class: "leise" }, "Katalog wird geladen …"));
  const s = seite(h("h1", {}, "Inhalte laden"), reiter("paket"), fat32Hinweis(), ziel);
  let posten, pakete;
  try {
    const [de, en, ex] = await Promise.all([api("katalog?sprache=" + sprache), api("katalog?sprache=eng"), api("extras")]);
    const kurz = SPRACHEN.find(s => s[0] === sprache)[1];
    pakete = PAKETE.map(([gb, ids]) => [gb, [...ids, "bbk-ratgeber-" + kurz]]); // der Ratgeber in der gewählten Sprache, falls es ihn gibt
    posten = POSTEN.map(([id, gruppe, titel, text, art, name, variante]) => {
      if (art === "extra") { const x = ex.find(x => x.id === id); return x && { id, gruppe, titel: x.titel, text: x.text, groesse: x.groesse, etwa: x.etwa, da: x.da, laden: () => api("extras/laden", { id }) }; }
      const x = (art === S ? de : en).eintraege.find(e => e.name === name.replace("_xx_", `_${kurz}_`) && (!variante || e.variante === variante));
      return x && { id, gruppe, titel, text, groesse: x.groesse, da: x.da === "ja", laden: () => api("katalog/laden", { sprache: art === S ? sprache : E, id: x.id }) };
    }).filter(Boolean).filter(p => !(sprache === "eng" && p.id === "med-en"));
  } catch (e) { ziel.replaceChildren(h("div", { class: "hinweis" }, e.message), h("button", { onclick: paketAnsicht }, "Erneut versuchen")); return; }
  if (!s.isConnected) return;
  const passend = pakete.filter(([gb]) => gb * 0.9e9 <= status.frei).pop() || pakete[0];
  let wahl = new Set(passend[1]);
  const kaesten = new Map(), summe = h("p", { role: "status" }), los = h("button", { class: "haupt" }, "Auswahl laden");
  const knoepfe = pakete.map(([gb, ids]) => h("button", { "aria-pressed": "false", onclick: () => { wahl = new Set(ids); male(); } }, `${gb}-GB-Stick`));
  const da = ids => ids.filter(x => kaesten.has(x));
  const offen = () => posten.filter(p => wahl.has(p.id) && !p.da);
  const male = () => {
    for (const [id, k] of kaesten) k.checked = wahl.has(id);
    pakete.forEach(([, ids], i) => knoepfe[i].setAttribute("aria-pressed", da(ids).length === da([...wahl]).length && da(ids).every(x => wahl.has(x))));
    const n = offen().reduce((s, p) => s + p.groesse, 0);
    summe.textContent = n ? `Noch zu laden: ${groesse(n)}. Frei auf dem Stick: ${groesse(status.frei)}.${n > status.frei ? " Das passt nicht, wähle weniger aus." : ""}` : "Alles Ausgewählte ist auf dem Stick.";
    los.disabled = !n || n > status.frei;
  };
  los.addEventListener("click", versuch(async () => {
    los.disabled = true;
    const fehler = [];
    // Kleines zuerst: Handbücher und Assistent sind dann schon nutzbar, während Wikipedia lädt.
    for (const p of offen().sort((a, b) => a.groesse - b.groesse)) { try { await p.laden(); } catch (e) { if (!/bereits geladen/.test(e.message)) fehler.push(`${p.titel}: ${e.message}`); } }
    pruefeAuftraege();
    melde(fehler.length ? fehler.join(" ") : "Der Download läuft. Lass NoahDrive geöffnet, bis alles fertig ist.");
    los.disabled = false;
  }));
  const gruppen = [...new Set(posten.map(p => p.gruppe))];
  ziel.replaceChildren(
    h("p", {}, "Wähle, was zu deinem Stick passt. Du kannst jede Auswahl anpassen und später mehr dazuladen. Nach einer Unterbrechung klickst du einfach wieder auf „Auswahl laden“."),
    h("div", { class: "zeile" }, h("label", {}, "Sprache ", h("select", { onchange: e => { sprache = e.target.value; paketAnsicht(); } }, SPRACHEN.map(([v, , t]) => h("option", { value: v, selected: v === sprache }, t)))),
      h("span", { class: "leise klein" }, "Für mehrere Sprachen lädst du nacheinander je eine Auswahl.")),
    h("div", { class: "zeile wahl" }, knoepfe),
    ...gruppen.map(g => h("fieldset", {}, h("legend", {}, g), posten.filter(p => p.gruppe === g).map(p => {
      const k = h("input", { type: "checkbox", onchange: e => { e.target.checked ? wahl.add(p.id) : wahl.delete(p.id); male(); } });
      kaesten.set(p.id, k);
      return h("label", { class: "posten" }, k, h("span", { class: "w" }, p.titel, h("small", {}, p.text)), h("span", { class: "leise zahl" }, p.da ? "Auf dem Stick" : (p.etwa ? "etwa " : "") + groesse(p.groesse)));
    }))),
    h("p", { class: "leise klein" }, "WikiHow gibt es nicht zum Herunterladen: Kiwix hat die Archive Ende 2024 auf Bitte von WikiHow gelöscht. Hast du noch eine alte WikiHow-Datei (.zim), kopiere sie nach „Inhalte/Archive“. Das US Army Survival Manual und der FEMA-Leitfaden „Are You Ready?“ sind schon dabei, du findest sie unter „Dateien“."),
    h("div", { class: "fuss" }, summe, los));
  male();
}

export async function extrasListe(art) {
  const l = (await api("extras")).filter(x => x.art === art && !x.da);
  if (!l.length) return null;
  const liste = l => h("ul", { class: "liste" }, l.map(x => h("li", {}, h("div", { class: "w" }, h("strong", {}, x.titel), h("p", {}, x.text)),
    h("span", { class: "zahl leise" }, (x.etwa ? "etwa " : "") + groesse(x.groesse)), h("button", { onclick: versuch(async e => { const k = e.currentTarget; k.disabled = true; try { await api("extras/laden", { id: x.id }); pruefeAuftraege(); } catch (f) { k.disabled = false; throw f; } }) }, "Laden"))));
  const amtlich = l.filter(x => x.id.startsWith("bbk-ratgeber-")), rest = l.filter(x => !amtlich.includes(x));
  return h("section", {}, h("h2", {}, art === "buch" ? "Handbücher zum Laden" : "Modell laden"), rest.length > 0 && liste(rest),
    amtlich.length > 0 && h("details", {}, h("summary", { class: "gross" }, "Leichte Sprache, Gebärdensprache und andere Sprachen"), liste(amtlich)));
}

// Einmal im Jahr angesteckt, ein Klick: vergleicht alles auf dem Stick mit dem Angebot im Internet.
export async function aktualisierenAnsicht() {
  const ziel = h("div", {});
  const pruefe = h("button", { class: "haupt" }, "Nach Neuem suchen");
  seite(h("h1", {}, "Inhalte laden"), reiter("aktualisieren"),
    h("p", {}, "NoahDrive vergleicht Archive, Karten, Handbücher, Linux-Images und Paketquellen auf dem Stick mit dem Angebot im Internet. Die alte Fassung wird erst gelöscht, wenn die neue vollständig geladen und geprüft ist."), h("div", { class: "zeile" }, pruefe), ziel, status.container && await autoBereich());
  pruefe.addEventListener("click", async () => {
    pruefe.disabled = true; ziel.replaceChildren(h("p", { class: "leise", role: "status" }, "Suche läuft …"));
    try {
      const { eintraege: l, frei } = await api("aktualisierungen");
      if (!l.length) { ziel.replaceChildren(h("p", { role: "status" }, "Alles auf dem Stick ist aktuell.")); return; }
      const summe = l.reduce((s, x) => s + x.groesse, 0), groesstes = Math.max(...l.map(x => x.groesse));
      const los = h("button", { class: "haupt", onclick: versuch(async () => {
        los.disabled = true; const fehler = [];
        for (const x of l) {
          try {
            if (x.art === "archiv") await api("katalog/laden", { sprache: x.sprache, id: x.id, ersetzt: x.alt });
            else if (x.art === "karte") await api("karten/laden", { name: x.datei.replace(/\.pmtiles$/, ""), bereich: x.bereich, zoom: x.zoom, ersetzen: true });
            else if (x.art === "pakete") await api("pakete/laden", { ordner: x.id });
            else if (x.art === "linux") await api("linux/laden", { id: x.id, ersetzt: x.alt });
            else await api("extras/laden", { id: x.id, ersetzen: true });
          } catch (e) { fehler.push(`${x.titel}: ${e.message}`); }
        }
        pruefeAuftraege(); melde(fehler.length ? fehler.join(" ") : "Die Aktualisierung läuft. Lass NoahDrive geöffnet, bis alles fertig ist.");
      }) }, "Alles aktualisieren");
      ziel.replaceChildren(h("ul", { class: "liste" }, l.map(x => h("li", {}, h("div", { class: "w" }, h("strong", {}, x.titel), h("p", {}, x.art === "linux" ? `${x.neu} ersetzt ${x.alt}` : `Stand ${x.stand}, neu ${x.neu}`)), h("span", { class: "zahl" }, x.groesse ? groesse(x.groesse) : "nur Geändertes")))),
        groesstes > frei ? h("div", { class: "hinweis" }, "Der freie Platz reicht nicht, um die größte neue Datei neben der alten zu speichern. Lösche das alte Archiv unter „Stick“ und lade es neu.") : "",
        h("div", { class: "fuss" }, h("p", {}, `Zu laden: ${groesse(summe)}. Frei auf dem Stick: ${groesse(frei)}.`), los));
    } catch (e) { ziel.replaceChildren(h("div", { class: "hinweis" }, e.message)); }
    finally { pruefe.disabled = false; }
  });
}
