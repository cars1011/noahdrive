import { kiAnsicht, dieneAnderen } from "./ki.js";
import { paketAnsicht, extrasListe, aktualisierenAnsicht } from "./paket.js";
import { anleitungen, sprachzeile } from "./anleitungen.js";
import { gemerkteSprache } from "./sprachen.js";
import { haftungLang, haftungSeite } from "./haftung.js";
import { linuxAnsicht } from "./linux.js";
import { notfallKnopf, notfallAnsicht } from "./notfall.js";
import { pdfTexteLesen } from "./texte.js";
import { anmeldung, abmelden } from "./container.js";
import { weitergebenAnsicht, uebernehmenAnsicht } from "./weitergeben.js";

const $ = (s, r = document) => r.querySelector(s);
const main = $("#haupt");
export let status = {};
let lesezeichen = [], aufraeumen = null, zustand = 0;

// Kleiner Baukasten statt HTML-Texten: Inhalte aus Archiven landen so nie als HTML in der Oberfläche.
export function h(tag, attrs = {}, ...kids) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v == null || v === false) continue;
    if (k.startsWith("on")) e.addEventListener(k.slice(2), v);
    else e.setAttribute(k, v === true ? "" : v);
  }
  e.append(...kids.flat(Infinity).filter(k => k != null && k !== false));
  return e;
}
export const seite = (...k) => { const s = h("div", { class: "seite" }, ...k); main.replaceChildren(s); main.scrollTop = 0; return s; };

export async function api(pfad, daten) {
  let r;
  try {
    r = await fetch("/api/" + pfad, daten === undefined ? {} : { method: "POST", headers: { "X-NoahDrive": "1", "Content-Type": "application/json" }, body: JSON.stringify(daten) });
  } catch { throw new Error("Das Programm auf dem Stick antwortet nicht. Starte es neu und lade diese Seite noch einmal."); }
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(j.fehler || "Fehler " + r.status);
  return j;
}
let meldeUhr;
export function melde(text) { const m = $("#meldung"); m.textContent = text; m.hidden = false; clearTimeout(meldeUhr); meldeUhr = setTimeout(() => m.hidden = true, 6000); }
export const versuch = f => async (...a) => { try { await f(...a); } catch (e) { melde(e.message); } };

export function groesse(n) {
  const e = ["B", "KB", "MB", "GB", "TB"]; let i = 0;
  while (n >= 1000 && i < 4) { n /= 1000; i++; }
  return n.toLocaleString("de-DE", { maximumFractionDigits: n < 10 && i > 1 ? 1 : 0 }) + " " + e[i];
}
export const zahl = n => n.toLocaleString("de-DE");
export const pfadTeile = p => p.split("/").map(encodeURIComponent).join("/");
export const inhalt = p => `${location.protocol}//${location.hostname}:${status.contentPort}${p}`;
export const leseLink = (id, pfad) => `#/lesen/${id}/${pfadTeile(pfad)}`;

// ---- Bibliothek ----
async function start() {
  const b = await api("bibliothek");
  if (!b.archive.length && !b.karten.length && !b.dateien.length && !b.defekt.length) {
    seite(notfallKnopf(), h("h1", {}, "Der Speicher ist noch leer"),
      h("p", {}, "Lade einmal mit Internet, was du offline brauchst: Wikipedia, Reiseführer, Medizinwissen oder Karten. Danach läuft alles ohne Netz."),
      h("p", {}, "Schon dabei sind ", h("a", { href: "#/anleitungen" }, "kurze Anleitungen"), " mit Zeichnungen, von Erster Hilfe über Wasser und Essen bis zum Garten."),
      haftungLang(gemerkteSprache()), await sprachzeile(),
      h("div", { class: "zeile" }, (status.lokal || status.container) && h("a", { class: "knopf haupt", href: "#/laden" }, "Paket auswählen"), status.lokal && h("a", { class: "knopf" + (status.herkunft ? " haupt" : ""), href: "#/uebernehmen" }, "Von einem anderen NoahDrive holen"), h("a", { class: "knopf", href: "#/dateien" }, "Eigene Dateien ablegen")));
    return;
  }
  seite(notfallKnopf(), h("h1", {}, "Bibliothek"), haftungLang(gemerkteSprache()), await sprachzeile(),
    !b.archive.length && [h("p", { class: "leise" }, "Noch keine Nachschlagewerke."), h("div", { class: "zeile" }, status.lokal && h("a", { class: "knopf" + (status.herkunft ? " haupt" : ""), href: "#/uebernehmen" }, "Von einem anderen NoahDrive holen"), h("a", { class: "knopf", href: "#/laden" }, "Aus dem Internet laden"))],
    h("ul", { class: "regal" }, b.archive.map(a => h("li", {},
      a.bild ? h("img", { src: a.bild, alt: "" }) : h("span", { class: "ohnebild", "aria-hidden": "true" }, a.titel.slice(0, 1)),
      h("div", {}, h("a", { class: "t", href: `#/lesen/${a.id}/` }, a.titel), h("p", {}, a.text + (VARIANTE[a.variante] ? ` (${VARIANTE[a.variante]})` : "")),
        h("span", { class: "leise klein zahl" }, `${zahl(a.artikel)} Artikel, ${groesse(a.groesse)}${a.datum ? ", Stand " + a.datum.slice(0, 7) : ""}`))))),
    b.defekt.map(d => h("div", { class: "hinweis" }, `${d.datei}: ${d.grund}`)),
    h("p", {}, h("a", { href: "#/weitergeben" }, "NoahDrive weitergeben"), h("span", { class: "leise" }, ": einen USB-Stick für andere erstellen, ohne Internet")),
    lesezeichen.length > 0 && [h("h2", {}, "Lesezeichen"), h("ul", { class: "treffer" }, lesezeichen.map(l => h("li", {}, h("a", { href: leseLink(l.id, l.pfad) }, l.titel || l.pfad))))]);
}

