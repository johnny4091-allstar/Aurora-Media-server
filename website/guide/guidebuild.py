"""Builds the Aurora Guide (website/public/guide/) from the articles in website/guide/articles.

Each article is a Markdown file with a short header:

    ---
    title: Add your first library
    category: start
    order: 4
    minutes: 3
    platforms: Windows and Linux
    summary: One sentence that shows in search and on the guide's front page.
    related: add-people, naming-files
    numbered: no          (optional: headings are numbered steps unless this says no)
    ---

The text understands a small part of Markdown, plus three things of its own:

    ## Heading             a step (numbered) or a section
    ![shot-id](Caption)   a picture from website/public/guide/img, with the arrows and numbers
                          recorded in img/shots.json drawn over it
    ::: tip               a box: before (Before you start), tip, note or warn; ends with :::
    - (1) Text            a list item with the same number as the one on the picture
    `Settings`            a button, menu item or key, as it is written on the screen
    [words](slug)         a link to another article ([words](slug#part) for a part of it)
"""
import html
import json
import os
import re

HERE = os.path.dirname(os.path.abspath(__file__))
UPDATED = "December 2026"
ISSUES = "https://github.com/johnny4091-allstar/Aurora-Media-server/issues"


def icon(d):
    return ('<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" '
            'stroke-linejoin="round" aria-hidden="true">' + d + "</svg>")


ICONS = {
    "start": icon('<path d="M5 12l5 5L20 7"/>'),
    "folder": icon('<path d="M3 6.5A1.5 1.5 0 0 1 4.5 5H9l2 2h8.5A1.5 1.5 0 0 1 21 8.5v9a1.5 1.5 0 0 1-1.5 1.5h-15A1.5 1.5 0 0 1 3 17.5z"/>'),
    "tv": icon('<rect x="3" y="5" width="18" height="12" rx="2"/><path d="M8 21h8M12 17v4"/>'),
    "live": icon('<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="3.5" fill="currentColor"/>'),
    "globe": icon('<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c3 3.2 3 14.8 0 18M12 3c-3 3.2-3 14.8 0 18"/>'),
    "req": icon('<path d="M4 4h16v12H8l-4 4z"/><path d="M8 9h8M8 12h5"/>'),
    "gear": icon('<circle cx="12" cy="12" r="3"/><path d="M12 2.5v3M12 18.5v3M4.2 4.2l2.1 2.1M17.7 17.7l2.1 2.1M2.5 12h3M18.5 12h3M4.2 19.8l2.1-2.1M17.7 6.3l2.1-2.1"/>'),
    "help": icon('<circle cx="12" cy="12" r="9"/><path d="M9.5 9a2.5 2.5 0 1 1 3.5 2.3c-.7.3-1 1-1 1.7M12 17h.01"/>'),
    "search": icon('<circle cx="11" cy="11" r="7"/><path d="M20 20l-3.5-3.5"/>'),
    "clock": icon('<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3.5 2"/>'),
    "device": icon('<rect x="3" y="4" width="18" height="12" rx="2"/><path d="M8 20h8"/>'),
    "bulb": icon('<path d="M9 18h6M10 21h4M12 3a6 6 0 0 0-3.5 10.9c.6.4 1 1.1 1 1.8V16h5v-.3c0-.7.4-1.4 1-1.8A6 6 0 0 0 12 3z"/>'),
    "warn": icon('<path d="M12 3 2 20h20z"/><path d="M12 9v5M12 17h.01"/>'),
    "list": icon('<path d="M8 6h13M8 12h13M8 18h13M3.5 6h.01M3.5 12h.01M3.5 18h.01"/>'),
    "arrow": icon('<path d="M5 12h14M13 6l6 6-6 6"/>'),
}

# The order and names of the guide's parts.
CATEGORIES = [
    ("start", "Getting started", "start", "Install Aurora, create your sign-in and add your first movies."),
    ("libraries", "Libraries & files", "folder", "Name and organise your files so Aurora finds everything."),
    ("watching", "Watching", "tv", "Phones, TVs, the remote, Chromecast and smart TVs."),
    ("live", "Live TV & recording", "live", "Add channels, read the guide and record programmes."),
    ("away", "Away from home", "globe", "Watch from anywhere, safely."),
    ("requests", "Aurora Requests", "req", "Let your household ask for new movies and series."),
    ("server", "Your server", "gear", "Settings, backups, updates and keeping it healthy."),
    ("trouble", "Troubleshooting", "help", "When something does not play, connect or look right."),
]
CAT = {c[0]: c for c in CATEGORIES}

