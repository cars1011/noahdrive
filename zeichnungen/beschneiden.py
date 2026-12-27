"""Schneidet alle Bilder auf ihren Inhalt zu. Braucht Chrome und Playwright, läuft nur beim Zeichnen."""
import glob, os, re
from playwright.sync_api import sync_playwright
D = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "anleitungen", "bilder", "")
with sync_playwright() as p:
    b = p.chromium.launch(executable_path="/usr/bin/google-chrome"); c = b.new_page()
    for x in sorted(glob.glob(D + "*.svg")):
        t = open(x).read(); c.set_content(t)
        q = c.evaluate("""() => { let a=1e9,b=1e9,c=-1e9,d=-1e9; const s=document.querySelector('svg'), v=s.viewBox.baseVal, m=s.getScreenCTM().inverse();
          for (const e of s.children) { const r=e.getBBox({stroke:true}), w=e.tagName==='text'?0:(+e.getAttribute('stroke-width')||0)/2, t=e.getCTM(), pts=[[r.x-w,r.y-w],[r.x+r.width+w,r.y-w],[r.x-w,r.y+r.height+w],[r.x+r.width+w,r.y+r.height+w]];
            const u=s.getCTM().inverse().multiply(t); for (const [px,py] of pts) { const X=u.a*px+u.c*py+u.e, Y=u.b*px+u.d*py+u.f; a=Math.min(a,X); b=Math.min(b,Y); c=Math.max(c,X); d=Math.max(d,Y); } }
          a-=8; b-=8; c+=8; d+=8; if (s.dataset.fest) [a,b,c,d]=[v.x,v.y,v.x+v.width,v.y+v.height]; return [a,b,c-a,d-b].map(Math.round) }""")
        open(x, "w").write(re.sub(r'viewBox="[^"]+" width="[^"]+" height="[^"]+"', f'viewBox="{q[0]} {q[1]} {q[2]} {q[3]}" width="{q[2]}" height="{q[3]}"', t, count=1))
    b.close()
