"""Bilder zu Vorrat, Geburt und Baby, Medikamente und Pflege."""
from stift import *
from haus import HAUT, glas
KISSEN, BABY = "#f0e2c4", "#e3a27f"
def dose(b, x, y, w=34, h=40, farbe="#c9714e"):
    b.kasten(x, y, w, h, "#c6d0d2", LINIE, 2.5, 4); b.kasten(x + 1, y + 9, w - 2, h - 18, farbe, "none", 0, 0)
def flasche(b, x, y, h=62, farbe="#cfe6f1"):
    b.pfad(f"M{x} {y+h}V{y+20}Q{x} {y+12} {x+6} {y+10}V{y}H{x+12}V{y+10}Q{x+18} {y+12} {x+18} {y+20}V{y+h}Z", LINIE, 2.5, farbe)
def bett(b, x, y, w, h=16): b.kasten(x, y, w, h, STOFF, LINIE, 2.5, 6); b.linie((x + 10, y + h), (x + 10, y + h + 22), farbe=HOLZ, w=7); b.linie((x + w - 10, y + h), (x + w - 10, y + h + 22), farbe=HOLZ, w=7)
def baby(b, x, y, g=1, muetze=True, r=1):
    """Baby im Profil, liegt. r=1: Kopf rechts."""
    b.oval(x, y, 26 * g, 13 * g, BABY, OPFER, 2); b.oval(x - r * 22 * g, y + 6 * g, 12 * g, 7 * g, BABY, OPFER, 2); b.kreis(x + r * 32 * g, y - 3 * g, 13 * g, BABY, OPFER, 2)
    if muetze: b.pfad(f"M{f(x + r*(26*g))} {f(y - 16*g)}A{f(14*g)} {f(14*g)} 0 0 {1 if r > 0 else 0} {f(x + r*(46*g))} {f(y - 3*g)}Z", LINIE, 2, "#fff")

# Vorrat
b = Bild("vo-menge", 380, 210); b.boden(196)
for i in range(2):
    x = 20 + i * 88; [flasche(b, x + 8 + k * 21, 96 - 0, 66) for k in range(3)]; b.kasten(x, 134, 80, 60, "#5f8fb0", LINIE, 3, 4); b.linie((x + 26, 150), (x + 54, 150), farbe="#fff", w=6)
b.pfad("M212 104L196 84M344 104L360 84", LINIE, 3); dose(b, 226, 72); dose(b, 264, 66, farbe="#5f8f4e"); b.kasten(300, 58, 34, 52, "#e6d3a8", LINIE, 2.5, 3); b.kasten(210, 104, 136, 90, "#d8b98a", LINIE, 3, 2); b.linie((278, 104), (278, 194), farbe="#b99b75", w=5); b.text(150, 40, "10 ×", 26); b.pfad("M186 20h22v22h-22zM186 28h22", LINIE, 2.5, "#fff"); b.kreis(240, 24, 9, HELFER); b.kasten(229, 36, 22, 22, HELFER, "none", 0, 8); b.fertig()
b = Bild("vo-regal", 360, 200)
for y in (96, 186): b.linie((14, y), (346, y), farbe=HOLZ, w=9)
b.linie((18, 10), (18, 192), farbe=HOLZ, w=9); b.linie((342, 10), (342, 192), farbe=HOLZ, w=9)
for i, (c, n) in enumerate((("#b9c6c9", 1), ("#9cb98b", 2), ("#c9714e", 3))): dose(b, 60 + i * 70, 44, 40, 46, c); b.text(80 + i * 70, 73, n, 17, "#fff")
for i in range(3): glas(b, 60 + i * 70, 118, 42, 54, ("#e6d3a8", "#d98b8b", "#d98b2b")[i], .85)
b.pfeil((290, 66), (326, 66)); b.pfeil((34, 26), (62, 40), w=4, spitze=9); b.fertig()
b = Bild("vo-kochen", 440, 250); b.boden(236)
b.linie((16, 236), (16, 90), (110, 26), (204, 90), (204, 236), w=5, fuell="#fff")
b.kasten(34, 196, 152, 8, HOLZ, LINIE, 2, 2); b.linie((44, 204), (44, 234), farbe=HOLZ, w=7); b.linie((176, 204), (176, 234), farbe=HOLZ, w=7)
b.kasten(46, 172, 46, 22, "#e6ecea", LINIE, 2.5, 3); b.flamme(69, 192, .42); b.pfad("M50 150H88V164Q88 170 82 170H56Q50 170 50 164Z", LINIE, 2.5, "#5d6a6d")
b.linie((112, 194), (124, 158), w=3.5); b.linie((172, 194), (160, 158), w=3.5); b.flamme(142, 194, .75); b.pfad("M116 126H168V150Q168 158 160 158H124Q116 158 116 150Z", LINIE, 2.5, "#b8573a"); b.linie((158, 128), (178, 96), farbe=HOLZ, w=4); b.haken(110, 78)
b.linie((250, 236), (264, 176), w=4); b.linie((322, 236), (308, 176), w=4); b.pfad("M242 150H330Q326 180 286 180T242 150Z", LINIE, 3, "#444"); b.linie((242, 148), (330, 148), farbe=GRAU, w=4); b.flamme(276, 150, .8); b.flamme(300, 150, .6)
b.kasten(370, 206, 44, 28, "#5f8fb0", LINIE, 2.5, 8); b.linie((362, 190), (422, 190), w=4); b.linie((392, 190), (392, 206), w=5); b.flamme(392, 189, .55); b.pfad("M364 138H420V160Q420 168 412 168H372Q364 168 364 160Z", LINIE, 2.5, "#5d6a6d")
b.pfad("M250 74q-12 -2 -10 -14q2 -12 16 -10q8 -16 24 -8q18 -4 18 12q12 4 6 14q-2 6 -12 6Z", LINIE, 2.5, "#fff"); b.haken(360, 66); b.fertig()

