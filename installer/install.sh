#!/bin/sh
# Installs Aurora Media Server (or Aurora Requests) on Linux as a systemd service.
#
#   curl -fsSL https://aurora-media-server.org/install.sh | sudo sh
#   curl -fsSL https://aurora-media-server.org/install.sh | sudo sh -s requests
#
# Run it again to update. To remove it (add --purge to delete Aurora's data too):
#
#   curl -fsSL https://aurora-media-server.org/install.sh | sudo sh -s uninstall
#   curl -fsSL https://aurora-media-server.org/install.sh | sudo sh -s requests uninstall
#
# Your media folders are never changed. The program goes in /opt/<name>, its data in
# /var/lib/<name>, and it runs as a system account of the same name.
set -eu

REPO="johnny4091-allstar/Aurora-Media-server"
DOWNLOAD="${AURORA_DOWNLOAD:-https://github.com/$REPO/releases/latest/download}"

APP=aurora
ACTION=install
PURGE=0
for a in "$@"; do
	case "$a" in
	requests | aurora-requests) APP=aurora-requests ;;
	aurora | server) APP=aurora ;;
	uninstall | remove) ACTION=uninstall ;;
	--purge) PURGE=1 ;;
	--print-unit) ACTION=unit ;;
	--print-readme) ACTION=readme ;;
	-h | --help) ACTION=help ;;
	*)
		echo "Unknown option: $a (try --help)" >&2
		exit 2
		;;
	esac
done

if [ "$APP" = aurora ]; then
	NAME="Aurora Media Server"
	PORT=2026
	TCP_PORTS="2026 2027" # the web page, and the secure port for casting and remote access
	UDP_PORTS="1900"      # smart TVs finding Aurora on the network (DLNA)
else
	NAME="Aurora Requests"
	PORT=2028
	TCP_PORTS="2028"
	UDP_PORTS=""
fi
PREFIX="/opt/$APP"
DATA="/var/lib/$APP"
UNIT="/etc/systemd/system/$APP.service"

# ---------------------------------------------------------------- output
if [ -t 1 ]; then
	B="$(printf '\033[1m')" G="$(printf '\033[32m')" Y="$(printf '\033[33m')" R="$(printf '\033[31m')" D="$(printf '\033[2m')" N="$(printf '\033[0m')"
else
	B="" G="" Y="" R="" D="" N=""
fi
ok() { printf '%s✓%s %s\n' "$G" "$N" "$*"; }
note() { printf '%s!%s %s\n' "$Y" "$N" "$*"; }
die() {
	printf '%s✗ %s%s\n' "$R" "$*" "$N" >&2
	exit 1
}

unit() {
	cat <<EOF
[Unit]
Description=$NAME
Documentation=https://aurora-media-server.org/support.html
Wants=network-online.target
After=network-online.target

[Service]
Type=simple
User=$APP
Group=$APP
ExecStart=$PREFIX/$APP -data $DATA
# Aurora restarts itself after an update by exiting; systemd starts it again.
Restart=always
RestartSec=3
NoNewPrivileges=yes
PrivateTmp=yes
ProtectSystem=full
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
EOF
}

readme() {
	cat <<EOF
$NAME for Linux: the program on its own
=====================================================

The easiest way to install it is the one command, which does everything below for you:

    curl -fsSL https://aurora-media-server.org/install.sh | sudo sh$([ "$APP" = aurora ] || printf ' -s requests')

To set it up by hand instead:

EOF
	if [ "$APP" = aurora ]; then
		cat <<EOF
1. Install ffmpeg from your system's software store, for example:
       sudo apt install ffmpeg        (Debian, Ubuntu, Raspberry Pi OS)
       sudo dnf install ffmpeg        (Fedora, with RPM Fusion)

2. Try it:
       ./$APP -data ~/.aurora
   then open http://<this computer's address>:$PORT in a browser.

EOF
	else
		cat <<EOF
1. Try it:
       ./$APP -data ~/.aurora-requests
   then open http://<this computer's address>:$PORT in a browser and connect it to Aurora.

EOF
	fi
	cat <<EOF
$([ "$APP" = aurora ] && echo 3 || echo 2). To start it with the computer, as a service:
       sudo useradd --system --home-dir $DATA --shell /usr/sbin/nologin $APP
       sudo mkdir -p $PREFIX $DATA
       sudo cp $APP $PREFIX/ && sudo chown -R $APP: $PREFIX $DATA
       sudo cp $APP.service /etc/systemd/system/
       sudo systemctl enable --now $APP

The service account must be able to read your media folders. Ports: $TCP_PORTS (TCP)$([ -n "$UDP_PORTS" ] && printf ', %s (UDP)' "$UDP_PORTS").
EOF
}

