#!/usr/bin/env python3
"""Builds the Aurora website into website/public/. Run: python3 website/build.py"""
import os

OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "public")
REPO = "https://github.com/johnny4091-allstar/Aurora-Media-server"
DL = REPO + "/releases/latest/download/"
UPDATED = "December 19, 2026"


def svg(d):
    return ('<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" '
            'stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' + d + "</svg>")


I = {
    "film": svg('<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M7 4v16M17 4v16M3 9h4M3 15h4M17 9h4M17 15h4"/>'),
    "tv": svg('<rect x="3" y="5" width="18" height="12" rx="2"/><path d="M8 21h8M12 17v4"/>'),
    "rec": svg('<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="3.5" fill="currentColor"/>'),
    "phone": svg('<rect x="7" y="2.5" width="10" height="19" rx="2.5"/><path d="M11 18h2"/>'),
    "bolt": svg('<path d="M13 2 4 14h7l-1 8 9-12h-7z"/>'),
    "globe": svg('<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c3 3.2 3 14.8 0 18M12 3c-3 3.2-3 14.8 0 18"/>'),
    "users": svg('<circle cx="9" cy="8" r="3.5"/><path d="M2.5 20c.6-3.6 3.2-5.5 6.5-5.5s5.900 1.900 6.500 5.500M16 4.800a3.500 3.500 0 0 1 0 6.400M18.500 14.800c1.700.800 2.700 2.500 3 5.200"/>'),
    "lock": svg('<rect x="4.500" y="10.500" width="15" height="10" rx="2"/><path d="M8 10.500V7.500a4 4 0 0 1 8 0v3"/>'),
    "clock": svg('<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3.500 2"/>'),
    "cast": svg('<path d="M3 8V6.500A1.500 1.500 0 0 1 4.500 5h15A1.500 1.500 0 0 1 21 6.500v11a1.500 1.500 0 0 1-1.500 1.500H14M3 12a7 7 0 0 1 7 7M3 15.500a3.500 3.500 0 0 1 3.500 3.500"/><circle cx="3.600" cy="18.400" r=".8" fill="currentColor"/>'),
    "music": svg('<path d="M9 18V5.500l11-2V16"/><circle cx="6.500" cy="18" r="2.500"/><circle cx="17.500" cy="16" r="2.500"/>'),
    "sub": svg('<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M7 14.500h4M13.500 14.500H17M7 11h2M11.500 11H17"/>'),
    "refresh": svg('<path d="M20 11a8 8 0 0 0-14.500-4L4 9M4 4v5h5M4 13a8 8 0 0 0 14.500 4L20 15M20 20v-5h-5"/>'),
    "grid": svg('<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9.500h18M3 15h18M9 4v16"/>'),
    "win": svg('<path d="M3 5.500 10.500 4.500v7H3zM12.500 4.200 21 3v8.500h-8.500zM3 13.500h7.500v7L3 19.500zM12.500 13.500H21V22l-8.500-1.200z" fill="currentColor" stroke="none"/>'),
    "down": svg('<path d="M12 4v11M7.500 11l4.500 4.500 4.500-4.500M5 20h14"/>'),
    "heart": svg('<path d="M12 20s-7.500-4.600-7.500-10.200A4.300 4.300 0 0 1 12 7.300a4.300 4.300 0 0 1 7.500 2.500C19.500 15.400 12 20 12 20z"/>'),
    "menu": svg('<path d="M4 7h16M4 12h16M4 17h16"/>'),
    "term": svg('<rect x="3" y="4" width="18" height="16" rx="2.500"/><path d="M7 9l3 3-3 3M12.500 15H17"/>'),
    "spark": svg('<path d="M10 3l1.900 5.600 5.600 1.900-5.600 1.900L10 18l-1.900-5.600-5.600-1.900 5.600-1.900zM18 14l.800 2.200 2.200.800-2.200.800L18 20l-.800-2.200-2.200-.800 2.200-.800z"/>'),
    "cal": svg('<rect x="3" y="5" width="18" height="16" rx="2"/><path d="M3 10h18M8 3v4M16 3v4M7.500 14h3v3h-3z"/>'),
    "copy": svg('<rect x="8" y="8" width="12" height="12" rx="2"/><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2"/>'),
}
SITE = "https://aurora-media-server.org"
INSTALL = "curl -fsSL aurora-media-server.org/install.sh | sudo sh"
PASS = '<span class="pass">Aurora Pass</span>'


