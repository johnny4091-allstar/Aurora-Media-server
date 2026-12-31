#!/usr/bin/env python3
"""Drives the real app on an Android emulator against a real Aurora server on the host.

Usage: emulator_test.py <apk> <server data dir> <screenshot dir>
The server must already run on the host's port 2026 (10.0.2.2 from the emulator) with an
administrator "admin" / "secret123".
"""
import json
import os
import re
import sqlite3
import subprocess
import sys
import time

APK, DATA, SHOTS = sys.argv[1], sys.argv[2], sys.argv[3]
PKG = "com.auroramediaserver.app"
os.makedirs(SHOTS, exist_ok=True)


def adb(*args, check=True):
    return subprocess.run(["adb", *args], capture_output=True, text=True, check=check).stdout


def dump():
    for _ in range(5):
        out = subprocess.run(["adb", "exec-out", "uiautomator", "dump", "/dev/tty"], capture_output=True, text=True).stdout
        if "<hierarchy" in out:
            return out
        time.sleep(1)
    return ""


def node(xml, rid):
    m = re.search(r'<node[^>]*resource-id="%s:id/%s"[^>]*>' % (PKG, rid), xml)
    return m.group(0) if m else None


def attr(n, name):
    m = re.search(r'%s="([^"]*)"' % name, n)
    return m.group(1) if m else ""


def wait_for(rid, timeout=40, text=None, gone=False):
    end = time.time() + timeout
    while time.time() < end:
        n = node(dump(), rid)
        if gone and n is None:
            return None
        if not gone and n is not None and (text is None or text in attr(n, "text")):
            return n
        time.sleep(1)
    shot("timeout-" + rid)
    sys.exit("FAIL: timed out waiting for %s%s (text=%r)" % (rid, " to disappear" if gone else "", text))


def keyboard_shown():
    return "mInputShown=true" in adb("shell", "dumpsys", "input_method")


def hide_keyboard():
    """What a person does when the on-screen keyboard covers the form: dismiss it."""
    if keyboard_shown():
        adb("shell", "input", "keyevent", "4")
        time.sleep(1)


