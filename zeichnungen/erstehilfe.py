from stift import *

def liegt(b, y=180, x=165, kopf=None, farbe=OPFER, arm=(-4, 0), **k):
    """Seitenansicht: Person auf dem Rücken, Kopf links."""
    return b.person(x, y, 180, kopf=kopf, arme=(arm, None), beine=((0, 0), None), farbe=farbe, blick=k.pop("blick", 90), **k)
def oben(b, x=170, y=130, arme=((-90, 180), (90, 0)), beine=((-6, 0), (6, 0)), kopf=180, farbe=OPFER, **k):
    """Blick von oben: Person auf dem Rücken, Kopf links, Helfer steht unten."""
    return b.person(x, y, 180, kopf=kopf, arme=arme, beine=beine, farbe=farbe, hinten=0, **k)

b = Bild("eh-ansprechen"); b.boden(190); liegt(b)
b.person(170, 145, 125, kopf=150, arme=(("zu", 125, 165, 1), None), beine=((-85, 0), (-75, 0)), blick=230)
b.pfad("M62 62q-24 -2 -24 18q0 15 13 18l-3 15l17 -14q28 0 28 -19q0 -20 -31 -18z", LINIE, 2.5, "#fff"); b.text(66, 92, "?", 24, AKZENT); b.fertig()

b = Bild("eh-atmung"); b.boden(190); liegt(b, kopf=212, blick=122)
b.person(150, 118, 158, kopf=205, arme=(("zu", 82, 170, 1), ("zu", 101, 176, 1)), beine=((-92, 0), (-75, 0)), blick=262)
b.pfad("M66 156q-10 -8 0 -16q8 -8 0 -16", WASSER, 4); b.fertig()

b = Bild("eh-seitenlage-1"); b.nr(24, 26, 1); oben(b, arme=((-90, 180), (12, 0))); b.pfeil((172, 196), (100, 196), bogen=-.15); b.fertig()
b = Bild("eh-seitenlage-2"); b.nr(24, 26, 2); oben(b, arme=((-90, 180), None)); b.person(170, 130, 180, arme=(("zu", 99, 147, -1), None), beine=(None, None), farbe=OPFER, hinten=0); b.pfeil((178, 92), (104, 92), bogen=.2); b.fertig()
b = Bild("eh-seitenlage-3"); b.nr(24, 26, 3); oben(b, arme=((-90, 180), None), beine=((0, 0), (62, -62))); b.person(170, 130, 180, arme=(("zu", 99, 147, -1), None), beine=(None, None), farbe=OPFER, hinten=0); b.kreis(188, 96, 9, "none", AKZENT, 4); b.pfeil((192, 78), (212, 178), bogen=-.35); b.fertig()
b = Bild("eh-seitenlage-4"); b.nr(24, 26, 4); b.boden(190)
b.person(180, 168, 184, kopf=206, arme=((-160, 182), None), beine=((-28, -8), (4, 2)), farbe=OPFER, blick=250); b.pfad("M100 188q-14 2 -24 -2", WASSER, 4)
b.pfeil((66, 128), (52, 160), bogen=.25); b.fertig()

b = Bild("eh-druckmassage"); b.boden(190); liegt(b)
p = b.person(172, 146, 128, kopf=140, arme=(("zu", 144, 166, 1), ("zu", 144, 166, 1)), beine=((-80, 0), (-68, 0)), blick=238)
b.pfeil((120, 112), (120, 146), w=6); b.pfeil((106, 146), (106, 112), w=4, spitze=9, farbe=GRAU); b.text(270, 100, "30 ×", 26); b.fertig()

b = Bild("eh-druckpunkt", 260, 230, fest=True)
b.pfad("M60 230V120q0 -34 40 -40q16 -4 16 -20h28q0 16 16 20q40 6 40 40V230", OPFER, 3, "#f3d8c8"); b.kreis(130, 36, 30, "#f3d8c8", OPFER, 3)
b.pfad("M130 96v78M130 100q-34 0 -44 22M130 100q34 0 44 22M130 120q-32 4 -42 24M130 120q32 4 42 24M130 142q-28 4 -36 24M130 142q28 4 36 24", "#c99a80", 5)
b.oval(130, 150, 17, 21, "#fff", AKZENT, 4); b.linie((130, 139), (130, 161), farbe=AKZENT, w=4); b.linie((120, 150), (140, 150), farbe=AKZENT, w=4)
b.kreis(100, 128, 3.5, OPFER); b.kreis(160, 128, 3.5, OPFER); b.fertig()