def page(name, title, desc, body, active="", root="", head="", js=""):
    """Writes one page. root is the way back to the top folder ("../" for pages in guide/)."""
    def nav(href, label):
        return '<a href="%s%s"%s>%s</a>' % (root, href, ' class="on"' if active == href else "", label)
    html = """<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{title}</title>
<meta name="description" content="{desc}">
<meta property="og:title" content="{title}">
<meta property="og:description" content="{desc}">
<meta property="og:type" content="website">
<meta property="og:image" content="{site}/img/social.png">
<meta name="twitter:card" content="summary_large_image">
<meta name="theme-color" content="#07070d">
<link rel="icon" href="{r}img/icon.svg" type="image/svg+xml">
<link rel="stylesheet" href="{r}site.css">{head}
</head>
<body>
<header class="top"><div class="wrap">
  <a class="brand" href="{home}"><img class="wm" src="{r}img/wordmark.svg" alt="Aurora Media Server" height="30"></a>
  <nav class="nav" id="nav">{nav}</nav>
  <a class="btn pri sm" href="{r}download.html">Download free</a>
  <button class="menu" aria-label="Menu" aria-controls="nav" aria-expanded="false">{menu}</button>
</div></header>
<main>
{body}
</main>
<footer><div class="wrap">
  <div class="cols">
    <div>
      <a class="brand" href="{home}"><img class="wm" src="{r}img/wordmark.svg" alt="Aurora Media Server" height="30"></a>
      <p>Your movies, shows, music and live TV, streamed from your own computer to every screen you own.</p>
    </div>
    <div><h4>Product</h4><a href="{r}features.html">Features</a><a href="{r}features.html#live">Live TV &amp; recording</a><a href="{r}pricing.html">Pricing</a><a href="{r}download.html">Download</a></div>
    <div><h4>Help</h4><a href="{r}guide/">Aurora Guide</a><a href="{r}support.html">Getting started</a><a href="{r}support.html#faq">Questions</a><a href="{repo}/issues">Report a problem</a><a href="{repo}/releases">Release notes</a></div>
    <div><h4>Company</h4><a href="{r}terms.html">Terms of service</a><a href="{r}privacy.html">Privacy</a><a href="{repo}">Source code</a></div>
  </div>
  <div class="legal"><span>&copy; 2026 Aurora Media Server</span><span>Aurora plays media you already own. It does not provide any films, shows or channels.</span></div>
</div></footer>
<script src="{r}config.js"></script>
<script src="{r}site.js"></script>{js}
</body>
</html>
""".format(title=title, desc=desc, body=body, repo=REPO, menu=I["menu"], site=SITE, r=root, home=root or "./", head=head, js=js,
           nav=nav("features.html", "Features") + nav("features.html#live", "Live TV") +
           nav("pricing.html", "Pricing") + nav("download.html", "Download") + nav("guide/", "Guide") + nav("support.html", "Support"))
    path = os.path.join(OUT, name)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w") as f:
        f.write(html)


def card(icon, title, text, badge=False):
    return '<div class="card rv"><div class="ico">%s</div><h3>%s%s</h3><p>%s</p></div>' % (
        I[icon], title, PASS if badge else "", text)


def split(eyebrow, title, text, ticks, media, flip=False, anchor=""):
    return """<section%s><div class="wrap split%s">
  <div class="txt rv"><span class="eyebrow">%s</span><h2>%s</h2><p>%s</p><ul class="ticks">%s</ul></div>
  <div class="rv">%s</div>
</div></section>""" % (' id="%s"' % anchor if anchor else "", " flip" if flip else "", eyebrow, title, text,
                       "".join("<li>%s</li>" % t for t in ticks), media)


def frame(img, alt):
    return '<div class="frame"><img src="img/%s" alt="%s" loading="lazy" width="1600" height="1000"></div>' % (img, alt)


PHONES = ('<div class="phones"><div class="phone"><img src="img/phone-home.jpg" alt="Aurora home screen on a phone" loading="lazy"></div>'
          '<div class="phone"><img src="img/phone-guide.jpg" alt="The TV guide on a phone" loading="lazy"></div></div>')

BAND = """<div class="band rv"><div class="in">
  <h2>Set it up tonight. Watch it tonight.</h2>
  <p>Aurora is free to download and takes a few minutes to install. No account, no card.</p>
  <div class="cta"><a class="btn pri" href="download.html">%s Download free</a><a class="btn sec" href="pricing.html">See pricing</a></div>
</div></div>""" % I["down"]

WAIT = """<div class="ov" id="wait" role="dialog" aria-modal="true" aria-labelledby="wt"><div class="dlg">
  <button class="x" aria-label="Close">&times;</button>
  <h3 id="wt">Aurora Pass opens soon</h3>
  <p>Checkout isn't switched on yet. Leave your e-mail and we'll tell you the day it opens. One message, nothing else.</p>
  <form name="waitlist" method="POST" data-netlify="true" netlify-honeypot="company">
    <input type="hidden" name="form-name" value="waitlist">
    <input type="hidden" name="plan" id="wplan" value="yearly">
    <label class="hp">Leave this empty <input name="company" tabindex="-1" autocomplete="off"></label>
    <input type="email" name="email" id="wemail" required placeholder="you@example.com" aria-label="E-mail address" autocomplete="email">
    <button class="btn pri wide" type="submit">Tell me when it opens</button>
    <div class="msg" role="status"></div>
  </form>
</div></div>"""