// ---- Suche ----
async function suche(q) {
  $("#q").value = q;
  const s = seite(h("h1", {}, `Suche: ${q}`), h("p", { class: "leise" }, "Suche läuft …"));
  const meine = zustand, g = await api(`suche?n=20&sprache=${gemerkteSprache()}&q=` + encodeURIComponent(q));
  if (meine !== zustand) return;
  s.lastChild.remove();
  if (!g.length) s.append(h("p", {}, "Kein Titel passt dazu. Die Suche findet Artikeltitel, Dateinamen, die Anleitungen und den Text deiner PDFs, nicht den Text der Artikel. Versuche ein einzelnes Stichwort oder frage den Assistenten."));
  for (const x of g) s.append(h("h2", {}, x.titel),
    x.art !== "archiv" || x.indiziert ? "" : h("p", { class: "leise klein" }, "Der Suchindex für dieses Archiv entsteht gerade. Bis dahin findet die Suche nur Titelanfänge."),
    h("ul", { class: "treffer" }, x.treffer.map(t => h("li", {}, x.art === "archiv" ? h("a", { href: leseLink(x.id, t.pfad) }, t.titel)
      : x.art === "anleitung" ? h("a", { href: `#/anleitungen/${pfadTeile(t.pfad)}/${encodeURIComponent(t.name ?? t.teil)}` }, t.titel)
      : h("a", { href: inhalt("/d/" + pfadTeile(t.pfad)) + (t.seite ? "#page=" + t.seite : ""), target: "_blank", rel: "noopener" }, t.seite ? t.titel : t.pfad)))));
}

