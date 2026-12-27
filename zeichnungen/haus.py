from stift import *
from orientierung import sonne, stern, NACHT, SONNE
HAUT = "#f3d8c8"
def glas(b, x, y, br=46, h=66, inhalt="#d98b8b", voll=.8, deckel=True):
    b.kasten(x, y + 8, br, h, "#eef4f4", LINIE, 2.5, 6); b.kasten(x + 3, y + 8 + h * (1 - voll), br - 6, h * voll - 3, inhalt, "none", 0, 4)
    if deckel: b.kasten(x + 3, y, br - 6, 10, "#9aa7aa", LINIE, 2, 2)
def haus(b, x, y, w, h, etagen=2):
    b.linie((x, y), (x, y - h), (x + w / 2, y - h - w * .28), (x + w, y - h), (x + w, y), farbe=LINIE, w=4, fuell="#fff", zu=True); b.linie((x, y - h), (x + w, y - h), w=2.5)
    for i in range(1, etagen): b.linie((x, y - h * i / etagen), (x + w, y - h * i / etagen), w=2.5)
def wellen(b, x, y, n, s=24, farbe=WASSER, w=4): b.pfad(f"M{x} {y}" + "".join(f"q{s/2} -8 {s} 0" if i % 2 == 0 else f"q{s/2} 8 {s} 0" for i in range(n)), farbe, w)
def mann(b, x, y, g=.6, farbe=HELFER, **k): return b.person(x, y, 90, arme=((-70, -80), (-110, -100)), beine=((-82, -92), (-98, -90)), g=g, farbe=farbe, hinten=0, **k)

# Notgepäck
b = Bild("np-rucksack", 300, 300); b.pfad("M70 70Q70 24 150 24T230 70V260Q230 280 210 280H90Q70 280 70 260Z", LINIE, 4, "#e9eeed"); b.pfad("M120 24q0 -18 30 -18t30 18", LINIE, 5)
b.kasten(84, 214, 132, 52, STOFF); b.kasten(84, 162, 62, 46, "#d8b98a"); b.kasten(154, 162, 62, 46, "#9cb98b"); b.kasten(84, 112, 132, 44, "#c9d3d8"); b.kasten(96, 60, 50, 44, "#fff"); b.kasten(114, 68, 14, 28, AKZENT, "none", 0, 2); b.kasten(107, 75, 28, 14, AKZENT, "none", 0, 2); b.kasten(156, 60, 50, 44, "#f0d58a")
for x, y, n in ((150, 246, 1), (115, 192, 2), (185, 192, 3), (150, 141, 4), (134, 112, 0), (181, 89, 6)):
    if n: b.text(x, y, n, 20)
b.nr(96, 60, 5); b.fertig()
b = Bild("np-zwiebel", 380, 230)
for i, (c, w) in enumerate(((HAUT, 44), ("#e8edec", 54), ("#9cb98b", 66), (STOFF, 78))):
    x = 50 + i * 94; b.kreis(x, 32, 18, HAUT, OPFER, 2.5); b.pfad(f"M{x-w/2} 200V{78}Q{x-w/2} 58 {x} 58T{x+w/2} 78V200Z", LINIE, 3, c); b.linie((x - w/2 + 9, 84), (x - w/2 + 9, 160), w=2.5); b.linie((x + w/2 - 9, 84), (x + w/2 - 9, 160), w=2.5)
    if i: b.text(x, 134, i, 20)