START_HERE = [
    ("install-windows", "Install Aurora", "On Windows or Linux, in a few minutes."),
    ("add-a-library", "Add your first library", "Show Aurora where your films are."),
    ("add-people", "Add the people who watch", "Everyone gets their own sign-in."),
    ("android-app", "Watch on your TV", "Install the app, or cast from a browser."),
]
POPULAR = ["add-a-library", "naming-files", "tv-remote", "away-from-home", "no-sound"]


# ---------------------------------------------------------------- reading the articles
def read_articles():
    folder = os.path.join(HERE, "articles")
    arts = []
    for fn in sorted(os.listdir(folder)):
        if not fn.endswith(".md"):
            continue
        text = open(os.path.join(folder, fn), encoding="utf-8").read()
        m = re.match(r"---\n(.*?)\n---\n(.*)", text, re.S)
        if not m:
            raise SystemExit("guide: %s has no header" % fn)
        meta = {}
        for line in m.group(1).splitlines():
            k, _, v = line.partition(":")
            meta[k.strip()] = v.strip()
        for k in ("title", "category", "order", "summary"):
            if not meta.get(k):
                raise SystemExit("guide: %s has no %s" % (fn, k))
        if meta["category"] not in CAT:
            raise SystemExit("guide: %s has an unknown category %s" % (fn, meta["category"]))
        meta["slug"] = fn[:-3]
        meta["order"] = float(meta["order"])
        meta["body"] = m.group(2)
        meta["numbered"] = meta.get("numbered", "yes") != "no"
        meta["related"] = [r.strip() for r in meta.get("related", "").split(",") if r.strip()]
        arts.append(meta)
    cat_pos = {c[0]: i for i, c in enumerate(CATEGORIES)}
    arts.sort(key=lambda a: (cat_pos[a["category"]], a["order"], a["title"]))
    return arts


def slugify(t):
    return re.sub(r"[^a-z0-9]+", "-", t.lower()).strip("-")