# ---------------------------------------------------------------- home
home = """<section class="hero"><div class="glow"></div><div class="wrap">
  <span class="eyebrow">Your own streaming service</span>
  <h1>Everything you own,<br><span class="grad">on every screen.</span></h1>
  <p class="lead">Aurora turns your Windows or Linux computer into a home for your movies, shows, music and live TV, and streams them to your phone, TV and browser.</p>
  <div class="cta"><a class="btn pri" href="download.html">{down} Download free</a><a class="btn sec" href="features.html">See what it does</a></div>
  <p class="sub">Free for Windows and Linux &middot; Android and Android TV app included</p>
  <div class="shot rv"><div class="bar"><i></i><i></i><i></i></div><img src="img/home.jpg" alt="The Aurora home screen with rows of movies and shows" width="1600" height="1000"></div>
</div></section>

<div class="strip"><div class="wrap">
  <span>{win} Windows server</span><span>{term} Linux server</span><span>{phone} Android phones</span><span>{tv} Android TV</span><span>{globe} Any web browser</span><span>{cast} Chromecast</span><span>{tv} Smart TVs (DLNA)</span>
</div></div>

{s1}{s2}{s3}

<section><div class="wrap center">
  <span class="eyebrow">Built in, not bolted on</span>
  <h2>The details that make it feel finished</h2>
  <div class="grid" style="text-align:left">{cards}</div>
  <div class="cta"><a class="btn sec" href="features.html">All features</a></div>
</div></section>

<section style="padding-top:0"><div class="wrap center">
  <span class="eyebrow">Simple pricing</span>
  <h2>Free to run. A small pass for the extras.</h2>
  <p class="lead" style="margin-top:16px">The server, the apps and your whole library are free. Aurora Pass adds live TV and recording, watching away from home and faster conversion with your graphics card.</p>
  <div class="plans">
    <div class="plan rv"><div class="name">Aurora Free</div><div class="price">$0</div><p class="note">Your library on every screen at home, for as long as you like.</p><a class="btn sec wide" href="download.html">Download</a></div>
    <div class="plan hot rv"><div class="name">Aurora Pass</div><div class="price">$2.99<small>/ month</small></div><p class="note">Or $24.99 a year, or $79.99 once for life.</p><a class="btn pri wide" href="pricing.html">Compare plans</a></div>
  </div>
</div></section>

{band}
""".format(
    down=I["down"], win=I["win"], term=I["term"], phone=I["phone"], tv=I["tv"], globe=I["globe"], cast=I["cast"], band=BAND,
    s1=split("Your library", "It sorts itself out",
             "Point Aurora at the folders where your files live. It works out what each one is, finds the poster and the description, and keeps your place in everything you watch.",
             ["Movies, TV shows and music, each in its own library",
              "Several folders or drives in one library",
              "Continue watching, Next up and Recently added",
              "New files appear on their own, on the schedule you choose"],
             frame("item.jpg", "A movie page in Aurora with poster, description and play button")),
    s2=split("Live TV &amp; recording " + PASS, "Live channels with a real guide",
             "Add a channel list, an Xtream account or an HDHomeRun tuner and watch live TV beside your library. The guide shows what is on now and next, and one click records it.",
             ["Full grid guide you can scroll through by day",
              "Record one programme or a whole series",
              "Recordings land in your library, ready to play anywhere"],
             frame("guide.jpg", "The Aurora TV guide showing channels and programmes in a grid"), flip=True),
    s3=split("Apps", "On the sofa, on the bus",
             "The Android app works on phones, tablets and Android TV with a remote. It plays most files exactly as they are, so nothing is lost in quality and your PC stays quiet.",
             ["One app for phone and TV, kept up to date automatically",
              "Plays HEVC, AV1, Dolby and DTS sound directly",
              "Install the web app on any phone or computer"],
             PHONES),
    cards=card("bolt", "Plays anything", "Files your device can play are sent untouched. Anything else is converted while you watch, and only the part that needs it.") +
    card("sub", "Subtitles and languages", "Pick the sound track and subtitles you want. Aurora remembers your language for next time.") +
    card("users", "A login for everyone", "Each person gets their own account, their own place in every show and their own watch history.") +
    card("clock", "Runs itself", "Library scans, backups and clean-ups run on a schedule you set, every hour or at 3 in the morning.") +
    card("refresh", "Always up to date", "Aurora checks for new versions and installs them for you. So does the Android app.") +
    card("lock", "Private by design", "Your files stay on your computer. No sign-up, no tracking, nothing uploaded."))

page("index.html", "Aurora Media Server: your movies, shows and live TV on every screen",
     "Aurora turns your Windows or Linux computer into your own streaming service for movies, shows, music and live TV. Free to download.", home)

