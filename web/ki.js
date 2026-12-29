// KI-Assistent: Das Modell rechnet vollständig in diesem Browser. Vor jeder Antwort sucht er
// passende Abschnitte aus den Archiven und PDFs auf dem Stick und nennt sie als Quellen.
import { haftungLink } from "./haftung.js";
import { gemerkteSprache } from "./sprachen.js";
import { kiTexte, setze } from "./kitexte.js";
import { notruf } from "./notfall.js";
import { h, seite, api, versuch, status, groesse, pfadTeile, inhalt, leseLink, pruefeAuftraege } from "./app.js";
import { markdown } from "./anleitungen.js";
import { extrasListe } from "./paket.js";
import { containerKi } from "./container.js";

const verlauf = []; // {rolle, text, quellen, fehler, sprache}
let maschine = null, geladen = "", laedt = false, rechnet = null, fortschritt = "";
let modelle = [];
const merk = { get: k => { try { return localStorage[k]; } catch { return undefined; } }, set: (k, v) => { try { v == null ? localStorage.removeItem(k) : localStorage[k] = v; } catch { /* privates Fenster */ } } };

// Die Grafikkarte ist schneller, hat aber bei manchen Windows-Rechnern den ganzen Rechner eingefroren.
// Darum ist sie nur auf dem Mac voreingestellt, und nach einem Absturz schaltet sie sich ab.
const abgestuerzt = merk.get("noah-gpu-versuch") === "1";
if (abgestuerzt) { merk.set("noah-gpu", "0"); merk.set("noah-gpu-versuch", null); }
const gpuMoeglich = () => "gpu" in navigator;
const gpuAn = () => gpuMoeglich() && (merk.get("noah-gpu") ?? (/Mac/.test(navigator.platform) ? "1" : "0")) === "1";

const aktiv = () => modelle.find(m => m.name === merk.get("noah-modell"))?.name || modelle.find(m => /2B/.test(m.name))?.name || modelle[0]?.name;

async function starte(sagen, t) {
  const name = aktiv(), gpu = gpuAn(), kennung = name + (gpu ? "|gpu" : "|cpu");
  if (geladen === kennung) return;
  laedt = true;
  try {
    if (maschine) { await maschine.exit().catch(() => {}); maschine = null; geladen = ""; }
    const { Wllama, LoggerWithoutDebug } = await import("/ki/wllama.js");
    const r = await fetch("/modelle/" + encodeURIComponent(name));
    if (!r.ok) throw new Error("Das Modell lässt sich nicht vom Stick lesen.");
    const gesamt = +r.headers.get("Content-Length") || 0; let da = 0, zuletzt = 0;
    const zaehler = new TransformStream({ transform(s, c) { da += s.byteLength; const p = gesamt ? Math.floor(da / gesamt * 100) : 0; if (p !== zuletzt) { zuletzt = p; sagen(setze(t.liestModell, { p })); } c.enqueue(s); } });
    const blob = await new Response(r.body.pipeThrough(zaehler)).blob();
    sagen(t.start);
    const w = new Wllama({ default: "/ki/wllama.wasm" }, { logger: LoggerWithoutDebug });
    w.setCompat({ wasm: "/ki/wllama-compat.wasm" }); // sonst würde Safari die Datei aus dem Internet holen
    // Virtuelle Kerne bringen beim Rechnen kaum etwas; kleine Rechner nutzen dagegen fast alles.
    const n = navigator.hardwareConcurrency || 4, kerne = n <= 4 ? Math.max(1, n - 1) : Math.min(8, Math.ceil(n / 2));
    if (gpu) merk.set("noah-gpu-versuch", "1");
    await w.loadModel([blob], { n_ctx: 6144, n_parallel: 1, n_threads: kerne, ...(gpu ? {} : { n_gpu_layers: 0 }) });
    maschine = w; geladen = kennung;
  } finally { laedt = false; }
}