usage() {
	cat <<EOF
Installs $NAME on Linux as a service that starts with the computer.

  curl -fsSL https://aurora-media-server.org/install.sh | sudo sh [-s -- OPTIONS]

Options:
  requests     Aurora Requests instead of Aurora Media Server
  uninstall    remove it (your media is never touched)
  --purge      with uninstall: also delete its data in /var/lib
EOF
}

case "$ACTION" in
help)
	usage
	exit 0
	;;
unit)
	unit
	exit 0
	;;
readme)
	readme
	exit 0
	;;
esac

# Everything runs from main, called on the last line: piped from curl, the whole script is then
# read before any of it runs, so a program that reads its input cannot swallow the rest.
main() {
	# ---------------------------------------------------------------- checks
	[ "$(uname -s)" = Linux ] || die "This installer is for Linux."
	[ "$(id -u)" -eq 0 ] || die "Run it with sudo: curl -fsSL https://aurora-media-server.org/install.sh | sudo sh"
	command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ] ||
		die "This computer does not use systemd, which the installer sets Aurora up with. Use the Docker image or the plain download instead."

	fw() { # fw add|remove: open or close Aurora's ports in an active firewall
		if command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -q "Status: active"; then
			for p in $TCP_PORTS; do
				if [ "$1" = add ]; then ufw allow "$p/tcp" >/dev/null; else ufw delete allow "$p/tcp" >/dev/null 2>&1 || true; fi
			done
			for p in $UDP_PORTS; do
				if [ "$1" = add ]; then ufw allow "$p/udp" >/dev/null; else ufw delete allow "$p/udp" >/dev/null 2>&1 || true; fi
			done
			echo ufw
		elif command -v firewall-cmd >/dev/null 2>&1 && firewall-cmd --state >/dev/null 2>&1; then
			for p in $TCP_PORTS; do firewall-cmd --permanent "--$1-port=$p/tcp" >/dev/null 2>&1 || true; done
			for p in $UDP_PORTS; do firewall-cmd --permanent "--$1-port=$p/udp" >/dev/null 2>&1 || true; done
			firewall-cmd --reload >/dev/null 2>&1 || true
			echo firewalld
		fi
	}

	if [ "$ACTION" = uninstall ]; then
		printf '%sRemoving %s%s\n' "$B" "$NAME" "$N"
		if [ -f "$UNIT" ]; then
			systemctl disable --now "$APP" >/dev/null 2>&1 || true
			rm -f "$UNIT"
			systemctl daemon-reload
			ok "Stopped and removed the $APP service"
		fi
		rm -rf "$PREFIX"
		ok "Removed the program from $PREFIX"
		[ -n "$(fw remove)" ] && ok "Closed its ports in the firewall"
		if [ "$PURGE" = 1 ]; then
			rm -rf "$DATA"
			id "$APP" >/dev/null 2>&1 && userdel "$APP" >/dev/null 2>&1 || true
			ok "Deleted its data and the \"$APP\" account"
		else
			[ -d "$DATA" ] && ok "Kept its data in $DATA (run with --purge to delete it)"
		fi
		printf '%sDone.%s Your media folders were not touched.\n' "$B" "$N"
		exit 0
	fi

	case "$(uname -m)" in
	x86_64 | amd64) ARCH=amd64 KIND="a 64-bit PC" ;;
	aarch64 | arm64) ARCH=arm64 KIND="64-bit ARM" ;;
	*) die "$NAME runs on 64-bit PCs and 64-bit ARM computers (such as a Raspberry Pi 4 or 5 with a 64-bit system). This one is $(uname -m)." ;;
	esac
	OS="Linux"
	if [ -r /etc/os-release ]; then
		OS="$(. /etc/os-release && echo "${PRETTY_NAME:-Linux}")"
	fi

	fetch() { # fetch URL FILE
		if command -v curl >/dev/null 2>&1; then
			curl -fsSL --retry 3 -o "$2" "$1"
		elif command -v wget >/dev/null 2>&1; then
			wget -q -O "$2" "$1"
		else
			die "Neither curl nor wget is installed."
		fi
	}
	sha256() {
		if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | cut -d' ' -f1; else shasum -a 256 "$1" | cut -d' ' -f1; fi
	}

	printf '\n%s%s installer%s\n' "$B" "$NAME" "$N"
	ok "$OS on $KIND"

	# ---------------------------------------------------------------- download
	TMP="$(mktemp -d)"
	STAGE=""
	trap 'rm -rf "$TMP" ${STAGE:+"$STAGE"}' EXIT
	FILE="$APP-linux-$ARCH"
	fetch "$DOWNLOAD/$FILE" "$TMP/$APP" || die "Could not download $FILE. Check the internet connection and try again."
	fetch "$DOWNLOAD/$FILE.sha256" "$TMP/sum" || die "Could not download the checksum for $FILE."
	[ "$(sha256 "$TMP/$APP")" = "$(cut -d' ' -f1 "$TMP/sum" | tr 'A-F' 'a-f')" ] || die "The download is damaged (its checksum does not match). Please try again."
	chmod 0755 "$TMP/$APP"
	VERSION="$("$TMP/$APP" -version 2>/dev/null || echo "")"
	# The installed program belongs to the service account (it updates itself), so it is never run
	# as root here: only as that account, to read its version.
	WAS=""
	if [ -x "$PREFIX/$APP" ] && id "$APP" >/dev/null 2>&1; then
		if command -v runuser >/dev/null 2>&1; then
			WAS="$(runuser -u "$APP" -- "$PREFIX/$APP" -version 2>/dev/null || echo "")"
		elif command -v setpriv >/dev/null 2>&1; then
			WAS="$(setpriv --reuid="$APP" --regid="$(id -g "$APP")" --clear-groups -- "$PREFIX/$APP" -version 2>/dev/null || echo "")"
		fi
	fi
	ok "Downloaded $NAME ${VERSION:-} and checked it"

	# ---------------------------------------------------------------- ffmpeg
	if [ "$APP" = aurora ]; then
		if ! command -v ffmpeg >/dev/null 2>&1; then
			if command -v apt-get >/dev/null 2>&1; then
				DEBIAN_FRONTEND=noninteractive apt-get update -qq >/dev/null 2>&1 || true
				DEBIAN_FRONTEND=noninteractive apt-get install -y -qq ffmpeg >/dev/null 2>&1 || true
			elif command -v dnf >/dev/null 2>&1; then
				dnf install -y -q ffmpeg >/dev/null 2>&1 || dnf install -y -q ffmpeg-free >/dev/null 2>&1 || true
			elif command -v pacman >/dev/null 2>&1; then
				pacman -Sy --noconfirm --needed ffmpeg >/dev/null 2>&1 || true
			elif command -v zypper >/dev/null 2>&1; then
				zypper --non-interactive install ffmpeg >/dev/null 2>&1 || true
			fi
			if command -v ffmpeg >/dev/null 2>&1; then
				ok "Installed ffmpeg from ${OS%% *}'s software store"
			else
				note "Could not install ffmpeg. Install it from your system's software store; until then, files that need converting will not play."
			fi
		else
			ok "ffmpeg is already installed"
		fi
		if command -v ffmpeg >/dev/null 2>&1 && ! ffmpeg -hide_banner -encoders 2>/dev/null | grep -q libx264; then
			note "This ffmpeg cannot make H.264 video (libx264), which Aurora converts to. On Fedora, enable RPM Fusion and install its ffmpeg."
		fi
	fi

	# ---------------------------------------------------------------- account and files
	if ! id "$APP" >/dev/null 2>&1; then
		SHELL_NO="$(command -v nologin || echo /bin/false)"
		useradd --system --home-dir "$DATA" --no-create-home --shell "$SHELL_NO" "$APP" 2>/dev/null ||
			adduser --system --home "$DATA" --no-create-home --group "$APP" >/dev/null 2>&1 ||
			die "Could not make the \"$APP\" system account."
		ok "Made a system account called \"$APP\" for the server"
	fi
	if [ "$APP" = aurora ]; then # the graphics card, for faster video conversion
		for g in video render; do
			getent group "$g" >/dev/null 2>&1 && usermod -aG "$g" "$APP" 2>/dev/null || true
		done
	fi
	mkdir -p "$PREFIX" "$DATA"
	# The new program is made ready in a folder only root can write to, on the same disk, then
	# renamed into place: a rename replaces whatever is there (even a link the service account
	# put there) and never writes through it. Replacing a running program this way is safe.
	STAGE="$(mktemp -d "$(dirname "$PREFIX")/.$APP-install.XXXXXX")"
	cp "$TMP/$APP" "$STAGE/$APP"
	chmod 0755 "$STAGE/$APP"
	if [ -d "$PREFIX/$APP" ] && [ ! -L "$PREFIX/$APP" ]; then rm -rf "${PREFIX:?}/${APP:?}"; fi
	mv -f "$STAGE/$APP" "$PREFIX/$APP"
	rmdir "$STAGE" && STAGE=""
	# The service owns its program so that it can install updates itself.
	chown -R "$APP:" "$PREFIX" "$DATA"
	chmod 0750 "$DATA"
	ok "Installed the program in $PREFIX"
	ok "$NAME's data lives in $DATA"

	# ---------------------------------------------------------------- service
	unit >"$UNIT"
	systemctl daemon-reload
	systemctl enable "$APP" >/dev/null 2>&1
	systemctl restart "$APP"
	ok "Started the $APP service; it starts with the computer"
	case "$(fw add)" in
	ufw | firewalld) ok "Opened its ports in the firewall ($TCP_PORTS)" ;;
	esac

	# Wait for it to answer.
	up=0
	for _ in $(seq 1 30); do
		if command -v curl >/dev/null 2>&1; then
			curl -fs -o /dev/null "http://127.0.0.1:$PORT/api/status" && up=1 && break
		else
			wget -q -O /dev/null "http://127.0.0.1:$PORT/api/status" && up=1 && break
		fi
		sleep 1
	done
	[ "$up" = 1 ] || die "$NAME did not start. See what happened with: journalctl -u $APP -n 50"

	IP="$(ip -4 route get 1.1.1.1 2>/dev/null | sed -n 's/.* src \([0-9.]*\).*/\1/p' | head -n 1)"
	[ -n "$IP" ] || IP="$(hostname -I 2>/dev/null | cut -d' ' -f1)"
	[ -n "$IP" ] || IP="localhost"

	echo
	if [ -n "$WAS" ] && [ "$WAS" != "$VERSION" ]; then
		printf '%s%s was updated from %s to %s.%s Open it at:\n' "$B" "$NAME" "$WAS" "$VERSION" "$N"
	elif [ -n "$WAS" ]; then
		printf '%s%s %s is running.%s Open it at:\n' "$B" "$NAME" "$VERSION" "$N"
	elif [ "$APP" = aurora ]; then
		printf '%s%s is running.%s Finish setting it up in a browser:\n' "$B" "$NAME" "$N"
	else
		printf '%s%s is running.%s Connect it to Aurora in a browser:\n' "$B" "$NAME" "$N"
	fi
	printf '    http://%s:%s\n\n' "$IP" "$PORT"
	if [ "$APP" = aurora ] && [ -z "$WAS" ]; then
		printf '%sAurora reads your media as the "%s" account. If a folder does not show up, let it in with:\n' "$D" "$APP"
		printf '    sudo setfacl -R -m u:%s:rX /path/to/your/media%s\n' "$APP" "$N"
	fi
}

main