# ---------------------------------------------------------------- features
features = """<section class="pagehero"><div class="glow"></div><div class="wrap">
  <span class="eyebrow">Features</span>
  <h1>One server. <span class="grad">The whole house.</span></h1>
  <p class="lead">Everything Aurora does today, in plain words.</p>
</div></section>

{a}{e}{b}{c}{d}

<section><div class="wrap center">
  <span class="eyebrow">Everything else</span>
  <h2>And a long list of smaller things</h2>
  <div class="grid" style="text-align:left">{cards}</div>
</div></section>
{band}
""".format(
    band=BAND,
    a=split("Library", "Your collection, properly presented",
            "Aurora reads your file names, matches each title and builds pages with posters, descriptions, seasons and episodes.",
            ["Movies, TV shows and music libraries",
             "Add more folders to a library at any time",
             "Fix a wrong match yourself in a few clicks",
             "Search everything from one box",
             "Filter by unwatched, sort by date added or name"],
            frame("home.jpg", "Aurora home screen")),
    e=split("Aurora Requests", "Ask for what is missing",
            "A separate server that works with Aurora. Everyone can browse what is new and popular and ask for a movie or series that is not there yet. You approve it, and they are told when it is ready to watch. Connect it to Aurora and it shows up inside the Aurora app too.",
            ["Discover: trending, popular and coming soon, by genre, studio or network",
             "Request whole series or single seasons, with limits per person",
             "Optional hand-off to Radarr and Sonarr, with download progress",
             "Report bad sound, video or subtitles, and reply in a thread",
             "News by email, Discord, Slack, Telegram and more",
             "Its own address and installer; people sign in with their Aurora accounts"],
            frame("requests.jpg", "Discover in Aurora, with posters marked as on the server or requested"), flip=True, anchor="requests"),
    b=split("Live TV " + PASS, "Watch live, guide included",
            "Bring your own channels and Aurora does the rest. Several people can watch the same channel without using a second connection.",
            ["Works with M3U channel lists, Xtream accounts and HDHomeRun tuners",
             "Programme guide from XMLTV, refreshed automatically",
             "Channel groups, favourites and quick channel switching",
             "A clear message when a channel is not sending anything"],
            frame("live.jpg", "The Live TV channel list in Aurora"), anchor="live"),
    c=split("Recording " + PASS, "Never miss the start again",
            "Record what is on now, pick something later in the week, or record every episode of a series. Recordings show up in your library like any other video.",
            ["Record from the guide or from the player",
             "Series recording with new episodes picked up for you",
             "Extra minutes before and after, so nothing is cut off",
             "Old recordings cleared automatically when you want"],
            frame("guide.jpg", "The TV guide with a programme selected for recording"), flip=True),
    d=split("For the person in charge", "See what your server is doing",
            "A dashboard shows who is watching what, how busy the computer is and what happened recently. Every setting is a plain-language page, not a config file.",
            ["Now playing, with the option to stop a stream",
             "Scheduled tasks with your own timetable",
             "Backups of your settings and watch history",
             "Activity log and one-click updates"],
            frame("dashboard.jpg", "The Aurora admin dashboard")),
    cards=card("bolt", "Smart conversion", "Aurora checks each file against what your device can play and converts only what it must.") +
    card("bolt", "Graphics card speed-up", "Use your NVIDIA, Intel or AMD graphics card to convert video faster, with a built-in test button.", True) +
    card("globe", "Watch away from home", "Turn on one switch and Aurora sets up your router so you can reach it from anywhere.", True) +
    card("spark", "For You", "Picks for each person from the kinds of films and shows they watch, worked out on your own server.") +
    card("cal", "Calendar", "When new episodes of your shows air, the recordings you planned, and what was added this week.") +
    card("cast", "Chromecast", "Send a video to the TV from your browser and use the page as the remote.") +
    card("tv", "Smart TVs and consoles", "Aurora appears as a source on TVs, consoles and players that support DLNA.") +
    card("music", "Music", "Albums, a play queue and shuffle, with music that keeps playing while you browse.") +
    card("sub", "Subtitles", "Built-in and separate subtitle files, switched on from the player.") +
    card("users", "Accounts", "Separate logins with their own progress. You decide who is an admin.") +
    card("phone", "Android and Android TV", "A real app with its own player, remote control support and automatic updates.") +
    card("clock", "Schedules", "Scans, guide refreshes, backups and clean-ups run when you choose.") +
    card("lock", "Security", "Encrypted passwords, lockout after repeated wrong guesses and a secure address built in.") +
    card("refresh", "Self-updating", "New versions are checked, verified and installed without you lifting a finger."))

page("features.html", "Features | Aurora Media Server",
     "Libraries, requests, live TV with a grid guide, recording, Android and Android TV apps, Chromecast and more.", features, "features.html")

# ---------------------------------------------------------------- pricing
def row(label, free, paid=True):
    y, n = '<span class="yes" aria-label="Included">&#10003;</span>', '<span class="no" aria-label="Not included">&mdash;</span>'
    return "<tr><td>%s</td><td>%s</td><td>%s</td></tr>" % (label, y if free else n, y if paid else n)


def grp(label):
    return '<tr class="grp"><td colspan="3">%s</td></tr>' % label


