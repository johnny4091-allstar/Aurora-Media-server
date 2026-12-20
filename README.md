# Aurora Media Server

A self-hosted media server for Windows and Linux (one program: `aurora.exe` on Windows, `aurora` on Linux). Website: https://aurora-media-server.netlify.app

## Features
- **Libraries** for Movies, TV Shows and Music with automatic filename parsing (`Name (2010).mkv`, `Show.S01E02.mkv`, `Artist/Album/01 - Track.flac`)
- **Web UI** (embedded, responsive, no internet needed): Home rows (Continue watching, Next up, Recently added), filter/sort/unwatched views, movie & show pages with seasons and episode thumbnails, album pages, live search (`/` to focus), toasts, admin dashboard with tabs
- **Player**: custom controls, keyboard shortcuts (Space/K, ←→ 5s, J/L 10s, ↑↓ volume, M, F, C subtitles, N next, 0-9 jump, Esc), speed, resume, auto-play next episode, subtitle picker, compatibility-mode toggle
- **Music**: albums, queue/shuffle bar that keeps playing while you browse, media-key support
- **Thumbnails** generated with ffmpeg for libraries without TMDb posters
- **Chromecast** (see below) and **DLNA/UPnP** for smart TVs, consoles and VLC
- **Installable app (PWA)** for phones/PCs, offline app shell, and D-pad/arrow-key navigation for TV browsers
- **Fix match**: admins can search TMDb and correct a wrong title/poster/summary
- **Security**: bcrypt passwords, login lockout after 10 failures/15 min, signed stream URLs, optional real TLS certificate
- **Direct play** with seeking, **automatic HLS transcoding** (ffmpeg) for formats browsers can't play (MKV, HEVC, AVI…)
- **Tracks**: audio-track switching (remembers your language), embedded subtitles extracted to WebVTT on demand and cached, sidecar `.srt`/`.vtt`, image subtitles (PGS/DVD) burned in via transcode
- **Smart playback**: ffprobe decides direct play vs HLS from the actual codecs; H.264 is remuxed (no re-encode) when only the container or audio is the problem; optional hardware encoders (NVENC/QSV/AMF) with a built-in test button
- **Wide codec support**: every player tells the server what it can decode, and gets the file untouched whenever it can play it. The Android / Android TV app has its own player (device decoders for HEVC, AV1, H.264, VP9, VP8, MPEG-4, MPEG-2, VC-1 where the device has them, plus bundled sound decoders for TrueHD, DTS, EAC3, AC3, ALAC, FLAC, Opus, Vorbis, AAC, MP3, PCM). When a device cannot decode something (for example WMA, or VC-1 on most phones) only that part is converted; HEVC video is passed through untouched when just the sound needs converting. Music in formats browsers lack (ALAC, WMA, AIFF…) is converted on the fly
- **Aurora Requests** (`cmd/aurora-requests`, its own installer `AuroraRequestsSetup.exe`): a separate request server on its own port (2028) with its own database. People sign in with their Aurora accounts, discover movies and series from TMDb (trending, popular, coming soon, genres, studios, networks, search, people, collections, watchlist), request movies, whole series or single seasons, and report problems. Admins approve or decline, set per-person permissions and limits, a blocklist, optional Radarr and Sonarr servers (with download progress) and notifications (email, Discord, Slack, Telegram, Pushover, Gotify, ntfy, webhook). It asks Aurora what is in the libraries (`GET /api/catalog`) and checks sign-ins with Aurora (`POST /api/auth/verify`), using an Aurora access key it makes during setup. Aurora can show it inside its own app: Settings → Request server takes the address and either its API key or an administrator's name and password; Aurora then passes `/api/rq/...` on to it for whoever is signed in
- **Multi-user** accounts (bcrypt), admin/non-admin roles, per-user progress
- **Metadata** (posters, summaries) from TMDb when you add an API key
- **Self-updater**: checks GitHub Releases, verifies SHA-256, swaps the binary and restarts (manual button or automatic)
- **Aurora Pass**: a paid key (Settings → Aurora Pass) for live TV and recording, watching away from home and graphics card conversion. Keys are checked with the licence server in `website/` and keep working for two weeks without internet. Nothing is locked until the pass is put on sale
- **Tray icon** (`AuroraTray.exe`, source in `cmd/aurora-tray`): shows that the server is running, opens it in the browser, and starts, stops or restarts it. It is carried inside `aurora.exe` in release builds and starts when you sign in to Windows
- **Windows service** with auto-restart; installer builds via Inno Setup
- **Linux**: a one-command installer (systemd service), Docker images, and plain downloads for 64-bit PCs and ARM

## Chromecast
Click the cast icon in the top bar (Chrome/Edge). The video moves to the TV and the player becomes a remote (play/pause, seek, volume, subtitles, next episode). Files a Chromecast can't decode (MKV, HEVC, …) are transcoded to H.264/AAC HLS automatically.
- The TV fetches media straight from the server using short-lived signed URLs (12h, scoped to one title), so it needs no login.
- Chrome only enables casting on `localhost` or **HTTPS**. Aurora also serves a self-signed HTTPS site on port **2027** (change/disable in Settings); from another PC use `https://<server>:2027` and accept the certificate warning once. A "🔒 Cast" button appears when you're on plain http.
- Open TCP 2026 in Windows Firewall (the installer does this).
- Limitations: the browser loads Google's `cast_sender.js`, so the *browser* needs internet; the page must stay open while casting (it is the remote); HLS transcodes are seekable only up to what ffmpeg has produced so far.

