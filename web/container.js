// Nur im Container: anmelden zum Verwalten und laufende Aktualisierung.
import { h, api, versuch, status } from "./app.js";

export function anmeldung() {
  const feld = h("input", { type: "password", autocomplete: "current-password", required: true, "aria-label": "Passwort" });
  const fehler = h("p", { class: "hinweis", role: "alert", hidden: true });
  const los = h("button", { class: "haupt" }, "Anmelden");
  return h("form", { onsubmit: async e => {
    e.preventDefault(); los.disabled = true; fehler.hidden = true;
    try { await api("anmelden", { passwort: feld.value }); location.reload(); }
    catch (x) { fehler.textContent = x.message; fehler.hidden = false; los.disabled = false; feld.select(); }
  } }, h("p", {}, "Lesen kann hier jeder im Netz. Zum Laden, Aktualisieren und Löschen brauchst du das Passwort."),
    h("div", { class: "zeile" }, feld, los), fehler,
    h("p", { class: "leise klein" }, "Du hast es selbst als NOAHDRIVE_PASSWORT festgelegt, oder NoahDrive hat es beim ersten Start erzeugt. Dann zeigt es dir dieser Befehl auf dem Gerät, auf dem der Container läuft:"), h("pre", {}, h("code", {}, "docker logs noahdrive")), h("p", { class: "leise klein" }, "Heißt dein Container anders, zeigt „docker ps“ den Namen. In einem Heimnetz, dem du vertraust, kannst du das Passwort mit NOAHDRIVE_OHNE_PASSWORT=ja abschalten."));
}

export const abmelden = () => h("button", { onclick: versuch(async () => { await api("abmelden", {}); location.reload(); }) }, "Abmelden");

const zeit = z => new Date(z).toLocaleString("de-DE", { dateStyle: "medium", timeStyle: "short" });

export async function autoBereich() {
  const ziel = h("section", {});
  const male = async () => {
    const a = await api("auto");
    const wahl = h("select", { id: "auto", onchange: versuch(async e => { await api("auto", { abstand: e.target.value }); await male(); }) },
      ["täglich", "wöchentlich", "monatlich", "aus"].map(v => h("option", { value: v, selected: v === a.abstand }, v)));
    ziel.replaceChildren(h("h2", {}, "Automatisch aktualisieren"),
      h("div", { class: "zeile" }, h("label", { for: "auto" }, "Nach neuen Fassungen suchen und sie laden"), wahl),
      h("p", { class: "leise" }, [a.zuletzt ? `Letzte Suche: ${zeit(a.zuletzt)}, ${a.neu?.length ? "geladen wird oder wurde: " + a.neu.join(", ") : "nichts Neues"}.` : "Es wurde noch nicht gesucht.", a.naechste && `Nächste Suche: ${zeit(a.naechste)}.`].filter(Boolean).join(" ")),
      a.fehler?.length ? h("div", { class: "hinweis" }, a.fehler.map(f => h("p", {}, f))) : "");
  };
  await male();
  return ziel;
}

// Browser rechnen die KI nur unter https oder localhost. Zu einem Raspberry Pi führt ein SSH-Tunnel.
export const containerKi = () => h("details", { class: "hinweis" }, h("summary", {}, "Freie Antworten der KI brauchen einen PC mit geöffnetem NoahDrive. So geht es"),
  h("p", {}, "Die KI rechnet in einem Browser, und der erlaubt das nur unter der Adresse localhost. Läuft der Container auf diesem PC, öffne ", h("a", { href: "http://localhost:" + status.port }, "http://localhost:" + status.port), " und melde dich dort falls nötig an. Läuft er auf einem anderen Gerät wie einem Raspberry Pi, tippe vorher am PC im Terminal:"),
  h("pre", {}, h("code", {}, `ssh -L ${status.port}:localhost:${status.port} -L ${status.contentPort}:localhost:${status.contentPort} BENUTZER@${location.hostname}`)),
  h("p", {}, "Solange das Fenster dort offen ist, beantwortet dieser PC auch die Fragen von Handys. Stellen aus Ratgebern und Handbüchern zeigt der Assistent immer, auch ohne PC."));