// Kleine Modelle bleiben manchmal hängen und schreiben nur noch "[1] [1] [1]" oder denselben Satz.
// schleife liefert, wie viel vom Text vor der Wiederholung brauchbar ist, sonst -1.
export function schleife(text) {
  const belege = /(?:\[\d(?:\s*,\s*\d)*\][\s.,;]*){4,}$/.exec(text);
  if (belege) return belege.index;
  // Auch fast gleiche Zeilen hintereinander sind eine Schleife: vier Zeilen, die sich kaum unterscheiden.
  const zeilen = [...text.matchAll(/[^\n]+/g)].filter(z => z[0].trim().length > 15).slice(-5, -1);
  const worte = z => new Set(z[0].toLowerCase().match(/\p{L}+/gu) || []);
  if (zeilen.length === 4 && zeilen.slice(1).every((z, i) => { const a = worte(zeilen[i]), b = worte(z), g = [...a].filter(w => b.has(w)).length; return a.size > 3 && g / (a.size + b.size - g) >= 0.7; })) return zeilen[1].index;
  const ende = text.slice(-600), m = /(.{12,180}?)\1{2,}$/s.exec(ende);
  return m ? text.length - ende.length + m.index + m[1].length : -1;
}

let haengt = false; // endete die letzte Antwort in einer Schleife?
const frageModell = (messages, max, temperature, abort, onText) => new Promise((ok, nein) => {
  let text = "", lang = 0; haengt = false;
  const halt = new AbortController(), weiter = () => halt.abort();
  abort.addEventListener("abort", weiter); if (abort.aborted) weiter();
  (async () => {
    const strom = await maschine.createChatCompletion({ messages, max_tokens: max, temperature, top_p: 0.9, top_k: 40, dry_multiplier: 0.6, dry_allowed_length: 4, dry_penalty_last_n: 160, stream: true, abortSignal: halt.signal, chat_template_kwargs: { enable_thinking: false } });
    for await (const t of strom) {
      const d = t.choices?.[0]?.delta?.content;
      if (d) {
        text += d;
        if (text.length - lang > 16) { lang = text.length; const n = schleife(text); if (n >= 0) { haengt = true; text = text.slice(0, n).trimEnd(); onText?.(text); weiter(); } }
        if (!halt.signal.aborted) onText?.(text);
      }
      if (halt.signal.aborted) break;
    }
  })().then(() => ok(text), e => halt.signal.aborted ? ok(text) : nein(e)).finally(() => abort.removeEventListener("abort", weiter));
});