## DLNA / UPnP
Enable it in Settings → DLNA. The server then shows up as a source on TVs/consoles (Samsung, LG, Sony, Xbox, VLC → Local Network) with Movies / TV Shows / Music folders. Each title offers the original file plus a live H.264/AAC transcode for TVs that can't play it. DLNA has **no login**, so it is off by default and only answers private-network addresses. Discovery uses UDP 1900 (the installer opens it).

## Install as an app / TV browsers
Open Aurora over HTTPS (`https://<server>:2027`, or your own certificate in Settings) and use the browser's *Install* / *Add to Home screen*. On TV browsers, arrow keys + Enter navigate, Backspace goes back.

## Remote access
**Android & Android TV app:** each release includes `Aurora-android.apk`. Install it, type the server's address (just the numbers at home, e.g. `192.168.1.50`), then your username and password. It works with a TV remote and updates itself from GitHub releases. Source is in `android/`.

**Away from home:** in Settings → Phones & TVs, tick “Let me reach Aurora from the internet”. Aurora asks your router (UPnP) to forward the HTTPS port and shows the address to open on your phone. It needs a router with UPnP on and an internet connection with its own public address (not carrier-grade NAT); the page tells you when either is missing.

Without that option, Aurora is meant for your LAN. To reach it from outside another way, prefer a private tunnel (Tailscale/WireGuard) or put a reverse proxy with a real certificate in front of it, and set the certificate paths in Settings. Do not simply forward port 2026.

## Run
```
aurora.exe                         # console mode, http://localhost:2026
aurora.exe -service install        # (admin prompt) install + start as a Windows service
```
First visit creates the admin account. Put `ffmpeg.exe`/`ffprobe.exe` next to `aurora.exe` (or set the path in Settings) to enable transcoding and durations.
Data lives in `%ProgramData%\Aurora` (override with `-data` or `AURORA_DATA`).

## Linux
One command (Ubuntu, Debian, Fedora, Raspberry Pi OS and other systemd systems; 64-bit PC or ARM):
```
curl -fsSL https://aurora-media-server.netlify.app/install.sh | sudo sh               # install or update
curl -fsSL https://aurora-media-server.netlify.app/install.sh | sudo sh -s requests   # Aurora Requests
curl -fsSL https://aurora-media-server.netlify.app/install.sh | sudo sh -s uninstall  # remove (add --purge to delete data)
```
The script (`installer/install.sh`, published by `website/build.py`) checks the download against its `.sha256`, installs ffmpeg from the system's packages, makes a system account (`aurora`), puts the program in `/opt/aurora` and its data in `/var/lib/aurora`, sets up `aurora.service`, opens the ports if ufw or firewalld is on, and prints the address. The service account owns `/opt/aurora`, so Settings → Updates works; restarting is done by exiting and letting systemd start it again.

Docker (`docker/Dockerfile`, example in `docker/compose.yaml`): `ghcr.io/johnny4091-allstar/aurora` and `ghcr.io/johnny4091-allstar/aurora-requests`, for amd64 and arm64. Data goes in `/data`. Pass `/dev/dri` for Intel or AMD graphics (VA-API). In a container Aurora does not replace itself: pull the new image instead.

Plain downloads: `aurora-linux-amd64.tar.gz` and `aurora-linux-arm64.tar.gz` hold the program, a service file and a read-me.

## Releasing / updating
Push a tag (`git tag v0.2.0 && git push --tag`), or run the Release workflow. `.github/workflows/release.yml` builds `aurora-windows-amd64.exe`, its `.sha256`, and `AuroraSetup.exe`; `aurora-linux-amd64` and `aurora-linux-arm64` with their `.sha256` and `.tar.gz`; the same for Aurora Requests; the Android app; and pushes the Docker images. Running servers pick it up from Settings → Updates (or automatically if enabled). An update without a matching checksum asset is refused.

## Develop
```
go test ./...
go run ./cmd/aurora -data ./.data
GOOS=windows GOARCH=amd64 go build ./cmd/aurora
```

## Known limits / not yet built
- Native apps for iPhone, Apple TV, Roku and the Samsung/LG stores - use the browser, Chromecast or DLNA there (Android and Android TV have their own app)
- Burn-in of image subtitles is implemented and unit-tested at the command level but has not been run against a real PGS file
- Chromecast and DLNA have been tested against mocks/unit tests, not real devices
- Seeking in a live HLS transcode is limited to what ffmpeg has produced; no multi-bitrate adaptive streaming
- Per-user library permissions, parental controls, music playlists, update signing (integrity is SHA-256 over HTTPS from your repo)
- The Linux VA-API encoder has been checked at the command level, not on real Intel or AMD hardware
