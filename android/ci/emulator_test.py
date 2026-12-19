#!/usr/bin/env python3
"""Drives the real app on an Android emulator against a real Aurora server on the host.

Usage: emulator_test.py <apk> <server data dir> <screenshot dir>
The server must already run on the host's port 2026 (10.0.2.2 from the emulator) with an
administrator "admin" / "secret123".
"""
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
    adb("shell", "am", "start", "-W", "-n", PKG + "/.MainActivity")
    time.sleep(3)


DPAD_DOWN, DPAD_CENTER, ENTER, BACK = 20, 23, 66, 4

adb("install", "-r", APK)
start = sessions()
print("server sessions at start:", start)

# 1. Phone: a first launch shows the splash (the wordmark), then the connect screen.
adb("shell", "am", "start", "-n", PKG + "/.MainActivity")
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


def play_and_check(title, mode, shot_name):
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
    key(BACK)
    time.sleep(3)
    pos = saved_position(mid)
    line = [l for l in player_log().splitlines() if "playing id=" in l][-1]
    if pos < 5:
        print(player_log()[-3000:])
        sys.exit("FAIL: %s played but the server has no saved position (%s)" % (title, pos))
    print("ok: %s -> %s, position saved at %ds" % (title, mode, pos))
    print("    " + line.split("AuroraPlayer:")[-1].strip()[:400])


play_and_check("Direct Play", "direct", "5b-direct-play")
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

hide_keyboard()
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
wait_for("server")
shot("9-back-to-connect")
print("ok: Back menu returns to the connect screen")
adb("shell", "wm", "size", "reset")
adb("shell", "wm", "density", "reset")
print("ALL ANDROID CHECKS PASSED")
