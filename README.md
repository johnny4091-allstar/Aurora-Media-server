<p align="center">
  <a href="https://aurora-media-server.org">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="docs/readme/banner-dark.png">
      <img alt="Aurora Media Server" src="docs/readme/banner-light.png" width="620">
    </picture>
  </a>
</p>

<p align="center">
  <a href="https://github.com/johnny4091-allstar/Aurora-Media-server/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/johnny4091-allstar/Aurora-Media-server/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/johnny4091-allstar/Aurora-Media-server/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/johnny4091-allstar/Aurora-Media-server?label=release&color=7aa8ff"></a>
  <a href="https://github.com/johnny4091-allstar/Aurora-Media-server/releases"><img alt="Downloads" src="https://img.shields.io/github/downloads/johnny4091-allstar/Aurora-Media-server/total?color=5eead4"></a>
  <a href="#get-aurora"><img alt="Platforms" src="https://img.shields.io/badge/platforms-Windows%20%7C%20Linux%20%7C%20Android%20%7C%20Android%20TV-8b7bff"></a>
  <a href="#docker"><img alt="Docker" src="https://img.shields.io/badge/docker-amd64%20%7C%20arm64-2496ED?logo=docker&logoColor=white"></a>
  <a href="go.mod"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/johnny4091-allstar/Aurora-Media-server?logo=go&logoColor=white"></a>
  <a href="https://aurora-media-server.org/guide/"><img alt="The Aurora Guide" src="https://img.shields.io/badge/docs-the%20Aurora%20Guide-5eead4"></a>
  <a href="https://aurora-media-server.org"><img alt="Website" src="https://img.shields.io/badge/website-aurora--media--server.org-0b0d14"></a>
</p>

Aurora is a self-hosted media server for Windows and Linux, with its own app for Android and Android TV. Keep your films, TV shows and music on one computer at home, and watch them on every screen you own: the TV, a phone, a tablet or any web browser, at home or away. Your library stays on your own computer.

## Get Aurora

