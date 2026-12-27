// Anleitungen und Kalender: Die Texte kommen als einfaches Markdown und werden hier zu echten Elementen.
import { h, seite, api } from "./app.js";
import { haftungKurz, haftungLang } from "./haftung.js";
import { texte, sprachname, meineSprache, merkeSprache, monate } from "./sprachen.js";

// Links führen ins Internet und werden darum als solche gekennzeichnet.
const fliess = (t, tipp) => t.split(/(\*\*[^*\n]+\*\*|\[[^\]]+\]\(https?:\/\/[^)\s]+\))/).filter(Boolean).map(s => {
  const l = /^\[([^\]]+)\]\((.+)\)$/.exec(s);
  return l ? h("a", { href: l[2], target: "_blank", rel: "noopener noreferrer", title: tipp || "Braucht Internet" }, l[1]) : s.startsWith("**") ? h("strong", {}, s.slice(2, -2)) : s;
});

export function markdown(text, tipp) {
  const aus = [], inhalt = []; let liste = null, teil = 0, absatz = null, reihe = null;
  for (const z of text.split(/\r?\n/)) {
    const p = /^(?:[-*]|(\d+)\.)\s+(.*)/.exec(z);
    const b = /^!\[([^\]]+)\]\(([a-z0-9][a-z0-9-]*\.(?:svg|png|jpg|webp))\)\s*$/.exec(z);
    if (b) { // Bilder in aufeinanderfolgenden Zeilen stehen nebeneinander
      if (!reihe) aus.push(reihe = h("div", { class: "bilder" }));
      reihe.append(h("figure", {}, h("img", { src: "/anleitungsbilder/" + b[2], alt: "", loading: "lazy" }), h("figcaption", {}, b[1])));
      liste = absatz = null; continue;
    }
    reihe = null;
    if (p) {
      const art = p[1] ? "ol" : "ul"; absatz = null;
      if (liste?.localName !== art) aus.push(liste = h(art, p[1] ? { start: p[1] } : {}));
      liste.append(h("li", {}, fliess(p[2], tipp))); continue;
    }
    if (!z.trim()) { absatz = null; continue; }
    if (z.startsWith("# ")) { aus.push(h("h1", {}, z.slice(2))); liste = absatz = null; }
    else if (z.startsWith("## ")) { const u = h("h2", { id: "teil-" + ++teil, tabindex: "-1" }, z.slice(3)); inhalt.push(u); aus.push(u); liste = absatz = null; }
    else if (z.startsWith("> ")) { aus.push(h("div", { class: "hinweis" }, fliess(z.slice(2), tipp))); liste = absatz = null; }
    else if (absatz) absatz.append(" ", ...fliess(z, tipp));
    else { liste = null; aus.push(absatz = h("p", {}, fliess(z, tipp))); }
  }
  return { aus, inhalt };
}

const drucken = t => h("button", { class: "drucken", onclick: () => print() }, t.drucken);

// Rahmen für eine Sprache: Schreibrichtung, Sprachkennung und Auswahl der anderen Sprachen.
function blatt(sprache, sprachen, ziel, ...kinder) {
  const t = texte(sprache);
  const wahl = sprachen.length > 1 && h("select", { "aria-label": t.sprache, class: "drucken", onchange: e => { merkeSprache(e.target.value); location.hash = ziel(e.target.value); } },
    sprachen.map(s => h("option", { value: s, lang: s, selected: s === sprache }, sprachname(s))));
  const s = seite(wahl && h("div", { class: "sprachwahl drucken" }, h("label", {}, h("span", {}, t.sprache === "Sprache" ? "Sprache / Language " : t.sprache + " "), wahl)), ...kinder);
  s.lang = sprache; s.dir = t.rtl ? "rtl" : "ltr";
}
const sortiert = l => [...new Set(l)].sort((x, y) => (y === "de") - (x === "de") || (y === "en") - (x === "en") || sprachname(x).localeCompare(sprachname(y)));

