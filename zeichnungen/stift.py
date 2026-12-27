"""Zeichenwerkzeug für die Bilder der Anleitungen. Erzeugt schlichte SVG-Dateien ohne Text, damit sie in jeder Sprache passen."""
import math, os

HELFER, OPFER, AKZENT, LINIE, GRAU, HELL = "#1d3f5c", "#c4551b", "#c22f2f", "#2b3a3f", "#8c9a9c", "#dfe5e3"
HOLZ, ERDE, WASSER, FEUER, GRUEN, STOFF = "#a9793f", "#b99b75", "#6fa8c9", "#e07a1f", "#5f8f4e", "#7f9fb5"
ZIEL = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "anleitungen", "bilder")

def f(x): return f"{x:.1f}".rstrip("0").rstrip(".")
def polar(x, y, a, l): return x + math.cos(math.radians(a)) * l, y - math.sin(math.radians(a)) * l

class Bild:
    def __init__(s, name, b=320, h=220, fest=False):
        s.name, s.b, s.h, s.t, s.fest = name, b, h, [], fest
    def roh(s, x): s.t.append(x)
    def linie(s, *p, farbe=LINIE, w=3, fuell="none", zu=False, strich=None, kappe="round"):
        d = "M" + "L".join(f"{f(x)} {f(y)}" for x, y in p) + ("Z" if zu else "")
        s.pfad(d, farbe, w, fuell, strich, kappe)
    def pfad(s, d, farbe=LINIE, w=3, fuell="none", strich=None, kappe="round"):
        s.t.append(f'<path d="{d}" fill="{fuell}" stroke="{farbe}" stroke-width="{f(w)}" stroke-linecap="{kappe}" stroke-linejoin="round"' + (f' stroke-dasharray="{strich}"' if strich else "") + "/>")
    def kreis(s, x, y, r, fuell=LINIE, farbe="none", w=0):
        s.t.append(f'<circle cx="{f(x)}" cy="{f(y)}" r="{f(r)}" fill="{fuell}" stroke="{farbe}" stroke-width="{f(w)}"/>')
    def oval(s, x, y, rx, ry, fuell=LINIE, farbe="none", w=0, dreh=0):
        s.t.append(f'<ellipse cx="{f(x)}" cy="{f(y)}" rx="{f(rx)}" ry="{f(ry)}" fill="{fuell}" stroke="{farbe}" stroke-width="{f(w)}"' + (f' transform="rotate({f(-dreh)} {f(x)} {f(y)})"' if dreh else "") + "/>")
    def kasten(s, x, y, b, h, fuell=HELL, farbe=LINIE, w=2.5, r=3, dreh=0):
        s.t.append(f'<rect x="{f(x)}" y="{f(y)}" width="{f(b)}" height="{f(h)}" rx="{f(r)}" fill="{fuell}" stroke="{farbe}" stroke-width="{f(w)}"' + (f' transform="rotate({f(-dreh)} {f(x+b/2)} {f(y+h/2)})"' if dreh else "") + "/>")
    def boden(s, y=None, x1=10, x2=None):
        y = y or s.h - 14
        s.linie((x1, y), (x2 or s.b - 10, y), farbe=GRAU, w=2.5)
    def text(s, x, y, t, g=17, farbe=LINIE, anker="middle", fett=True):
        s.t.append(f'<text x="{f(x)}" y="{f(y)}" font-family="system-ui,sans-serif" font-size="{g}" font-weight="{700 if fett else 400}" fill="{farbe}" text-anchor="{anker}">{t}</text>')
    def nr(s, x, y, n):
        s.kreis(x, y, 13, AKZENT); s.text(x, y + 6, n, 17, "#fff")
    def pfeil(s, *p, farbe=AKZENT, w=5, spitze=12, bogen=0):
        (x1, y1), (x2, y2) = p[-2], p[-1]
        if bogen:
            (xa, ya), (xb, yb) = p[0], p[-1]; mx, my = (xa + xb) / 2, (ya + yb) / 2; dx, dy = xb - xa, yb - ya
            cx, cy = mx + dy * bogen, my - dx * bogen; x1, y1 = cx, cy
        a = math.atan2(y2 - y1, x2 - x1); ex, ey = x2 - math.cos(a) * spitze * .8, y2 - math.sin(a) * spitze * .8
        if bogen: s.pfad(f"M{f(p[0][0])} {f(p[0][1])}Q{f(cx)} {f(cy)} {f(ex)} {f(ey)}", farbe, w)
        else: s.linie(*p[:-1], (ex, ey), farbe=farbe, w=w)
        q = [(x2, y2)] + [(x2 - math.cos(a + d) * spitze * 1.35, y2 - math.sin(a + d) * spitze * 1.35) for d in (.48, -.48)]
        s.linie(*q, farbe=farbe, w=1.5, fuell=farbe, zu=True)
    def haken(s, x, y, g=1): s.linie((x - 9*g, y), (x - 2*g, y + 8*g), (x + 11*g, y - 10*g), farbe=GRUEN, w=6*g)
    def kreuz(s, x, y, g=1):
        s.linie((x - 9*g, y - 9*g), (x + 9*g, y + 9*g), farbe=AKZENT, w=6*g); s.linie((x + 9*g, y - 9*g), (x - 9*g, y + 9*g), farbe=AKZENT, w=6*g)
    def flamme(s, x, y, g=1):
        s.pfad(f"M{f(x)} {f(y)}c{f(-18*g)} 0 {f(-20*g)} {f(-20*g)} {f(-8*g)} {f(-32*g)}c{f(1*g)} {f(8*g)} {f(5*g)} {f(9*g)} {f(7*g)} {f(9*g)}c{f(-2*g)} {f(-12*g)} {f(3*g)} {f(-20*g)} {f(8*g)} {f(-25*g)}c{f(0)} {f(12*g)} {f(13*g)} {f(18*g)} {f(13*g)} {f(32*g)}c0 {f(10*g)} {f(-8*g)} {f(16*g)} {f(-20*g)} {f(16*g)}z", "none", 0, FEUER)
        s.pfad(f"M{f(x)} {f(y)}c{f(-8*g)} 0 {f(-10*g)} {f(-10*g)} {f(-3*g)} {f(-18*g)}c{f(9*g)} {f(6*g)} {f(12*g)} {f(18*g)} {f(3*g)} {f(18*g)}z", "none", 0, "#f6c453")
    def person(s, x, y, rumpf=90, kopf=None, arme=((-60, -60), (-120, -120)), beine=((-80, -90), (-100, -90)), farbe=HELFER, g=1, hinten=1, blick=None, halo=True, nurkopf=False):
        """x,y = Hüfte. Winkel in Grad, 90 = nach oben. Glied: (Winkel, Winkel) oder ("zu", x, y, ±1) für ein Ziel. Glied 0 liegt vorn, Glied 1 hinten."""
        w = 13 * g; kopf = rumpf if kopf is None else kopf
        nx, ny = polar(x, y, rumpf, 50 * g); kx, ky = polar(nx, ny, kopf, 19 * g); sx, sy = polar(x, y, rumpf, 44 * g)
        def glied(q, bx, by, a, b):
            if q[0] != "zu":
                m = polar(bx, by, q[0], a * g); return m, polar(*m, q[1], b * g)
            _, zx, zy, r = q; dx, dy = zx - bx, zy - by; d = max(1e-3, min(math.hypot(dx, dy), (a + b) * g * .999)); w0 = math.atan2(dy, dx)
            c = max(-1, min(1, (d*d + (a*g)**2 - (b*g)**2) / (2 * d * a * g))); t = w0 + r * math.acos(c)
            m = bx + math.cos(t) * a * g, by + math.sin(t) * a * g; return m, (bx + math.cos(w0) * d, by + math.sin(w0) * d)
        def zug(p, fa, dick):
            if halo: s.linie(*p, farbe="#fff", w=dick + 4 * g)
            s.linie(*p, farbe=fa, w=dick)
        hell = {HELFER: "#6f8aa0", OPFER: "#de9b74"}.get(farbe, farbe) if hinten else farbe
        A = [glied(q, sx, sy, 27, 26) if q else None for q in arme]; B = [glied(q, x, y, 36, 36) if q else None for q in beine]
        if A[1]: zug([(sx, sy), *A[1]], hell, w * .78)
        if B[1]: zug([(x, y), *B[1]], hell, w)
        zug([(x, y), polar(x, y, rumpf, 43 * g)], farbe, w * 1.5)
        if B[0]: zug([(x, y), *B[0]], farbe, w)
        if halo: s.kreis(kx, ky, 14 * g, "#fff")
        s.kreis(kx, ky, 12 * g, farbe)
        if blick is not None:
            q = polar(kx, ky, blick, 14.5 * g); s.kreis(*q, 3 * g, farbe)
        if A[0]: zug([(sx, sy), *A[0]], farbe, w * .78)
        return dict(kopf=(kx, ky), hals=(nx, ny), schulter=(sx, sy), hand=A[0] and A[0][1], hand2=A[1] and A[1][1], fuss=B[0] and B[0][1], fuss2=B[1] and B[1][1], knie=B[0] and B[0][0], knie2=B[1] and B[1][0])
    def seil(s, punkte, farbe="#d8a04a", w=11, teile=14):
        """Seil als glatte Kurve durch (x, y, höhe). Größere Höhe liegt oben."""
        p = [punkte[0]] + list(punkte) + [punkte[-1]]; q = []
        for i in range(1, len(p) - 2):
            for k in range(teile):
                t = k / teile
                q.append(tuple(.5 * ((2 * p[i][c]) + (-p[i-1][c] + p[i+1][c]) * t + (2*p[i-1][c] - 5*p[i][c] + 4*p[i+1][c] - p[i+2][c]) * t*t + (-p[i-1][c] + 3*p[i][c] - 3*p[i+1][c] + p[i+2][c]) * t**3) for c in range(3)))
        q.append(tuple(map(float, punkte[-1])))
        return [(q[i:i+3], farbe, w, q[max(0, i-1):i+4]) for i in range(0, len(q) - 1, 2)]
    def seile(s, *alle):
        st = sorted((x for a in alle for x in a), key=lambda x: sum(p[2] for p in x[0]) / len(x[0]))
        # Gleiche Höhe zusammen zeichnen: erst der dunkle Rand, dann die Farbe, damit keine Nähte entstehen.
        n = 0
        while n < len(st):
            h0 = sum(p[2] for p in st[n][0]) / len(st[n][0]); m = n
            while m < len(st) and sum(p[2] for p in st[m][0]) / len(st[m][0]) - h0 < .3: m += 1
            for _, fa, w, q in st[n:m]: s.linie(*[(a, b) for a, b, _ in q], farbe="#4a3517", w=w + 4, kappe="butt")
            for _, fa, w, q in st[n:m]: s.linie(*[(a, b) for a, b, _ in q], farbe=fa, w=w)
            n = m
    def fertig(s):
        os.makedirs(ZIEL, exist_ok=True)
        with open(os.path.join(ZIEL, s.name + ".svg"), "w") as d:
            d.write(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {s.b} {s.h}" width="{s.b}" height="{s.h}"' + (' data-fest="1"' if s.fest else "") + ">" + "".join(s.t) + "</svg>\n")