pricing = """<section class="pagehero"><div class="glow"></div><div class="wrap">
  <span class="eyebrow">Pricing</span>
  <h1>Free to run. <span class="grad">Fair to upgrade.</span></h1>
  <p class="lead">Aurora is free for your library at home. Aurora Pass adds the extras, for less than a coffee a month.</p>
  <div class="toggle" role="group" aria-label="How to pay">
    <button data-plan="monthly">Monthly</button><button data-plan="yearly" class="on">Yearly<small>save 30%</small></button><button data-plan="lifetime">Lifetime</button>
  </div>
  <div class="plans">
    <div class="plan">
      <div class="name">Aurora Free</div>
      <div class="price">$0<small>forever</small></div>
      <p class="note">Everything you need to enjoy your own library around the house.</p>
      <a class="btn sec wide" href="download.html">Download free</a>
      <ul class="ticks"><li>Unlimited movies, shows and music</li><li>Web, Android and Android TV apps</li><li>Chromecast and smart TVs</li><li>Accounts for the whole household</li><li>Automatic updates</li></ul>
    </div>
    <div class="plan hot">
      <div class="name">Aurora Pass</div>
      <div class="price"><span id="amt">$24.99</span><small id="per">/ year</small></div>
      <p class="note" id="pnote">Works out to about $2.08 a month. You save 30% compared with paying monthly.</p>
      <a class="btn pri wide" href="#" data-buy id="buy">Join the waiting list</a>
      <ul class="ticks"><li>Everything in Aurora Free</li><li>Live TV with the full guide</li><li>Recording, including whole series</li><li>Watch away from home</li><li>Faster conversion with your graphics card</li><li>You help pay for what comes next</li></ul>
    </div>
  </div>
  <p class="fine">Prices in US dollars. One pass covers one Aurora server and everyone who uses it. Payments are handled by Stripe; Aurora never sees your card number.<br>Aurora Pass is not on sale yet. Until it opens, every feature on this page is unlocked in the free download.</p>
</div></section>

<section style="padding-top:20px"><div class="wrap">
  <h2 class="center">Compare the plans</h2>
  <table class="cmp">
    <thead><tr><th></th><th>Free</th><th>Aurora Pass</th></tr></thead>
    <tbody>{rows}</tbody>
  </table>
</div></section>

<section style="padding-top:0"><div class="wrap">
  <h2 class="center">Questions about paying</h2>
  <div class="faq">
    <details><summary>Is the free version really free?</summary><p>Yes. There is no trial clock and no limit on how much you can add to your library or how long you can use it.</p></details>
    <details><summary>Can I buy Aurora Pass today?</summary><p>Not yet. Checkout is being set up. Join the waiting list and you will get one e-mail the day it opens. Until then, every feature is unlocked in the free download.</p></details>
    <details><summary>How do I cancel?</summary><p>Monthly and yearly passes can be cancelled at any time from the link in your receipt. You keep the pass until the end of the time you paid for.</p></details>
    <details><summary>Can I get my money back?</summary><p>Yes. If Aurora Pass is not for you, ask within 14 days of paying and you will be refunded in full.</p></details>
    <details><summary>Does lifetime really mean lifetime?</summary><p>You pay once and keep Aurora Pass on your server for as long as Aurora exists, including new Pass features added later.</p></details>
    <details><summary>Does Aurora Pass include channels or films?</summary><p>No. Aurora plays media you already have and channels from a provider or tuner you bring yourself. It does not sell or supply any content.</p></details>
  </div>
</div></section>
{band}
{wait}
""".format(band=BAND, wait=WAIT, rows=(
    grp("Your library") + row("Movies, TV shows and music", True) + row("Posters and descriptions", True) +
    row("Several folders per library", True) + row("Continue watching and Next up", True) +
    row("Aurora Requests, with Radarr and Sonarr", True) + row("Problem reports", True) +
    grp("Playback") + row("Play files untouched where the device can", True) + row("Automatic conversion", True) +
    row("Subtitles and sound track choice", True) + row("Faster conversion with your graphics card", False) +
    grp("Live TV") + row("Live channels (M3U, Xtream, HDHomeRun)", False) + row("Full grid guide", False) +
    row("Recording and series recording", False) +
    grp("Where you watch") + row("Web browser at home", True) + row("Android and Android TV app", True) +
    row("Chromecast and smart TVs", True) + row("Watch away from home", False) +
    grp("Running it") + row("Accounts for everyone", True) + row("Dashboard and scheduled tasks", True) +
    row("Backups", True) + row("Automatic updates", True)))

page("pricing.html", "Pricing | Aurora Media Server",
     "Aurora is free for your library at home. Aurora Pass adds live TV, recording and watching away from home from $2.99 a month.",
     pricing, "pricing.html")