export async function anleitungen(sprache, id, stelle) {
  const d = await api("anleitungen");
  if (id) merkeSprache(sprache);
  if (id === "kalender") return kalender(sprache, stelle, sortiert(d.kalender));
  if (id) {
    const t = texte(sprache), a = await api(`anleitungen/${encodeURIComponent(sprache)}/${encodeURIComponent(id)}`), { aus, inhalt } = markdown(a.text, t.internet);
    const kopf = aus[0]?.localName === "h1" ? aus.shift() : h("h1", {}, a.titel);
    const springe = u => { u.scrollIntoView(); u.focus({ preventScroll: true }); };
    blatt(sprache, sortiert(d.anleitungen.filter(x => x.id === id).map(x => x.sprache)), s => `#/anleitungen/${s}/${encodeURIComponent(id)}`,
      h("p", { class: "klein drucken" }, h("a", { href: "#/anleitungen/" + sprache }, t.alle)),
      h("div", { class: "kopfzeile" }, kopf, drucken(t)), haftungKurz(sprache), t.maschine && h("p", { class: "leise klein" }, t.maschine),
      h("article", { class: "anleitung" },
        aus[0]?.className === "hinweis" && aus.shift(),
        inhalt.length > 2 && h("nav", { class: "inhalt drucken", "aria-label": t.inhalt }, inhalt.map(u => h("a", { href: `#/anleitungen/${sprache}/${id}/${u.id.slice(5)}`, onclick: e => { e.preventDefault(); springe(u); } }, u.textContent))),
        aus), haftungLang(sprache));
    const u = stelle > 0 && inhalt[stelle - 1];
    if (u) springe(u);
    return;
  }
  const da = sortiert([...d.anleitungen.map(a => a.sprache), ...d.kalender]);
  sprache = da.includes(sprache) ? sprache : meineSprache(da);
  const t = texte(sprache);
  blatt(sprache, da, s => "#/anleitungen/" + s, h("h1", {}, t.anleitungen), haftungLang(sprache), h("p", { class: "leise" }, t.kurz), gruppen(d, sprache, t));
}

// Für Menschen, die kein Deutsch lesen, führt schon die Startseite zu den übersetzten Anleitungen.
export async function sprachzeile() {
  const d = await api("anleitungen"), l = sortiert(d.anleitungen.map(a => a.sprache)).filter(s => s !== "de");
  return l.length > 0 && h("nav", { class: "sprachzeile", "aria-label": "Guides" }, l.map(s => h("a", { href: "#/anleitungen/" + s, lang: s }, `${texte(s).anleitungen === texte("en").anleitungen && s !== "en" ? "" : texte(s).anleitungen + " · "}${sprachname(s)}`)));
}

// Die Kennung ist in allen Sprachen gleich, darum reicht eine Einteilung für alle.
const GRUPPEN = [/^0[1-4]-|^06-/, /^0[789]b?-/, /^(05|2\d)-/, /^4\d-/, /^(1\d|30|60|50)-|^kalender$/, /./];
function gruppen(d, s, t) {
  let rest = d.anleitungen.filter(a => a.sprache === s);
  if (d.kalender.includes(s)) rest.push({ id: "kalender", titel: t.kalender, kurz: t.kalenderKurz });
  return GRUPPEN.map((muster, i) => {
    const da = rest.filter(a => muster.test(a.id)); rest = rest.filter(a => !da.includes(a));
    return da.length > 0 && [h("h3", {}, t.gruppen[i]), h("ul", { class: "regal" }, da.map(a => karte(`#/anleitungen/${s}/${encodeURIComponent(a.id)}`, a.titel, a.kurz)))];
  });
}
const karte = (href, titel, text) => h("li", {}, h("div", {}, h("a", { class: "t", href }, titel), h("p", {}, text)));

// ---- Kalender ----
const ARTEN = ["vorziehen", "saeen", "pflanzen", "ernten"];
// Zeiträume über den Jahreswechsel werden zu zwei Balken.
const stuecke = l => l.flatMap(([a, b]) => a <= b ? [[a, b]] : [[a, 35], [0, b]]);
const imMonat = (l, m) => stuecke(l).some(([a, b]) => a <= m * 3 + 2 && b >= m * 3);

