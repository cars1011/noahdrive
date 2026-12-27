from stift import *
SONNE = "#f0b429"
def sonne(b, x, y, r=17):
    b.kreis(x, y, r, SONNE)
    for a in range(0, 360, 45): b.linie(polar(x, y, a, r + 5), polar(x, y, a, r + 13), farbe=SONNE, w=4)
def stern(b, x, y, r=6, c=SONNE): b.linie(*[polar(x, y, 90 + i * 36, r if i % 2 == 0 else r * .45) for i in range(10)], farbe=c, w=1, fuell=c, zu=True)

b = Bild("or-uhr", 340, 300)
cx, cy, r = 150, 160, 104; dreh = 0
b.kreis(cx, cy, r, "#fff", LINIE, 5)
z = lambda h: 90 - h * 30   # Zeiger auf 16 Uhr zeigt zur Sonne
for h in range(1, 13):
    b.linie(polar(cx, cy, z(h), r - 6), polar(cx, cy, z(h), r - 16), farbe=LINIE, w=5 if h % 3 == 0 else 3); q = polar(cx, cy, z(h), r - 30); b.text(q[0], q[1] + 6, h, 17)
sonne(b, *polar(cx, cy, z(4), r + 50)); b.linie(polar(cx, cy, z(4), r + 6), polar(cx, cy, z(4), r + 26), farbe=SONNE, w=4, strich="2 8")
b.linie((cx, cy), polar(cx, cy, z(4), 54), farbe=LINIE, w=9); b.linie((cx, cy), polar(cx, cy, z(12), 66), farbe=GRAU, w=3, strich="5 6")
b.pfeil((cx, cy), polar(cx, cy, z(2), r + 38), w=6, spitze=15); q = polar(cx, cy, z(2), r + 58); b.text(q[0], q[1] + 8, "S", 26, AKZENT)
b.kreis(cx, cy, 7); b.fertig()

b = Bild("or-schatten", 360, 250); b.boden(200)
b.linie((180, 60), (180, 200), farbe=HOLZ, w=9); sonne(b, 60, 34); b.kreis(262, 34, 17, "none", SONNE, 4); b.pfeil((92, 24), (232, 24), bogen=-.12, farbe=SONNE, w=4)
b.linie((180, 200), (296, 200), farbe="#6b7679", w=8); b.linie((180, 200), (92, 200), farbe="#b8c1c2", w=8)
b.kreis(296, 200, 9, AKZENT); b.text(296, 232, "1", 20, AKZENT); b.kreis(92, 200, 9, AKZENT); b.text(92, 232, "2", 20, AKZENT); b.fertig()
b = Bild("or-schatten-oben", 300, 230)
b.kreis(150, 176, 8, HOLZ, LINIE, 2.5); b.linie((150, 176), (78, 90), farbe="#6b7679", w=6); b.linie((150, 176), (196, 84), farbe="#b8c1c2", w=6)
b.linie((40, 92), (250, 81), farbe=AKZENT, w=4); b.kreis(78, 90, 8, AKZENT); b.kreis(196, 84, 8, AKZENT); b.text(78, 72, "1", 19); b.text(196, 66, "2", 19); b.text(24, 100, "W", 22, AKZENT)
b.pfeil((146, 126), (142, 26), w=5); b.text(166, 40, "N", 22, AKZENT); b.fertig()

NACHT = "#16263a"
b = Bild("or-polarstern", 400, 290, fest=True); b.kasten(0, 0, 400, 290, NACHT, "none", 0, 10); b.roh('<path d="M0 262Q90 244 180 260T400 252V290H0Z" fill="#0b1420"/>')
# Vorderkante des Wagens zeigt auf den Polarstern, Abstand fünfmal so lang
u, o = (200, 236), (203, 215); d = (o[0] - u[0], o[1] - u[1]); P = (o[0] + 5 * d[0], o[1] + 5 * d[1])
W = [(66, 190), (96, 180), (122, 192), (148, 200), (152, 230), u, o]; b.linie(*W, W[3], farbe="#6d87a3", w=2)
for q in W: stern(b, *q, 7, "#fff")
for i in range(5): b.linie((o[0] + d[0] * (i + .3), o[1] + d[1] * (i + .3)), (o[0] + d[0] * (i + .7), o[1] + d[1] * (i + .7)), farbe=SONNE, w=3)
stern(b, *P, 14); K = [(208, 30), (232, 48), (254, 28), (278, 42), (296, 18)]
b.linie(*K, farbe="#6d87a3", w=2)
for q in K: stern(b, *q, 6, "#fff")
P = (P[0] + 60, P[1])
b.pfeil((P[0], 120), (P[0], 244), w=4, farbe="#e9a08f"); b.text(P[0], 280, "N", 22, "#fff"); b.text(o[0] + 28, 160, "5 ×", 18, SONNE); b.fertig()