// Antwortet in das Objekt a. Fragen von hier und von anderen Geräten laufen nacheinander.
let schlange = Promise.resolve();
const beantworte = (...x) => schlange = schlange.then(() => rechne(...x));
async function rechne(a, frage, nachschlagen, fruehere, vorher, male) {
  const t = kiTexte(a.sprache), sagen = s => { a.stand = s; male(); };
  const stopp = rechnet = new AbortController();
  try {
    sagen(t.start); await starte(sagen, t);
    if (stopp.signal.aborted) return;
    let auszuege = [];
    if (nachschlagen) {
      sagen(t.ueberlegt);
      const stich = await frageModell([
        { role: "system", content: t.stich },
        { role: "user", content: `${t.frage}: ${t.beispiel[0]}` }, { role: "assistant", content: t.beispiel[1] }, ...vorher.slice(-2), { role: "user", content: `${t.frage}: ${frage}` }], 60, 0, stopp.signal);
      const titel = stich.split(/[\n,;،，、]+/).map(z => z.replace(/^[\s\d.)*•"„-]+|["“*.\s]+$/g, "").trim()).filter(z => z.length > 1 && z.length < 60).slice(0, 4);
      if (stopp.signal.aborted) return;
      sagen(titel.length ? setze(t.schlaegtIn, { t: titel.join(", ") }) : t.schlaegt);
      auszuege = await api("nachschlagen", { frage, titel, sprache: a.sprache, zeichen: gpuAn() ? 6000 : 3800 });
      a.quellen = auszuege.map(({ titel, werk, art, id, pfad, seite, text }) => ({ titel, werk, art, id, pfad, seite, wortlaut: text }));
    }
    sagen(auszuege.length ? t.liest : t.schreibt);
    const regeln = t.rolle + (auszuege.length ? t.mit : t.ohne) + t.regeln;
    const inhaltFrage = auszuege.length ? `${t.auszuege}:\n${auszuege.map((p, i) => `[${i + 1}] ${p.titel} (${p.werk})\n${p.text}`).join("\n\n")}\n\n${fruehere ? `${t.vorige}: ${fruehere}\n` : ""}${t.frage}: ${frage}` : frage;
    let zuletzt = 0;
    const schreibe = temperatur => frageModell([{ role: "system", content: regeln }, ...(auszuege.length ? [] : vorher), { role: "user", content: inhaltFrage }], 700, temperatur, stopp.signal, s => { a.text = s; a.stand = ""; const j = performance.now(); if (j - zuletzt > 80) { zuletzt = j; male(); } });
    a.text = await schreibe(0.3);
    const putze = s => s.replace(/^(?:\s*\[\d\][\s,.;]*){2,}/, "").replace(/^\s*Frage:[^\n]*\n+\s*Antwort:\s*/, "");
    // Manchmal schreibt es nach der Antwort die Auszüge ab. Die stehen ohnehin darunter.
    const ohneAbschrift = s => { const n = auszuege.map((p, i) => s.indexOf(`[${i + 1}] ${p.titel} (${p.werk})`)).filter(n => n > 40); return n.length ? s.slice(0, Math.min(...n)).trimEnd() : s; };
    // Brach die Antwort gleich am Anfang in Wiederholungen ab, hilft meist ein zweiter Anlauf.
    if (haengt && a.text.replace(/\[[\d\s,]*\]/g, "").trim().length < 40 && !stopp.signal.aborted) { a.text = ""; sagen(t.nochmal); a.text = await schreibe(0.6); }
    a.text = ohneAbschrift(putze(a.text));
    merk.set("noah-gpu-versuch", null);
    if (!a.text && !stopp.signal.aborted) a.fehler = t.leer;
  } catch (e) {
    merk.set("noah-gpu-versuch", null);
    console.error(e);
    a.fehler = gpuAn() ? t.abbruchGpu : /memory|allocat|OOM/i.test(String(e?.message)) ? t.speicher : `${t.abbruch} (${e?.message || e})`;
    maschine?.exit().catch(() => {}); maschine = null; geladen = "";
  } finally { a.stand = ""; if (stopp.signal.aborted && !a.text) a.fehler = t.gestoppt; rechnet = null; male(); }
}

// Handy und Tablet: Der Rechner mit dem Stick antwortet, hier wird nur angezeigt.
async function frageFern(a, frage, nachschlagen, fruehere, _, male) {
  const stopp = rechnet = new AbortController(), t = kiTexte(a.sprache);
  try {
    const { id } = await api("fragen", { frage, fruehere, nachschlagen, sprache: a.sprache });
    while (!stopp.signal.aborted) {
      const s = await api("fragen/" + id);
      Object.assign(a, { text: s.text, stand: s.fertig ? "" : s.stand || (s.text ? "" : t.rechner), quellen: s.quellen || [], fehler: s.fehler }); male();
      if (s.fertig) break;
      await new Promise(r => setTimeout(r, 700));
    }
    if (stopp.signal.aborted && !a.text) a.fehler = t.gestoppt;
  } catch (e) { a.fehler = a.sprache === "de" ? e.message : t.fern; }
  a.stand = ""; rechnet = null; male();
}