async function kalender(sprache, vorgabe, sprachen) {
  const k = await api(`anleitungen/${encodeURIComponent(sprache)}/kalender`), t = texte(sprache), MONATE = monate(sprache);
  const arten = ARTEN.map((w, i) => [w, t.arten[i]]);
  const wann = i => t.wann[i % 3].replace(/\{([mg])\}/, (_, x) => MONATE[Math.floor(i / 3)][x]);
  const spanne = l => l.map(([a, b]) => a === b ? wann(a) : t.bis.replace("{a}", wann(a)).replace("{b}", wann(b))).join(t.oder);
  const jetzt = new Date().getMonth(), seiteLinks = t.rtl ? "right" : "left";
  const monat = h("select", { "aria-label": t.monat }, h("option", { value: "" }, t.jahr), MONATE.map(({ m }, i) => h("option", { value: i }, m + (i === jetzt ? ` (${t.jetzt})` : ""))));
  const art = h("select", { "aria-label": t.art }, h("option", { value: "" }, t.alles), arten.map(([w, n]) => h("option", { value: w }, n)));
  const filter = h("input", { type: "search", placeholder: t.pflanze, "aria-label": t.suchen, value: vorgabe || "" });
  const liste = h("div", { class: "kalender" });
  const male = () => {
    const m = monat.value === "" ? null : +monat.value, f = filter.value.trim().toLowerCase();
    const passt = k.pflanzen.filter(p => (!f || p.name.toLowerCase().includes(f)) && ARTEN.some(w => (!art.value || art.value === w) && p[w].length && (m === null || imMonat(p[w], m))));
    const gruppen = [...new Set(passt.map(p => p.gruppe))];
    liste.replaceChildren(...(passt.length ? gruppen.flatMap(g => [h("h2", {}, g),
      h("div", { class: "monate", "aria-hidden": "true" }, h("span"), h("div", {}, MONATE.map(({ m: n }, i) => h("span", { class: i === (m ?? jetzt) ? "an" : null }, ["ar", "zh", "hi"].includes(sprache) ? i + 1 : n[0].toLocaleUpperCase(sprache))))),
      ...passt.filter(p => p.gruppe === g).map(p => h("details", { class: "pflanze", open: passt.length <= 2 }, h("summary", {}, h("span", { class: "name" }, p.name),
        h("span", { class: "jahr", "aria-hidden": "true" }, m !== null && h("i", { class: "spalte", style: `${seiteLinks}:${m / 12 * 100}%` }),
          arten.filter(([w]) => p[w].length).map(([w, n]) => h("span", { class: "spur" }, stuecke(p[w]).map(([a, b]) => h("i", { class: w, title: `${p.name}: ${n}, ${spanne(p[w])}`, style: `${seiteLinks}:${a / 36 * 100}%;width:${(b - a + 1) / 36 * 100}%` })))))),
        h("dl", {}, arten.filter(([w]) => p[w].length).map(([w, n]) => [h("dt", {}, h("i", { class: "punkt " + w }), n), h("dd", {}, spanne(p[w]))]), h("dt", {}, t.abstand), h("dd", {}, p.abstand), h("dt", {}, t.pflege), h("dd", {}, p.pflege))))])
      : [h("p", {}, t.nichts)]));
  };
  for (const e of [monat, art]) e.addEventListener("change", male);
  filter.addEventListener("input", male);
  blatt(sprache, sprachen, s => `#/anleitungen/${s}/kalender`, h("p", { class: "klein drucken" }, h("a", { href: "#/anleitungen/" + sprache }, t.alle)),
    h("div", { class: "kopfzeile" }, h("h1", {}, t.kalender), drucken(t)), haftungKurz(sprache), t.maschine && h("p", { class: "leise klein" }, t.maschine),
    h("p", { class: "leise" }, k.hinweis), h("div", { class: "zeile drucken" }, monat, art, filter),
    h("div", { class: "legende klein" }, arten.map(([w, n]) => h("span", {}, h("i", { class: "punkt " + w }), n))), liste, h("p", { class: "leise klein quellenzeile" }, fliess(k.quellen, t.internet)), haftungLang(sprache));
  male();
}
// Zum Drucken klappen alle Pflanzen auf, danach wieder zu.
let zu = [];
addEventListener("beforeprint", () => { zu = [...document.querySelectorAll(".pflanze:not([open])")]; zu.forEach(d => d.open = true); });
addEventListener("afterprint", () => { zu.forEach(d => d.open = false); zu = []; });