b.fertig()
# Gefahren
b = Bild("ge-gas", 300, 230); b.boden(210); haus(b, 60, 210, 130, 140); mann(b, 125, 114, .5); b.pfad("M200 206q-10 -26 14 -30q4 -22 28 -14q20 -14 32 8q22 4 14 34Z", GRUEN, 2.5, "#c9dcae"); b.pfad("M10 206q0 -22 20 -18q12 -10 22 4v14Z", GRUEN, 2.5, "#c9dcae"); b.pfeil((210, 140), (150, 104), w=5); b.fertig()
b = Bild("ge-strahlung", 300, 260); haus(b, 80, 170, 130, 120); b.boden(170); b.kasten(80, 170, 130, 70, "#d9cdbb", LINIE, 4, 0); mann(b, 145, 202, .46); b.kreis(38, 42, 22, "#f0cf3a", LINIE, 2.5); b.kreis(38, 42, 4)
for a in (90, 210, 330): b.linie(polar(38, 42, a - 28, 7), polar(38, 42, a - 28, 18), polar(38, 42, a + 28, 18), polar(38, 42, a + 28, 7), farbe=LINIE, w=1, fuell=LINIE, zu=True)
b.pfeil((236, 110), (236, 204), w=6); b.fertig()
b = Bild("ge-zwei-waende", 320, 240); b.kasten(20, 20, 280, 200, "#fff", LINIE, 9, 0); b.kasten(120, 80, 90, 80, "#cfe3c5", LINIE, 7, 0); b.linie((20, 100), (116, 100), w=7); b.linie((212, 100), (300, 100), w=7); b.linie((160, 164), (160, 220), w=7)
for x in (60, 230): b.linie((x, 20), (x + 36, 20), farbe="#a8d3e6", w=9, kappe="butt")
b.linie((144, 160), (182, 160), farbe="#cfe3c5", w=8, kappe="butt"); b.kreis(165, 116, 11, HELFER); b.kasten(150, 128, 30, 17, HELFER, "none", 0, 8); b.kreuz(66, 62); b.kreuz(264, 62); b.haken(192, 98, .8); b.fertig()
b = Bild("ge-sirene", 380, 150); b.pfad("M16 54" + "q15 -52 30 0t30 0" * 5, AKZENT, 5); b.text(356, 60, "!", 34, AKZENT); b.linie((16, 116), (316, 116), farbe=GRUEN, w=6); b.haken(352, 116); b.text(166, 146, "60 s", 16); b.text(166, 16, "", 10); b.fertig()
b = Bild("ge-fett", 300, 200); b.pfad("M50 120H190V150Q190 172 168 172H72Q50 172 50 150Z", LINIE, 3, "#8b979a"); b.linie((190, 130), (260, 124), w=10); b.flamme(120, 122, 1.7); b.pfad("M232 24l40 14l-12 44l-40 -12z", LINIE, 3, "#dcecf4"); b.pfad("M218 66q-22 6 -30 30M226 72q-14 8 -20 28", WASSER, 5); b.kreuz(258, 96, 1.2); b.fertig()
b = Bild("ge-fett-deckel", 300, 200); b.pfad("M50 120H190V150Q190 172 168 172H72Q50 172 50 150Z", LINIE, 3, "#8b979a"); b.linie((190, 130), (260, 124), w=10); b.pfad("M44 114Q120 74 196 114Z", LINIE, 3, "#c6d0d2"); b.kreis(120, 88, 7); b.pfeil((120, 30), (120, 74), w=6); b.haken(258, 60, 1.2); b.fertig()
b = Bild("ge-rauch", 330, 220); b.boden(206); b.linie((186, 40), (186, 206), w=7); b.pfad("M196 46H320V130q-14 14 -28 2t-28 4t-30 -4t-38 2Z", "none", 0, "#a9b2b4"); b.flamme(276, 204, 1.7); b.person(76, 124, 74, kopf=70, arme=((-40, 20), (-150, -110)), beine=((-50, -110), (-120, -170)), blick=170); b.pfeil((150, 24), (70, 24), w=6); b.fertig()
b = Bild("ge-kohlenmonoxid", 300, 210); haus(b, 50, 196, 150, 130, 1); b.boden(196); b.kasten(96, 176, 56, 14, "#444"); b.linie((102, 190), (98, 196)); b.linie((146, 190), (150, 196)); b.flamme(124, 176, .8); b.text(124, 108, "CO", 26, AKZENT); b.kreuz(248, 90, 1.5); b.fertig()
b = Bild("ge-hochwasser", 320, 240); haus(b, 80, 180, 130, 130); b.kasten(80, 180, 130, 46, WASSER, LINIE, 4, 0); mann(b, 145, 86 + 4, .48); wellen(b, 4, 168, 3); wellen(b, 216, 168, 4); wellen(b, 4, 186, 3); wellen(b, 216, 186, 4); b.pfeil((240, 140), (240, 60), w=6); b.kreuz(145, 204); b.fertig()
b = Bild("ge-toilette", 280, 230); b.pfad("M80 90H200L186 214H94Z", LINIE, 3, "#d5dcde"); b.oval(140, 90, 66, 14, "#fff", LINIE, 4); b.pfad("M74 92q-10 30 6 46M206 92q10 30 -6 46M80 80q60 -18 120 0", "#5a676a", 5); b.oval(140, 92, 40, 7, "#5a676a"); b.pfad("M104 168q18 -16 36 -4t36 2l-6 40H110Z", "none", 0, HOLZ); b.nr(38, 130, 1); b.pfeil((56, 130), (78, 126), w=3, spitze=8); b.nr(38, 186, 2); b.pfeil((56, 186), (104, 184), w=3, spitze=8); b.fertig()
b = Bild("ge-erdbeben", 280, 210); b.boden(196); b.linie((40, 80), (240, 80), farbe=HOLZ, w=13); b.linie((60, 84), (60, 194), farbe=HOLZ, w=10); b.linie((220, 84), (220, 194), farbe=HOLZ, w=10); b.person(118, 164, 40, kopf=-10, arme=(("zu", 212, 130, 1), ("zu", 166, 106, 1)), beine=((-40, 180), (-50, 185)), blick=-60)
for x, y in ((90, 30), (150, 48), (200, 22)): b.linie((x, y), (x + 16, y - 6), (x + 22, y + 10), (x + 6, y + 14), farbe=GRAU, w=2, fuell="#c3caca", zu=True)
b.fertig()
# Notsignale
b = Bild("si-boden", 380, 170)
for x, k in ((16, "V"), (142, "X"), (268, "")): b.kasten(x, 14, 98, 98, "#5f8f4e", LINIE, 2.5, 6)
b.linie((36, 34), (65, 94), (94, 34), farbe="#fff", w=14); b.linie((164, 36), (218, 92), farbe="#fff", w=14); b.linie((218, 36), (164, 92), farbe="#fff", w=14)
b.linie((317, 94), (317, 34), farbe="#fff", w=12); b.linie((298, 54), (317, 32), (336, 54), farbe="#fff", w=12)
for i, x in enumerate((65, 191, 317)): b.text(x, 144, i + 1, 20)
b.fertig()
b = Bild("si-arme", 300, 230); b.boden(214); b.person(80, 138, 90, arme=((45, 45), (135, 135)), beine=((-82, -92), (-98, -90)), hinten=0); b.person(220, 138, 90, arme=((45, 45), (225, 225)), beine=((-82, -92), (-98, -90)), farbe=GRAU, hinten=0); b.haken(28, 44); b.kreuz(272, 172); b.fertig()
b = Bild("si-alpin", 400, 110); b.linie((14, 72), (386, 72), farbe=GRAU, w=3)
for i in range(6): b.linie((26 + i * 30, 72), (26 + i * 30, 34), farbe=AKZENT, w=8)
for i in range(3): b.linie((316 + i * 30, 72), (316 + i * 30, 34), farbe=GRUEN, w=8)
b.text(101, 100, "6 × / 60 s", 17); b.text(240, 58, "60 s", 17, GRAU); b.text(346, 100, "3 ×", 17); b.fertig()
b = Bild("si-spiegel", 380, 210); sonne(b, 60, 40); b.boden(196); p = b.person(130, 124, 90, arme=((-20, 60), (30, 32)), beine=((-80, -92), (-100, -90)), blick=20); h, h2 = p["hand"], p["hand2"]
b.kasten(h[0] - 10, h[1] - 13, 20, 26, "#dcecf4", LINIE, 3, 2, dreh=30); b.linie((82, 48), (h[0] - 8, h[1] - 10), farbe=SONNE, w=3); b.pfeil((h[0] + 10, h[1] - 6), (322, 40), farbe=SONNE, w=4); b.pfad("M322 30l34 6l-34 10zM334 30l-8 -14h8l12 16M330 44l-10 12h8l14 -12", LINIE, 2, LINIE); b.fertig()
b = Bild("si-sos", 380, 70)
x = 16
for n in (3, 0, 3):
    for i in range(3):
        l = 8 if n else 34; b.linie((x, 34), (x + l, 34), farbe=AKZENT, w=12); x += l + 26
    x += 16