// Läuft am Rechner im Hintergrund und beantwortet Fragen von anderen Geräten.
export async function dieneAnderen() {
  if (!status.lokal || !window.isSecureContext) return;
  for (;;) {
    try {
      modelle = (await api("bibliothek")).modelle;
      if (!modelle.length) { await new Promise(r => setTimeout(r, 15000)); continue; }
      const f = await api("fragen/naechste");
      if (!f.id) continue;
      const a = { text: "", quellen: [], stand: "", sprache: f.sprache || "de" };
      let zuletzt = 0;
      const melden = fertig => api("fragen/antwort", { id: f.id, text: a.text, stand: a.stand, fehler: a.fehler || "", quellen: a.quellen, fertig }).catch(() => {});
      const puls = setInterval(() => melden(false), 10000);
      await beantworte(a, f.frage, f.nachschlagen, f.fruehere, f.fruehere ? [{ role: "user", content: f.fruehere }] : [], () => { const j = performance.now(); if (j - zuletzt > 500) { zuletzt = j; melden(false); } });
      clearInterval(puls); await melden(true);
    } catch { await new Promise(r => setTimeout(r, 5000)); }
  }
}

// Wenig Markdown, als echte Elemente statt HTML-Text.
function fliess(t, quellen) {
  return t.split(/(\*\*[^*\n]+\*\*|\[\d(?:\s*,\s*\d)*\])/).filter(Boolean).flatMap(s => {
    if (/^\*\*/.test(s)) return h("strong", {}, s.slice(2, -2));
    if (/^\[\d/.test(s)) return s.match(/\d/g).map(n => quellen[n - 1] ? h("a", { class: "beleg", ...ziel(quellen[n - 1]), title: quellen[n - 1].titel }, n) : "");
    return s;
  });
}
// "[1][1][2, 1]" wird zu "[1][2]".
const einmal = t => t.replace(/\[\d(?:\s*,\s*\d)*\](?:\s*\[\d(?:\s*,\s*\d)*\])*/g, s => [...new Set(s.match(/\d/g))].map(n => `[${n}]`).join(""));
function text(t, quellen) {
  const aus = []; let liste = null;
  for (const z of einmal(t).split("\n")) {
    const p = /^\s*(?:[-*•]|(\d+)[.)])\s+(.*)/.exec(z), u = /^#+\s+(.*)/.exec(z);
    if (p) { const art = p[1] ? "ol" : "ul"; if (!liste || liste.localName !== art) aus.push(liste = h(art, p[1] ? { start: p[1] } : {})); liste.append(h("li", {}, fliess(p[2], quellen))); }
    else if (!z.trim()) continue;
    else { liste = null; aus.push(u ? h("p", {}, h("strong", {}, u[1].replace(/\*\*/g, ""))) : h("p", {}, fliess(z, quellen))); }
  }
  return aus;
}
const stelle = (q, t) => q.art === "datei" && q.seite ? setze(t.seite, { n: q.seite }) : "";
const ziel = q => q.art === "anleitung" ? { href: `#/anleitungen/${encodeURIComponent(q.id)}/${encodeURIComponent(q.pfad)}/${q.seite || ""}` } : q.art === "archiv" ? { href: leseLink(q.id, q.pfad) } : { href: inhalt("/d/" + pfadTeile(q.pfad)) + "#page=" + q.seite, target: "_blank", rel: "noopener" };

// Beim ersten Start liest der Browser die Handbücher noch ein. Danach kann eine bessere Stelle da sein.
async function warteAufHandbuecher(a, frage) {
  for (let i = 0; i < 100 && a.liest; i++) {
    await new Promise(r => setTimeout(r, 3000));
    const d = await api(`stellen?sprache=${gemerkteSprache()}&frage=` + encodeURIComponent(frage)).catch(() => null);
    if (!d) continue;
    if (d.stellen.length) delete a.weiter;
    Object.assign(a, { stellen: d.stellen, notruf: d.notruf, liest: d.liest }); aktuell?.();
  }
  a.liest = false; aktuell?.();
}