# Geburt und Baby
def bauch(b, x, y, r=13): b.kreis(x, y, r + 2, "#fff"); b.kreis(x, y, r, OPFER)
b = Bild("gb-haltung", 460, 190); b.boden(176)
b.kasten(8, 158, 146, 16, KISSEN, LINIE, 2.5, 7); b.kasten(6, 142, 30, 16, "#fff", LINIE, 2, 7); b.person(92, 144, 180, kopf=172, arme=((-60, 10), None), beine=((14, -28), (0, -10)), farbe=OPFER); bauch(b, 76, 146, 11)
b.person(260, 116, 178, kopf=196, arme=(("zu", 214, 172, 1), ("zu", 224, 172, 1)), beine=((-86, 0), (-94, 0)), farbe=OPFER); bauch(b, 240, 126, 12)
b.person(388, 150, 78, kopf=88, arme=(("zu", 432, 122, -1), None), beine=((30, -112), (24, -106)), farbe=OPFER); bauch(b, 404, 126, 12); b.linie((438, 176), (438, 84), farbe=HOLZ, w=9)
for i, x in enumerate((22, 196, 340)): b.text(x, 30, i + 1, 20)
b.fertig()
b = Bild("gb-seite", 340, 170); b.boden(156); b.kasten(14, 132, 312, 22, STOFF, LINIE, 2.5, 7); b.kasten(24, 112, 44, 20, "#fff", LINIE, 2.5, 8); b.kasten(134, 106, 62, 26, KISSEN, LINIE, 2.5, 11)
b.person(166, 94, 192, kopf=186, arme=((-20, 20), None), beine=((26, -50), (4, -24)), farbe=OPFER, g=1.15); bauch(b, 142, 98, 13); b.pfeil((166, 26), (166, 70)); b.fertig()
b = Bild("gb-knie", 340, 180); b.boden(166); b.kasten(14, 142, 312, 22, STOFF, LINIE, 2.5, 7); b.kasten(30, 124, 44, 18, "#fff", LINIE, 2.5, 8); b.kasten(150, 110, 66, 16, KISSEN, LINIE, 2.5, 8); b.kasten(150, 126, 66, 16, KISSEN, LINIE, 2.5, 8)
p = b.person(178, 94, 200, kopf=188, arme=(("zu", 158, 56, -1), None), beine=((128, 20), (120, 12)), farbe=OPFER, g=1.15); b.pfeil((222, 34), (180, 38), w=5); b.fertig()
b = Bild("gb-haut", 340, 220); b.boden(206); b.kasten(14, 176, 312, 28, STOFF, LINIE, 2.5, 7); b.pfad("M30 176L64 96H92L86 176Z", LINIE, 2.5, "#fff")
b.linie((94, 156), (128, 104), farbe=HAUT, w=44); b.linie((94, 156), (128, 104), farbe=OPFER, w=2, strich="1 60"); b.linie((102, 160), (296, 162), farbe=HAUT, w=34); b.kreis(142, 66, 21, HAUT, OPFER, 2.5); b.pfad("M121 70Q118 40 146 44Q166 46 163 64Q150 52 138 60Q134 78 121 70Z", LINIE, 2, "#7a4b2a")
b.pfad("M146 100Q186 100 196 140", BABY, 28); b.kreis(150, 98, 15, BABY, OPFER, 2); b.pfad("M136 92A15 15 0 0 1 164 90Q150 82 136 92Z", LINIE, 2, "#fff"); b.pfad("M135 95A15.500 15.500 0 0 1 165 95Z", LINIE, 2.5, "#fff")
b.pfad("M150 116Q200 96 226 134Q280 140 308 146V184H112Q104 168 116 150Q124 128 150 116Z", LINIE, 3, "#9cb98b"); b.linie((112, 122), (150, 142), (182, 132), farbe=HAUT, w=13); b.pfad("M107 118L148 135L182 125M112 134L150 150L184 139", OPFER, 2); b.fertig()
b = Bild("gb-nabel", 400, 190); b.oval(44, 104, 46, 62, BABY, OPFER, 3); b.pfad("M88 104Q180 74 250 108T392 96", OPFER, 20); b.pfad("M88 104Q180 74 250 108T392 96", "#e9c4b4", 14); b.pfad("M88 104Q180 74 250 108T392 96", "#9fb4d0", 3, strich="9 7")
for x, y in ((184, 92), (262, 109)):
    b.linie((x, y - 15), (x, y + 15), farbe="#fff", w=8); b.linie((x, y - 15), (x, y + 15), farbe=HELFER, w=5); b.linie((x, y - 14), (x - 12, y - 28), farbe=HELFER, w=4); b.linie((x, y - 14), (x + 12, y - 28), farbe=HELFER, w=4)