# ---------------------------------------------------------------- pictures with arrows
def overlay(sid, shot):
    """An SVG drawn over a picture: a box round each marked button, its number, and a label with an arrow."""
    W, H = shot["w"], shot["h"]
    k = max(1.0, W / 820.0)  # big pictures are shown smaller, so draw their marks bigger
    pad, fs = 6 * k, 17 * k
    out = ['<svg viewBox="0 0 %d %d" aria-hidden="true" focusable="false"><defs>'
           '<marker id="ah-%s" viewBox="0 0 10 10" refX="6" refY="5" markerWidth="4.2" markerHeight="4.2" orient="auto-start-reverse">'
           '<path d="M0 0L10 5L0 10z" fill="#ffcf4a"/></marker>'
           '<filter id="sh-%s" x="-30%%" y="-30%%" width="160%%" height="160%%"><feDropShadow dx="0" dy="%.1f" stdDeviation="%.1f" '
           'flood-color="#000" flood-opacity=".75"/></filter></defs>' % (W, H, sid, sid, 2 * k, 3 * k)]
    font = 'font-family="Inter,Segoe UI,Roboto,sans-serif"'
    for m in shot["marks"]:
        x, y, w, h = m["box"]
        x0, y0, x1, y1 = x - pad, y - pad, x + w + pad, y + h + pad
        out.append('<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="%.1f" fill="none" stroke="#000" stroke-opacity=".45" stroke-width="%.1f"/>'
                   % (x0, y0, x1 - x0, y1 - y0, 10 * k, 8 * k))
        out.append('<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="%.1f" fill="#ffcf4a" fill-opacity=".10" stroke="#ffcf4a" stroke-width="%.1f"/>'
                   % (x0, y0, x1 - x0, y1 - y0, 10 * k, 3.5 * k))
        if m.get("label"):
            text = m["label"]
            tw, th = len(text) * fs * 0.56 + 30 * k, 38 * k
            gap = 58 * k
            cx, cy = (x0 + x1) / 2, (y0 + y1) / 2
            side = m.get("side") or "right"
            # turn round when there is no room on the side asked for
            if side == "right" and x1 + gap + tw > W - 8:
                side = "left" if x0 - gap - tw > 8 else "below"
            if side == "left" and x0 - gap - tw < 8:
                side = "right" if x1 + gap + tw < W - 8 else "below"
            if side == "below" and y1 + gap + th > H - 8:
                side = "above"
            if side == "above" and y0 - gap - th < 8:
                side = "below"
            if side == "right":
                px, py = x1 + gap, cy - th / 2
            elif side == "left":
                px, py = x0 - gap - tw, cy - th / 2
            elif side == "below":
                px, py = cx - tw / 2, y1 + gap
            else:
                px, py = cx - tw / 2, y0 - gap - th
            px = min(max(px, 8), W - tw - 8)
            py = min(max(py, 8), H - th - 8)
            # the arrow runs from the label to the nearest edge of the box
            if side == "right":
                a, b = (px, py + th / 2), (x1 + 3 * k, cy)
            elif side == "left":
                a, b = (px + tw, py + th / 2), (x0 - 3 * k, cy)
            elif side == "below":
                a, b = (px + tw / 2, py), (min(max(px + tw / 2, x0 + 12 * k), x1 - 12 * k), y1 + 3 * k)
            else:
                a, b = (px + tw / 2, py + th), (min(max(px + tw / 2, x0 + 12 * k), x1 - 12 * k), y0 - 3 * k)
            dx, dy = b[0] - a[0], b[1] - a[1]
            qx, qy = (a[0] + b[0]) / 2 - dy * 0.22, (a[1] + b[1]) / 2 + dx * 0.22
            d = "M%.1f %.1f Q%.1f %.1f %.1f %.1f" % (a[0], a[1], qx, qy, b[0], b[1])
            out.append('<path d="%s" fill="none" stroke="#000" stroke-opacity=".5" stroke-width="%.1f" stroke-linecap="round"/>' % (d, 8 * k))
            out.append('<path d="%s" fill="none" stroke="#ffcf4a" stroke-width="%.1f" stroke-linecap="round" marker-end="url(#ah-%s)"/>' % (d, 4 * k, sid))
            out.append('<g filter="url(#sh-%s)"><rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="%.1f" fill="#ffcf4a"/>'
                       '<text x="%.1f" y="%.1f" text-anchor="middle" %s font-weight="700" font-size="%.1f" fill="#14110a">%s</text></g>'
                       % (sid, px, py, tw, th, th / 2, px + tw / 2, py + th / 2 + fs * 0.36, font, fs, html.escape(text)))
        if m.get("n"):
            r = 15 * k
            bx = x0 if m.get("at") == "left" else x1
            bx, by = min(max(bx, r + 3), W - r - 3), min(max(y0, r + 3), H - r - 3)
            out.append('<g filter="url(#sh-%s)"><circle cx="%.1f" cy="%.1f" r="%.1f" fill="#ffcf4a"/>'
                       '<text x="%.1f" y="%.1f" text-anchor="middle" %s font-weight="800" font-size="%.1f" fill="#14110a">%d</text></g>'
                       % (sid, bx, by, r, bx, by + fs * 0.36, font, fs, m["n"]))
    out.append("</svg>")
    return "".join(out)


def figure(sid, caption, shots, uses):
    if sid not in shots:
        raise SystemExit("guide: there is no picture called %s (add it to guide/shots.json and run make-shots.sh)" % sid)
    shot = shots[sid]
    uses[sid] = uses.get(sid, 0) + 1
    fid = sid if uses[sid] == 1 else "%s-%d" % (sid, uses[sid])
    cap = inline(caption) if caption else ""
    alt = html.escape(re.sub(r"[`*]", "", caption or ""), quote=True)
    return ('<figure class="shot"><button class="zoom" type="button" aria-label="Show this picture bigger">'
            '<img src="img/%s.jpg" alt="%s" width="%d" height="%d" loading="lazy">%s</button>%s</figure>'
            % (sid, alt, shot["w"], shot["h"], overlay(fid, shot), "<figcaption>%s</figcaption>" % cap if cap else ""))


# ---------------------------------------------------------------- text
SLUGS = set()