// Der Wortlaut einer Quelle als Antwort. PDF-Seiten benutzen Pfeile als Aufzählung.
const direkt = (m, t) => [m.notruf && notruf(m.sprache), m.liest && h("p", { class: "leise denkt" }, t.einlesen),
  !m.stellen.length && !m.liest && h("p", { class: "hinweis" }, t.keine),
  m.stellen.length > 0 && !(m.stellen[0].pfad === "04-gefahren" && m.stellen[0].seite === 13) && h("p", { class: "leise klein" }, m.ernst ? t.ernst : t.dazu),
  m.stellen.map(q => h("section", { class: "stelle anleitung", dir: "auto" }, h("h2", {}, h("a", ziel(q), q.titel + stelle(q, t))), markdown(q.text.replace(/\s*→\s*/g, "\n- ")).aus, h("p", { class: "leise klein" }, t.quelle, q.werk))),
  m.weiter && !m.liest && h("button", { onclick: m.weiter }, t.kiFragen)];

export async function kiAnsicht() {
  modelle = (await api("bibliothek")).modelle;
  // Über die Adresse eines Containers im Netz verweigert der Browser das Rechnen, auch nach der Anmeldung.
  const fern = !status.lokal || status.container && !window.isSecureContext, meine = gemerkteSprache(), o = kiTexte(meine);
  // Ohne Modell zeigt der Assistent trotzdem die passenden Stellen aus Ratgebern und Handbüchern.
  const ohne = !modelle.length;
  const strom = h("div", { class: "gespraech", "aria-live": "polite" });
  const feld = h("textarea", { rows: 2, placeholder: o.platz, "aria-label": o.frage, dir: "auto" });
  const nach = h("input", { type: "checkbox", checked: merk.get("noah-nachschlagen") !== "0", onchange: e => merk.set("noah-nachschlagen", e.target.checked ? "1" : "0") });
  const los = h("button", { class: "haupt" }, o.fragen);
  const wechsel = h("select", { "aria-label": o.modell, onchange: e => merk.set("noah-modell", e.target.value) }, modelle.map(m => h("option", { value: m.name, selected: m.name === aktiv() }, m.name.replace(/-Q\d.*\.gguf$|\.gguf$/, "") + ` (${groesse(m.groesse)})`)));
  const gpu = h("input", { type: "checkbox", checked: gpuAn(), disabled: !gpuMoeglich(), onchange: e => merk.set("noah-gpu", e.target.checked ? "1" : "0") });
  const male = () => {
    if (!strom.isConnected) return;
    const eltern = document.querySelector("#haupt"), oben = eltern.scrollTop;
    strom.replaceChildren(...(verlauf.length ? verlauf.map(m => { const s = m.sprache || meine, t = kiTexte(s); return m.rolle === "user" ? h("div", { class: "frage", dir: "auto" }, m.text) : h("div", { class: "antwort", lang: s, dir: s === "ar" ? "rtl" : "ltr" },
      m.stellen && direkt(m, t), m.text && text(m.text, m.quellen), m.stand && h("p", { class: "leise denkt" }, m.stand), m.fehler && h("p", { class: "hinweis" }, m.fehler),
      m.text && !m.stand && !m.quellen.length && h("p", { class: "hinweis klein" }, t.ohneQuelle),
      m.text && m.quellen.length > 0 && !m.stand && h("div", { class: "quellen klein" }, h("span", { class: "leise" }, t.nachIn), m.quellen.map((q, i) => h("a", ziel(q), `${i + 1}. ${q.titel}${stelle(q, t)}`))),
      // Kleine Modelle lassen beim Zusammenfassen Wichtiges weg. Der Wortlaut steht deshalb immer dabei.
      m.text && !m.stand && m.quellen.some(q => q.wortlaut) && h("details", { class: "wortlaut", open: true }, h("summary", {}, t.wortlaut),
        m.quellen.map((q, i) => q.wortlaut && h("blockquote", {}, h("a", { class: "klein", ...ziel(q) }, `${i + 1}. ${q.titel}${stelle(q, t)}`), h("p", { dir: "auto" }, q.wortlaut))))); })
      : [h("p", { class: "leise" }, ohne ? o.ohneModell : fern ? o.startFern : o.startLokal)]));
    los.textContent = rechnet ? o.anhalten : o.fragen; wechsel.disabled = gpu.disabled = !!rechnet || laedt; if (!gpuMoeglich()) gpu.disabled = true;
    eltern.scrollTop = oben; // Wer liest, soll nicht verschoben werden
  };
  const frageModus = (a, f, fruehere, vorher) => {
    a.stand = rechnet ? kiTexte(a.sprache).wartet : kiTexte(a.sprache).start; aktuell?.();
    (fern ? frageFern : beantworte)(a, f, nach.checked, fruehere, vorher, () => aktuell?.()); aktuell?.();
  };
  const senden = async () => {
    if (rechnet) return void rechnet.abort();
    const f = feld.value.trim(); if (!f) return;
    feld.value = "";
    // Kleine Modelle schreiben frühere Antworten gern ab. Mit Auszügen bekommen sie nur die letzte Frage dazu.
    const fruehere = verlauf.filter(m => m.rolle === "user").pop()?.text.slice(0, 300) || "";
    const vorher = verlauf.filter(m => !m.fehler && m.text).slice(-4).map(m => ({ role: m.rolle, content: m.text.slice(0, 900) }));
    const a = { rolle: "assistant", text: "", quellen: [], stand: o.schlaegt };
    verlauf.push({ rolle: "user", text: f }, a); male();
    strom.querySelector(".frage:last-of-type, .frage:nth-last-child(2)")?.scrollIntoView();
    // Steht die Antwort schon in einer Quelle auf dem Stick, zeigen wir sie sofort und im Wortlaut.
    const d = await api(`stellen?sprache=${meine}${nach.checked ? "" : "&nur=sprache"}&frage=` + encodeURIComponent(f)).catch(() => null);
    a.sprache = d?.sprache || meine;
    if (d?.ernst || d?.stellen?.length) {
      Object.assign(a, { stand: "", stellen: d.stellen, ernst: d.ernst, notruf: d.notruf, liest: d.liest });
      if (d.liest) warteAufHandbuecher(a, f);
      if (!ohne && (!d.ernst || !d.stellen.length)) a.weiter = () => { delete a.weiter; frageModus(a, f, fruehere, vorher); };
      aktuell?.();
    } else if (ohne) { Object.assign(a, { stand: "", stellen: [] }); aktuell?.(); }
    else frageModus(a, f, fruehere, vorher);
  };
  aktuell = male;
  los.addEventListener("click", senden);
  feld.addEventListener("keydown", e => { if (e.key === "Enter" && !e.shiftKey && !e.isComposing) { e.preventDefault(); if (!rechnet) senden(); } });
  seite(h("h1", {}, o.titel), haftungLink(meine), abgestuerzt && h("div", { class: "hinweis" }, o.absturz), status.container && fern && !ohne && !status.assistent && containerKi(), strom,
    h("div", { class: "fuss eingabe" }, h("div", { class: "zeile" }, feld, los),
      h("details", { class: "klein" }, h("summary", {}, o.einstellungen), h("div", { class: "zeile" }, h("label", {}, nach, " " + o.nach), !ohne && !fern && h("label", {}, gpu, " " + o.gpu), !ohne && !fern && h("label", {}, o.modell + " ", wechsel), h("button", { class: "still", onclick: () => { if (!rechnet) { verlauf.length = 0; male(); } } }, o.loeschen))),
      h("p", { class: "leise klein" }, o.warnung)),
    ohne && [h("h2", {}, o.freiTitel), h("p", {}, o.modellFehlt), status.lokal ? await extrasListe("modell") : h("p", {}, o.modellFern)]);
  male();
}
let aktuell = null;