* [**Windows**](https://github.com/johnny4091-allstar/Aurora-Media-server/releases/latest/download/AuroraSetup.exe): download `AuroraSetup.exe` and run it. Aurora starts with Windows and lives in the tray.
* [**Linux**](#linux): one command for Ubuntu, Debian, Fedora, Raspberry Pi OS and other systemd systems, on 64-bit PCs and ARM.
  ```sh
  curl -fsSL https://aurora-media-server.org/install.sh | sudo sh
  ```
* [**Docker**](#docker): `ghcr.io/johnny4091-allstar/aurora`, for amd64 and arm64.
* [**Android and Android TV**](https://github.com/johnny4091-allstar/Aurora-Media-server/releases/latest/download/Aurora-android.apk): install `Aurora-android.apk` on a phone, tablet, Google TV, Fire TV or any Android TV box.
* [**The Aurora Guide**](https://aurora-media-server.org/guide/): step-by-step help for everything, from the first install to live TV.

Aurora is free to download. Live TV and recording, watching away from home and graphics-card conversion are part of [Aurora Pass](https://aurora-media-server.org/pricing.html), the optional upgrade.

## About Aurora

Aurora turns a Windows or Linux computer into a private streaming service for your household. Point it at your folders, and it finds the films, series and albums in them, fetches posters and summaries, and keeps everyone's place in what they are watching. Every phone, TV and browser in the house then sees the same library, with its own sign-in for each person.

It is a single program with everything built in: the web app, the player, live TV, recording, casting and the update system. There is no account to create with us, and nothing to set up in the cloud.

## Beautiful on every screen

One design that fits the screen it is on. On a TV it is made for the remote: big focus rings, a menu across the top, and Back that always does what you expect. On a phone it is compact, with a menu along the bottom and controls that suit your thumb. In a browser it is a full streaming site, and it installs as an app. A little robot writes "Aurora" with a laser each time it opens.

<p align="center">
  <img alt="Aurora on a TV, a phone and in a web browser" src="docs/readme/devices.png" width="900">
</p>

The Android and Android TV app carries its own copy of the screens, so its menus change when the app updates, whatever version the server runs. It plays video with the device's own decoders, and works with older TVs and boxes too, from Android 5.1 on.

## Plays everything

Aurora asks each device what it can play, and sends the file as it is whenever it can. When something does not suit the device, only that part is converted: just the sound, or just the container, without touching the picture. When the picture itself has to change, a graphics card does the work, with NVENC, Quick Sync, AMF or VA-API.

<p align="center">
  <img alt="Direct Play, or converting only what is needed, to the Aurora app, browsers, Chromecast and smart TVs" src="docs/readme/playback.png" width="860">
</p>

* **Video**: HEVC, AV1, H.264, VP9, VP8, MPEG-4, MPEG-2 and VC-1, as far as the device can decode them.
* **Sound**: TrueHD, DTS, E-AC-3, AC-3, ALAC, FLAC, Opus, Vorbis, AAC, MP3 and PCM in the app; other formats are converted on the fly.
* **Subtitles and tracks**: text subtitles inside the file or beside it (`.srt`, `.vtt`), image subtitles burned in when needed, and the audio language you chose last time.
* **Casting**: Chromecast from the browser, and DLNA for smart TVs, games consoles and VLC.

## Made for the whole household

Everyone gets their own sign-in, their own place in every show, and their own list. The home screen picks up where you left off, **For You** suggests what to watch next, and the **Calendar** shows new episodes, recordings and what was just added.

<p align="center">
  <img alt="The Calendar: new episodes, recordings and what was just added" src="docs/readme/calendar.jpg" width="900">
</p>

**Aurora Requests**, a companion server, lets the household ask for films and series: people browse what is popular, coming soon or by genre, ask for what they want, and the administrator approves it, with Radarr and Sonarr if you use them.

## Live TV and recording

Add your TV provider's channel list (M3U, Xtream Codes or an HDHomeRun tuner) and its programme guide (XMLTV). Watch live in the app or a browser, change channel with the remote, and record a programme, or every episode of a series, from the guide.

<p align="center">
  <img alt="The live TV guide" src="docs/readme/live-tv.jpg" width="900">
</p>

## Looks after itself

* **Updates itself**: Aurora checks for new versions, verifies each download against its SHA-256 checksum, and restarts into it. The Android app updates itself too.
* **Runs in the background**: a Windows service with a tray icon, a systemd service on Linux, or a container.
* **Keeps your library tidy**: it notices new files, fills in missing posters, and lets you fix a wrong match.
* **Backs itself up every day**: users, watch history, lists and settings. Your films are never touched.
* **An Overview** shows at a glance whether anything needs you.

## Private and secure

* Passwords are stored with bcrypt, and sign-ins lock after repeated failures.
* Video links are signed, short-lived and only work for one title.
* HTTPS on its own port, with a certificate Aurora makes itself or one of your own.
* DLNA is off until you turn it on, and only answers your home network.
* Watching away from home is a choice in Settings: Aurora asks your router to open the HTTPS port and tells you when that is not possible.

## Documentation

* [Install on Windows](https://aurora-media-server.org/guide/install-windows.html) · [Install on Linux](https://aurora-media-server.org/guide/install-linux.html) · [The Android and Android TV app](https://aurora-media-server.org/guide/android-app.html)
* [Add a library](https://aurora-media-server.org/guide/add-a-library.html) · [How to name your files](https://aurora-media-server.org/guide/naming-files.html) · [Which devices work](https://aurora-media-server.org/guide/which-devices.html)
* [Add live TV](https://aurora-media-server.org/guide/add-live-tv.html) · [Record](https://aurora-media-server.org/guide/record.html) · [Watch away from home](https://aurora-media-server.org/guide/away-from-home.html)
* [Updates](https://aurora-media-server.org/guide/updates.html) · [Backups](https://aurora-media-server.org/guide/backups.html) · [All guides](https://aurora-media-server.org/guide/)

<details>
<summary><b>Installing in more detail</b></summary>

### Windows

`AuroraSetup.exe` installs Aurora as a Windows service that restarts by itself, opens TCP 2026 (and UDP 1900 for DLNA) in Windows Firewall, and adds the tray icon (`AuroraTray.exe`, source in `cmd/aurora-tray`), which shows that the server is running and opens, starts, stops or restarts it. Without the installer:

```
aurora.exe                         # console mode, http://localhost:2026
aurora.exe -service install        # (admin prompt) install and start as a Windows service
```

The first visit creates the administrator account. Put `ffmpeg.exe` and `ffprobe.exe` next to `aurora.exe` (or set the path in Settings) for conversion and durations. Data lives in `%ProgramData%\Aurora` (change it with `-data` or `AURORA_DATA`).

### Linux

```
curl -fsSL https://aurora-media-server.org/install.sh | sudo sh               # install or update
curl -fsSL https://aurora-media-server.org/install.sh | sudo sh -s requests   # Aurora Requests
curl -fsSL https://aurora-media-server.org/install.sh | sudo sh -s uninstall  # remove (add --purge to delete data)
```

The script (`installer/install.sh`, published by `website/build.py`) checks the download against its `.sha256`, installs ffmpeg from the system's packages, makes a system account (`aurora`), puts the program in `/opt/aurora` and its data in `/var/lib/aurora`, sets up `aurora.service`, opens the ports if ufw or firewalld is on, and prints the address. The service account owns `/opt/aurora`, so Settings → Updates works; restarting is done by exiting and letting systemd start it again.

Plain downloads: `aurora-linux-amd64.tar.gz` and `aurora-linux-arm64.tar.gz` hold the program, a service file and a read-me.

### Docker

Images: `ghcr.io/johnny4091-allstar/aurora` and `ghcr.io/johnny4091-allstar/aurora-requests`, for amd64 and arm64 (`docker/Dockerfile`, example in `docker/compose.yaml`). Data goes in `/data`. Pass `/dev/dri` for Intel or AMD graphics (VA-API). In a container Aurora does not replace itself: pull the new image instead.

### Android and Android TV

Each release includes `Aurora-android.apk`. Install it, type the server's address (just the numbers at home, such as `192.168.1.50`), then your username and password. It works with a TV remote and updates itself from GitHub releases. Source is in `android/`.

</details>

<details>
<summary><b>Chromecast, DLNA and watching away from home</b></summary>

### Chromecast

Choose the cast icon in the top bar (Chrome or Edge). The video moves to the TV and the player becomes a remote (play and pause, seek, volume, subtitles, next episode). Files a Chromecast cannot decode (MKV, HEVC…) are converted to H.264/AAC HLS automatically.

* The TV fetches media straight from the server with short-lived signed links (12 hours, one title), so it needs no sign-in.
* Chrome only casts from `localhost` or **HTTPS**. Aurora also serves HTTPS on port **2027** (change or turn off in Settings); from another PC use `https://<server>:2027` and accept the certificate warning once. A "🔒 Cast" button appears when you are on plain http.
* Limits: the browser loads Google's `cast_sender.js`, so the browser needs internet; the page must stay open while casting (it is the remote); a converted stream can only be sought as far as ffmpeg has got.

### DLNA / UPnP

Turn it on in Settings → DLNA. Aurora then shows up as a source on TVs and consoles (Samsung, LG, Sony, Xbox, VLC → Local Network) with Movies, TV Shows and Music folders. Each title offers the original file plus a live H.264/AAC conversion for TVs that cannot play it. DLNA has **no sign-in**, so it is off by default and only answers private-network addresses. Discovery uses UDP 1900 (the installer opens it).

### Install as an app, and TV browsers

Open Aurora over HTTPS (`https://<server>:2027`, or your own certificate in Settings) and use the browser's *Install* or *Add to Home screen*. On TV browsers, the arrow keys and Enter move around, and Backspace goes back.

### Away from home

In Settings → Phones & TVs, tick "Let me reach Aurora from the internet". Aurora asks your router (UPnP) to forward the HTTPS port and shows the address to open on your phone. It needs a router with UPnP on and an internet connection with its own public address (not carrier-grade NAT); the page tells you when either is missing.

Without that option, Aurora is meant for your home network. To reach it from outside another way, prefer a private tunnel (Tailscale, WireGuard) or a reverse proxy with a real certificate in front of it, and set the certificate paths in Settings. Do not simply forward port 2026.

</details>

<details>
<summary><b>Aurora Requests</b></summary>

`cmd/aurora-requests`, with its own installer `AuroraRequestsSetup.exe`, is a separate request server on its own port (2028) with its own database. People sign in with their Aurora accounts, discover films and series from TMDb (trending, popular, coming soon, genres, studios, networks, search, people, collections, watchlist), ask for films, whole series or single seasons, and report problems. Administrators approve or decline, set per-person permissions and limits and a blocklist, and can add Radarr and Sonarr servers (with download progress) and notifications (email, Discord, Slack, Telegram, Pushover, Gotify, ntfy, webhook).

It asks Aurora what is in the libraries (`GET /api/catalog`) and checks sign-ins with Aurora (`POST /api/auth/verify`), with an Aurora access key it makes during setup. Aurora can show it inside its own app: Settings → Aurora Requests takes its address and either its API key or an administrator's name and password; Aurora then passes `/api/rq/...` on to it for whoever is signed in.

</details>

## For developers

Aurora is written in Go, with a web app in plain JavaScript embedded in the program, and an Android app in Java.

```sh
go test ./...                              # the tests
go run ./cmd/aurora -data ./.data          # run it: http://localhost:2026
GOOS=windows GOARCH=amd64 go build ./cmd/aurora
```

| Folder | What is in it |
| --- | --- |
| `cmd/aurora` | the server program |
| `cmd/aurora-requests`, `cmd/aurora-tray` | Aurora Requests, and the Windows tray icon |
| `internal/server` | the web API and the embedded web app (`internal/server/web`) |
| `internal/look` | styles, fonts and scripts shared by Aurora and Aurora Requests |
| `internal/livetv`, `internal/dlna`, `internal/updater`, … | live TV, DLNA, self-updates and the rest |
| `android/` | the Android and Android TV app, and its emulator test (`android/ci`) |
| `installer/`, `docker/` | the Windows installer (Inno Setup), the Linux install script and the Docker images |
| `website/` | aurora-media-server.org, the Aurora Guide, and the Aurora Pass licence server |

After changing the web app, run `scripts/legacy-js.sh` (the copies for older TV browsers) and `python3 scripts/app-ui.py` (the Android app's copy of the screens); `go test ./...` says when either is out of date.

**Releasing**: run the Release workflow (or push a tag such as `v1.2.3`). `.github/workflows/release.yml` builds the Windows program, `AuroraSetup.exe`, the Linux programs and archives, Aurora Requests, the Android app and the Docker images, each with its `.sha256`. Running servers pick it up from Settings → Updates (or by themselves, when automatic updates are on); an update without a matching checksum is refused.

## Known limits

* No native apps yet for iPhone, Apple TV, Roku or the Samsung and LG stores: use the browser, Chromecast or DLNA there.
* Burning in image subtitles (PGS, DVD) is tested at the command level, not yet against a real PGS file.
* Chromecast and DLNA are tested against stand-ins, not real devices.
* Seeking in a converted stream is limited to what ffmpeg has produced; there is no multi-bitrate streaming.
* Not built yet: per-user library permissions, parental controls, music playlists, and signed updates (downloads are checked with SHA-256 over HTTPS).
* The Linux VA-API encoder is tested at the command level, not on real Intel or AMD hardware.

---

<p align="center">
  <a href="https://aurora-media-server.org">aurora-media-server.org</a> ·
  <a href="https://aurora-media-server.org/guide/">The Aurora Guide</a> ·
  <a href="https://aurora-media-server.org/support.html">Support</a> ·
  <a href="https://github.com/johnny4091-allstar/Aurora-Media-server/releases">Releases</a>
</p>
