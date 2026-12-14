# Aurora Media Server

A self-hosted media server for Windows (single `aurora.exe`, also runs on Linux/macOS for development).

## Features
- **Libraries** for Movies, TV Shows and Music with automatic filename parsing (`Name (2010).mkv`, `Show.S01E02.mkv`, `Artist/Album/01 - Track.flac`)
- **Web UI** (embedded, responsive, no internet needed): Home rows (Continue watching, Next up, Recently added), filter/sort/unwatched views, movie & show pages with seasons and episode thumbnails, album pages, live search (`/` to focus), toasts, admin dashboard with tabs
- **Player**: custom controls, keyboard shortcuts (Space/K, ←→ 5s, J/L 10s, ↑↓ volume, M, F, C subtitles, N next, 0-9 jump, Esc), speed, resume, auto-play next episode, subtitle picker, compatibility-mode toggle
- **Music**: albums, queue/shuffle bar that keeps playing while you browse, media-key support
- **Thumbnails** generated with ffmpeg for libraries without TMDb posters
- **Chromecast** (see below)
- **Direct play** with seeking, **automatic HLS transcoding** (ffmpeg) for formats browsers can't play (MKV, HEVC, AVI…)
- **Subtitles**: sidecar `.srt`/`.vtt` files
- **Multi-user** accounts (bcrypt), admin/non-admin roles, per-user progress
- **Metadata** (posters, summaries) from TMDb when you add an API key
- **Self-updater**: checks GitHub Releases, verifies SHA-256, swaps the binary and restarts (manual button or automatic)
- **Windows service** with auto-restart; installer builds via Inno Setup

## Chromecast
Click the cast icon in the top bar (Chrome/Edge). The video moves to the TV and the player becomes a remote (play/pause, seek, volume, subtitles, next episode). Files a Chromecast can't decode (MKV, HEVC, …) are transcoded to H.264/AAC HLS automatically.
- The TV fetches media straight from the server using short-lived signed URLs (12h, scoped to one title), so it needs no login.
- Chrome only enables casting on `localhost` or **HTTPS**. Aurora also serves a self-signed HTTPS site on port **8920** (change/disable in Admin → Settings); from another PC use `https://<server>:8920` and accept the certificate warning once. A "🔒 Cast" button appears when you're on plain http.
- Open TCP 8096 in Windows Firewall (the installer does this).
- Limitations: the browser loads Google's `cast_sender.js`, so the *browser* needs internet; the page must stay open while casting (it is the remote); HLS transcodes are seekable only up to what ffmpeg has produced so far.

## Run
```
aurora.exe                         # console mode, http://localhost:8096
aurora.exe -service install        # (admin prompt) install + start as a Windows service
```
First visit creates the admin account. Put `ffmpeg.exe`/`ffprobe.exe` next to `aurora.exe` (or set the path in Admin → Settings) to enable transcoding and durations.
Data lives in `%ProgramData%\Aurora` (override with `-data` or `AURORA_DATA`).

## Releasing / updating
Push a tag (`git tag v0.2.0 && git push --tag`). `.github/workflows/release.yml` builds `aurora-windows-amd64.exe`, its `.sha256`, and `AuroraSetup.exe`. Running servers pick it up from Admin → Updates (or automatically if enabled). An update without a matching checksum asset is refused.

## Develop
```
go test ./...
go run ./cmd/aurora -data ./.data
GOOS=windows GOARCH=amd64 go build ./cmd/aurora
```

## Not yet built (roadmap)
DLNA, server-side casting without a browser, per-user library permissions, subtitle extraction from MKV, hardware transcoding, music playlists/queue, HTTPS, remote-access helper, system-tray app, a real signed-release key for the updater (currently integrity = SHA-256 over HTTPS from your repo).
