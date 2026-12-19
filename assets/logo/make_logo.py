"""Builds the Aurora Media Server logo (option B, "Editorial") as SVG paths.

Letters come from Bitstream Charter (AURORA) and Inter Medium (MEDIA SERVER), turned
into outlines so the logo looks identical everywhere, with no font needed.
Writes SVG files into the output folder given as the first argument.
"""
import os
import sys

from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
from fontTools.pens.boundsPen import BoundsPen
from fontTools.t1Lib import T1Font
from fontTools.ttLib import TTFont

OUT = sys.argv[1]
os.makedirs(OUT, exist_ok=True)

charter = T1Font('/usr/share/fonts/X11/Type1/c0648bt_.pfb')
cgs = charter.getGlyphSet()
inter = TTFont('/usr/share/fonts/opentype/inter/Inter-Medium.otf')
igs = inter.getGlyphSet()
icmap = inter.getBestCmap()
IUPM = inter['head'].unitsPerEm


def run(text, gs, names, upm, size, spacing, x, baseline):
    """Lays out text as one path. Returns (path d, ink left, ink right)."""
    pen = SVGPathPen(None)
    s = size / upm
    cx = x
    left = right = None
    for ch in text:
        if ch == ' ':
            cx += size * 0.28 + spacing
            continue
        g = gs[names(ch)]
        tp = TransformPen(pen, (s, 0, 0, -s, cx, baseline))
        g.draw(tp)
        bp = BoundsPen(gs)
        g.draw(bp)
        if bp.bounds:
            l, r = cx + bp.bounds[0] * s, cx + bp.bounds[2] * s
            left = l if left is None else min(left, l)
            right = r if right is None else max(right, r)
        cx += g.width * s + spacing
    return pen.getCommands(), left, right


def centred(text, gs, names, upm, size, spacing, centre, baseline):
    _, l, r = run(text, gs, names, upm, size, spacing, 0, baseline)
    return run(text, gs, names, upm, size, spacing, centre - (l + r) / 2, baseline)


cname = lambda ch: ch
iname = lambda ch: icmap[ord(ch)]

GRAD = ('<linearGradient id="{id}" x1="0" y1="0" x2="1" y2="0" gradientUnits="objectBoundingBox">'
        '<stop offset="0" stop-color="#5eead4"/><stop offset=".55" stop-color="#7aa8ff"/><stop offset="1" stop-color="#8b7bff"/></linearGradient>')
GLOW = ('<radialGradient id="{id}a" cx=".18" cy="0" r=".9"><stop offset="0" stop-color="#5eead4" stop-opacity=".16"/><stop offset="1" stop-color="#5eead4" stop-opacity="0"/></radialGradient>'
        '<radialGradient id="{id}b" cx="1" cy="1" r=".9"><stop offset="0" stop-color="#8b7bff" stop-opacity=".22"/><stop offset="1" stop-color="#8b7bff" stop-opacity="0"/></radialGradient>')

# ---- wordmark: AURORA, a gradient rule each side, MEDIA SERVER ----
W, H = 560, 120
word, wl, wr = centred('AURORA', cgs, cname, 1000, 70, 10, W / 2, 70)
sub, sl, sr = centred('MEDIA SERVER', igs, iname, IUPM, 14, 7, W / 2, 99)


def wordmark(fg='#ffffff', sub_fill='#5eead4', gid='awg', bg=None):
    gap = 18
    lines = (f'<rect x="{wl:.1f}" y="93" width="{sl - gap - wl:.1f}" height="2" rx="1" fill="url(#{gid})"/>'
             f'<rect x="{sr + gap:.1f}" y="93" width="{wr - sr - gap:.1f}" height="2" rx="1" fill="url(#{gid})"/>')
    back = ''
    if bg:
        back = (f'<rect width="{W}" height="{H}" fill="{bg}"/>')  # not used
    vb = f'{wl - 1:.1f} 21 {wr - wl + 2:.1f} 80'  # trimmed to the ink
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="{vb}" role="img" aria-label="Aurora Media Server">'
            f'<defs>{GRAD.format(id=gid)}</defs>{back}'
            f'<path d="{word}" fill="{fg}"/>{lines}<path d="{sub}" fill="{sub_fill}"/></svg>')


# ---- monogram: the A over a gradient bar ----
def mono_paths(box=150):
    a, al, ar = centred('A', cgs, cname, 1000, 96 * box / 150, 0, box / 2, 104 * box / 150)
    bw, bh = 70 * box / 150, 4 * box / 150
    bar = f'<rect x="{(box - bw) / 2:.2f}" y="{118 * box / 150:.2f}" width="{bw:.2f}" height="{bh:.2f}" rx="{bh / 2:.2f}" fill="url(#amg)"/>'
    return f'<path d="{a}" fill="#fff"/>' + bar


def monogram_mark():
    # transparent, for dark backgrounds (menus, splash): viewBox trimmed to the ink
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="30 30 90 96" role="img" aria-label="Aurora">'
            f'<defs>{GRAD.format(id="amg")}</defs>{mono_paths()}</svg>')


def monogram_tile(radius=34, size=150):
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {size} {size}" role="img" aria-label="Aurora">'
            f'<defs>{GRAD.format(id="amg")}{GLOW.format(id="atg")}</defs>'
            f'<rect width="{size}" height="{size}" rx="{radius}" fill="#0b0d14"/>'
            f'<rect width="{size}" height="{size}" rx="{radius}" fill="url(#atga)"/><rect width="{size}" height="{size}" rx="{radius}" fill="url(#atgb)"/>'
            f'{mono_paths(size)}</svg>')


files = {
    'aurora-wordmark.svg': wordmark(),
    'aurora-wordmark-ink.svg': wordmark(fg='#0b0d14', sub_fill='#0f766e', gid='awi'),
    'aurora-monogram.svg': monogram_mark(),
    'aurora-icon.svg': monogram_tile(),
    'aurora-icon-square.svg': monogram_tile(radius=0),
}
for name, svg in files.items():
    with open(os.path.join(OUT, name), 'w') as f:
        f.write(svg + '\n')
print('wordmark ink', round(wl, 1), round(wr, 1), 'sub', round(sl, 1), round(sr, 1))