b = Bild("eh-beatmung"); b.boden(190); liegt(b, kopf=212, blick=122)
b.person(140, 122, 168, kopf=236, arme=(("zu", 100, 176, 1), ("zu", 80, 166, 1)), beine=((-92, 0), (-75, 0)), blick=236)
b.text(270, 100, "2 ×", 26); b.fertig()

b = Bild("eh-aed", 260, 230, fest=True)
b.pfad("M60 230V120q0 -34 40 -40q16 -4 16 -20h28q0 16 16 20q40 6 40 40V230", OPFER, 3, "#f3d8c8"); b.kreis(130, 36, 30, "#f3d8c8", OPFER, 3)
b.kasten(80, 98, 30, 40, "#fff", LINIE, 3, 6); b.kasten(168, 158, 30, 40, "#fff", LINIE, 3, 6)
for x, y in ((95, 118), (183, 178)): b.linie((x + 4, y - 11), (x - 5, y + 1), (x + 4, y + 1), (x - 4, y + 12), farbe=FEUER, w=3.5)
b.kreis(108, 146, 3.5, OPFER); b.kreis(156, 146, 3.5, OPFER); b.pfad("M80 118C10 118 10 210 30 214M198 178C246 178 246 214 236 220", LINIE, 3); b.fertig()

b = Bild("eh-verschlucken-1"); b.boden(206); b.nr(24, 26, 1)
b.person(150, 128, 32, kopf=10, arme=((-80, -60), None), beine=((-85, -95), (-100, -95)), farbe=OPFER, blick=-40)
b.person(98, 126, 78, arme=(("zu", 176, 92, 1), ("zu", 176, 116, -1)), beine=((-75, -100), (-110, -95)), blick=0)
b.pfeil((156, 50), (178, 82), w=6); b.fertig()
b = Bild("eh-verschlucken-2"); b.boden(206); b.nr(24, 26, 2)
b.person(152, 126, 62, kopf=45, arme=((-60, -50), None), beine=((-85, -95), (-100, -95)), farbe=OPFER, blick=-20)
b.person(122, 128, 78, kopf=70, arme=(("zu", 176, 104, -1), None), beine=((-75, -100), (-110, -95)), blick=-10)
b.pfeil((214, 110), (188, 88), w=6); b.fertig()
b = Bild("eh-verschlucken-saeugling"); b.boden(206)
b.person(80, 150, 88, kopf=70, arme=(None, None), beine=((-8, -88), (-20, -88)), blick=-20); b.kasten(40, 152, 52, 50, HELL)
b.person(150, 130, -22, kopf=-28, arme=((-100, -90), None), beine=((165, 175), None), farbe=OPFER, g=.55, blick=-100)
b.person(80, 150, 88, kopf=70, arme=(("zu", 128, 122, 1), None), beine=(None, None), blick=-20)
b.pfeil((150, 82), (160, 116), w=5); b.fertig()

def arm(b, y=120): b.pfad(f"M0 {y-26}L196 {y-20}Q214 {y-20} 226 {y-22}L286 {y-20}q12 2 0 9l-26 2M196 {y+20}Q222 {y+26} 246 {y+18}L290 {y+12}q12 -4 2 -11l-22 -2M0 {y+28}L196 {y+20}", OPFER, 3, "none"); b.roh(f'<path d="M0 {y-26}L196 {y-20}L226 {y-22}L286 {y-20}L290 {y+12}L246 {y+18}L196 {y+20}L0 {y+28}Z" fill="#f3d8c8" opacity=".9"/>')
def binde(b, x, y, n, ab=0):
    for i in range(n): b.kasten(x + i * 15 - 8, y - 32, 20, 66, "#fff", GRAU, 2, 5, dreh=-5 + (i % 2) * 10)
b = Bild("eh-druckverband-1", 300, 200, fest=True); arm(b, 110); b.oval(110, 106, 20, 9, AKZENT); b.pfad("M124 112q4 20 -2 40", AKZENT, 5); b.kasten(84, 88, 52, 38, "#fff", GRAU, 2.5, 4); b.oval(110, 107, 9, 5, "#e39a9a"); b.pfeil((110, 36), (110, 80), w=6); b.nr(24, 24, 1); b.fertig()
b = Bild("eh-druckverband-2", 300, 200, fest=True); arm(b, 110); binde(b, 80, 110, 5); b.pfeil((160, 40), (60, 40), bogen=.25); b.nr(24, 24, 2); b.fertig()
b = Bild("eh-druckverband-3", 300, 200, fest=True); arm(b, 110); binde(b, 80, 110, 5); b.kasten(88, 54, 46, 28, "#fff", LINIE, 3, 8); b.linie((111, 58), (111, 78), farbe=GRAU, w=2.5); b.pfeil((111, 16), (111, 48), w=6); b.nr(24, 24, 3); b.fertig()
b = Bild("eh-druckverband-4", 300, 200, fest=True); arm(b, 110); b.kasten(86, 62, 50, 24, "#fff", GRAU, 2.5, 9); binde(b, 74, 106, 6); b.pfad("M74 78Q111 52 150 78", GRAU, 3); b.linie((86, 96), (140, 124), farbe="#e8c79b", w=9); b.nr(24, 24, 4); b.haken(270, 34); b.fertig()