def inline(t):
    t = html.escape(t, quote=False)
    keep = []

    def stash(s):
        keep.append(s)
        return "\x00%d\x00" % (len(keep) - 1)
    t = re.sub(r"`([^`]+)`", lambda m: stash('<kbd class="k">%s</kbd>' % m.group(1)), t)

    def link(m):
        words, to = m.group(1), m.group(2)
        if re.match(r"https?://", to):
            return stash('<a href="%s" rel="noopener">%s</a>' % (to, words))
        if to.startswith("/"):
            return stash('<a href="..%s">%s</a>' % (to, words))
        slug, _, part = to.partition("#")
        if slug and slug not in SLUGS:
            raise SystemExit("guide: a link goes to %s, which is not an article" % to)
        return stash('<a href="%s%s">%s</a>' % (slug + ".html" if slug else "", "#" + part if part else "", words))
    t = re.sub(r"\[([^\]]+)\]\(([^)\s]+)\)", link, t)
    t = re.sub(r"\*\*(.+?)\*\*", r"<b>\1</b>", t)
    t = re.sub(r"(?<![\w*])\*(?!\s)(.+?)(?<!\s)\*(?!\w)", r"<i>\1</i>", t)
    return re.sub(r"\x00(\d+)\x00", lambda m: keep[int(m.group(1))], t)


BOXES = {"before": ("Before you start", "list"), "tip": ("Tip", "bulb"), "note": ("Good to know", "bulb"), "warn": ("Careful", "warn")}


def blocks(lines, shots, uses):
    """Paragraphs, lists, tables, boxes, pictures and code, from a list of lines."""
    out, i = [], 0
    while i < len(lines):
        line = lines[i]
        s = line.strip()
        if not s:
            i += 1
            continue
        if s.startswith("```"):
            j = i + 1
            while j < len(lines) and not lines[j].strip().startswith("```"):
                j += 1
            out.append('<pre><code>%s</code></pre>' % html.escape("\n".join(lines[i + 1:j])))
            i = j + 1
            continue
        m = re.match(r":::\s*(\w+)\s*(.*)", s)
        if m:
            kind, title = m.group(1), m.group(2)
            if kind not in BOXES:
                raise SystemExit("guide: unknown box %s" % kind)
            j = i + 1
            while j < len(lines) and lines[j].strip() != ":::":
                j += 1
            head, ic = BOXES[kind]
            out.append('<div class="box %s">%s<div><b>%s</b>%s</div></div>'
                       % (kind, ICONS[ic], html.escape(title or head), blocks(lines[i + 1:j], shots, uses)))
            i = j + 1
            continue
        m = re.match(r"!\[([\w-]+)\](?:\((.*)\))?$", s)
        if m:
            out.append(figure(m.group(1), m.group(2) or "", shots, uses))
            i += 1
            continue
        if s.startswith("### "):
            out.append("<h3>%s</h3>" % inline(s[4:]))
            i += 1
            continue
        if s.startswith("|"):
            rows = []
            while i < len(lines) and lines[i].strip().startswith("|"):
                cells = [c.strip() for c in lines[i].strip().strip("|").split("|")]
                if not all(re.match(r"^:?-+:?$", c) for c in cells):
                    rows.append(cells)
                i += 1
            head = "".join("<th>%s</th>" % inline(c) for c in rows[0])
            body = "".join("<tr>%s</tr>" % "".join("<td>%s</td>" % inline(c) for c in r) for r in rows[1:])
            out.append('<div class="tbl"><table><thead><tr>%s</tr></thead><tbody>%s</tbody></table></div>' % (head, body))
            continue
        m = re.match(r"(-|\d+\.)\s+(.*)", s)
        if m:
            ordered = m.group(1) != "-"
            items = []
            while i < len(lines):
                m2 = re.match(r"\s*(-|\d+\.)\s+(.*)", lines[i])
                if m2 and (m2.group(1) != "-") == ordered:
                    items.append(m2.group(2))
                elif lines[i].startswith("  ") and lines[i].strip() and items:
                    items[-1] += " " + lines[i].strip()
                else:
                    break
                i += 1
            marked = all(re.match(r"\(\d+\)\s", it) for it in items)
            lis = []
            for it in items:
                n = re.match(r"\((\d+)\)\s+(.*)", it)
                lis.append('<li><span class="mk">%s</span><span>%s</span></li>' % (n.group(1), inline(n.group(2))) if n and marked else "<li>%s</li>" % inline(it))
            tag = "ol" if ordered and not marked else "ul"
            out.append('<%s%s>%s</%s>' % (tag, ' class="marks"' if marked else "", "".join(lis), tag))
            continue
        para = [s]
        i += 1
        while i < len(lines) and lines[i].strip() and not re.match(r"(\s*(-|\d+\.)\s|#|!\[|:::|```|\|)", lines[i].strip()):
            para.append(lines[i].strip())
            i += 1
        out.append("<p>%s</p>" % inline(" ".join(para)))
    return "".join(out)