// ---- Leser ----
let leser = null;
function lesen(id, pfad) {
  if (leser && leser.id === id && leser.pfad === pfad) return;
  if (!leser || leser.id !== id || !leser.rahmen.isConnected) {
    const titel = h("span", { class: "titel" }, "Lädt …");
    const rahmen = h("iframe", { title: "Artikel", allow: "fullscreen" });
    const stern = h("button", { class: "still", onclick: versuch(async () => {
      lesezeichen = await api("lesezeichen", { id, pfad: leser.pfad, titel: titel.textContent }); zeigeStern();
    }) });
    const zeigeStern = () => { const an = lesezeichen.some(l => l.id === id && l.pfad === leser.pfad); stern.textContent = an ? "Lesezeichen entfernen" : "Lesezeichen setzen"; };
    leser = { id, pfad, rahmen, titel, zeigeStern };
    main.replaceChildren(h("div", { class: "leser" }, h("div", { class: "leiste" },
      h("button", { class: "still", onclick: () => history.back() }, "Zurück"),
      h("a", { class: "knopf still", href: `#/lesen/${id}/` }, "Startseite"),
      h("button", { class: "still", onclick: versuch(async () => { const z = await api("zufall?id=" + id); location.hash = leseLink(id, z.pfad); }) }, "Zufall"),
      titel, status.lokal && stern), rahmen));
    rahmen.src = inhalt(`/z/${id}/${pfadTeile(pfad)}`);
  } else {
    leser.pfad = pfad;
    // replace statt src: so entsteht kein zweiter Eintrag im Verlauf.
    leser.rahmen.contentWindow.location.replace(inhalt(`/z/${id}/${pfadTeile(pfad)}`));
  }
  leser.zeigeStern();
}
addEventListener("message", e => {
  if (e.origin !== inhalt("") || !e.data || typeof e.data !== "object") return;
  if (e.data.noah === "suche") return $("#q").focus();
  if (e.data.noah === "extern" && /^https?:/.test(e.data.url)) {
    if (confirm("Dieser Link führt ins Internet:\n" + e.data.url + "\n\nIn neuem Tab öffnen?")) window.open(e.data.url, "_blank", "noopener");
    return;
  }
  if (e.data.noah !== "seite" || !leser || e.source !== leser.rahmen.contentWindow) return;
  const m = /^\/z\/([0-9a-f]{32})\/([^?#]*)/.exec(e.data.pfad);
  if (!m) return;
  leser.pfad = decodeURIComponent(m[2]);
  leser.titel.textContent = e.data.titel || leser.pfad;
  history.replaceState(null, "", leseLink(m[1], leser.pfad));
  leser.zeigeStern();
});

// ---- Karte ----
async function karte(wunsch) {
  const meine = zustand, b = await api("bibliothek");
  if (!b.karten.length) {
    seite(h("h1", {}, "Noch keine Karte"), h("p", {}, "Lade einmal mit Internet einen Ausschnitt, zum Beispiel dein Bundesland oder ganz Deutschland."),
      status.lokal && h("a", { class: "knopf haupt", href: "#/laden/karten" }, "Karte laden"));
    return;
  }
  const { Map: Karte, NavigationControl, ScaleControl, GeolocateControl, Marker, addProtocol, AttributionControl } = await import("./vendor/maplibre-gl.mjs");
  if (meine !== zustand) return;
  const name = b.karten.some(k => k.name === wunsch) ? wunsch : b.karten[0].name;
  const quelle = new pmtiles.PMTiles(`${location.origin}/karten/${encodeURIComponent(name)}`);
  const protokoll = new pmtiles.Protocol(); protokoll.add(quelle);
  addProtocol("pmtiles", protokoll.tile);
  let kopf;
  try { kopf = await quelle.getHeader(); } catch { seite(h("h1", {}, "Karte nicht lesbar"), h("p", {}, `${name} ist beschädigt oder keine PMTiles-Karte. Lösche sie unter „Stick“ und lade sie neu.`)); return; }
  if (meine !== zustand) return;
  const dunkel = matchMedia("(prefers-color-scheme:dark)").matches;
  const ebenen = basemaps.layers("welt", basemaps.namedFlavor(dunkel ? "dark" : "light"), { lang: "de" }).map(l => {
    if (l.layout) for (const k of Object.keys(l.layout)) if (k.startsWith("icon-")) delete l.layout[k];
    return l;
  });
  const liste = h("ul", { hidden: true }), feld = h("input", { type: "search", placeholder: "Ort suchen", "aria-label": "Ort suchen", autocomplete: "off" });
  const flaeche = h("div", { id: "karte" });
  main.replaceChildren(h("div", { id: "kartenansicht" }, h("div", { class: "leiste" },
    h("div", { class: "ortsuche" }, feld, liste),
    b.karten.length > 1 && h("select", { "aria-label": "Karte wählen", onchange: e => location.hash = "#/karte/" + encodeURIComponent(e.target.value) },
      b.karten.map(k => h("option", { value: k.name, selected: k.name === name }, k.name.replace(/\.pmtiles$/, ""))))), flaeche));
  const m = new Karte({
    container: flaeche, attributionControl: false,
    bounds: [kopf.minLon, kopf.minLat, kopf.maxLon, kopf.maxLat], maxZoom: 19,
    style: { version: 8, sources: { welt: { type: "vector", url: "pmtiles://" + quelle.source.getKey(), attribution: "© OpenStreetMap-Mitwirkende, Protomaps" } }, layers: ebenen },
  });
  m.addControl(new AttributionControl({ compact: false })); m.addControl(new NavigationControl()); m.addControl(new ScaleControl());
  if (isSecureContext) m.addControl(new GeolocateControl({ trackUserLocation: true }));
  let marke, uhr;
  const setze = (x, y) => { marke?.remove(); marke = new Marker({ color: "#d9480f" }).setLngLat([x, y]).addTo(m); };
  const geh = p => { liste.hidden = true; feld.value = p.n; setze(p.x, p.y); m.flyTo({ center: [p.x, p.y], zoom: Math.max(12, m.getZoom()), duration: matchMedia("(prefers-reduced-motion:reduce)").matches ? 0 : 1200 }); };
  let folge = 0;
  const finde = versuch(async () => {
    const q = feld.value.trim(), nr = ++folge; if (!q) { liste.hidden = true; return; }
    const k = /^(-?\d+[.,]\d+)[\s,;]+(-?\d+[.,]\d+)$/.exec(q);
    const orte = k ? [{ n: q, y: +k[1].replace(",", "."), x: +k[2].replace(",", ".") }] : await api(`karten/orte?karte=${encodeURIComponent(name)}&q=${encodeURIComponent(q)}`);
    if (nr !== folge) return;
    liste.replaceChildren(...(orte.length ? orte.map(o => h("li", {}, h("button", { type: "button", onclick: () => geh(o) }, o.n))) : [h("li", { class: "leise klein" }, "Kein Ort mit diesem Namen auf dieser Karte")]));
    liste.hidden = false;
  });
  feld.addEventListener("input", () => { clearTimeout(uhr); uhr = setTimeout(finde, 250); });
  feld.addEventListener("keydown", e => { if (e.key === "Enter") $("button", liste)?.click(); if (e.key === "Escape") liste.hidden = true; });
  m.on("click", () => liste.hidden = true);
  window.__karte = m;
  aufraeumen = () => { m.remove(); delete window.__karte; };
}

// ---- Dateien ----
async function dateien() {
  const b = await api("bibliothek");
  pdfTexteLesen();
  seite(h("h1", {}, "Eigene Dateien"),
    h("p", { class: "leise" }, "Kopiere PDFs, Bilder oder Notizen in den Ordner „Inhalte/Dateien“ auf dem Stick. Sie erscheinen hier, und die Suche findet auch den Text in PDFs."),
    status.lokal && await extrasListe("buch"), b.dateien.length > 0 && h("h2", {}, "Auf dem Stick"), status.lokal && h("div", { class: "zeile" }, !status.container && h("button", { onclick: versuch(() => api("ordner", {})) }, "Ordner öffnen"), h("button", { class: "still", onclick: zeige }, "Neu einlesen")),
    b.dateien.length ? h("ul", { class: "liste" }, b.dateien.map(d => h("li", {}, h("a", { class: "w", href: inhalt("/d/" + pfadTeile(d.pfad)), target: "_blank", rel: "noopener" }, d.pfad), h("span", { class: "leise zahl" }, groesse(d.groesse)))))
      : h("p", {}, "Hier liegt noch nichts."));
}

// ---- Inhalte laden ----
const EMPFOHLEN = [["wikipedia_de_all", "nopic"], ["wikipedia_de_top", "maxi"], ["wikipedia_de_medicine", "maxi"], ["wikivoyage_de_all", "maxi"], ["wikipedia_de_all", "maxi"], ["wikibooks_de_all", "maxi"], ["wiktionary_de_all", "nopic"], ["ifixit_de_all", ""]];
export const VARIANTE = { maxi: "mit Bildern", nopic: "ohne Bilder", mini: "nur Einleitungen" };
const GEBIETE = [
  ["Deutschland", [5.86, 47.27, 15.05, 55.06]], ["Österreich", [9.53, 46.37, 17.17, 49.03]], ["Schweiz", [5.95, 45.81, 10.5, 47.81]],
  ["Baden-Württemberg", [7.51, 47.53, 10.5, 49.8]], ["Bayern", [8.97, 47.27, 13.85, 50.57]], ["Berlin und Brandenburg", [11.26, 51.35, 14.77, 53.56]],
  ["Hessen", [7.77, 49.39, 10.24, 51.66]], ["Mecklenburg-Vorpommern", [10.59, 53.11, 14.42, 54.69]], ["Niedersachsen und Bremen", [6.65, 51.29, 11.6, 53.9]],
  ["Nordrhein-Westfalen", [5.86, 50.32, 9.47, 52.54]], ["Rheinland-Pfalz und Saarland", [6.1, 48.96, 8.51, 50.95]], ["Sachsen", [11.87, 50.17, 15.05, 51.69]],
  ["Sachsen-Anhalt", [10.56, 50.93, 13.19, 53.05]], ["Schleswig-Holstein und Hamburg", [7.86, 53.35, 11.32, 55.06]], ["Thüringen", [9.87, 50.2, 12.66, 51.65]],
  ["Europa", [-25, 34, 45, 72]], ["Welt", [-180, -85, 180, 85]]];
async function laden(teil) {
  if (!status.lokal && status.container) return seite(h("h1", {}, "Inhalte laden"), anmeldung());
  if (!status.lokal) return seite(h("h1", {}, "Nur am Gerät mit dem Stick"), h("p", {}, "Inhalte lädst du an dem Rechner, in dem der Stick steckt."));
  if (teil === "karten") return ladeKarten();
  if (teil === "linux") return void (location.hash = "#/linux");
  if (teil === "aktualisieren") return aktualisierenAnsicht();
  if (teil !== "katalog") return paketAnsicht();
  let sprache = sessionStorage.sprache || "deu";
  const ziel = h("div"), filter = h("input", { type: "search", placeholder: "Katalog filtern", "aria-label": "Katalog filtern" });
  let daten = null, max = 40;
  const wahl = h("select", { "aria-label": "Sprache", onchange: e => { sessionStorage.sprache = sprache = e.target.value; hole(false); } },
    [["deu", "Deutsch"], ["eng", "Englisch"], ["fra", "Französisch"], ["spa", "Spanisch"], ["ita", "Italienisch"], ["tur", "Türkisch"], ["ukr", "Ukrainisch"], ["pol", "Polnisch"]].map(([v, t]) => h("option", { value: v, selected: v === sprache }, t)));
  const eintrag = e => h("li", {}, h("div", { class: "w" }, h("strong", {}, e.titel), VARIANTE[e.variante] ? ` (${VARIANTE[e.variante]})` : "",
    h("p", {}, e.text), h("p", {}, [e.artikel ? zahl(e.artikel) + " Artikel" : "", e.datum ? "Stand " + e.datum.slice(0, 7) : ""].filter(Boolean).join(", "))),
    h("span", { class: "zahl" }, groesse(e.groesse)),
    e.da === "ja" ? h("span", { class: "leise" }, "Auf dem Stick") : h("button", { onclick: versuch(async ev => {
      const k = ev.currentTarget; k.disabled = true;
      try { await api("katalog/laden", { sprache, id: e.id }); pruefeAuftraege(); } catch (x) { k.disabled = false; throw x; }
    }) }, e.da === "alt" ? "Neueren Stand laden" : "Laden"));
  const male = () => {
    if (!daten) return;
    const w = filter.value.toLowerCase().split(/\s+/).filter(Boolean);
    const alle = daten.eintraege.filter(e => { const t = `${e.titel} ${e.text} ${e.name} ${e.kategorie} ${VARIANTE[e.variante] || ""}`.toLowerCase(); return w.every(x => t.includes(x)); });
    const top = w.length ? [] : EMPFOHLEN.flatMap(([n, v]) => alle.filter(e => e.name === n && (!v || e.variante === v)).slice(0, 1));
    ziel.replaceChildren(
      ...(top.length ? [h("h2", {}, "Empfohlen für den Anfang"), h("ul", { class: "liste" }, top.map(eintrag))] : []),
      h("h2", {}, w.length ? `${zahl(alle.length)} Treffer` : `Alle ${zahl(alle.length)} Archive`),
      h("ul", { class: "liste" }, alle.slice(0, max).map(eintrag)),
      ...(alle.length > max ? [h("div", { class: "zeile" }, h("button", { onclick: () => { max += 100; male(); } }, "Mehr zeigen"))] : []),
      h("p", { class: "leise klein" }, `Katalog vom ${new Date(daten.stand).toLocaleDateString("de-DE")}. `));
  };
  const hole = async neu => {
    daten = null; ziel.replaceChildren(h("p", { class: "leise" }, "Katalog wird geladen …"));
    const s = sprache;
    try { const d = await api(`katalog?sprache=${s}${neu ? "&neu=1" : ""}`); if (s !== sprache) return; daten = d; male(); }
    catch (e) { ziel.replaceChildren(h("div", { class: "hinweis" }, e.message), h("button", { onclick: () => hole(true) }, "Erneut versuchen")); }
  };
  filter.addEventListener("input", () => { max = 40; male(); });
  seite(h("h1", {}, "Inhalte laden"), h("p", { class: "leise" }, `Frei auf dem Stick: ${groesse(status.frei)}. Unterbrochene Downloads setzt du mit „Laden“ einfach fort.`),
    fat32Hinweis(),
    reiter("katalog"),
    h("div", { class: "zeile" }, filter, wahl, h("button", { class: "still", onclick: () => hole(true) }, "Katalog neu laden")), ziel);
  await hole(false);
}
export const reiter = an => h("nav", { class: "reiter", "aria-label": "Inhalte laden" }, [["paket", "Paket", "#/laden"], ["katalog", "Ganzer Katalog", "#/laden/katalog"], ["karten", "Karten", "#/laden/karten"], ["aktualisieren", "Aktualisieren", "#/laden/aktualisieren"]].map(([k, t, l]) => h("a", { href: l, "aria-current": k === an ? "page" : null }, t)));
export const fat32Hinweis = () => status.fat32 && h("div", { class: "hinweis" }, "Dieser Stick ist mit FAT32 formatiert und speichert keine Dateien ab 4 GB. Für große Archive formatiere ihn als exFAT. Dabei wird der Stick gelöscht, sichere vorher deine Daten.");

function ladeKarten() {
  const gebiet = h("select", { id: "gebiet", onchange: () => neu() }, GEBIETE.map(([n], i) => h("option", { value: i }, n)), h("option", { value: "eigen" }, "Eigener Ausschnitt"));
  const zoom = h("select", { id: "zoom", onchange: () => neu() }, [[8, "Übersicht: Städte und Autobahnen"], [11, "Mittel: Orte und Landstraßen"], [13, "Fein: Straßen und Wege"], [15, "Alles: Gebäude und Hausnummern"]].map(([v, t]) => h("option", { value: v, selected: v === 13 }, t)));
  const eck = ["West", "Süd", "Ost", "Nord"].map((n, i) => h("input", { type: "number", step: "any", placeholder: n, "aria-label": n + " in Grad", value: GEBIETE[0][1][i], oninput: () => neu(), style: "width:7em" }));
  const eigen = h("div", { class: "zeile", hidden: true }, eck);
  const name = h("input", { type: "text", value: "Deutschland", "aria-label": "Name der Karte" });
  const info = h("p", { class: "leise", role: "status" }), los = h("button", { class: "haupt", onclick: versuch(async () => { await api("karten/laden", { ...anfrage(), name: name.value }); pruefeAuftraege(); melde("Die Karte wird geladen."); }) }, "Karte laden");
  const anfrage = () => ({ bereich: gebiet.value === "eigen" ? eck.map(e => +e.value) : GEBIETE[gebiet.value][1], zoom: +zoom.value });
  const neu = () => { eigen.hidden = gebiet.value !== "eigen"; if (!eigen.hidden) { if (GEBIETE.some(g => g[0] === name.value)) name.value = "Eigene Karte"; } else name.value = GEBIETE[gebiet.value][0]; info.textContent = ""; };
  const mess = h("button", { onclick: async () => {
    mess.disabled = true; info.textContent = "Größe wird ermittelt …";
    try { const g = await api("karten/groesse", anfrage()); info.textContent = `Diese Karte braucht etwa ${groesse(g.groesse)}. Frei sind ${groesse(status.frei)}.`; } catch (e) { info.textContent = e.message; }
    mess.disabled = false;
  } }, "Größe ermitteln");
  seite(h("h1", {}, "Inhalte laden"), h("p", { class: "leise" }, "Die Karten stammen von OpenStreetMap, aufbereitet von Protomaps. Je feiner die Stufe, desto größer die Datei."), fat32Hinweis(),
    reiter("karten"),
    h("div", { class: "zeile" }, h("label", { for: "gebiet" }, "Gebiet"), gebiet), eigen,
    h("div", { class: "zeile" }, h("label", { for: "zoom" }, "Detailstufe"), zoom),
    h("div", { class: "zeile" }, h("label", {}, "Name ", name)), h("div", { class: "zeile" }, los, mess), info);
}

// ---- Stick ----
async function stick() {
  await ladeStatus();
  const b = await api("bibliothek");
  const weg = (art, datei, text) => h("button", { class: "still", onclick: versuch(async () => {
    if (!confirm(`${text || datei} vom Stick löschen? Zum Wiederherstellen musst du die Datei neu laden.`)) return;
    await api("loeschen", { art, datei }); melde("Gelöscht."); zeige();
  }) }, "Löschen");
  const reihe = (t, n, k) => h("li", {}, h("span", { class: "w" }, t), h("span", { class: "leise zahl" }, groesse(n)), status.lokal && k);
  const cont = status.container, an = cont || status.wlanAn, qr = an && status.wlan.length ? (await import("./vendor/qrcode.mjs")).default : null;
  const code = url => { const q = qr(0, "M"); q.addData(url); q.make(); return h("img", { class: "qr", alt: "QR-Code für " + url, src: q.createDataURL(6, 12) }); };
  seite(h("h1", {}, "Stick"), h("p", {}, `Frei: ${groesse(status.frei)}`, status.ordner ? h("span", { class: "leise" }, ` in ${status.ordner}`) : ""), fat32Hinweis(),
    h("h2", {}, "Belegt durch"),
    h("ul", { class: "liste" },
      b.archive.map(a => reihe(h("span", {}, a.titel, h("p", {}, a.datei)), a.groesse, weg("archiv", a.datei, a.titel))),
      b.defekt.map(d => h("li", {}, h("span", { class: "w" }, d.datei, h("p", {}, d.grund)), status.lokal && weg("archiv", d.datei))),
      b.karten.map(k => reihe("Karte: " + k.name.replace(/\.pmtiles$/, ""), k.groesse, weg("karte", k.name))),
      b.modelle.map(m => reihe("KI-Modell: " + m.name.replace(/\.gguf$/, ""), m.groesse, weg("modell", m.name))),
      b.linux.map(i => reihe("Linux-Image: " + i.name, i.groesse, weg("linux", i.name))),
      b.pakete.map(p => reihe(h("span", {}, "Paketquelle: " + p.titel, !p.fertig && h("p", {}, "Unvollständig")), p.groesse, weg("pakete", p.ordner, "Die Paketquelle " + p.titel))),
      b.teile.map(t => reihe("Unfertiger Download: " + t.name.replace(/\.part$/, ""), t.groesse, weg("archiv", t.name))),
      b.dateien.length > 0 && reihe(h("a", { href: "#/dateien" }, `Eigene Dateien (${zahl(b.dateien.length)})`), b.dateien.reduce((s, d) => s + d.groesse, 0))),
    h("h2", {}, "Weitergeben"), h("p", {}, "Erstelle für andere einen eigenen USB-Stick mit dem Programm und den Inhalten, die hier schon liegen. Das geht ohne Internet."),
    h("div", { class: "zeile" }, h("a", { class: "knopf", href: "#/weitergeben" }, "NoahDrive weitergeben"), status.lokal && h("a", { class: "knopf", href: "#/uebernehmen" }, "Inhalte von einem anderen NoahDrive holen")),
    cont && [h("h2", {}, "Handy und Tablet"),
      status.wlan.length ? [h("p", {}, "Verbinde das Gerät mit demselben Netz und scanne den Code oder tippe die Adresse ein:"), h("div", { class: "zeile adressen" }, h("figure", {}, code(location.origin), h("figcaption", { class: "zahl" }, location.origin)))]
        : h("p", {}, "Öffne NoahDrive über die Adresse dieses Rechners im Netz statt über localhost, zum Beispiel http://raspberrypi.local:8480. Dann erscheint hier ein QR-Code."),
      h("h2", {}, "Verwalten"), status.lokal ? [status.ohnePasswort ? h("div", { class: "hinweis" }, "Verwalten geht hier ohne Passwort, so ist es mit NOAHDRIVE_OHNE_PASSWORT eingestellt. Jeder im Netz kann Inhalte laden und löschen.") : h("p", {}, "Du bist angemeldet."), h("p", {}, "Das Programm selbst aktualisierst du mit Docker: neues Image holen und den Container neu anlegen."), !status.ohnePasswort && abmelden()] : anmeldung()],
    !cont && status.lokal && [h("h2", {}, "Handy und Tablet"),
      an && status.wlan.length > 0 && [h("p", {}, "Verbinde das Gerät mit demselben WLAN oder Hotspot und scanne den Code oder tippe die Adresse ein:"),
        h("div", { class: "zeile adressen" }, status.wlan.map(ip => { const u = `http://${ip}:${status.port}`; return h("figure", {}, code(u), h("figcaption", { class: "zahl" }, u)); }))],
      an && !status.wlan.length && h("p", {}, "Dieser Rechner ist gerade in keinem lokalen Netz. Sobald er in einem WLAN ist oder selbst einen Hotspot öffnet, erscheint hier die Adresse."),
      h("p", { class: "leise" }, an ? "Die Freigabe ist an. Andere Geräte können lesen und den Assistenten fragen, aber nichts ändern oder löschen. Jeder in diesem Netz kann auch deine eigenen Dateien lesen. Schalte die Freigabe in fremden Netzen aus. Fragt die Firewall nach, erlaube den Zugriff für private Netze." : "Die Freigabe ist aus. NoahDrive ist nur an diesem Rechner erreichbar."),
      h("button", { onclick: versuch(async () => { await api("wlan", { an: !an }); zeige(); }) }, an ? "Freigabe ausschalten" : "Freigabe einschalten"),
      h("h2", {}, "Beenden"), h("p", {}, "Beende das Programm, bevor du den Stick auswirfst."),
      h("button", { onclick: versuch(async () => { await api("beenden", {}); clearInterval(takt); seite(h("h1", {}, "Beendet"), h("p", {}, "Du kannst den Stick jetzt auswerfen und dieses Fenster schließen.")); $("header").hidden = true; $("#auftraege").hidden = true; }) }, "Programm beenden")]);
}

// ---- Laufende Downloads ----
let vorher = {};
export async function pruefeAuftraege() {
  if (!status.lokal) return;
  let l; try { l = await api("auftraege"); } catch { return; }
  const box = $("#auftraege"); box.hidden = !l.length;
  const text = { wartet: "wartet", liest: "Paketliste wird gelesen", freigabe: "wartet auf deine Freigabe", prueft: "wird geprüft", fertig: "fertig", abgebrochen: "angehalten", fehler: "" };
  box.replaceChildren(...l.map(a => {
    const laeuft = ["wartet", "liest", "laedt", "prueft", "freigabe", "schreibt"].includes(a.status);
    if (a.datei.startsWith("weitergeben:")) text.fertig = "fertig und geprüft. Wirf den USB-Stick jetzt aus"; else text.fertig = "fertig";
    return h("div", { class: "auftrag" }, h("span", { class: "n" }, a.titel, a.fehler && h("div", { class: "klein", style: "color:var(--warn)" }, a.fehler)),
      laeuft && h("progress", { max: 100, value: a.prozent, "aria-label": a.titel }),
      h("span", { class: "leise klein zahl" }, ["laedt", "schreibt"].includes(a.status) ? (a.gesamt ? `${a.status === "schreibt" ? "geschrieben: " : ""}${groesse(a.fertig)} von ${groesse(a.gesamt)}` : "wird vorbereitet") : text[a.status]),
      h("button", { class: "still", onclick: versuch(async () => { await api("auftraege/abbrechen", { id: a.id }); pruefeAuftraege(); }) }, laeuft ? "Anhalten" : "Ausblenden"));
  }));
  const jetzt = Object.fromEntries(l.map(a => [a.id, a.status]));
  if (l.some(a => a.status === "fertig" && vorher[a.id] && vorher[a.id] !== "fertig") && /^(#?\/?$|#\/(stick|dateien|laden$|linux|ki))/.test(location.hash)) zeige();
  if (l.some(a => a.status === "fertig" && vorher[a.id] !== "fertig")) pdfTexteLesen();
  vorher = jetzt;
}
const takt = setInterval(() => { if (!document.hidden) pruefeAuftraege(); }, 1500);

// ---- Wege ----
async function zeige() {
  zustand++;
  const [bereich = "", ...rest] = location.hash.replace(/^#\/?/, "").split("/");
  const nav = { "": "start", lesen: "start", suche: "", notfall: "start", weitergeben: "stick", uebernehmen: "stick" }[bereich] ?? bereich;
  document.querySelectorAll("nav a").forEach(a => a.dataset.nav === nav ? a.setAttribute("aria-current", "page") : a.removeAttribute("aria-current"));
  if (aufraeumen) { aufraeumen(); aufraeumen = null; }
  if (bereich !== "lesen") leser = null;
  try {
    const t = rest.map(decodeURIComponent).join("/");
    if (bereich === "lesen") lesen(decodeURIComponent(rest[0]), rest.slice(1).map(decodeURIComponent).join("/"));
    else if (bereich === "suche") await suche(t);
    else if (bereich === "anleitungen") await anleitungen(...rest.map(decodeURIComponent));
    else if (bereich === "notfall") notfallAnsicht();
    else if (bereich === "ki") await kiAnsicht();
    else if (bereich === "karte") await karte(t);
    else if (bereich === "dateien") await dateien();
    else if (bereich === "laden") await laden(t);
    else if (bereich === "linux") await linuxAnsicht(t);
    else if (bereich === "stick") await stick();
    else if (bereich === "weitergeben") await weitergebenAnsicht();
    else if (bereich === "uebernehmen") await uebernehmenAnsicht();
    else if (bereich === "haftung") haftungSeite(seite);
    else await start();
  } catch (e) { seite(h("h1", {}, "Das hat nicht geklappt"), h("p", {}, e.message), h("button", { onclick: zeige }, "Erneut versuchen")); }
}
$("#suche").addEventListener("submit", e => { e.preventDefault(); const q = $("#q").value.trim(); if (q) location.hash = "#/suche/" + encodeURIComponent(q); });
addEventListener("keydown", e => { if (e.key === "/" && !/^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName)) { e.preventDefault(); $("#q").focus(); } });
addEventListener("hashchange", zeige);
async function ladeStatus() {
  status = await api("status");
  // Der Container kennt nur seine eigene Adresse. Die richtige steht in der Adresszeile.
  if (status.container) { status.port = +location.port || (location.protocol === "https:" ? 443 : 80); status.wlan = /^(localhost|127\.|\[?::1)/.test(location.hostname) ? [] : [location.hostname]; }
}
try {
  [, lesezeichen] = await Promise.all([ladeStatus(), api("lesezeichen")]);
  document.querySelectorAll(".nur-lokal").forEach(e => e.hidden = !status.lokal && !status.container);
  await zeige(); pruefeAuftraege(); if (status.lokal) { setTimeout(pdfTexteLesen, 1500); dieneAnderen(); }
} catch (e) { seite(h("h1", {}, "Keine Verbindung"), h("p", {}, e.message)); }