b = Bild("or-sternuhr", 320, 300, fest=True); b.kasten(0, 0, 320, 300, NACHT, "none", 0, 10); c = (160, 150)
for h in range(24):
    a = 90 + h * 15; b.linie(polar(*c, a, 104), polar(*c, a, 112 if h % 6 else 116), farbe="#6d87a3", w=3 if h % 6 == 0 else 1.5)
    if h % 3 == 0: q = polar(*c, a, 131); b.text(q[0], q[1] + 6, h, 17, "#fff")
stern(b, *c, 11); a = 90 + 45
p1, p2 = polar(*c, a, 80), polar(*c, a, 95); b.linie(c, polar(*c, a, 74), farbe=SONNE, w=3, strich="6 6"); stern(b, *p1, 7, "#fff"); stern(b, *p2, 7, "#fff")
b.pfeil(polar(*c, 100, 60), polar(*c, 150, 60), bogen=-.2, farbe="#e9a08f", w=4); b.fertig()

b = Bild("or-suedkreuz", 300, 270, fest=True); b.kasten(0, 0, 300, 270, NACHT, "none", 0, 10); b.roh('<path d="M0 246Q90 232 180 244T300 238V270H0Z" fill="#0b1420"/>')
o, u = (110, 30), (120, 62); d = (10, 32); 
for q in (o, u, (98, 50), (134, 42)): stern(b, *q, 7, "#fff")
b.linie(o, u, farbe="#6d87a3", w=2); b.linie((98, 50), (134, 42), farbe="#6d87a3", w=2)
for i in range(5): b.linie((u[0] + d[0] * (i + .2), u[1] + d[1] * (i + .2)), (u[0] + d[0] * (i + .85), u[1] + d[1] * (i + .85)), farbe=SONNE, w=3)
b.kreis(u[0] + 50, u[1] + 160, 6, "none", SONNE, 3); b.text(186, 140, "5 ×", 18, SONNE); b.text(200, 262, "S", 22, "#fff"); b.fertig()

b = Bild("or-hand", 340, 220); b.linie((10, 176), (330, 176), farbe=GRAU, w=3); sonne(b, 70, 52)
for i in range(4): b.kasten(110, 73 + i * 26, 118 - (i in (0, 3)) * 12, 24, "#f3d8c8", OPFER, 2.5, 12)
b.pfad("M112 74H60Q40 74 40 100V176H60", OPFER, 0); b.roh('<path d="M118 74Q100 120 118 177H160V74Z" fill="#f3d8c8"/>')
b.linie((250, 72), (250, 176), farbe=LINIE, w=2.5); b.linie((243, 72), (257, 72), w=2.5); b.linie((243, 176), (257, 176), w=2.5); b.text(296, 131, "≈ 1 h", 20); b.fertig()

b = Bild("or-mittag", 360, 230); b.kreis(180, 200, 7, HOLZ, LINIE, 2.5); T = [(70, 100), (110, 116), (146, 126), (180, 129), (214, 126), (250, 116), (290, 100)]
for i, q in enumerate(T): b.linie((180, 200), q, farbe=AKZENT if i == 3 else "#aeb8b9", w=6 if i == 3 else 4); b.kreis(*q, 6, AKZENT if i == 3 else LINIE)
b.pfad("M70 100Q180 160 290 100", GRAU, 2, strich="5 6"); b.pfeil((180, 116), (180, 40), w=5); b.text(204, 56, "N", 22, AKZENT); b.fertig()

b = Bild("or-sonnenstand", 380, 210); b.linie((20, 180), (360, 180), farbe=GRAU, w=3); b.pfad("M40 180Q190 -60 340 180", SONNE, 3, strich="4 8")
for t, h in ((0, 6), (.25, 9), (.5, 12), (.75, 15), (1, 18)):
    x = (1-t)**2*40 + 2*t*(1-t)*190 + t*t*340; y = (1-t)**2*180 + 2*t*(1-t)*-60 + t*t*180; b.kreis(x, y, 21, SONNE); b.text(x, y + 6, h, 18)
b.text(190, 204, "S", 22, AKZENT); b.fertig()