b.linie((204, 34), (232, 128), farbe=GRAU, w=7); b.linie((246, 34), (214, 128), farbe=GRAU, w=7); b.kreis(198, 24, 11, "none", LINIE, 4); b.kreis(252, 24, 11, "none", LINIE, 4)
b.linie((90, 158), (184, 158), w=2.5); b.linie((90, 150), (90, 166), w=2.5); b.linie((184, 150), (184, 166), w=2.5); b.linie((262, 150), (262, 166), w=2.5); b.linie((184, 158), (262, 158), w=2.5); b.text(137, 184, "10 cm", 16); b.text(223, 184, "5 cm", 16); b.fertig()
b = Bild("gb-bauch", 340, 170); b.boden(156); b.kasten(14, 130, 312, 24, STOFF, LINIE, 2.5, 7); b.kasten(24, 110, 46, 20, "#fff", LINIE, 2.5, 8)
b.person(190, 114, 180, kopf=176, arme=((-172, -178), None), beine=((8, -8), (4, -4)), farbe=OPFER, g=1.25); b.linie((168, 30), (182, 90), farbe="#fff", w=20); b.linie((160, 6), (184, 88), farbe=HELFER, w=15); b.oval(188, 94, 17, 9, HELFER)
b.pfeil((214, 88), (164, 76), bogen=.55, w=4, spitze=10); b.fertig()
b = Bild("gb-becher", 300, 240); b.pfad("M60 240Q58 150 100 140Q130 134 150 160L240 196V240Z", LINIE, 3, STOFF)
b.pfad("M112 232Q104 160 138 136Q176 150 172 232Z", LINIE, 3, "#9cb98b"); b.kreis(146, 104, 36, BABY, OPFER, 3); b.kreis(158, 96, 3.5); b.pfad("M168 116q8 3 12 -2", OPFER, 3); b.pfad("M114 90Q120 62 150 66Q132 78 114 90Z", "none", 0, "#7a4b2a")
b.linie((60, 176), (112, 116), farbe=HAUT, w=20); b.pfad("M52 170L104 110M68 186L120 126", OPFER, 2); b.pfad("M178 96L222 74L238 116L200 134Q186 122 178 96Z", LINIE, 3, "#eef4f4"); b.pfad("M181 106L230 96L238 116L200 134Q188 124 181 106Z", "none", 0, "#fff"); b.pfad("M181 106L230 96", GRAU, 2.5); b.linie((292, 70), (234, 98), farbe=HAUT, w=18); b.pfad("M290 60L230 88M296 80L240 108", OPFER, 2); b.fertig()
b = Bild("gb-schlaf", 380, 200); b.boden(186); b.kasten(24, 128, 270, 18, "#fff", LINIE, 2.5, 5); b.kasten(18, 146, 282, 10, HOLZ, LINIE, 2.5, 3)
for x in (22, 296): b.linie((x, 60), (x, 186), farbe=HOLZ, w=8)
b.pfad("M88 126Q70 92 112 92Q190 84 214 96Q222 112 214 127Z", LINIE, 3, "#9cb98b"); b.linie((110, 110), (202, 110), farbe="#6f8f5e", w=2.5); b.kreis(238, 106, 21, BABY, OPFER, 2.5); b.kreis(246, 92, 2.8); b.pfad("M236 84q2 -6 7 -4", OPFER, 2.5)
for x in range(48, 290, 26): b.linie((x, 66), (x, 130), farbe="#c9a878", w=3)
b.linie((22, 64), (296, 64), farbe=HOLZ, w=8); b.haken(340, 40); b.text(342, 110, "18 °C", 18); b.fertig()