b.fertig()
# Feuer und Unterschlupf
b = Bild("fe-tipi", 260, 220); b.boden(200)
for x in (50, 78, 182, 210): b.linie((x, 198), (130 + (x - 130) * .12, 60), farbe=HOLZ, w=8)
b.pfad("M104 198q26 -34 52 0Z", "none", 0, "#d9c08a"); b.flamme(130, 196, 1.2); b.linie((112, 198), (126, 66), farbe=HOLZ, w=6); b.linie((150, 198), (134, 66), farbe=HOLZ, w=6)
for x in (36, 224): b.kreis(x, 190, 14, "#a7b0b1", LINIE, 2.5)
b.fertig()
b = Bild("fe-holz", 380, 150)
for i, (w, n) in enumerate(((2, 7), (5, 5), (11, 4), (26, 2))):
    x = 30 + i * 92
    for k in range(n): b.linie((x + k * (w + 3), 20), (x + k * (w + 3) + (3 if w < 6 else 0), 112), farbe=HOLZ if i else "#d9c08a", w=w)
    b.text(x + 22, 142, i + 1, 19)
b.fertig()
b = Bild("fe-laubdach", 340, 220); b.boden(204); b.linie((40, 200), (70, 70), farbe=HOLZ, w=9); b.linie((100, 200), (66, 70), farbe=HOLZ, w=9); b.pfad("M62 74L318 200H110Z", "none", 0, "#a89a5d"); b.linie((58, 70), (322, 200), farbe=HOLZ, w=10)
for i in range(9): x = 90 + i * 25; y = 86 + i * 12.6; b.linie((x, y), (x - 10, 200), farbe="#7d6b35", w=4)
for i in range(26): b.oval(86 + (i * 37) % 200, 112 + (i * 37) % 200 * .42 + (i * 13) % 44, 9, 5, ("#8a7a3d", "#b8893e", "#6f7f3f")[i % 3], dreh=i * 40)
b.fertig()
b = Bild("fe-plane", 340, 220); b.boden(204); b.linie((50, 204), (50, 46), farbe=HOLZ, w=11); b.linie((290, 204), (290, 46), farbe=HOLZ, w=11); b.linie((50, 66), (290, 66), farbe="#d8a04a", w=5); b.pfad("M72 66H268L300 176H40Z", LINIE, 3, STOFF); b.linie((40, 176), (22, 204), farbe="#d8a04a", w=4); b.linie((300, 176), (320, 204), farbe="#d8a04a", w=4)
b.pfad("M100 190q8 -10 16 0t16 0t16 0t16 0t16 0t16 0t16 0", "#8a7a3d", 6); b.fertig()
b = Bild("fe-boden", 320, 180); b.boden(166); b.pfad("M30 164q10 -30 40 -26q30 -10 60 0q40 -10 70 0q40 -8 60 2q30 0 34 24Z", LINIE, 2, "#a89a5d"); b.kasten(40, 118, 244, 16, STOFF, LINIE, 2.5, 7); b.person(180, 106, 180, arme=((0, 0), None), beine=((0, 0), None), blick=90); b.linie((300, 134), (300, 164), w=2.5); b.linie((294, 134), (306, 134), w=2.5); b.linie((294, 164), (306, 164), w=2.5); b.text(300, 116, "20 cm", 13, LINIE, "start"); b.fertig()
b = Bild("fe-loeschen", 330, 150)
for i, x in enumerate((54, 164, 274)):
    b.kreis(x - 30, 100, 10, "#a7b0b1", LINIE, 2); b.kreis(x + 30, 100, 10, "#a7b0b1", LINIE, 2); b.oval(x, 102, 24, 7, "#555"); b.text(x, 144, i + 1, 19)
