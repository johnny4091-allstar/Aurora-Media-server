#!/usr/bin/env python3
"""Gives the test server live TV: adds the stand-in provider and makes one short recording.

Usage: live_setup.py <server address> <provider address>   (administrator "admin" / "secret123")
"""
import http.cookiejar
import json
import sys
import time
import urllib.request

SERVER, PROVIDER = sys.argv[1].rstrip("/"), sys.argv[2].rstrip("/")
opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))


def call(method, path, body=None):
    req = urllib.request.Request(SERVER + path, method=method, data=json.dumps(body).encode() if body is not None else None, headers={"Content-Type": "application/json"})
    with opener.open(req, timeout=90) as r:
        return json.loads(r.read() or b"null")


call("POST", "/api/login", {"name": "admin", "password": "secret123"})
call("POST", "/api/live/sources", {"kind": "m3u", "name": "Test provider", "url": PROVIDER + "/list.m3u"})
channels = call("GET", "/api/live/channels")["channels"]
if len(channels) != 2:
    sys.exit("FAIL: expected 2 live channels, got %d" % len(channels))
print("live channels:", [(c["id"], c["name"]) for c in channels])

rec = call("POST", "/api/live/recordings", {"channelId": channels[0]["id"], "minutes": 5, "title": "Recorded Show"})
time.sleep(40)
call("DELETE", "/api/live/recordings/%d" % rec["id"])
for _ in range(30):
    mine = [r for r in call("GET", "/api/live/recordings")["recordings"] if r["id"] == rec["id"]]
    if mine and mine[0]["status"] == "done" and mine[0]["mediaId"]:
        print("recording ready: %d bytes, plays as item %d" % (mine[0]["size"], mine[0]["mediaId"]))
        sys.exit(0)
    time.sleep(1)
sys.exit("FAIL: the recording was not finished: %r" % mine)