def render(art, shots, uses):
    """The article's body: the introduction, then one section per heading. Returns (html, headings)."""
    parts = re.split(r"^## (.+)$", art["body"], flags=re.M)
    intro, rest = parts[0], parts[1:]
    heads, html_parts, n = [], [], 0
    intro_lines = intro.strip("\n").splitlines()
    # the first paragraph is the introduction, in larger type
    first = []
    while intro_lines and intro_lines[0].strip():
        first.append(intro_lines.pop(0).strip())
    if first:
        html_parts.append('<p class="intro">%s</p>' % inline(" ".join(first)))
    html_parts.append(blocks(intro_lines, shots, uses))
    for k in range(0, len(rest), 2):
        title, body = rest[k].strip(), rest[k + 1]
        sid = slugify(title)
        if art["numbered"]:
            n += 1
            h = '<h2><span class="n">%d</span>%s</h2>' % (n, inline(title))
            heads.append((sid, "%d. %s" % (n, re.sub(r"`", "", title))))
        else:
            h = "<h2>%s</h2>" % inline(title)
            heads.append((sid, re.sub(r"`", "", title)))
        html_parts.append('<section class="gs%s" id="%s">%s%s</section>' % ("" if art["numbered"] else " plain", sid, h, blocks(body.splitlines(), shots, uses)))
    return "".join(html_parts), heads


def plain(t):
    t = re.sub(r"!\[[^\]]*\](\([^)]*\))?", " ", t)
    t = re.sub(r"\[([^\]]+)\]\([^)]+\)", r"\1", t)
    t = re.sub(r"[`*#|>]|:::\s*\w*|\(\d+\)", " ", t)
    return re.sub(r"\s+", " ", t).strip()


# ---------------------------------------------------------------- pages
def search_box(big):
    return ('<div class="gsearch%s" role="search"><label>%s<span class="vh">Search the guide</span>'
            '<input type="search" placeholder="%s" autocomplete="off" spellcheck="false" data-gsearch>%s</label>'
            '<div class="gres" hidden></div></div>') % (
        " big" if big else "", ICONS["search"],
        "Search the guide, for example “subtitles”" if big else "Search the guide", "<kbd>/</kbd>" if big else "")


def sidebar(arts, cur):
    out = ['<nav class="gside" aria-label="Guide">', search_box(False), '<a class="ghome" href="./">%s Guide home</a>' % ICONS["arrow"]]
    for key, name, ic, _ in CATEGORIES:
        items = [a for a in arts if a["category"] == key]
        open_ = cur["category"] == key
        out.append('<details%s><summary>%s<span>%s</span></summary>' % (" open" if open_ else "", ICONS[ic], name))
        for a in items:
            on = a is cur
            out.append('<a href="%s.html"%s>%s</a>' % (a["slug"], ' class="on" aria-current="page"' if on else "", html.escape(a["title"])))
        out.append("</details>")
    out.append("</nav>")
    return "".join(out)


