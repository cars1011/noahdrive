// Liest den Text eigener PDFs im Browser aus und legt ihn auf dem Stick ab, für Suche und Assistent.
import { api, pfadTeile } from "./app.js";
let laeuft = false;
export async function pdfTexteLesen() {
  if (laeuft) return;
  laeuft = true;
  try {
    const offen = await api("texte/offen");
    if (!offen.length) return;
    const pdf = await import("./vendor/pdf/pdf.min.mjs");
    pdf.GlobalWorkerOptions.workerSrc = new URL("./vendor/pdf/pdf.worker.min.mjs", import.meta.url).href;
    for (const pfad of offen) {
      const seiten = [];
      try {
        const aufgabe = pdf.getDocument({ url: "/pdf/" + pfadTeile(pfad), isEvalSupported: false, disableFontFace: true, verbosity: 0 });
        const doc = await aufgabe.promise;
        for (let i = 1; i <= Math.min(doc.numPages, 3000); i++) {
          const s = await doc.getPage(i), t = await s.getTextContent();
          let text = "", y = null;
          for (const x of t.items) {
            // Größere Zeilenabstände trennen Absätze.
            const ny = x.transform?.[5];
            if (y != null && ny != null && Math.abs(ny - y) > 2.1 * (x.height || 10)) text += "\n"; else if (x.hasEOL || text && !/\s$/.test(text) && y !== ny) text += " ";
            text += x.str; if (ny != null) y = ny;
          }
          seiten.push(text.replace(/(\p{Ll})[-\u00ad]\s+(\p{Ll})/gu, "$1$2").replace(/[ \t]+/g, " ").trim());
          s.cleanup();
        }
        await aufgabe.destroy();
      } catch { /* defektes oder verschlüsseltes PDF: leer ablegen, damit es nicht jedes Mal neu versucht wird */ }
      await api("texte", { pfad, seiten });
    }
  } catch { /* Lesen im Hintergrund: beim nächsten Öffnen erneut */ } finally { laeuft = false; }
}