b.pfad("M40 30h28v24h-28z", LINIE, 2.5, "#dcecf4"); wellen(b, 42, 72, 1, 24); wellen(b, 42, 84, 1, 24); b.linie((150, 26), (170, 96), farbe=HOLZ, w=7); b.pfeil((140, 86), (190, 86), bogen=-.4, w=4, spitze=9); b.kasten(262, 52, 26, 18, HAUT, OPFER, 2.5, 7)
for i in range(4): b.linie((265 + i * 6.5, 68), (265 + i * 6.5, 86), farbe=OPFER, w=5)
b.fertig()
b = Bild("un-gewitter", 330, 210); b.boden(196); b.person(210, 166, 60, kopf=20, arme=(("zu", 232, 164, -1), None), beine=((10, -150), (8, -150)), blick=-20); b.linie((60, 196), (60, 120), farbe=HOLZ, w=13); b.kreis(60, 92, 42, GRUEN); b.linie((92, 0), (70, 44), (92, 46), (66, 92), farbe=SONNE, w=7); b.kreuz(118, 160); b.haken(284, 116); b.fertig()
# Kochstellen
b = Bild("hd-dreistein", 280, 210); b.boden(196)
b.oval(66, 172, 28, 26, "#a7b0b1", LINIE, 3); b.oval(214, 172, 28, 26, "#a7b0b1", LINIE, 3); b.oval(140, 178, 22, 18, "#8f9a9b", LINIE, 3); b.pfad("M62 90H218V134Q218 148 204 148H76Q62 148 62 134Z", LINIE, 3, "#5d6a6d"); b.pfad("M62 100q-26 4 0 26M218 100q26 4 0 26", LINIE, 4); b.linie((8, 190), (118, 184), farbe=HOLZ, w=9); b.linie((272, 190), (162, 184), farbe=HOLZ, w=9); b.flamme(114, 188, .7); b.flamme(166, 188, .7); b.fertig()
b = Bild("hd-rakete", 320, 290)
for r in range(6):
    for s in range(3):
        x = 60 + s * 62 + (r % 2) * 0; y = 226 - r * 27
        if s == 1 and r >= 1: continue
        if s == 0 and r == 1: continue
        b.kasten(x, y, 60, 25, "#c9714e", LINIE, 2.5, 2)
b.kasten(60, 209 - 6, 0.1, 0.1, "none", "none", 0); b.linie((10, 210), (136, 210), farbe=HOLZ, w=8); b.linie((10, 220), (130, 218), farbe=HOLZ, w=7); b.flamme(150, 222, 1.3); b.pfeil((152, 160), (152, 104), w=5, farbe=FEUER); b.pfeil((14, 184), (58, 206), farbe=WASSER, w=4, spitze=10)
b.linie((86, 86), (86, 78), w=8); b.linie((218, 86), (218, 78), w=8); b.pfad("M78 22H226V62Q226 74 214 74H90Q78 74 78 62Z", LINIE, 3, "#5d6a6d"); b.boden(254); b.nr(24, 238, 1); b.nr(24, 168, 2); b.nr(152, 92, 3); b.fertig()
b = Bild("hd-erdloch", 340, 230); b.pfad("M4 90H84V196Q84 206 94 206H214Q226 206 226 196L262 90H336V226H4Z", LINIE, 3, ERDE); b.pfad("M124 90H186L206 166H136V150H124Z", LINIE, 3, ERDE); b.flamme(108, 202, 1.3); b.pfad("M62 40H146V72Q146 80 138 80H70Q62 80 62 72Z", LINIE, 3, "#5d6a6d"); b.linie((58, 86), (150, 86), farbe=GRAU, w=4); b.pfeil((268, 50), (240, 120), farbe=WASSER, w=5); b.pfeil((214, 188), (150, 188), farbe=WASSER, w=5); b.fertig()
b = Bild("hd-lehmofen", 380, 270); b.boden(256); b.kasten(40, 176, 300, 80, "#b9c0c0", LINIE, 3, 3)
for x, y in ((90, 200), (150, 226), (210, 198), (270, 228), (310, 200), (70, 236)): b.oval(x, y, 24, 13, "#a3abab", LINIE, 1.5)
b.kasten(48, 160, 284, 18, "#c9714e", LINIE, 2.5, 1); b.pfad("M84 84Q104 22 190 22Q318 22 318 160H292Q292 48 190 48Q126 48 106 92Z", LINIE, 3, ERDE); b.nr(300, 60, 1); b.flamme(236, 158, 1.3)
b.linie((190, 52), (190, 156), farbe=AKZENT, w=2.5); b.text(214, 92, "40 cm", 15, AKZENT, "start"); b.linie((190, 90), (210, 88), farbe=AKZENT, w=1.5); b.linie((110, 92), (110, 156), farbe=AKZENT, w=2.5); b.text(118, 130, "25 cm", 15, AKZENT, "start"); b.pfeil((92, 118), (44, 96), farbe=GRAU, w=4, spitze=10); b.fertig()
for i in range(1, 5):
    b = Bild(f"hd-lehm-{i}", 260, 190); b.nr(22, 22, i); b.kasten(30, 150, 200, 26, "#c9714e", LINIE, 2.5, 1)
    for x in range(70, 230, 40): b.linie((x, 150), (x, 176), w=2)
    if i == 1: b.pfad("M60 150Q60 56 130 56T200 150Z", LINIE, 3, "#e6d29b"); [b.kreis(74 + (k * 29) % 112, 140 - (k * 17) % 50, 2, "#b39a55") for k in range(20)]
    if i == 2: b.pfad("M40 150Q40 32 130 32T220 150Z", LINIE, 3, ERDE); b.pfad("M60 150Q60 56 130 56T200 150Z", LINIE, 2, "#e6d29b", "5 5")
    if i == 3: b.pfad("M40 150Q40 32 130 32T220 150Z", LINIE, 3, ERDE); b.pfad("M100 150V112Q100 92 130 92T160 112V150Z", LINIE, 3, "#4b3a2c"); b.pfad("M100 176q20 -30 60 -4z", LINIE, 1.5, "#e6d29b"); b.pfeil((130, 134), (130, 184), w=5)
    if i == 4: b.pfad("M40 150Q40 32 130 32T220 150Z", LINIE, 3, ERDE); b.pfad("M100 150V112Q100 92 130 92T160 112V150Z", LINIE, 3, "#4b3a2c"); b.flamme(130, 148, .9); b.pfad("M176 40q-10 -10 0 -18M196 50q-10 -10 0 -18", GRAU, 4)
    b.fertig()
