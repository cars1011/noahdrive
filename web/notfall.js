// Notfall: sechs große Knöpfe, die ohne Lesen und Suchen zum richtigen Abschnitt führen.
import { h, seite } from "./app.js";
import { gemerkteSprache, merkeSprache, TEXTE } from "./sprachen.js";

// Die Nummern der Abschnitte gelten für alle Sprachen (siehe TestNotfall).
export const ORTE = ["01-erste-hilfe/4", "01-erste-hilfe/7", "01-erste-hilfe/6", "01-erste-hilfe/10", "04-gefahren/6", "01-erste-hilfe/20", "04-gefahren/13", "41-geburt-baby/4"];
const T = {
  de: ["Notfall", "Zuerst den Notruf 112 anrufen", "Was ist passiert?", "Atmet nicht", "Blutet stark", "Verschluckt, bekommt keine Luft", "Schmerzen in der Brust", "Feuer", "Vergiftet", "Ich will nicht mehr leben", "Mehr Erste Hilfe", "Geburt: Das Baby kommt"],
  en: ["Emergency", "First call 112 or your local emergency number", "What has happened?", "Not breathing", "Bleeding heavily", "Choking", "Chest pain", "Fire", "Poisoned", "I no longer want to live", "More first aid", "Birth: the baby is coming"],
  es: ["Emergencia", "Primero llama al 112 o al número de emergencias", "¿Qué ha pasado?", "No respira", "Sangra mucho", "Se ha atragantado", "Dolor en el pecho", "Fuego", "Intoxicación", "Ya no quiero vivir", "Más primeros auxilios", "Parto: llega el bebé"],
  fr: ["Urgence", "Appelez d’abord le 112", "Que s’est-il passé ?", "Ne respire pas", "Saigne beaucoup", "S’étouffe", "Douleur dans la poitrine", "Feu", "Intoxication", "Je ne veux plus vivre", "Autres premiers secours", "Accouchement : le bébé arrive"],
  tr: ["Acil durum", "Önce 112'yi ara", "Ne oldu?", "Nefes almıyor", "Çok kanıyor", "Boğazına bir şey kaçtı", "Göğüs ağrısı", "Yangın", "Zehirlenme", "Artık yaşamak istemiyorum", "Diğer ilk yardım konuları", "Doğum: bebek geliyor"],
  uk: ["Невідкладна допомога", "Спершу телефонуйте 112", "Що сталося?", "Не дихає", "Сильна кровотеча", "Подавився", "Біль у грудях", "Пожежа", "Отруєння", "Я більше не хочу жити", "Інша перша допомога", "Пологи: дитина йде"],
  ar: ["طوارئ", "اتصل أولًا بالرقم 112 أو برقم الطوارئ في بلدك", "ماذا حدث؟", "لا يتنفس", "ينزف بشدة", "يختنق", "ألم في الصدر", "حريق", "تسمم", "لم أعد أرغب في الحياة", "المزيد من الإسعافات الأولية", "ولادة: الطفل قادم"],
  hi: ["आपातकाल", "पहले 112 पर फ़ोन करें", "क्या हुआ है?", "साँस नहीं ले रहा", "बहुत ख़ून बह रहा है", "गले में कुछ अटक गया", "सीने में दर्द", "आग", "ज़हर", "मैं अब जीना नहीं चाहता", "और प्राथमिक उपचार", "प्रसव: बच्चा आ रहा है"],
  zh: ["紧急情况", "先拨打急救电话（德国 112，中国 120）", "发生了什么？", "没有呼吸", "大量出血", "噎住了", "胸口疼", "着火", "中毒", "我不想活了", "更多急救知识", "分娩：孩子要出生了"],
};
const texte = s => T[s] || T.en;
const richtung = s => ({ lang: T[s] ? s : "en", dir: s === "ar" ? "rtl" : "ltr" });

export const notfallKnopf = () => { const s = gemerkteSprache(); return h("a", { class: "notfall", href: "#/notfall", ...richtung(s) }, texte(s)[0]); };
// Steht groß über Antworten, bei denen jede Minute zählt.
export const notruf = s => h("a", { class: "notfall", href: "tel:112", ...richtung(s) }, texte(s)[1]);

export function notfallAnsicht() {
  const s = gemerkteSprache(), t = texte(s), sp = T[s] ? s : "en";
  const wahl = h("select", { "aria-label": "Sprache / Language", onchange: e => { merkeSprache(e.target.value); notfallAnsicht(); } }, Object.keys(T).map(k => h("option", { value: k, selected: k === sp }, TEXTE[k].name)));
  const ziel = i => `#/anleitungen/${sp}/${ORTE[i]}`;
  seite(h("div", richtung(s), h("div", { class: "kopfzeile" }, h("h1", {}, t[0]), h("div", { class: "sprachwahl" }, wahl)), notruf(s), h("h2", {}, t[2]),
    h("div", { class: "notfaelle" }, t.slice(3, 9).map((x, i) => h("a", { href: ziel(i) }, x))),
    h("p", { class: "zeile" }, h("a", { class: "knopf", href: ziel(6) }, t[9]), h("a", { class: "knopf", href: ziel(7) }, t[11]), h("a", { class: "knopf", href: `#/anleitungen/${sp}/01-erste-hilfe` }, t[10]))));
}