def tap(rid):
    if node(dump(), rid) is None:
        hide_keyboard()
    n = wait_for(rid)
    x1, y1, x2, y2 = map(int, re.findall(r"\d+", attr(n, "bounds")))
    adb("shell", "input", "tap", str((x1 + x2) // 2), str((y1 + y2) // 2))
    time.sleep(1)


def type_text(s):
    adb("shell", "input", "text", s)
    time.sleep(1)


def key(code):
    adb("shell", "input", "keyevent", str(code))
    time.sleep(1)


def shot(name):
    with open(os.path.join(SHOTS, name + ".png"), "wb") as f:
        f.write(subprocess.run(["adb", "exec-out", "screencap", "-p"], capture_output=True).stdout)


def sessions():
    db = sqlite3.connect("file:%s?mode=ro" % os.path.join(DATA, "aurora.db"), uri=True)
    try:
        return db.execute("select count(*) from sessions").fetchone()[0]
    finally:
        db.close()


def wait_sessions(n, timeout=40):
    end = time.time() + timeout
    while time.time() < end:
        if sessions() == n:
            return
        time.sleep(1)
    shot("timeout-sessions")
    sys.exit("FAIL: server has %d sessions, expected %d" % (sessions(), n))


def launch():
    # without the opening animation (the robot), which the test of its own below checks
    adb("shell", "am", "start", "-W", "-n", PKG + "/.MainActivity", "--ez", "intro", "false")
    time.sleep(3)


class DevTools:
    """The app's page, reached through Chrome's remote debugging (test builds only), so a test can
    see where the remote's highlight is after real key presses."""

    def __init__(self):
        import base64, json, socket, urllib.parse, urllib.request
        self.json, self.base64 = json, base64
        names = []
        for _ in range(20):
            names = re.findall(r"@(webview_devtools_remote_\d+)", adb("shell", "cat", "/proc/net/unix", check=False))
            if names:
                break
            time.sleep(1)
        if not names:
            sys.exit("FAIL: the app's page cannot be inspected (is this a test build?)")
        adb("forward", "tcp:9229", "localabstract:" + names[-1])
        page = None
        for _ in range(20):
            try:
                targets = json.load(urllib.request.urlopen("http://127.0.0.1:9229/json", timeout=5))
                page = next((t for t in targets if t.get("type") == "page" and t.get("url", "").startswith("http")), None)
            except Exception:
                page = None
            if page:
                break
            time.sleep(1)
        if not page:
            sys.exit("FAIL: the app's page is not open")
        u = urllib.parse.urlparse(page["webSocketDebuggerUrl"])
        self.s = socket.create_connection(("127.0.0.1", 9229), timeout=20)
        k = base64.b64encode(os.urandom(16)).decode()
        self.s.sendall(("GET %s HTTP/1.1\r\nHost: 127.0.0.1:9229\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n"
                        "Sec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n" % (u.path, k)).encode())
        head = b""
        while b"\r\n\r\n" not in head:
            head += self.s.recv(1)
        if b" 101 " not in head.split(b"\r\n")[0]:
            sys.exit("FAIL: could not talk to the app's page: %r" % head[:80])
        self.n = 0

    def _send(self, obj):
        import struct
        data = self.json.dumps(obj).encode()
        n, mask = len(data), os.urandom(4)
        head = bytes([0x81]) + (bytes([0x80 | n]) if n < 126 else bytes([0x80 | 126]) + struct.pack(">H", n) if n < 65536 else bytes([0x80 | 127]) + struct.pack(">Q", n))
        self.s.sendall(head + mask + bytes(b ^ mask[i % 4] for i, b in enumerate(data)))

    def _read(self, n):
        out = b""
        while len(out) < n:
            out += self.s.recv(n - len(out))
        return out

    def _recv(self):
        import struct
        msg = b""
        while True:
            b0, b1 = self._read(2)
            n = b1 & 0x7F
            if n == 126:
                n = struct.unpack(">H", self._read(2))[0]
            elif n == 127:
                n = struct.unpack(">Q", self._read(8))[0]
            msg += self._read(n)
            if b0 & 0x80:
                return msg

    def eval(self, expr):
        self.n += 1
        self._send({"id": self.n, "method": "Runtime.evaluate", "params": {"expression": expr, "returnByValue": True}})
        while True:
            m = self.json.loads(self._recv())
            if m.get("id") == self.n:
                return m.get("result", {}).get("result", {}).get("value")

    def wait(self, expr, fail, timeout=30):
        end = time.time() + timeout
        while time.time() < end:
            if self.eval(expr):
                return
            time.sleep(1)
        sys.exit("FAIL: " + fail)


FOCUS_JS = """(() => { const a = document.activeElement;
  if (!a || a === document.body) return 'body';
  if (a.id === 'search') return 'search';
  const t = (a.getAttribute('aria-label') || a.textContent || '').trim().replace(/\\s+/g, ' ').slice(0, 40);
  return (a.closest('#nav') ? 'menu:' : a.matches('a.card') ? 'card:' : a.tagName.toLowerCase() + ':') + t; })()"""


DPAD_DOWN, DPAD_CENTER, ENTER, BACK = 20, 23, 66, 4
DPAD_UP, DPAD_LEFT, DPAD_RIGHT = 19, 21, 22

adb("install", "-r", APK)
start = sessions()
print("server sessions at start:", start)

# 0. The app's own opening animation: the robot plays at launch, and a press of the remote skips it.
# (uiautomator waits for a still screen before it reads one, and the robot never keeps still, so
# the app's view list from dumpsys says whether its view is showing: V visible, G gone.)
def intro_view():
    m = re.search(r"\{[0-9a-f]+ ([VGI])[^}]*id/intro\}", adb("shell", "dumpsys", "activity", "top", check=False))
    return m.group(1) if m else ""


adb("shell", "am", "start", "-n", PKG + "/.MainActivity")
for _ in range(20):
    if intro_view() == "V":
        break
    time.sleep(0.5)
shot("0-intro")
assert intro_view() == "V", "the opening animation is not showing at launch (%r)" % intro_view()
time.sleep(3)
shot("0-intro-3s")
assert intro_view() == "V", "the opening animation ended by itself within 3 seconds (%r)" % intro_view()
key(DPAD_CENTER)
for _ in range(16):
    if intro_view() != "V":
        break
    time.sleep(0.5)
assert intro_view() != "V", "a press of the remote did not skip the opening animation"
wait_for("server")
print("ok: the opening animation plays at launch, and a press skips it")
adb("shell", "am", "force-stop", PKG)

# 1. Phone: a first launch shows the splash (the wordmark), then the connect screen.
adb("shell", "am", "start", "-n", PKG + "/.MainActivity", "--ez", "intro", "false")
for i in range(6):  # a few pictures while it starts, so one catches the splash
    time.sleep(0.4)
    shot("0-splash-%d" % i)
time.sleep(3)
wait_for("server")
shot("1-connect-screen")
print("ok: connect screen shown")

# 2. Not an Aurora server / nothing there.
tap("server")
type_text("10.0.2.2:9")
tap("go")
wait_for("error", text="reach")
shot("2-unreachable")
print("ok: unreachable server explained:", attr(node(dump(), "error"), "text")[:60])

# 3. Wrong password is reported, nobody is signed in.
adb("shell", "pm", "clear", PKG)
launch()
tap("server")
type_text("10.0.2.2")
tap("user")
type_text("admin")
tap("pass")
type_text("wrongpass")
key(ENTER)
wait_for("error", text="Wrong")
shot("3-wrong-password")
if sessions() != start:
    sys.exit("FAIL: a session was created with a wrong password")
print("ok: wrong password rejected")

# 4. Right password signs in and shows the library.
tap("pass")
type_text("secret123")
key(ENTER)
wait_sessions(start + 1)
wait_for("server", gone=True)
time.sleep(6)
shot("4-signed-in")
xml = dump()
print("ok: signed in; server sessions:", sessions())
print("web content visible to accessibility:", sorted(set(re.findall(r'text="([^"]{3,30})"', xml)))[:12])

# 5. Closing and reopening goes straight back in, without asking again.
adb("shell", "am", "force-stop", PKG)
launch()
time.sleep(8)
if node(dump(), "server") is not None:
    shot("5-asked-again")
    sys.exit("FAIL: the app asked for the server again after a restart")
if sessions() != start + 1:
    sys.exit("FAIL: reopening created another session")
shot("5-reopened")
print("ok: reopening keeps you signed in")

# 5b. Videos play in the app's own player. A file with HEVC picture and DTS sound is handed over
#     untouched; a Windows Media file, which Android cannot open, is converted by the server.
def media_id(title):
    db = sqlite3.connect("file:%s?mode=ro" % os.path.join(DATA, "aurora.db"), uri=True)
    try:
        row = db.execute("select id from media where title like ?", (title + "%",)).fetchone()
        return row[0] if row else None
    finally:
        db.close()


def saved_position(mid):
    db = sqlite3.connect("file:%s?mode=ro" % os.path.join(DATA, "aurora.db"), uri=True)
    try:
        row = db.execute("select max(position) from progress where media_id=?", (mid,)).fetchone()
        return (row[0] or 0) if row else 0
    finally:
        db.close()


def player_log():
    return adb("logcat", "-d", "-s", "AuroraPlayer:V", check=False)


def resumed():
    """The activity on screen, as Android reports it."""
    for l in adb("shell", "dumpsys", "activity", "activities", check=False).splitlines():
        if "mResumedActivity" in l or "topResumedActivity" in l:
            return l
    return ""


def play_and_check(title, mode, shot_name, controls=False):
    mid = media_id(title)
    if mid is None:
        sys.exit("FAIL: the server has no item called " + title)
    adb("logcat", "-c", check=False)
    adb("shell", "am", "start", "-n", PKG + "/.MainActivity", "--el", "play", str(mid))
    want = "playing id=%d mode=%s" % (mid, mode)
    end = time.time() + 90
    while time.time() < end and want not in player_log():
        time.sleep(2)
    log = player_log()
    if want not in log:
        shot(shot_name + "-failed")
        print(log[-3000:])
        sys.exit("FAIL: %s did not start playing as '%s'" % (title, mode))
    end = time.time() + 60
    while time.time() < end and saved_position(mid) < 5:
        time.sleep(2)
    shot(shot_name)
    if controls:
        # With the remote: OK shows the controls, and Back first hides them, as on other TV apps.
        key(DPAD_CENTER)
        time.sleep(1.5)
        key(BACK)
        time.sleep(2)
        if "PlayerActivity" not in resumed():
            sys.exit("FAIL: Back with the player's controls showing left the player instead of hiding them")
        print("ok: OK shows the player's controls and Back hides them first")
    key(BACK)
    time.sleep(3)
    if "PlayerActivity" in resumed():  # the controls were still showing
        key(BACK)
        time.sleep(3)
    pos = saved_position(mid)
    line = [l for l in player_log().splitlines() if "playing id=" in l][-1]
    if pos < 5:
        print(player_log()[-3000:])
        sys.exit("FAIL: %s played but the server has no saved position (%s)" % (title, pos))
    print("ok: %s -> %s, position saved at %ds" % (title, mode, pos))
    print("    " + line.split("AuroraPlayer:")[-1].strip()[:400])


play_and_check("Direct Play", "direct", "5b-direct-play", controls=True)
play_and_check("Windows Media", "converted", "5c-converted")
if node(dump(), "server") is not None:
    sys.exit("FAIL: leaving the player did not return to the library")

# 5d. A recording made from live TV plays in the same player, handed over untouched.
play_and_check("Recorded Show", "direct", "5d-recording")


# 5e. Live TV plays in the app's own live player; the remote's down key changes channel, and
#     leaving tells the server so the channel is freed.
def live_channels():
    db = sqlite3.connect("file:%s?mode=ro" % os.path.join(DATA, "aurora.db"), uri=True)
    try:
        return [r[0] for r in db.execute("select id from live_channels order by source_id, sort")]
    finally:
        db.close()


def live_log():
    return adb("logcat", "-d", "-s", "AuroraLive:V", check=False)


def wait_live(want, what, timeout=90):
    end = time.time() + timeout
    while time.time() < end and want not in live_log():
        time.sleep(2)
    if want not in live_log():
        shot("5e-live-failed")
        print(live_log()[-3000:])
        sys.exit("FAIL: " + what)


chans = live_channels()
if len(chans) != 2:
    sys.exit("FAIL: the server has %d live channels, expected 2" % len(chans))
adb("logcat", "-c", check=False)
adb("shell", "am", "start", "-n", PKG + "/.MainActivity", "--el", "live", str(chans[0]))
wait_live("live playing channel=%d " % chans[0], "the first live channel did not start in the app's player")
time.sleep(4)
shot("5e-live-tv")
wait_live("live info channel=%d name=Test News now=Evening News canRecord=true" % chans[0], "the live player does not know the channel name, what is on, or that an administrator may record", 30)
print("ok: live channel plays; overlay shows channel, programme and Record")
print("    " + [l for l in live_log().splitlines() if "live playing" in l][-1].split("AuroraLive:")[-1].strip()[:300])
key(DPAD_DOWN)
wait_live("live playing channel=%d " % chans[1], "remote 'down' did not switch to the next channel")
wait_live("live left channel=%d" % chans[0], "the server was not told the first channel was left", 20)
shot("5f-live-next-channel")
print("ok: remote 'down' switched channel")
key(BACK)
wait_live("live left channel=%d" % chans[1], "leaving the live player did not free the channel", 20)
time.sleep(3)
if node(dump(), "server") is not None:
    sys.exit("FAIL: leaving the live player did not return to the app")
print("ok: Back leaves live TV and frees the channel")

# 6. Android TV style: TV-sized screen, remote control keys only (no touch).
adb("shell", "pm", "clear", PKG)
adb("shell", "wm", "size", "1920x1080")
adb("shell", "wm", "density", "320")
adb("shell", "settings", "put", "system", "accelerometer_rotation", "0")
adb("shell", "settings", "put", "system", "user_rotation", "1")  # sideways, like a TV
time.sleep(3)
launch()
n = wait_for("server")
if attr(n, "focused") != "true":
    shot("6-no-focus")
    sys.exit("FAIL: on a TV the address field must have focus at start")
type_text("10.0.2.2")
hide_keyboard()
key(DPAD_DOWN)
if attr(wait_for("user"), "focused") != "true":
    sys.exit("FAIL: remote 'down' did not move to the username field")
type_text("admin")
hide_keyboard()
key(DPAD_DOWN)
type_text("secret123")
hide_keyboard()
key(DPAD_DOWN)
if attr(wait_for("go"), "focused") != "true":
    shot("6-button-not-focused")
    sys.exit("FAIL: remote 'down' did not reach the Connect button")
shot("6-tv-connect-screen")
key(DPAD_CENTER)
wait_sessions(start + 2)
wait_for("server", gone=True)
time.sleep(6)
shot("7-tv-signed-in")
print("ok: signed in on a TV-sized screen using only remote control keys")

# 7b. Around the library with the remote alone: real key presses, and in the page itself a check
# of where the highlight is after each one.
cdp = DevTools()
cdp.wait("!!document.querySelector('#nav a[data-r=\"/\"]') && !!document.querySelector('a.card')", "the library did not load in the app")
# The menus and screens are the app's own copy (assets/ui), with the server's version on the page.
own = cdp.eval("document.documentElement.getAttribute('data-screens') + ' ' + document.documentElement.getAttribute('data-version')")
if not own.startswith("app "):
    sys.exit("FAIL: the app is not showing its own screens (%s)" % own)
print("ok: the app shows its own menus and screens (server %s)" % own.split(" ")[1])
focus = lambda: cdp.eval(FOCUS_JS)
key(DPAD_DOWN)
if focus() == "body":
    shot("7b-nothing-chosen")
    sys.exit("FAIL: the remote's first press chose nothing")
# The menu is in the bar across the top on a TV, along the bottom on a narrow screen (or down the
# left side, as Aurora had it before).
where_menu = cdp.eval("(() => { const r = document.querySelector('#nav').getBoundingClientRect(); return r.height >= r.width ? 'side' : r.top < innerHeight / 2 ? 'top' : 'bottom'; })()")
to_menu, back, along, into = {"side": (DPAD_LEFT, DPAD_UP, DPAD_DOWN, DPAD_RIGHT), "top": (DPAD_UP, DPAD_LEFT, DPAD_RIGHT, DPAD_DOWN),
                              "bottom": (DPAD_DOWN, DPAD_LEFT, DPAD_RIGHT, DPAD_UP)}[where_menu]
print("layout: menu %s" % {"side": "down the side", "top": "across the top", "bottom": "along the bottom"}[where_menu])
for _ in range(15):
    if focus().startswith("menu:"):
        break
    key(to_menu)
if not focus().startswith("menu:"):
    shot("7b-no-menu")
    sys.exit("FAIL: the remote did not reach the menu (at %s)" % focus())
for _ in range(8):
    if focus() == "menu:Home":
        break
    key(back)
for _ in range(8):
    if focus() == "menu:Movies":
        break
    key(along)
if focus() != "menu:Movies":
    shot("7b-no-movies")
    sys.exit("FAIL: moving along the menu did not reach Movies (at %s)" % focus())
key(DPAD_CENTER)
cdp.wait("location.hash.startsWith('#/lib/')", "OK on Movies did not open the movies")
cdp.wait("[...document.querySelectorAll('#grid a.card .thumb')].length > 0 && [...document.querySelectorAll('#grid a.card .thumb')].every(t => t.getBoundingClientRect().height > 40)", "the movies' pictures are not shown (collapsed cards)")
print("ok: movie cards are drawn (engine: %s)" % cdp.eval("navigator.userAgent.match(/Chrome\\/[\\d.]+/)[0]"))
for _ in range(8):
    if focus().startswith("card:"):
        break
    key(into if focus().startswith("menu:") else DPAD_RIGHT if _ % 2 == 0 else DPAD_DOWN)
if not focus().startswith("card:"):
    shot("7b-no-card")
    sys.exit("FAIL: the remote did not reach a movie (at %s)" % focus())
title = focus()
key(DPAD_CENTER)
cdp.wait("location.hash.startsWith('#/item/')", "OK on %s did not open it" % title)
shot("7b-movie-page")
key(BACK)
cdp.wait("location.hash.startsWith('#/lib/')", "Back did not return to the movies")
print("ok: with the remote: menu, Movies, a movie and Back (%s)" % title)
# Up to the bar at the top and along it to search: moving never opens the keyboard by itself (it
# would take over the remote); OK on the search button opens the search box for typing.
for _ in range(16):
    if keyboard_shown():
        shot("7b-keyboard")
        sys.exit("FAIL: the keyboard opened while moving with the remote (at %s)" % focus())
    if focus() in ("search", "button:Search"):
        break
    in_bar = cdp.eval("!!document.activeElement.closest('#bar, #side')")
    key(DPAD_RIGHT if in_bar and where_menu == "top" else DPAD_RIGHT if focus() == "a:Aurora home" else DPAD_UP)
if focus() == "button:Search":
    key(DPAD_CENTER)
    time.sleep(1)
    if focus() != "search":
        shot("7b-search-closed")
        sys.exit("FAIL: OK on the search button did not open the search box (at %s)" % focus())
    print("ok: the remote reaches search in the top bar, and OK opens it")
elif focus() == "search":
    key(DPAD_DOWN)
    if focus() == "search" or keyboard_shown():
        shot("7b-stuck-search")
        sys.exit("FAIL: the remote is stuck in the search box")
    print("ok: the search box does not take over the remote")
else:
    print("note: the remote did not reach search on the way up (at %s)" % focus())

hide_keyboard()
# 7c. More free TV: the home screen's row of free apps. None is installed on the test device, so OK
# on one offers to get it (or, with no app store on the device, says so); Back closes that.
cdp.eval("document.activeElement && document.activeElement.blur(), location.hash = '/', 1")
cdp.wait("document.querySelectorAll('[data-free]').length > 0", "the More free TV row is not on the home screen")
free = json.loads(cdp.eval("AuroraApp.freeApps()"))
ids = [a["id"] for a in free["apps"]]
if ids != ["tubi", "pluto", "redbull", "nasa"] or any(a["installed"] for a in free["apps"]):
    sys.exit("FAIL: the app's free apps: %s" % free)
if cdp.eval("[...document.querySelectorAll('[data-free]')].map(e => e.dataset.free).join()") != "tubi,pluto,redbull,nasa":
    sys.exit("FAIL: the More free TV row: %s" % cdp.eval("[...document.querySelectorAll('[data-free]')].map(e => e.dataset.free).join()"))
cdp.eval("(() => { const t = document.querySelector('[data-free=\"tubi\"]'); t.scrollIntoView({ block: 'center' }); t.focus(); return 1; })()")
time.sleep(1)
key(DPAD_CENTER)
cdp.wait("!document.querySelector('#modal').hidden && /Tubi isn.t on this (TV|device) yet/.test(document.querySelector('#mbody').innerText)", "OK on Tubi did not offer to get it")
shot("7c-free-tv")
key(BACK)
cdp.wait("document.querySelector('#modal').hidden", "Back did not close the get-the-app dialog")
print("ok: More free TV: four free apps (store: %s); OK offers to get one that is not installed, Back closes it" % free["store"])

# 8. Back at the top level offers changing server; choosing it returns to the connect screen.
key(BACK)
time.sleep(2)
shot("8-back-menu")
xml = dump()
if "Change server or user" not in xml:
    # The web page may have had history to go back through first.
    for _ in range(4):
        key(BACK)
        time.sleep(2)
        xml = dump()
        if "Change server or user" in xml:
            break
if "Change server or user" not in xml:
    sys.exit("FAIL: Back did not offer the app menu")
key(DPAD_CENTER)  # first entry: Change server or user
# On a TV-shaped screen the form is scrolled to the password box (the address is filled in
# already), so the address box can be out of sight: the Connect button is always there.
wait_for("go")
shot("9-back-to-connect")
print("ok: Back menu returns to the connect screen")
adb("shell", "wm", "size", "reset")
adb("shell", "settings", "put", "system", "user_rotation", "0")
adb("shell", "wm", "density", "reset")
print("ALL ANDROID CHECKS PASSED")