# Brot
def laib(b, x, y, w=120, h=56, c="#c98a45"): b.pfad(f"M{x-w/2} {y}Q{x-w/2-6} {y-h} {x} {y-h}T{x+w/2} {y}Z", LINIE, 3, c)
b = Bild("br-falten", 380, 150)
for i, x in enumerate((64, 190, 316)):
    b.kreis(x, 66, 48, "#f0e2c4", LINIE, 3); b.text(x, 144, i + 1, 19)
b.pfeil((64, 22), (64, 74), w=5); b.pfeil((190, 110), (190, 58), w=5); b.pfeil((276, 66), (322, 66), w=5); b.pfeil((356, 66), (330, 66), w=5, spitze=10); b.fertig()
b = Bild("br-fingerprobe", 360, 150)
for x, t in ((90, 0), (270, 1)):
    laib(b, x, 130, 150, 66, "#f0e2c4"); b.linie((x, 8), (x, 52 if not t else 60), farbe=HAUT, w=20); b.pfad(f"M{x-10} 8V{50 if not t else 58}q10 14 20 0V8", OPFER, 2.5)
b.pfad("M72 78q18 24 36 0", LINIE, 3, "#d8c49a"); b.text(90, 122, "", 1); b.haken(150, 34); b.pfad("M262 78q8 5 16 0", LINIE, 3); b.pfeil((306, 60), (306, 26), w=4, spitze=9); b.fertig()
b = Bild("br-topf", 300, 210); b.boden(196)
for x in range(40, 270, 22): b.kreis(x, 188, 10, "#d95f2b" if x % 3 else "#6b3a2a")
b.pfad("M70 90H230V160Q230 178 212 178H88Q70 178 70 160Z", LINIE, 3, "#5d6a6d"); b.linie((60, 86), (240, 86), w=8); laib(b, 150, 172, 120, 50)
for x in range(90, 220, 22): b.kreis(x, 74, 9, "#d95f2b" if x % 4 else "#6b3a2a")
b.pfad("M70 90Q150 -10 230 90", LINIE, 3); b.fertig()
b = Bild("br-stock", 320, 190); b.boden(176); b.linie((10, 150), (300, 60), farbe=HOLZ, w=7)
for i in range(7): x = 170 + i * 15; b.linie((x - 4, 104 - i * 4.7 + 12), (x + 8, 92 - i * 4.7 - 8), farbe="#8a5a24", w=15); b.linie((x - 4, 104 - i * 4.7 + 12), (x + 8, 92 - i * 4.7 - 8), farbe="#dba85c", w=11)
for x in range(180, 290, 18): b.kreis(x, 168, 9, "#d95f2b" if x % 4 else "#6b3a2a")
b.fertig()
b = Bild("br-sauerteig", 400, 170)
for i, v in enumerate((.3, .36, .5, .62, .82)):
    x = 18 + i * 76; glas(b, x, 20, 56, 96, "#e6d3a8", v)
    for k in range(i * 3): b.kreis(x + 10 + (k * 17) % 38, 120 - (k * 23) % int(96 * v - 12), 2.5, "#b99b5a")
    b.text(x + 28, 150, i + 1, 19)
b.fertig()
# Marmelade
b = Bild("ma-gelierprobe", 380, 140)
for x, t in ((95, 0), (285, 1)):
    b.oval(x, 80, 82, 40, "#fff", LINIE, 3); b.oval(x, 78, 58, 26, "#eef1f1", GRAU, 1.5)
