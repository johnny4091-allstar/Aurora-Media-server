#!/bin/sh
# Makes copies of the web interface's scripts that older TV browsers can read (Chrome 53 and up:
# Fire TV and Android TV boxes whose web engine is not updated, older Samsung and LG TVs). The
# page loads them only where today's JavaScript cannot be read. Run it after changing app.js or
# requests.js; "go test" fails until the copies match.
#
#   scripts/legacy-js.sh
set -eu
cd "$(dirname "$0")/.."
ESBUILD="npx --yes esbuild@0.24.2"
build() {
	src=$1 out=$2
	sum=$(tr -d '\r' < "$src" | sha256sum | cut -d' ' -f1)
	{
		printf '// Made by scripts/legacy-js.sh from %s (sha256 %s), for older TV browsers. Do not edit.\n' "$(basename "$src")" "$sum"
		$ESBUILD "$src" --target=chrome53 --charset=utf8 --log-level=warning
	} > "$out.tmp"
	# Chrome 53 reads JavaScript up to ES2016: check the copy is no newer than that.
	npx --yes acorn@8 --ecma2016 --silent "$out.tmp" || { echo "$out would not run on older TVs" >&2; exit 1; }
	mv "$out.tmp" "$out"
	echo "$out"
}
build internal/server/web/app.js internal/server/web/app.legacy.js
build internal/look/requests.js internal/look/requests.legacy.js
