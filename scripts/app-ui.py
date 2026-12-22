#!/usr/bin/env python3
"""Copies Aurora's screens (the page, its scripts, styles, fonts and icons) into the Android app, so
the app shows its own copy: the menus, home screen, settings and the rest come with the app and
change when the app is updated. The server still supplies everything else (films, pictures,
settings and progress). Run it after changing the interface; "go test" fails until the app's copy
matches.

    scripts/legacy-js.sh && python3 scripts/app-ui.py

NEEDS_SERVER is the oldest server whose API these screens work with. With an older server the app
uses the server's own screens instead. Raise it when the screens start using something a server
does not have yet.
"""
import json
import os
import runpy
import shutil

NEEDS_SERVER = "1.0.27"  # the first to put its version in its page, which is how the app tells

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = os.path.join(ROOT, 'android', 'app', 'src', 'main', 'assets', 'ui')
WEB = os.path.join(ROOT, 'internal', 'server', 'web')
LOOK = os.path.join(ROOT, 'internal', 'look')

# served path -> source file
FILES = {
    '/index.html': os.path.join(WEB, 'index.html'),
    '/app.js': os.path.join(WEB, 'app.js'),
    '/app.legacy.js': os.path.join(WEB, 'app.legacy.js'),
    '/intro.js': os.path.join(WEB, 'intro.js'),
    '/hls.min.js': os.path.join(WEB, 'hls.min.js'),
    '/icon-192.png': os.path.join(WEB, 'icon-192.png'),
    '/icon-512.png': os.path.join(WEB, 'icon-512.png'),
    '/manifest.webmanifest': os.path.join(WEB, 'manifest.webmanifest'),
    '/style.css': os.path.join(LOOK, 'style.css'),
    '/compat.js': os.path.join(LOOK, 'compat.js'),
    '/art.js': os.path.join(LOOK, 'art.js'),
    '/requests.js': os.path.join(LOOK, 'requests.js'),
    '/requests.legacy.js': os.path.join(LOOK, 'requests.legacy.js'),
}
for f in sorted(os.listdir(os.path.join(LOOK, 'fonts'))):
    FILES['/fonts/' + f] = os.path.join(LOOK, 'fonts', f)

if os.path.isdir(OUT):
    shutil.rmtree(OUT)
for path, src in FILES.items():
    dst = os.path.join(OUT, path.lstrip('/'))
    os.makedirs(os.path.dirname(dst), exist_ok=True)
    if path == '/index.html':  # marked, so the app (and its tests) can tell its own copy is showing
        page = open(src, encoding='utf-8').read()
        assert page.count('<html lang="en">') == 1
        with open(dst, 'w', encoding='utf-8', newline='\n') as f:
            f.write(page.replace('<html lang="en">', '<html lang="en" data-screens="app">'))
    else:
        shutil.copyfile(src, dst)
with open(os.path.join(OUT, 'screens.json'), 'w', encoding='utf-8', newline='\n') as f:
    json.dump({'needsServer': NEEDS_SERVER, 'files': sorted(FILES)}, f, indent=1)
    f.write('\n')
print('android/app/src/main/assets/ui: %d files' % len(FILES))
runpy.run_path(os.path.join(ROOT, 'scripts', 'app-intro.py'))  # and the opening animation the app plays itself