b = Bild("eh-tourniquet", 300, 200, fest=True); arm(b, 110); b.oval(160, 108, 24, 11, AKZENT); b.kasten(78, 78, 24, 66, "#444", LINIE, 2, 4); b.linie((62, 92), (120, 74), farbe=LINIE, w=8); b.pfeil((52, 66), (118, 48), bogen=.45, w=4)
b.linie((104, 166), (136, 166), farbe=LINIE, w=2.5); b.linie((104, 160), (104, 172), farbe=LINIE, w=2.5); b.linie((136, 160), (136, 172), farbe=LINIE, w=2.5); b.text(120, 190, "5–7 cm", 15); b.fertig()

b = Bild("eh-schocklage"); b.boden(190); b.person(165, 180, 180, arme=((-4, 0), None), beine=((22, 0), None), farbe=OPFER, blick=90); b.kasten(204, 166, 54, 22, HOLZ, LINIE, 2.5, 4)
b.pfad("M74 172Q110 142 170 158T268 144", STOFF, 5); b.linie((282, 146), (282, 188), farbe=LINIE, w=2.5); b.linie((276, 146), (288, 146), w=2.5); b.linie((276, 188), (288, 188), w=2.5); b.text(292, 136, "20 cm", 14); b.fertig()
b = Bild("eh-sitzen"); b.boden(190); b.linie((78, 74), (112, 186), farbe=HOLZ, w=9); b.person(138, 178, 112, arme=((-60, -10), None), beine=((38, -42), None), farbe=OPFER, blick=30); b.fertig()
b = Bild("eh-bauch"); b.boden(190); b.person(165, 180, 180, arme=((10, 20), None), beine=((52, -52), None), farbe=OPFER, blick=90); b.oval(186, 172, 20, 14, STOFF, LINIE, 2.5); b.kasten(76, 176, 36, 12, STOFF, LINIE, 2, 6); b.fertig()

def kopf(b, x, y, g=1, farbe=OPFER): b.pfad(f"M{x-44*g} {y+96*g}V{y+62*g}Q{x-66*g} {y+40*g} {x-62*g} {y}Q{x-58*g} {y-58*g} {x} {y-60*g}Q{x+58*g} {y-58*g} {x+62*g} {y}Q{x+66*g} {y+40*g} {x+44*g} {y+62*g}V{y+96*g}", farbe, 3, "#f3d8c8")
b = Bild("eh-schlaganfall", 470, 200)
kopf(b, 74, 78, .85); b.kreis(52, 68, 5); b.linie((88, 72), (102, 72), w=4); b.pfad("M50 104q20 8 32 0q10 -2 18 14", AKZENT, 5)
b.person(212, 118, 90, arme=((14, 14), (194, 220)), beine=((-80, -90), (-100, -90)), farbe=OPFER, hinten=0); b.pfeil((160, 88), (152, 122), w=5)
b.pfad("M304 46q-36 -2 -36 34t22 32l-4 26l28 -24q56 2 56 -34t-66 -34z", LINIE, 3, "#fff"); b.pfad("M286 74q8 -14 14 0t14 0t10 6M288 94q10 -8 16 0", AKZENT, 5); b.text(420, 88, "112", 28, AKZENT); b.fertig()

b = Bild("eh-armtuch", 240, 220); b.pfad("M52 220V126q0 -28 34 -34q18 -4 18 -20h32q0 16 18 20q34 6 34 34v94", OPFER, 3, "#f3d8c8"); b.kreis(120, 44, 32, "#f3d8c8", OPFER, 3)
b.linie((66, 124), (72, 172), (152, 156), farbe=OPFER, w=20); b.pfad("M92 86L58 184Q110 208 164 164L144 86L128 140Z", LINIE, 2.5, STOFF); b.linie((152, 156), (172, 150), farbe="#f3d8c8", w=13); b.kreis(92, 84, 7, STOFF, LINIE, 2.5); b.fertig()

