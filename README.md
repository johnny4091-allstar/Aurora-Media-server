# Aurora Media Server

A self-hosted media server for Windows (single `aurora.exe`, also runs on Linux/macOS for development).

## Features
- **Libraries** for Movies, TV Shows and Music with automatic filename parsing (`Name (2010).mkv`, `Show.S01E02.mkv`, `Artist/Album/01 - Track.flac`)
- **Web UI** (embedded, works on any browser/phone/TV browser) with search, continue-watching, watched marks
- **Direct play** with seeking, **automatic HLS transcoding** (ffmpeg) for formats browsers can't play (MKV, HEVC, AVI…)
- **Subtitles**: sidecar `.srt`/`.vtt` files
- **Multi-user** accounts (bcrypt), admin/non-admin roles, per-user progress
- **Metadata** (posters, summaries) from TMDb when you add an API key
- **Self-updater**: checks GitHub Releases, verifies SHA-256, swaps the binary and restarts (manual button or automatic)
- **Windows service** with auto-restart; installer builds via Inno Setup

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
DLNA/Chromecast, per-user library permissions, subtitle extraction from MKV, hardware transcoding, music playlists/queue, HTTPS, remote-access helper, system-tray app, a real signed-release key for the updater (currently integrity = SHA-256 over HTTPS from your repo).
