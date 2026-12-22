#!/usr/bin/env bash
# Takes the Aurora Guide's pictures again, from a real Aurora with demo files, after the app has
# changed. Needs Go, ffmpeg, Python 3, Node and Playwright (npm i -D playwright; npx playwright
# install chromium). Then rebuild the website: python3 website/build.py
#
#   website/guide/make-shots.sh
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
W="$(mktemp -d)"
cleanup() { kill $(jobs -p) 2>/dev/null || true; rm -rf "$W"; }
trap cleanup EXIT
PORT=9876 LIVE=9877

# The pictures show the newest release's number, not the 0.1.0 of a build from source.
VERSION="${VERSION:-$(curl -fsS https://api.github.com/repos/johnny4091-allstar/Aurora-Media-server/releases/latest 2>/dev/null | sed -n 's/.*"tag_name": *"v\{0,1\}\([^"]*\)".*/\1/p' | head -1)}"
VERSION="${VERSION:-1.0.0}"
echo "Building Aurora $VERSION…"
(cd "$ROOT" && go build -ldflags "-X github.com/johnny4091-allstar/aurora-media-server/internal/version.Current=$VERSION" -o "$W/aurora" ./cmd/aurora)

echo "Making demo files…"
# Each film is a colour wash with its name on it, so the pictures look like a real library.
clip() { # file seconds title colour colour
  mkdir -p "$(dirname "$1")"
  ffmpeg -nostdin -loglevel error -f lavfi -i "gradients=size=640x360:rate=5:duration=$2:c0=$4:c1=$5:x0=0:y0=0:x1=640:y1=360:speed=0.01" \
    -f lavfi -i "sine=frequency=330:duration=$2" \
    -vf "drawtext=font='DejaVu Serif':text='$3':fontcolor=white:fontsize=50:x=(w-text_w)/2:y=(h-text_h)/2:shadowcolor=black@0.5:shadowx=2:shadowy=3" \
    -c:v libx264 -preset ultrafast -c:a aac -shortest "$1"
}
while IFS='|' read -r m a b; do
  clip "$W/media/Movies/$m/$m.mp4" 120 "${m% (*}" "$a" "$b"
done <<'LIST'
Northern Lights (2024)|0x0f2b5b|0x2fb79a
Salt and Iron (2022)|0x3b1d12|0xc0632d
Quiet Orbit (2020)|0x0b0b2a|0x6a4bd8
Amber Dunes (2022)|0x5a2a08|0xe6a23c
Glass Houses (2017)|0x10303a|0x8fd3e8
Hollow Pines (2023)|0x0d2214|0x4f8f4a
Silver Tide (2021)|0x1b2333|0x9aa8c2
Outer Ring (2024)|0x2a0b2e|0xd0457a
LIST
while IFS='|' read -r s a b; do
  for e in 01 02 03; do clip "$W/media/TV Shows/$s/Season 1/$s S01E$e.mp4" 60 "$s" "$a" "$b"; done
done <<'LIST'
The Long Coast|0x0a3049|0x3aa6c9
Night Shift|0x120c24|0x7b3fa0
Wild Garden|0x1d3311|0xa3c14a
LIST

echo "Starting Aurora and a stand-in TV provider…"
mkdir -p "$W/data"
printf '{"port":%d,"httpsPort":2027,"serverName":"Living room PC","dlnaEnabled":true}\n' "$PORT" > "$W/data/config.json"
AURORA_PASS_REQUIRED=0 AURORA_INTRO=off "$W/aurora" -data "$W/data" > "$W/aurora.log" 2>&1 &
python3 "$ROOT/android/ci/live_provider.py" "$LIVE" > "$W/live.log" 2>&1 &
for _ in $(seq 1 30); do curl -sf "http://127.0.0.1:$PORT/api/status" > /dev/null && break; sleep 1; done

echo "Taking the pictures…"
node "$ROOT/website/guide/shoot.cjs" "http://127.0.0.1:$PORT" "$W/media" "http://127.0.0.1:$LIVE/list.m3u"