# ---------------------------------------------------------------- download
download = """<section class="pagehero"><div class="glow"></div><div class="wrap">
  <span class="eyebrow">Download</span>
  <h1>Get <span class="grad">Aurora</span></h1>
  <p class="lead">Install the server on the Windows or Linux computer that holds your files, then open it on anything.</p>
  <div class="dl four">
    <div class="card"><div class="ico">{win}</div><h3>Aurora for Windows</h3><p>The server, with everything it needs included. Installs as a background service and starts with your PC.</p><a class="btn pri wide" href="{dl}AuroraSetup.exe">{down} Download installer</a><small data-version>Latest version</small><small>Windows 10 or 11, 64-bit</small></div>
    <div class="card"><div class="ico">{term}</div><h3>Aurora for Linux</h3><p>The same server as a background service that starts with the computer. One command installs it, with ffmpeg from your system's own software store.</p><a class="btn pri wide" href="#linux">{term} How to install</a><small data-version>Latest version</small><small>Ubuntu, Debian, Fedora, Raspberry Pi OS and most others &middot; 64-bit PC or ARM</small></div>
    <div class="card"><div class="ico">{phone}</div><h3>Android and Android TV</h3><p>One app for phones, tablets and TVs. On a TV, type <b>aurora-media-server.org/android</b> into the Downloader app. <a href="guide/android-app.html" style="color:#b9a2ff">Step by step</a></p><a class="btn sec wide" href="{dl}Aurora-android.apk">{down} Download app (APK)</a><small data-version>Latest version</small><small>Android 7 or newer</small></div>
    <div class="card"><div class="ico">{globe}</div><h3>Everything else</h3><p>iPhone, iPad, Mac, smart TV browser: open your server's address in the browser. No download needed.</p><a class="btn sec wide" href="guide/web-player.html">How to connect</a><small>Works in Chrome, Edge, Safari and Firefox</small></div>
  </div>
</div></section>

<section style="padding-top:30px"><div class="wrap center">
  <h2>Up and running in three steps</h2>
  <div class="steps" style="text-align:left">
    <div class="card"><h3>Install</h3><p>Run the installer on your Windows PC, or the install command on Linux. Then open Aurora in your browser.</p></div>
    <div class="card"><h3>Add your folders</h3><p>Create your admin login, then tell Aurora where your movies, shows and music are.</p></div>
    <div class="card"><h3>Press play</h3><p>Open Aurora on your phone, TV or another computer and sign in.</p></div>
  </div>
  <p class="fine">Windows may show a blue "Windows protected your PC" box the first time, because the installer is new. Choose "More info", then "Run anyway".<br>Prefer a single file without an installer? <a href="{dl}aurora-windows-amd64.exe">Download aurora.exe</a>. Older versions are on the <a href="{repo}/releases">releases page</a>.</p>
</div></section>

<section id="linux" style="padding-top:10px;scroll-margin-top:90px"><div class="wrap">
  <h2 class="center">Three ways to run it on Linux</h2>
  <div class="ways">
    <div class="card"><span class="eyebrow">Recommended</span><h3>One command</h3><p>Downloads Aurora, checks it, installs ffmpeg, and sets it up as a service that starts with the computer. Run the same command again to update, or update from Aurora's settings.</p>
      <div class="cmd"><code>{install}</code><button class="cp" type="button" aria-label="Copy the command">{copy}</button></div>
      <p class="sm">Aurora Requests: add <code>-s requests</code> at the end. To remove Aurora: add <code>-s uninstall</code>. <a href="install.sh">Read the script</a></p></div>
    <div class="card"><span class="eyebrow">Docker</span><h3>A container</h3><p>For servers that already run everything in Docker or on a NAS. Point it at your media folders and a folder for Aurora's data. <a href="{repo}/blob/main/docker/compose.yaml">Full example</a></p>
      <pre class="cmd">services:
  aurora:
    image: ghcr.io/johnny4091-allstar/aurora
    network_mode: host
    volumes:
      - ./aurora-data:/data
      - /srv/media:/media:ro
    restart: unless-stopped</pre>
      <p class="sm">Aurora Requests: <code>ghcr.io/johnny4091-allstar/aurora-requests</code></p></div>
    <div class="card"><span class="eyebrow">Advanced</span><h3>Just the program</h3><p>A single file to run however you like. You install ffmpeg and set up the service yourself; a read-me inside says how.</p>
      <a class="cmd" href="{dl}aurora-linux-amd64.tar.gz">{down}<code>aurora-linux-amd64.tar.gz</code></a>
      <a class="cmd" href="{dl}aurora-linux-arm64.tar.gz">{down}<code>aurora-linux-arm64.tar.gz</code></a>
      <p class="sm">64-bit PC (amd64) or ARM (arm64, such as a Raspberry Pi 4 or 5).</p></div>
  </div>
</div></section>

<section id="requests" style="padding-top:10px"><div class="wrap">
  <div class="card reqdl"><div class="ico">{down}</div><div><span class="eyebrow">Optional</span><h3>Aurora Requests</h3>
  <p>A separate server where the people who use your Aurora find new movies and series and ask for the ones you do not have yet. It runs on its own address (port 2028), on the same computer or another one, and people sign in with their Aurora accounts. Connect it to Aurora under Settings → Aurora Requests to show it inside Aurora too.</p>
  <a class="btn sec" href="{dl}AuroraRequestsSetup.exe">{down} Download for Windows</a> <a class="btn sec" href="#linux">{term} Linux</a> <small data-version>Latest version</small></div></div>
</div></section>
{band}
""".format(win=I["win"], phone=I["phone"], globe=I["globe"], down=I["down"], term=I["term"], copy=I["copy"], install=INSTALL, dl=DL, repo=REPO, band=BAND)

page("download.html", "Download | Aurora Media Server",
     "Download Aurora Media Server for Windows or Linux, and the Android and Android TV app. Free.", download, "download.html")

