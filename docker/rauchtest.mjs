// Öffnet das fertige Image in einem echten Browser und prüft alles, was aus fremden Bausteinen besteht:
// Anmeldung, Ratgeber, Karte, PDF, QR-Code und KI. Aufruf: node rauchtest.mjs <Adresse> <Passwort>
import { createRequire } from "node:module";
const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT || "playwright-core");
const [adresse, passwort] = process.argv.slice(2);
const b = await chromium.launch({ channel: process.env.BROWSER_KANAL || undefined, args: ["--no-proxy-server", "--use-angle=swiftshader", "--enable-unsafe-swiftshader"] });
const p = await b.newPage(), fehler = [];
p.on("pageerror", e => fehler.push(e.message));
const pruefe = async (name, f) => {
  const t = Date.now();
  try { await f(); if (fehler.length) throw new Error("Fehler auf der Seite: " + fehler.join("; ")); console.log(`ok      ${name} (${Date.now() - t} ms)`); }
  catch (e) { console.log(`FEHLER  ${name}: ${e.message}`); await b.close(); process.exit(1); }
};
const muss = (x, text) => { if (!x) throw new Error(text); };
const api = pfad => p.evaluate(async q => (await fetch("/api/" + q)).json(), pfad);

await pruefe("Anmeldung", async () => {
  await p.goto(adresse + "/#/stick");
  await p.fill("input[type=password]", passwort);
  await p.click("form button:has-text('Anmelden')");
  await p.getByRole("button", { name: "Abmelden" }).waitFor({ timeout: 10000 });
});
await pruefe("Ratgeber", async () => {
  await p.goto(adresse + "/#/anleitungen/de/01-erste-hilfe");
  await p.waitForFunction(() => document.querySelector("#haupt").textContent.length > 3000, null, { timeout: 10000 });
});
await pruefe("PDF-Text", async () => {
  for (let i = 0; i < 90; i++) { if (!(await api("texte/offen")).length) break; await p.waitForTimeout(1000); }
  muss(!(await api("texte/offen")).length, "Die Handbücher wurden nicht eingelesen");
  const g = await api("suche?q=tourniquet&sprache=en");
  muss(g.some(x => x.treffer.some(t => t.seite)), "Im Text der Handbücher wird nichts gefunden");
});
await pruefe("Karte", async () => {
  await p.goto(adresse + "/#/karte");
  await p.waitForFunction(() => window.__karte?.loaded() && window.__karte.queryRenderedFeatures().length > 0, null, { timeout: 30000 });
});
await pruefe("QR-Code", async () => muss(await p.evaluate(async () => { const q = (await import("/vendor/qrcode.mjs")).default(0, "M"); q.addData("http://192.168.1.20:8480"); q.make(); return q.createDataURL(6, 12).length > 300; }), "Kein QR-Code"));
await pruefe("KI", async () => {
  const text = await p.evaluate(async () => {
    const { Wllama, LoggerWithoutDebug } = await import("/ki/wllama.js");
    const l = await (await fetch("/api/bibliothek")).json(), blob = await (await fetch("/modelle/" + l.modelle[0].name)).blob();
    const w = new Wllama({ default: "/ki/wllama.wasm" }, { logger: LoggerWithoutDebug });
    w.setCompat({ wasm: "/ki/wllama-compat.wasm" });
    await w.loadModel([blob], { n_ctx: 256, n_parallel: 1, n_threads: 2, n_gpu_layers: 0 });
    let t = "";
    for await (const c of await w.createChatCompletion({ messages: [{ role: "user", content: "Once upon a time" }], max_tokens: 24, stream: true, dry_multiplier: 0.6 })) t += c.choices?.[0]?.delta?.content || "";
    await w.exit(); return t;
  });
  muss(text.trim().length > 10, "Das Modell antwortet nicht: " + JSON.stringify(text));
});
await b.close();
