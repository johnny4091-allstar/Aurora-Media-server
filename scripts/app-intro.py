#!/usr/bin/env python3
"""Copies the opening animation (the robot that writes Aurora with a laser) into the Android app, so
the app plays it itself each time it opens, whatever version the server runs. It takes the splash
markup from internal/server/web/index.html, its styles from internal/look/style.css and
internal/server/web/intro.js as it is. Run it after changing any of those; "go test" fails until
the app's copy matches.

    python3 scripts/app-intro.py
"""
import os
import re
import shutil

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = os.path.join(ROOT, 'android', 'app', 'src', 'main', 'assets')
START, END = '/* ---------- the opening animation', '/* ---------- end of the opening animation ---------- */'

css = open(os.path.join(ROOT, 'internal', 'look', 'style.css'), encoding='utf-8').read()
css = css[css.index(START):css.index(END) + len(END)]
page = open(os.path.join(ROOT, 'internal', 'server', 'web', 'index.html'), encoding='utf-8').read()
markup = re.search(r'<div id="splash".*?\n', page).group(0).strip()

html = '''<!doctype html>
<!-- Made by scripts/app-intro.py from the server's opening animation. Do not edit. -->
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<style>
html,body{margin:0;height:100%%;overflow:hidden;background:#07080c}
%s
</style>
</head>
<body>
<script>window.auroraAppIntro = true;</script>
%s
<script src="intro.js"></script>
</body>
</html>
''' % (css, markup)

os.makedirs(OUT, exist_ok=True)
with open(os.path.join(OUT, 'intro.html'), 'w', encoding='utf-8', newline='\n') as f:
    f.write(html)
shutil.copyfile(os.path.join(ROOT, 'internal', 'server', 'web', 'intro.js'), os.path.join(OUT, 'intro.js'))
print('android/app/src/main/assets/intro.html, intro.js')