b = Bild("eh-nasenbluten", 260, 220); b.boden(208); b.kasten(60, 150, 56, 56, HELL); p = b.person(90, 142, 66, kopf=30, arme=(None, ("zu", 146, 97, -1)), beine=((-5, -88), None), farbe=OPFER, blick=-30); b.pfad("M150 108v34", AKZENT, 4, strich="4 7"); b.fertig()

b = Bild("eh-fremdkoerper", 300, 190, fest=True); arm(b, 110); b.linie((118, 112), (142, 22), farbe="#667", w=8); b.oval(98, 100, 22, 15, "#fff", GRAU, 2.5, 20); b.oval(146, 104, 22, 15, "#fff", GRAU, 2.5, -20); b.pfad("M60 84Q74 112 66 138M178 88Q168 112 176 132", GRAU, 12); b.pfad("M60 84Q74 112 66 138M178 88Q168 112 176 132", "#fff", 8); b.kreuz(196, 36); b.pfeil((148, 40), (156, 12), w=5); b.fertig()

b = Bild("eh-verbrennung", 280, 200, fest=True); arm(b, 140); b.oval(180, 136, 30, 12, "#e58a7a"); b.kasten(150, 8, 52, 18, HELL); b.kasten(166, 24, 20, 14, HELL)
for x in (169, 176, 183): b.linie((x, 42), (x, 122), farbe=WASSER, w=4)
b.pfad("M140 128q-14 10 -20 34M214 128q14 10 20 34", WASSER, 4); b.kreis(62, 48, 32, "#fff", LINIE, 3); b.linie((62, 48), (62, 26), w=4); b.roh(f'<path d="M62 48V16A32 32 0 0 1 89 64Z" fill="{AKZENT}" opacity=".35"/>'); b.linie((62, 48), (78, 57), w=4); b.text(62, 104, "20 min", 17); b.fertig()

b = Bild("eh-zecke", 280, 190, fest=True); b.pfad("M0 140Q70 128 140 138T280 136V190H0Z", OPFER, 3, "#f3d8c8"); b.oval(140, 112, 24, 17, "#5b3a2a"); b.linie((140, 126), (140, 142), farbe="#5b3a2a", w=6)
for d in (-1, 1):
    for i in range(3): b.pfad(f"M{140+d*16} {118-i*7}q{d*14} {-6-i*2} {d*20} {8-i*6}", "#5b3a2a", 3)
b.linie((40, 40), (132, 132), farbe="#7a8890", w=7); b.linie((62, 16), (148, 132), farbe="#7a8890", w=7); b.pfeil((190, 96), (190, 34), w=6); b.fertig()

b = Bild("eh-waerme"); b.boden(190); b.kasten(40, 184, 240, 8, STOFF, LINIE, 2, 4); b.person(165, 172, 180, arme=((0, 0), None), beine=((0, 0), None), farbe=OPFER, blick=90)
b.pfad("M112 184Q108 154 132 152H240Q258 152 256 184Z", "#b98d1e", 3, "#f0cf6a"); b.pfad("M120 160q10 8 20 0t20 0t20 0t20 0t20 0", "#b98d1e", 2.5); b.pfad("M270 66q-14 8 -4 18t-4 18M292 66q-14 8 -4 18t-4 18", WASSER, 4); b.kreuz(279, 126, .8); b.fertig()

b = Bild("eh-ablauf", 460, 150)
b.kreis(60, 66, 44, "#fff", LINIE, 3); b.pfad("M60 40l28 50h-56z", AKZENT, 6, "#fff"); b.linie((60, 58), (60, 72), w=5); b.kreis(60, 81, 3)
b.kreis(174, 66, 44, "#fff", LINIE, 3); b.pfad("M144 66q30 -30 60 0q-30 30 -60 0z", LINIE, 4); b.kreis(174, 66, 9)
b.kreis(288, 66, 44, "#fff", LINIE, 3); b.text(288, 76, "112", 28, AKZENT)
b.kreis(402, 66, 44, "#fff", LINIE, 3); b.kasten(393, 40, 18, 52, AKZENT, "none", 0, 3); b.kasten(376, 57, 52, 18, AKZENT, "none", 0, 3)
for i, x in enumerate((60, 174, 288, 402)): b.text(x, 138, i + 1, 20)
for x in (106, 220, 334): b.pfeil((x, 66), (x + 22, 66), w=4, spitze=9)
b.fertig()