# ---------------------------------------------------------------- support
support = """<section class="pagehero"><div class="glow"></div><div class="wrap">
  <span class="eyebrow">Support</span>
  <h1>Help is <span class="grad">right here</span></h1>
  <p class="lead">Short answers to the things people ask most.</p>
</div></section>

<section style="padding-top:20px"><div class="wrap">
  <div class="grid">
    <div class="card"><div class="ico">{down}</div><h3>The Aurora Guide</h3><p>Step-by-step help with a picture for every step: installing, libraries, TVs and phones, live TV and fixing problems. <a href="guide/" style="color:#b9a2ff">Open the guide</a></p></div>
    <div class="card"><div class="ico">{phone}</div><h3>Connecting a device</h3><p>On the same Wi-Fi, open <b>http://your-pc-address:2026</b> in a browser, or type the same address into the Android app. <a href="guide/android-app.html" style="color:#b9a2ff">Install the app</a></p></div>
    <div class="card"><div class="ico">{heart}</div><h3>Something not working?</h3><p>Tell us what happened and we will look into it. <a href="{repo}/issues" style="color:#b9a2ff">Report a problem</a></p></div>
  </div>

  <h2 class="center" id="faq" style="margin-top:90px;scroll-margin-top:90px">Common questions</h2>
  <div class="faq">
    <details><summary>What do I need to run Aurora?</summary><p>A PC with Windows 10 or 11, or a computer with Linux (a 64-bit PC or a Raspberry Pi 4 or 5), that stays on while you watch, and your media files on that computer or a drive connected to it. That is all.</p></details>
    <details><summary>How do I update or remove Aurora on Linux?</summary><p>Aurora updates itself from Settings, like on Windows. You can also run the install command again. To remove it, run the install command with <b>-s uninstall</b> at the end; your media is never touched. With Docker, pull the new image and recreate the container.</p></details>
    <details><summary>How should I name my files?</summary><p>Movies: <b>Name (Year).mkv</b>. Shows: <b>Show Name S01E02.mkv</b>, ideally in a folder per show. Music: <b>Artist / Album / 01 - Track</b>. Aurora handles most other naming too.</p></details>
    <details><summary>Why are some posters missing?</summary><p>Posters and descriptions come from an online film database. Add the free key in Settings, then run "Refresh posters". If one title is wrong, open it and choose "Fix match".</p></details>
    <details><summary>How do I watch on my TV?</summary><p>On Android TV, install the Aurora app. On other TVs, use Chromecast from your browser, turn on DLNA in Settings so the TV sees Aurora as a source, or open Aurora in the TV's web browser.</p></details>
    <details><summary>Can I watch when I am not at home?</summary><p>Yes. In Settings, open "Phones &amp; TVs" and switch on "Let me reach Aurora from the internet". Aurora sets up your router and shows you the address to use. Your router needs UPnP switched on.</p></details>
    <details><summary>How do I add live TV?</summary><p>In Settings, open "Live TV" and add a source: a channel list address (M3U), an Xtream login from your provider, or an HDHomeRun tuner on your network. Aurora does not come with channels of its own.</p></details>
    <details><summary>A video keeps stopping to load. What can I do?</summary><p>That usually means your PC is converting the video and cannot keep up. Try the Android app, which plays most files without conversion, or switch on graphics card conversion in Settings.</p></details>
    <details><summary>How do I update?</summary><p>Aurora checks for updates by itself. You can also press "Check now" under Settings, Updates. The Android app offers new versions when it starts.</p></details>
    <details><summary>Where does Aurora keep my data?</summary><p>On your PC, in the Aurora data folder. Your files are never moved or changed, and nothing is uploaded anywhere.</p></details>
    <details><summary>Is there an app for iPhone, Apple TV or Roku?</summary><p>Not yet. On those devices, use the web browser, Chromecast or DLNA for now. The guide shows <a href="/guide/which-devices.html">the best way to watch on each kind of TV and phone</a>.</p></details>
  </div>
</div></section>
{band}
""".format(down=I["down"], phone=I["phone"], heart=I["heart"], repo=REPO, band=BAND)

page("support.html", "Support | Aurora Media Server",
     "Getting started with Aurora Media Server and answers to common questions.", support, "support.html")

# ---------------------------------------------------------------- legal
terms = """<section class="pagehero"><div class="wrap"><h1>Terms of service</h1><p class="lead">Last updated {d}</p></div></section>
<div class="prose">
<p>These terms cover the Aurora Media Server software, the Aurora apps and this website (together, "Aurora"). By downloading or using Aurora you agree to them.</p>
<h2>1. What Aurora is</h2>
<p>Aurora is software you install on your own computer to organise and play media that you already have. Aurora does not supply, host or sell any films, shows, music or television channels.</p>
<h2>2. Your media and your responsibility</h2>
<p>You are responsible for the files you add and the channel sources you connect, and for having the right to use them. Do not use Aurora to share media with people who have no right to it.</p>
<h2>3. Aurora Free and Aurora Pass</h2>
<p>The core of Aurora is free to use. Aurora Pass is an optional paid upgrade that unlocks extra features, listed on the pricing page. One pass covers one Aurora server.</p>
<h2>4. Payments, renewals and cancelling</h2>
<p>Payments are processed by Stripe. Monthly and yearly passes renew automatically at the price shown when you bought them until you cancel. You can cancel at any time, and the pass stays active until the end of the period you paid for. A lifetime pass is a single payment that does not renew.</p>
<h2>5. Refunds</h2>
<p>If you are not happy with Aurora Pass, ask within 14 days of your payment and you will receive a full refund. This does not affect any rights you have under the law where you live.</p>
<h2>6. Updates and changes</h2>
<p>Aurora changes over time. Features may be added, changed or removed, and features may move between the free version and Aurora Pass. Features you paid for will not be taken out of a pass that is still running without a refund for the unused time.</p>
<h2>7. No warranty</h2>
<p>Aurora is provided "as is". We work hard to make it reliable, but we cannot promise that it will be free of faults or that it will work with every file, device or provider. Keep your own backups of anything important.</p>
<h2>8. Limit of liability</h2>
<p>As far as the law allows, Aurora's makers are not liable for indirect or consequential loss, or for loss of data. Where liability cannot be excluded, it is limited to the amount you paid for Aurora Pass in the previous twelve months.</p>
<h2>9. Changes to these terms</h2>
<p>If these terms change in a way that matters, the new version will be posted here with a new date before it takes effect.</p>
<h2>10. Contact</h2>
<p>Questions about these terms can be raised through the <a href="{repo}/issues">support page</a>.</p>
</div>""".format(d=UPDATED, repo=REPO)
page("terms.html", "Terms of service | Aurora Media Server", "The terms that apply to Aurora Media Server and Aurora Pass.", terms)

