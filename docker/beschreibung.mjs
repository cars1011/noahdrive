// Überträgt die Beschreibung mit Haftungshinweis auf die Seite bei Docker Hub: beschreibung.mjs <name/noahdrive>
import { readFileSync } from "node:fs";
const image = process.argv[2], api = "https://hub.docker.com/v2/", kopf = { "Content-Type": "application/json" };
const rufe = async (weg, methode, daten, mehr = {}) => {
  const r = await fetch(api + weg, { method: methode, headers: { ...kopf, ...mehr }, body: JSON.stringify(daten) });
  if (!r.ok) throw new Error(`Docker Hub antwortet mit ${r.status} auf ${weg}`);
  return r.json();
};
const { access_token } = await rufe("auth/token", "POST", { identifier: process.env.DOCKERHUB_BENUTZER, secret: process.env.DOCKERHUB_TOKEN });
await rufe("repositories/" + image, "PATCH", {
  description: "Offline-Bibliothek: Wikipedia, Karten, Ratgeber, KI im Browser. Keine Haftung / no liability.",
  full_description: readFileSync(new URL("./HUB.md", import.meta.url), "utf8").replaceAll("DEIN-DOCKER-NAME/noahdrive", image),
}, { Authorization: "Bearer " + access_token });
console.log("Beschreibung auf Docker Hub aktualisiert.");
