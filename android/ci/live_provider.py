#!/usr/bin/env python3
"""A stand-in TV provider for the emulator test: a playlist, a guide and two endless test channels.

Usage: live_provider.py [port]   (needs ffmpeg on the PATH)
"""
import http.server
import socketserver
import subprocess
import sys
import time

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 9922
BASE = "http://127.0.0.1:%d" % PORT
CHANNELS = [("101", "Test News", "news", "testsrc2", "Evening News"), ("102", "Test Sports", "sports", "smptebars", "Match of the Day")]


def playlist():
    out = ['#EXTM3U url-tvg="%s/guide.xml"' % BASE]
    for num, name, key, _, _ in CHANNELS:
        out.append('#EXTINF:-1 tvg-id="%s" tvg-chno="%s" group-title="Test",%s' % (key, num, name))
        out.append("%s/stream/%s.ts" % (BASE, key))
    return "\n".join(out) + "\n"


def guide():
    start = int(time.time()) // 3600 * 3600 - 3600
    stamp = lambda t: time.strftime("%Y%m%d%H%M%S +0000", time.gmtime(t))
    out = ["<tv>"]
    for _, name, key, _, show in CHANNELS:
        for i in range(12):
            out.append('<programme start="%s" stop="%s" channel="%s"><title>%s</title></programme>' % (stamp(start + i * 7200), stamp(start + (i + 1) * 7200), key, show))
    return "\n".join(out) + "</tv>"


class Handler(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def text(self, body, kind):
        data = body.encode()
        self.send_response(200)
        self.send_header("Content-Type", kind)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        path = self.path.split("?")[0]
        if path == "/list.m3u":
            return self.text(playlist(), "audio/x-mpegurl")
        if path == "/guide.xml":
            return self.text(guide(), "application/xml")
        pattern = {"/stream/%s.ts" % c[2]: c[3] for c in CHANNELS}.get(path)
        if not pattern:
            self.send_error(404)
            return
        self.send_response(200)
        self.send_header("Content-Type", "video/mp2t")
        self.end_headers()
        proc = subprocess.Popen(["ffmpeg", "-v", "error", "-re", "-f", "lavfi", "-i", pattern + "=size=640x360:rate=25", "-f", "lavfi", "-i", "sine=frequency=330",
                                 "-c:v", "libx264", "-preset", "ultrafast", "-tune", "zerolatency", "-g", "25", "-pix_fmt", "yuv420p", "-b:v", "800k",
                                 "-c:a", "aac", "-b:a", "96k", "-f", "mpegts", "-"], stdout=subprocess.PIPE)
        try:
            while True:
                chunk = proc.stdout.read(16384)
                if not chunk:
                    break
                self.wfile.write(chunk)
        except Exception:
            pass
        finally:
            proc.kill()


class Server(socketserver.ThreadingMixIn, http.server.HTTPServer):
    daemon_threads = True
    allow_reuse_address = True


Server(("127.0.0.1", PORT), Handler).serve_forever()