b.pfad("M66 76Q74 58 98 62T122 78Q112 92 92 90T66 76Z", "none", 0, "#b8324a"); b.haken(152, 24); b.pfad("M250 70Q270 56 300 60Q330 58 338 82Q330 86 326 104Q310 94 300 96Q290 120 280 98Q256 96 250 70Z", "none", 0, "#d4687a"); b.kreuz(352, 24); b.fertig()
b = Bild("ma-fuellen", 380, 170)
for i, x in enumerate((30, 160, 290)): b.text(x + 28, 162, i + 1, 19)
b.kasten(30, 60, 58, 80, "#eef4f4", LINIE, 3, 6); b.pfad("M40 44q-8 -10 0 -20t0 -18M60 44q-8 -10 0 -20t0 -18M80 44q-8 -10 0 -20t0 -18", GRAU, 4)
glas(b, 160, 52, 58, 80, "#b8324a", .92, False); b.pfad("M150 4h78l-26 34v14h-26v-14z", LINIE, 3, "#d5dcde"); glas(b, 290, 50, 58, 82, "#b8324a", .92); b.haken(364, 40); b.fertig()
# Hausmittel
b = Bild("ha-wadenwickel", 340, 170); b.boden(156); b.person(120, 140, 172, arme=((0, 0), None), beine=((0, 0), (0, 0)), farbe=OPFER, blick=90, g=1.4) ; b.kasten(172, 120, 42, 36, "#a8cfe0", LINIE, 2.5, 6); b.kasten(168, 128, 50, 20, "#fff", LINIE, 2, 6); b.pfeil((193, 60), (193, 108), w=5); b.fertig()
b = Bild("ha-trinkloesung", 400, 150); b.pfad("M24 24H88V34L80 48V130Q80 138 72 138H40Q32 138 32 130V48L24 34Z", LINIE, 3, "#dcecf4"); b.text(56, 98, "1 l", 22); b.text(112, 90, "+", 28)
def loeffel(b, x, y, c="#fff"): b.oval(x, y, 11, 8, c, LINIE, 2.5); b.linie((x + 11, y), (x + 40, y), w=4)
for i in range(6): loeffel(b, 146 + (i % 2) * 62, 42 + (i // 2) * 36)
b.text(276, 90, "+", 28); b.oval(312, 78, 11, 8, "#fff", LINIE, 2.5); b.roh('<path d="M312 70A11 8 0 0 0 312 86Z" fill="#7a8890"/>'); b.linie((323, 78), (352, 78), w=4); b.text(326, 116, "½", 24); b.text(180, 144, "6 ×", 18); b.fertig()
# Wasser
b = Bild("wa-filter", 200, 300); b.pfad("M40 14V190L88 236V256H112V236L160 190V14", LINIE, 4, "#eef4f4")
for y, h, c in ((40, 34, "#a5adad"), (76, 34, "#c9b98f"), (112, 34, "#e6d7a6"), (148, 34, "#3f4445")): b.kasten(43, y, 114, h, c, "none", 0, 0)
b.pfad("M44 184H156L112 230H88Z", "none", 0, "#fff"); b.pfad("M44 184H156", GRAU, 2)
for i, y in enumerate((63, 99, 135, 171)): b.text(100, y, i + 1, 18, "#fff" if i == 3 else LINIE)
b.text(100, 206, "5", 18); b.pfad("M100 264v18M100 290v3", WASSER, 6); b.fertig()
b = Bild("wa-kochen", 240, 220); b.pfad("M40 90H200V170Q200 190 180 190H60Q40 190 40 170Z", LINIE, 3, "#8b979a"); wellen(b, 50, 88, 5, 28)
for x in (76, 120, 164): b.kreis(x, 110, 6, "#dcecf4"); b.pfad(f"M{x} 62q-10 -10 0 -22t0 -22", GRAU, 4)
b.flamme(120, 216, .7); b.fertig()
b = Bild("wa-sodis", 340, 180); sonne(b, 50, 44); b.linie((90, 160), (320, 128), farbe=GRAU, w=6)
for x in (120, 200): y = 146 - (x - 120) * .14; b.pfad(f"M{x} {y}l58 -8q8 -1 9 -9l-1 -14q-1 -9 -10 -8l-58 8z", LINIE, 2.5, "#cfe6f2"); b.linie((x - 6, y - 14), (x, y - 15), w=12, farbe="#5f8fc0")
b.text(270, 58, "6 h", 26); b.fertig()
# Garten
b = Bild("ga-saattiefe", 320, 170); b.kasten(8, 60, 304, 100, ERDE, "none", 0, 0); b.linie((8, 60), (312, 60), farbe="#6b5434", w=4)
for x, r in ((66, 5), (160, 10), (254, 17)): b.oval(x, 60 + r * 5, r * 1.2, r, "#f0e2c4", LINIE, 2); b.linie((x + r + 12, 62), (x + r + 12, 60 + r * 4), farbe=AKZENT, w=3)
b.text(160, 40, "2–3 ×", 20); b.fertig()
b = Bild("ga-schnitt", 340, 190)
for x, k in ((70, 1), (180, 0), (280, 0)):
    b.linie((x, 180), (x, 70 if k else (28 if x < 200 else 62)), farbe="#7a6a48", w=16, kappe="butt"); b.pfad(f"M{x+6} 92q24 -4 22 -28q-20 4 -22 28", GRUEN, 2, "#8fbf6f")
b.linie((56, 80), (86, 62), farbe=AKZENT, w=5); b.linie((166, 26), (196, 26), farbe=AKZENT, w=5); b.linie((266, 54), (296, 78), farbe=AKZENT, w=5); b.haken(70, 28); b.kreuz(214, 28, .8); b.kreuz(316, 34, .8); b.fertig()
b = Bild("ga-baum", 320, 260); b.kasten(8, 130, 304, 122, ERDE, "none", 0, 0); b.linie((8, 130), (312, 130), farbe="#6b5434", w=4); b.pfad("M80 130L96 222H224L240 130Z", "#6b5434", 3, "#8f7350"); b.linie((160, 160), (160, 20), farbe="#7a6a48", w=13); b.pfad("M160 156Q130 170 116 198M160 156Q150 180 150 208M160 156Q176 180 180 208M160 156Q190 170 206 194", "#7a6a48", 5); b.oval(160, 112, 14, 11, "#a08a5c", LINIE, 2.5); b.linie((186, 112), (186, 130), farbe=AKZENT, w=3); b.text(224, 126, "10 cm", 15, AKZENT); b.linie((100, 216), (100, 40), farbe=HOLZ, w=10); b.pfad("M100 62Q130 50 160 62Q130 78 100 62", "#444", 4); b.linie((160, 46), (116, 14), farbe="#7a6a48", w=7); b.linie((160, 34), (206, 8), farbe="#7a6a48", w=7); b.fertig()
b = Bild("ga-fruchtfolge", 300, 240)
for i, (x, y, c) in enumerate(((30, 20, "#8fae6f"), (166, 20, "#e0a24a"), (166, 126, "#b7c98f"), (30, 126, "#c9b28a"))): b.kasten(x, y, 104, 90, c, LINIE, 3, 6); b.text(x + 52, y + 54, i + 1, 28)
b.pfeil((136, 60), (164, 60), w=5); b.pfeil((218, 108), (218, 130), w=5); b.pfeil((164, 176), (136, 176), w=5); b.pfeil((82, 128), (82, 106), w=5); b.fertig()
# Einwecken
b = Bild("ei-topf", 340, 240); b.pfad("M30 40H310V200Q310 222 288 222H52Q30 222 30 200Z", LINIE, 4, "#dfe5e3"); b.kasten(34, 128, 272, 90, "#bcdcea", "none", 0, 6); wellen(b, 36, 128, 11, 24.4); b.linie((44, 206), (296, 206), farbe=GRAU, w=7)
for x, c in ((60, "#c8494f"), (144, "#e0a24a"), (228, "#7a9b52")): glas(b, x, 104, 54, 88, c, .84)
b.fertig()
b = Bild("ei-deckel", 320, 150)
for x, t in ((90, 0), (230, 1)): b.kasten(x - 48, 50, 96, 90, "#eef4f4", LINIE, 3, 6); b.kasten(x - 43, 72, 86, 64, "#c8494f", "none", 0, 4)
b.pfad("M38 52V38H60Q90 48 120 38H142V52Z", LINIE, 3, "#9aa7aa"); b.pfad("M178 52V38H200Q230 14 260 38H282V52Z", LINIE, 3, "#9aa7aa"); b.haken(60, 14, .8); b.kreuz(290, 14, .8); b.fertig()
b = Bild("ei-kraut", 240, 250); b.pfad("M50 40H190V220Q190 236 174 236H66Q50 236 50 220Z", LINIE, 4, "#eef4f4"); b.kasten(54, 70, 132, 162, "#dce6c0", "none", 0, 8); b.kasten(54, 118, 132, 114, "#b9c98a", "none", 0, 8)
for i in range(16): b.pfad(f"M{66 + (i*31)%104} {132 + (i*19)%88}q10 -7 20 0", "#8ba15a", 2.5)
b.kasten(66, 102, 108, 15, "#fff", LINIE, 2.5, 7); b.linie((40, 70), (56, 70), farbe=WASSER, w=4); b.linie((204, 72), (204, 100), farbe=AKZENT, w=3); b.text(216, 92, "2 cm", 14, AKZENT, "start"); b.pfad("M44 34Q120 10 196 34", STOFF, 7); b.fertig()
# Solar
def panel(b, x, y, w=90, h=64): b.kasten(x, y, w, h, "#24507a", LINIE, 3, 3); [b.linie((x + w * i / 4, y + 2), (x + w * i / 4, y + h - 2), farbe="#8fb3d0", w=1.5) for i in (1, 2, 3)]; b.linie((x + 2, y + h / 2), (x + w - 2, y + h / 2), farbe="#8fb3d0", w=1.5)
def akku(b, x, y, w=96, h=56): b.kasten(x, y, w, h, "#d5dcde", LINIE, 3, 4); b.kasten(x + 12, y - 9, 16, 9, "#c22f2f", LINIE, 2, 1); b.kasten(x + w - 28, y - 9, 16, 9, "#333", LINIE, 2, 1); b.text(x + 20, y + 24, "+", 20, AKZENT); b.text(x + w - 20, y + 24, "−", 20)
b = Bild("so-schaltung", 400, 290); panel(b, 20, 16, 110, 72); b.kasten(170, 116, 110, 70, "#9cb98b", LINIE, 3, 6); akku(b, 176, 224); b.kreis(352, 150, 22, "#f6d76b", LINIE, 3); b.kasten(344, 170, 16, 14, "#9aa7aa", LINIE, 2, 2)
b.linie((50, 90), (50, 160), (168, 160), farbe="#333", w=5); b.linie((100, 90), (100, 136), (168, 136), farbe=AKZENT, w=5); b.linie((196, 214), (196, 188), farbe=AKZENT, w=5); b.linie((252, 214), (252, 188), farbe="#333", w=5); b.linie((282, 140), (330, 140), farbe=AKZENT, w=5); b.linie((282, 164), (336, 164), farbe="#333", w=5)
b.kasten(186, 194, 20, 14, "#fff", AKZENT, 3, 3); b.nr(290, 236, 1); b.nr(140, 110, 3); b.nr(306, 116, 2); b.fertig()
b = Bild("so-reihe", 400, 170); panel(b, 20, 40, 80, 56); panel(b, 130, 40, 80, 56); b.text(34, 32, "−", 20); b.text(90, 32, "+", 20, AKZENT); b.text(144, 32, "−", 20); b.text(200, 32, "+", 20, AKZENT); b.pfad("M90 98V116H144V98", LINIE, 5); b.linie((34, 98), (34, 146), (300, 146), farbe="#333", w=5); b.linie((200, 98), (200, 124), (300, 124), farbe=AKZENT, w=5); b.text(350, 78, "V + V", 20); b.text(350, 141, "A", 20); b.fertig()
b = Bild("so-parallel", 400, 170); panel(b, 20, 40, 80, 56); panel(b, 130, 40, 80, 56); b.text(34, 32, "−", 20); b.text(90, 32, "+", 20, AKZENT); b.text(144, 32, "−", 20); b.text(200, 32, "+", 20, AKZENT); b.linie((34, 98), (34, 146), (300, 146), farbe="#333", w=5); b.linie((90, 98), (90, 122), (300, 122), farbe=AKZENT, w=5); b.linie((200, 98), (200, 122), farbe=AKZENT, w=5); b.linie((144, 112), (144, 132), farbe="#fff", w=17); b.linie((144, 98), (144, 146), farbe="#333", w=5); b.kreis(144, 146, 5, "#333", "none", 0); b.kreis(200, 122, 5, AKZENT, "none", 0); b.text(350, 78, "V", 20); b.text(350, 141, "A + A", 20); b.fertig()
b = Bild("so-winkel", 400, 190); b.boden(176)
for x, a, t in ((100, 65, "65°"), (290, 25, "25°")): q = polar(x - 40, 174, a, 100); b.linie((x - 40, 174), q, farbe="#24507a", w=11); b.linie(q, (q[0], 174), farbe=HOLZ, w=5); b.pfad(f"M{x} 174A40 40 0 0 0 {f(polar(x-40,174,a,40)[0])} {f(polar(x-40,174,a,40)[1])}", AKZENT, 3); b.text(x + 22, 164, t, 17, AKZENT)
sonne(b, 24, 90, 12); sonne(b, 214, 30, 12); [b.linie(polar(150, 34, a, 13), polar(150, 34, a + 180, 13), farbe=WASSER, w=3) for a in (30, 90, 150)]; b.fertig()
# Fallen
b = Bild("fa-kasten", 380, 210); b.boden(190); b.kasten(90, 96, 220, 92, "#e6d3b0", LINIE, 3.5, 2); b.linie((108, 40), (108, 150), farbe=HOLZ, w=12); b.pfeil((82, 70), (82, 140), w=5); b.linie((108, 40), (200, 26), (266, 60), farbe="#d8a04a", w=4); b.linie((200, 26), (200, 94), farbe=HOLZ, w=7); b.linie((266, 60), (266, 168), farbe="#d8a04a", w=4); b.kasten(236, 166, 54, 9, HOLZ, LINIE, 2, 2, dreh=6); b.oval(284, 156, 9, 7, "#e0a24a", LINIE, 2); b.pfad("M14 186q2 -22 26 -20q14 0 18 12q-4 10 -18 8z", LINIE, 2, "#8b8178"); b.kreis(50, 172, 2.5); b.pfad("M14 184q-14 -4 -8 -18", "#8b8178", 3); b.fertig()
b = Bild("fa-eimer", 300, 230); b.pfad("M80 70H220L206 214H94Z", LINIE, 3.5, "#d5dcde"); b.linie((56, 62), (244, 62), farbe=GRAU, w=4); b.kasten(120, 46, 60, 32, "#e0b04a", LINIE, 3, 14); b.oval(150, 46, 12, 6, HOLZ); b.linie((20, 214), (88, 66), farbe=HOLZ, w=9); b.pfeil((186, 34), (200, 66), bogen=-.3, w=4, spitze=9); b.pfad("M130 200q2 -20 24 -18q14 0 18 11q-4 9 -18 7z", LINIE, 2, "#8b8178"); b.fertig()
# Tiere
b = Bild("ti-stall", 380, 250); b.boden(236); b.linie((60, 236), (60, 86), (320, 86), (320, 236), farbe=LINIE, w=4, fuell="#f4ead6", zu=True); b.linie((40, 96), (190, 24), (340, 96), farbe="#a5562f", w=11); b.kasten(150, 56, 60, 14, "#a8cfe0", LINIE, 2, 2)
b.linie((190, 150), (306, 150), farbe=HOLZ, w=9); 
def huhn(b, x, y, c="#fff"): b.pfad(f"M{x} {y}q-26 0 -26 -18q-10 -2 -12 -14q14 6 24 6q10 0 14 -14q2 -10 12 -8q8 2 6 14q4 34 -18 34z", LINIE, 2.5, c); b.kreis(x + 11, y - 38, 1.8); b.linie((x + 18, y - 38), (x + 24, y - 35), farbe=FEUER, w=4); b.linie((x + 10, y - 46), (x + 14, y - 48), farbe=AKZENT, w=5); b.linie((x - 4, y), (x - 4, y + 7), farbe=FEUER, w=2.5)
huhn(b, 236, 142); huhn(b, 288, 142, "#c98a45"); b.kasten(204, 192, 50, 42, HOLZ, LINIE, 2.5); b.kasten(262, 192, 50, 42, HOLZ, LINIE, 2.5); b.oval(229, 214, 9, 11, "#fff"); b.kasten(74, 178, 40, 56, "#6b5434", LINIE, 3, 3); b.linie((94, 234), (24, 236), farbe=HOLZ, w=6); huhn(b, 150, 228, "#c98a45"); b.nr(178, 140, 1); b.nr(282, 176, 2); b.nr(134, 64, 3); b.nr(94, 158, 4); b.fertig()
b = Bild("ti-ei", 380, 150)
for i, x in enumerate((65, 190, 315)): b.pfad(f"M{x} 10C{x+34} 10 {x+44} 62 {x+44} 80A44 40 0 0 1 {x-44} 80C{x-44} 62 {x-34} 10 {x} 10Z", LINIE, 3, "#fbe3a8" if i != 2 else "#caa574"); b.text(x, 146, i + 1, 18)
b.oval(65, 82, 18, 16, "#f3c258"); b.kreis(190, 74, 7, AKZENT)
for a in range(20, 360, 45): b.pfad(f"M190 74Q{f(polar(190,74,a+20,16)[0])} {f(polar(190,74,a+20,16)[1])} {f(polar(190,74,a,28)[0])} {f(polar(190,74,a,28)[1])}", AKZENT, 2.5)
b.pfad("M288 84q20 -26 54 -8q8 20 -20 24t-34 -16z", "none", 0, "#8a5b3a"); b.fertig()
b = Bild("he-baerlauch", 380, 260)
def blatt(b, x, y, a, l=120, w=26, c="#7fb05f", stiel=30): q = polar(x, y, a, stiel); z = polar(*q, a, l); m = polar(*q, a, l * .42); p1 = polar(*m, a + 90, w); p2 = polar(*m, a - 90, w); b.linie((x, y), q, farbe=GRUEN, w=5); b.pfad(f"M{f(q[0])} {f(q[1])}Q{f(p1[0])} {f(p1[1])} {f(z[0])} {f(z[1])}Q{f(p2[0])} {f(p2[1])} {f(q[0])} {f(q[1])}Z", GRUEN, 2.5, c); b.linie(q, z, farbe=GRUEN, w=1.8)
b.linie((8, 236), (372, 236), farbe="#6b5434", w=3)
for x, a in ((60, 104), (88, 92), (116, 76)): blatt(b, x, 236, a, 124, 30, stiel=56)
b.linie((275, 236), (275, 176), farbe=GRUEN, w=8); blatt(b, 275, 180, 112, 140, 38, "#5e9a55", 4); blatt(b, 275, 180, 68, 140, 38, "#6aa75f", 4)
b.haken(88, 22); b.kreuz(275, 20); b.fertig()