# Medikamente und Pflege
b = Bild("pf-tonkrug", 320, 230); b.boden(216); b.pfad("M50 74H250L224 214H76Z", LINIE, 3, "#c9714e"); b.pfad("M70 84H230L208 200H92Z", "none", 0, "#d9c08a")
for i in range(46): b.kreis(78 + (i * 53) % 142, 92 + (i * 31) % 102, 2, "#8a7440")
b.pfad("M104 62H196L184 180H116Z", LINIE, 3, "#e09a78"); b.pfad("M114 72H186L176 170H124Z", "none", 0, "#fff"); b.kasten(134, 110, 13, 52, "#dcecf4", LINIE, 2.5, 3); b.kasten(134, 102, 13, 9, HELFER, LINIE, 2, 2); b.kasten(154, 116, 13, 46, "#dcecf4", LINIE, 2.5, 3); b.kasten(154, 108, 13, 9, HELFER, LINIE, 2, 2)
b.pfad("M80 60Q150 40 220 60Q230 76 224 92Q214 82 206 92Q200 66 150 64T94 92Q86 82 76 92Q70 76 80 60Z", LINIE, 2.5, "#a8cfe0")
for x in (92, 150, 208): b.pfad(f"M{x} 10q-9 12 0 17q9 -5 0 -17Z", "none", 0, WASSER)
b.pfeil((262, 120), (300, 96), farbe=WASSER, w=4, spitze=10); b.pfeil((264, 160), (304, 150), farbe=WASSER, w=4, spitze=10); b.fertig()
b = Bild("pf-sauerstoff", 420, 200); b.boden(186); b.kasten(40, 80, 34, 104, "#e8edec", LINIE, 3, 14); b.kasten(50, 64, 14, 16, GRAU, LINIE, 2.5, 2); b.text(57, 138, "O₂", 17); p = b.person(118, 124, 88, arme=((-50, -20), (-120, -100)), beine=((-6, -90), (-10, -90)), farbe=OPFER); b.kasten(98, 128, 48, 10, HOLZ, LINIE, 2, 3); b.linie((102, 138), (102, 184), farbe=HOLZ, w=5); b.linie((142, 138), (142, 184), farbe=HOLZ, w=5)
x, y = p["kopf"]; b.pfad(f"M57 66Q70 30 {f(x)} {f(y-14)}Q{f(x+20)} {f(y-8)} {f(x+13)} {f(y+3)}", "#5f8fb0", 3.5)
b.linie((166, 150), (330, 150), farbe=AKZENT, w=3); b.linie((166, 140), (166, 160), farbe=AKZENT, w=3); b.linie((330, 140), (330, 160), farbe=AKZENT, w=3); b.text(248, 138, "3 m", 22, AKZENT); b.kasten(344, 134, 60, 50, "#e8edec", LINIE, 3, 3); b.flamme(374, 132, 1); b.kasten(236, 50, 46, 9, "#fff", LINIE, 2, 1); b.kasten(270, 50, 12, 9, FEUER, LINIE, 2, 1); b.kreis(259, 54, 32, "none", AKZENT, 5); b.linie((237, 32), (281, 76), farbe=AKZENT, w=5); b.fertig()
b = Bild("pf-lagern", 360, 200); b.kasten(20, 150, 320, 30, STOFF, LINIE, 3, 8)
b.pfad("M196 148Q206 96 268 84Q296 100 286 148Z", LINIE, 3, KISSEN); b.roh('<g transform="rotate(-28 170 110)">'); b.oval(170, 112, 74, 32, OPFER); b.oval(170, 112, 40, 17, "#de9b74"); b.roh("</g>"); b.kreis(182, 52, 25, "#fff"); b.kreis(178, 54, 22, OPFER); b.kreis(168, 38, 3.5, OPFER)
b.linie((110, 146), (250, 146), farbe=LINIE, w=2, strich="5 5"); b.linie((110, 146), (222, 84), farbe=AKZENT, w=2, strich="5 5"); b.text(74, 134, "30°", 20, AKZENT); b.pfeil((60, 70), (110, 60), bogen=-.4, w=5); b.text(320, 40, "2–3 h", 20); b.fertig()
b = Bild("pf-fersen", 340, 150); b.kasten(14, 112, 312, 26, STOFF, LINIE, 3, 7); b.pfad("M96 110Q92 82 130 82H190Q226 82 222 110Z", LINIE, 3, KISSEN); b.linie((20, 96), (110, 74), (258, 74), farbe=HAUT, w=26); b.pfad("M20 83L110 61H262Q276 40 286 42Q294 46 284 74Q282 90 262 88H112L20 109", OPFER, 2.5, HAUT)
b.kreis(272, 82, 11, "none", GRUEN, 4); b.pfeil((272, 128), (272, 98), farbe=GRUEN, w=4, spitze=9); b.haken(316, 30); b.fertig()
b = Bild("pf-rollstuhl", 420, 330)
b.linie((6, 96), (96, 96), (96, 146), (166, 146), (166, 196), (236, 196), (236, 246), (306, 246), (306, 296), (412, 296), w=4); b.pfad("M6 96H96V146H166V196H236V246H306V296H412V322H6Z", "none", 0, "#dfe5e3")
cx, cy = 184, 150; b.kreis(cx, cy, 42, "none", LINIE, 5); b.kreis(cx, cy, 5); [b.linie((cx, cy), polar(cx, cy, a, 40), farbe=GRAU, w=2) for a in range(0, 360, 45)]
b.linie((146, 72), (170, 132), (232, 112), (258, 150), w=6); b.linie((146, 72), (126, 66), w=7); b.kreis(248, 162, 8, "#fff", LINIE, 4)
b.person(178, 122, 112, kopf=104, arme=((-20, 20), None), beine=((16, -58), (14, -60)), farbe=OPFER, g=.92)
b.person(82, 42, 46, kopf=40, arme=(("zu", 128, 62, -1), None), beine=(("zu", 86, 92, 1), ("zu", 48, 92, 1)), g=.95)
b.person(326, 226, 112, kopf=112, arme=(("zu", 262, 150, 1), ("zu", 258, 138, 1)), beine=(("zu", 322, 292, -1), ("zu", 352, 292, -1)), g=1); b.pfeil((262, 36), (330, 84), w=6); b.fertig()
