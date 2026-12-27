// Haftungshinweis in allen Sprachen. Derselbe Wortlaut steht in paket/LIES MICH.txt, auf GitHub und im Video.
import { h } from "./app.js";
import { gemerkteSprache } from "./sprachen.js";

export const HAFTUNG = {
  de: ["Keine Haftung. Nutzung auf eigene Gefahr.",
    "NoahDrive ist ein privates, kostenloses Projekt. Der Autor übernimmt keine Verantwortung und keine Haftung für Schäden, die durch die Nutzung entstehen, soweit das Gesetz dies zulässt. Die Ratgeber fassen öffentlich zugängliche Dokumente zusammen, die in jedem Ratgeber verlinkt sind. Themen ohne öffentliche Quelle sind dort genannt. Keine Fachstelle und kein Arzt hat die Texte geprüft, sie können Fehler enthalten. Sie ersetzen keinen Arzt, keinen Erste-Hilfe-Kurs und keinen Fachbetrieb. Prüfe Angaben immer an der Quelle. Im Notfall rufe 112.",
    "Der Autor übernimmt keine Verantwortung. Zusammengefasst aus öffentlichen Dokumenten, nicht von Fachleuten geprüft. Die Quellen stehen am Ende.", "Ganzen Hinweis lesen"],
  en: ["No liability. Use at your own risk.",
    "NoahDrive is a private, free project. The author accepts no responsibility and no liability for damage resulting from its use, as far as the law allows. The guides summarise publicly available documents, which are linked in each guide. Topics without a public source are named there. No doctor or professional body has reviewed the texts, and they may contain errors. They do not replace a doctor, a first aid course or a qualified tradesperson. Always check the source. In an emergency, call 112 (Europe) or your local number.",
    "The author accepts no responsibility. Summarised from public documents, not reviewed by professionals. The sources are at the end.", "Read the full notice"],
  es: ["Sin responsabilidad. Uso bajo tu propio riesgo.",
    "NoahDrive es un proyecto privado y gratuito. El autor no asume ninguna responsabilidad por daños derivados de su uso, en la medida en que la ley lo permita. Las guías resumen documentos de acceso público, enlazados en cada guía. Los temas sin fuente pública se indican allí. Ningún médico ni organismo profesional ha revisado los textos y pueden contener errores. No sustituyen a un médico, a un curso de primeros auxilios ni a un profesional cualificado. Comprueba siempre los datos en la fuente. En una emergencia llama al 112 (Europa) o al número de tu país.",
    "El autor no asume ninguna responsabilidad. Resumen de documentos públicos, no revisado por profesionales. Las fuentes están al final.", "Leer el aviso completo"],
  fr: ["Aucune responsabilité. Utilisation à vos risques et périls.",
    "NoahDrive est un projet privé et gratuit. L’auteur décline toute responsabilité pour les dommages liés à son utilisation, dans la mesure permise par la loi. Les guides résument des documents accessibles au public, dont les liens figurent dans chaque guide. Les sujets sans source publique y sont indiqués. Aucun médecin ni organisme spécialisé n’a vérifié les textes, ils peuvent contenir des erreurs. Ils ne remplacent ni un médecin, ni une formation aux premiers secours, ni un professionnel qualifié. Vérifiez toujours les indications à la source. En cas d’urgence, appelez le 112 (Europe) ou le numéro de votre pays.",
    "L’auteur décline toute responsabilité. Résumé de documents publics, non vérifié par des professionnels. Les sources sont à la fin.", "Lire l’avis complet"],
  tr: ["Sorumluluk kabul edilmez. Kullanım riski sana aittir.",
    "NoahDrive özel ve ücretsiz bir projedir. Yazar, yasanın izin verdiği ölçüde, kullanımdan doğan zararlar için hiçbir sorumluluk kabul etmez. Rehberler herkese açık belgeleri özetler, bağlantıları her rehberde verilir. Açık kaynağı olmayan konular orada belirtilir. Metinleri hiçbir doktor veya uzman kurum kontrol etmedi, hata içerebilirler. Doktorun, ilk yardım kursunun veya uzman bir işletmenin yerini tutmazlar. Bilgileri her zaman kaynağından kontrol et. Acil durumda 112'yi ara.",
    "Yazar hiçbir sorumluluk kabul etmez. Herkese açık belgelerden özetlendi, uzmanlarca kontrol edilmedi. Kaynaklar sondadır.", "Uyarının tamamını oku"],
  uk: ["Без відповідальності. Користування на власний ризик.",
    "NoahDrive — приватний безкоштовний проєкт. Автор не несе жодної відповідальності за шкоду від користування ним, наскільки це дозволяє закон. Посібники стисло передають загальнодоступні документи, посилання на які є в кожному посібнику. Теми без публічного джерела там названо. Жоден лікар чи фахова установа не перевіряли тексти, у них можуть бути помилки. Вони не замінюють лікаря, курсу першої допомоги чи фахівця. Завжди перевіряйте відомості за джерелом. У надзвичайній ситуації телефонуйте 112 або за місцевим номером.",
    "Автор не несе жодної відповідальності. Стислий виклад публічних документів, не перевірений фахівцями. Джерела наведено в кінці.", "Прочитати все застереження"],
  ar: ["لا مسؤولية. الاستخدام على مسؤوليتك الخاصة.",
    "NoahDrive مشروع خاص ومجاني. لا يتحمل المؤلف أي مسؤولية عن الأضرار الناتجة عن استخدامه، بالقدر الذي يسمح به القانون. تلخّص الأدلة وثائق متاحة للعموم، وروابطها موجودة في كل دليل. والمواضيع التي ليس لها مصدر عام مذكورة هناك. لم يراجع النصوص أي طبيب أو جهة مختصة، وقد تحتوي على أخطاء. وهي لا تغني عن الطبيب ولا عن دورة الإسعافات الأولية ولا عن الفني المختص. تحقق دائمًا من المعلومات في مصدرها. في حالة الطوارئ اتصل بالرقم 112 (أوروبا) أو برقم الطوارئ في بلدك.",
    "لا يتحمل المؤلف أي مسؤولية. ملخّص من وثائق عامة، لم يراجعه مختصون. المصادر في النهاية.", "اقرأ التنبيه كاملًا"],
  hi: ["कोई ज़िम्मेदारी नहीं। इस्तेमाल अपने जोखिम पर करें।",
    "NoahDrive एक निजी और मुफ़्त परियोजना है। जहाँ तक क़ानून अनुमति देता है, लेखक इसके इस्तेमाल से हुए नुक़सान की कोई ज़िम्मेदारी नहीं लेता। मार्गदर्शिकाएँ सार्वजनिक दस्तावेज़ों का सार हैं, जिनके लिंक हर मार्गदर्शिका में दिए हैं। जिन विषयों का सार्वजनिक स्रोत नहीं है, वे वहाँ बताए गए हैं। किसी डॉक्टर या विशेषज्ञ संस्था ने पाठ की जाँच नहीं की है, इनमें ग़लतियाँ हो सकती हैं। ये डॉक्टर, प्राथमिक उपचार के कोर्स या योग्य कारीगर की जगह नहीं लेते। जानकारी हमेशा स्रोत से मिलाएँ। आपातकाल में 112 या अपने देश का नंबर मिलाएँ।",
    "लेखक कोई ज़िम्मेदारी नहीं लेता। सार्वजनिक दस्तावेज़ों का सार, विशेषज्ञों ने जाँचा नहीं है। स्रोत अंत में हैं।", "पूरी सूचना पढ़ें"],
  zh: ["不承担责任。使用风险自负。",
    "NoahDrive 是一个私人免费项目。在法律允许的范围内，作者对因使用本项目造成的损害不承担任何责任。各指南是对公开文件的概括，每篇指南中都附有链接。没有公开来源的内容会在那里注明。没有医生或专业机构审核过这些文字，其中可能有错误。它们不能代替医生、急救课程或专业人员。请始终核对来源。紧急情况下请拨打 112（欧洲）或当地急救电话。",
    "作者不承担任何责任。内容概括自公开文件，未经专业人员审核。来源列在文末。", "阅读完整声明"],
};
const texte = s => HAFTUNG[s] || HAFTUNG.en;
const kasten = (s, ...k) => h("div", { class: "hinweis haftung", role: "note", lang: HAFTUNG[s] ? s : "en", dir: s === "ar" ? "rtl" : "ltr" }, ...k);

// Oben im Ratgeber kurz, damit die Hilfe nicht nach unten rutscht. Der ganze Text steht am Ende und auf der Startseite.
export const haftungKurz = s => { const t = texte(s); return kasten(s, h("strong", {}, t[0]), " ", t[2]); };
export const haftungLang = s => { const t = texte(s); return kasten(s, h("strong", {}, t[0]), h("p", {}, t[1])); };
// Für den Assistenten: Seine Antworten sind keine Ratgeber, daher nur Überschrift und Verweis.
export const haftungLink = s => { const t = texte(s); return kasten(s, h("strong", {}, t[0]), " ", h("a", { href: "#/haftung" }, t[3])); };
export function haftungSeite(seite) {
  const erste = gemerkteSprache();
  seite(h("h1", {}, "Haftung"), [erste, ...Object.keys(HAFTUNG).filter(s => s !== erste)].map(haftungLang));
}