def build(page, OUT):
    arts = read_articles()
    SLUGS.update(a["slug"] for a in arts)
    for a in arts:
        for r in a["related"]:
            if r not in SLUGS:
                raise SystemExit("guide: %s is related to %s, which is not an article" % (a["slug"], r))
    for s, _, _ in START_HERE:
        if s not in SLUGS:
            raise SystemExit("guide: the start list names %s, which is not an article" % s)
    shots = json.load(open(os.path.join(OUT, "guide", "img", "shots.json")))
    head = '\n<link rel="stylesheet" href="guide.css">'
    js = '\n<script src="guide.js" defer></script>'
    index = []
    for i, a in enumerate(arts):
        uses = {}
        body, heads = render(a, shots, uses)
        cat = CAT[a["category"]]
        prev, nxt = arts[i - 1] if i else None, arts[i + 1] if i + 1 < len(arts) else None
        meta = ['<span>%s %s min</span>' % (ICONS["clock"], a.get("minutes", "2"))]
        if a.get("platforms"):
            meta.append('<span>%s %s</span>' % (ICONS["device"], html.escape(a["platforms"])))
        meta.append("<span>Updated %s</span>" % UPDATED)
        related = ""
        if a["related"]:
            rel = [next(x for x in arts if x["slug"] == r) for r in a["related"]]
            related = '<div class="grel"><h3>Related</h3>%s</div>' % "".join(
                '<a href="%s.html"><b>%s</b><span>%s</span></a>' % (r["slug"], html.escape(r["title"]), html.escape(r["summary"])) for r in rel)
        toc = ""
        if len(heads) > 1:
            toc = '<aside class="gtoc"><h4>On this page</h4>%s</aside>' % "".join(
                '<a href="#%s">%s</a>' % (sid, html.escape(t)) for sid, t in heads)
        article = """<div class="gwrap"><div class="ga">
{side}
<article class="gart">
  <div class="crumb"><a href="./">Guide</a><span>›</span><a href="./#{ck}">{cn}</a></div>
  <h1>{title}</h1>
  <div class="gmeta">{meta}</div>
  {body}
  <div class="ghelp" data-help><span>Did this help?</span><button type="button" data-yes>Yes</button><button type="button" data-no>No</button>
    <p class="ok" hidden>Thank you.</p><p class="no" hidden>Sorry about that. <a href="{issues}">Tell us what was missing</a> and we will improve this page.</p></div>
  {related}
  <div class="gnext">{prev}{next}</div>
</article>
{toc}
</div></div>""".format(side=sidebar(arts, a), ck=cat[0], cn=cat[1], title=html.escape(a["title"]), meta="".join(meta), body=body,
                        issues=ISSUES, related=related, toc=toc,
                        prev='<a href="%s.html"><small>Previous</small>%s</a>' % (prev["slug"], html.escape(prev["title"])) if prev else "<span></span>",
                        next='<a class="nx" href="%s.html"><small>Next</small>%s</a>' % (nxt["slug"], html.escape(nxt["title"])) if nxt else "<span></span>")
        page("guide/%s.html" % a["slug"], "%s | Aurora Guide" % a["title"], html.escape(a["summary"], quote=True), article,
             active="guide/", root="../", head=head, js=js)
        index.append({"s": a["slug"], "t": a["title"], "c": cat[1], "d": a["summary"],
                      "h": [t for _, t in heads], "x": plain(a["body"])[:1500]})

    # the front page
    by_cat = "".join(
        '<section class="gcat" id="%s"><div class="ico">%s</div><h3>%s</h3><p>%s</p><ul>%s</ul></section>' % (
            key, ICONS[ic], name, desc,
            "".join('<li><a href="%s.html">%s</a></li>' % (a["slug"], html.escape(a["title"])) for a in arts if a["category"] == key))
        for key, name, ic, desc in CATEGORIES)
    pop = " · ".join('<a href="%s.html">%s</a>' % (s, html.escape(next(a for a in arts if a["slug"] == s)["title"])) for s in POPULAR)
    start = "".join('<a class="gstep" href="%s.html"><b>%d</b><div><strong>%s</strong><span>%s</span></div></a>' % (s, n, t, d)
                    for n, (s, t, d) in enumerate(START_HERE, 1))
    home = """<section class="ghero"><div class="glow"></div><div class="gwrap">
  <span class="eyebrow">Aurora Guide</span>
  <h1>How can we <span class="grad">help?</span></h1>
  <p class="lead">Step-by-step help for Aurora Media Server, the apps and Aurora Requests, with a picture for every step.</p>
  {search}
  <div class="gpop">Popular: {pop}</div>
</div></section>
<div class="gwrap">
<h2 class="gh">New to Aurora? Start here</h2>
<div class="gstart">{start}</div>
<h2 class="gh">Browse by topic</h2>
<div class="gcats">{cats}</div>
<div class="gstuck">{help}<div><b>Still stuck?</b><span>Tell us what happened, what you expected, and which version you have (it is under Settings, Updates).</span></div><a class="btn sec" href="{issues}">Ask for help</a></div>
</div>""".format(search=search_box(True), pop=pop, start=start, cats=by_cat, help=ICONS["help"], issues=ISSUES)
    page("guide/index.html", "Aurora Guide | Aurora Media Server",
         "Step-by-step help for Aurora Media Server: installing, adding libraries, watching on TVs and phones, live TV, and fixing problems.",
         home, active="guide/", root="../", head=head, js=js)
    with open(os.path.join(OUT, "guide", "search.json"), "w") as f:
        json.dump(index, f, ensure_ascii=False, separators=(",", ":"))
    print("guide:", len(arts), "articles")