privacy = """<section class="pagehero"><div class="wrap"><h1>Privacy</h1><p class="lead">Last updated {d}</p></div></section>
<div class="prose">
<p>The short version: Aurora runs on your computer, and your library stays there.</p>
<h2>What stays on your computer</h2>
<p>Your media files, your library, user accounts, passwords, watch history and settings are stored only on the computer where you installed Aurora. They are not sent to us.</p>
<h2>What Aurora connects to</h2>
<ul>
<li><b>Updates:</b> Aurora and the Android app ask this website which version they should have, sending only their version number and a random install number (made on your device, not linked to you or your Aurora Pass). We use it to roll updates out step by step and to count which versions are in use. The update itself is downloaded from GitHub.</li>
<li><b>Posters and descriptions:</b> if you add a film database key, Aurora sends the titles in your library to TMDb to find matching artwork.</li>
<li><b>Live TV:</b> Aurora connects to the channel and guide sources that you enter.</li>
<li><b>Aurora Requests:</b> if you install it, it asks TMDb for lists of films and series and for what people search for there. Approved requests go to the Radarr or Sonarr server you set up, and news goes to the notification services you choose (for example email, Discord or Telegram).</li>
<li><b>Chromecast:</b> casting loads Google's casting component in your browser.</li>
</ul>
<p>Each of those services receives your internet address, as any website does, and has its own privacy policy.</p>
<h2>This website</h2>
<p>This website does not use advertising or tracking cookies. If you join the waiting list, we keep your e-mail address only to tell you when Aurora Pass opens. Ask at any time and it will be deleted.</p>
<h2>Payments</h2>
<p>When Aurora Pass is on sale, payments are handled by Stripe. Stripe collects your payment details under its own privacy policy. We receive your e-mail address and a record of what you bought, never your card number.</p>
<h2>Your choices</h2>
<p>You can ask for a copy of the information we hold about you, or ask for it to be deleted, through the <a href="{repo}/issues">support page</a>.</p>
<h2>Changes</h2>
<p>If this policy changes, the new version will be posted here with a new date.</p>
</div>""".format(d=UPDATED, repo=REPO)
page("privacy.html", "Privacy | Aurora Media Server", "How Aurora Media Server handles your information.", privacy)

page("404.html", "Page not found | Aurora Media Server", "That page does not exist.",
     '<section class="pagehero" style="padding:140px 0"><div class="glow"></div><div class="wrap"><h1>Nothing playing <span class="grad">here</span></h1>'
     '<p class="lead">That page does not exist.</p><div class="cta"><a class="btn pri" href="./">Back to the start</a></div></div></section>')


# ---------------------------------------------------------------- Aurora Pass key pages
page("thanks.html", "Your Aurora Pass key | Aurora Media Server", "Your Aurora Pass key.",
     '<section class="pagehero" style="padding-bottom:90px"><div class="glow"></div><div class="wrap" id="thanks">'
     '<div class="spin"></div><h1>Getting your key</h1><p class="lead">This takes a few seconds. Please keep this page open.</p></div></section>'
     '<script src="thanks.js" defer></script>')

with open(os.path.join(OUT, "admin.html"), "w") as f:
    f.write("""<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex,nofollow"><title>Aurora admin</title>
<link rel="icon" href="img/icon.svg" type="image/svg+xml"><link rel="stylesheet" href="site.css"></head>
<body><div id="app"></div><script src="admin.js"></script></body></html>
""")
print("built", sorted(f for f in os.listdir(OUT) if f.endswith(".html")))

# ---------------------------------------------------------------- the Aurora Guide
import sys
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "guide"))
sys.dont_write_bytecode = True  # no __pycache__ next to the articles
import guidebuild
guidebuild.build(page, OUT)

# ---------------------------------------------------------------- Linux install script
# Served at /install.sh: "curl -fsSL aurora-media-server.org/install.sh | sudo sh"
import shutil
shutil.copyfile(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "installer", "install.sh"), os.path.join(OUT, "install.sh"))
