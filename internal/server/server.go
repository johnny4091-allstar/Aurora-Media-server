// Package server exposes the REST API and embedded web UI.
package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/johnny4091-allstar/aurora-media-server/internal/webguard"
	"html"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/config"
	"github.com/johnny4091-allstar/aurora-media-server/internal/dlna"
	"github.com/johnny4091-allstar/aurora-media-server/internal/livetv"
	"github.com/johnny4091-allstar/aurora-media-server/internal/look"
	"github.com/johnny4091-allstar/aurora-media-server/internal/meta"
	"github.com/johnny4091-allstar/aurora-media-server/internal/remote"
	"github.com/johnny4091-allstar/aurora-media-server/internal/scanner"
	"github.com/johnny4091-allstar/aurora-media-server/internal/transcode"
	"github.com/johnny4091-allstar/aurora-media-server/internal/updater"
	"github.com/johnny4091-allstar/aurora-media-server/internal/version"
)

//go:embed web
var webFS embed.FS

type Server struct {
	Cfg     *config.Config
	DB      *sql.DB
	Scan    *scanner.Scanner
	TC      *transcode.Manager
	Upd     *updater.Updater
	Restart func() // called after a successful update is applied
	TMDB    *meta.TMDB
	DLNA    *dlna.Server
	Remote  *remote.Manager

	limiter  limiter
	scanMu   sync.Mutex
	scanning map[int64]bool
	play     playing
	seenAt   sync.Map // session token -> time of the last "last seen" write
	tasks    taskState

	liveOnce    sync.Once
	liveStreams *livetv.Streams
	liveBusy    sync.Map // source id -> being refreshed
	dvr         dvrState
	started     time.Time // when background work began; schedules count from here
	dvrCtx      context.Context
}

type ctxKey int

const userKey ctxKey = 0

type user struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Admin bool   `json:"admin"`
}

func init() { mime.AddExtensionType(".webmanifest", "application/manifest+json") }

func New(cfg *config.Config, db *sql.DB, sc *scanner.Scanner, tc *transcode.Manager, upd *updater.Updater) *Server {
	return &Server{Cfg: cfg, DB: db, Scan: sc, TC: tc, Upd: upd, scanning: map[int64]bool{}}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	pub := func(p string, h http.HandlerFunc) { mux.HandleFunc(p, h) }
	usr := func(p string, h http.HandlerFunc) { mux.Handle(p, s.auth(false, h)) }
	adm := func(p string, h http.HandlerFunc) { mux.Handle(p, s.auth(true, h)) }
	{ // Live TV and recording are part of Aurora Pass
		u, a := usr, adm
		usr = func(p string, h http.HandlerFunc) {
			if strings.Contains(p, " /api/live/") {
				h = s.needPass(h)
			}
			u(p, h)
		}
		adm = func(p string, h http.HandlerFunc) {
			if strings.Contains(p, " /api/live/") {
				h = s.needPass(h)
			}
			a(p, h)
		}
	}

	pub("GET /api/status", s.status)
	pub("POST /api/setup", s.setup)
	pub("POST /api/login", s.login)
	usr("POST /api/logout", s.logout)
	usr("GET /api/me", s.me)

	usr("GET /api/libraries", s.listLibraries)
	adm("POST /api/libraries", s.addLibrary)
	adm("DELETE /api/libraries/{id}", s.delLibrary)
	adm("POST /api/libraries/{id}/scan", s.scanLibrary)
	adm("POST /api/libraries/{id}/paths", s.addLibraryPath)
	adm("DELETE /api/libraries/{id}/paths", s.delLibraryPath)
	adm("GET /api/fs", s.browseFS)

	usr("GET /api/media", s.listMedia)
	usr("GET /api/shows", s.listShows)
	usr("GET /api/mylist", s.getMyList)
	usr("PUT /api/mylist", s.setMyList)
	usr("DELETE /api/mylist", s.setMyList)
	usr("GET /api/continue", s.continueWatching)
	usr("GET /api/nextup", s.nextUp)
	usr("GET /api/foryou", s.forYou)
	usr("GET /api/calendar", s.calendar)
	usr("POST /api/me/password", s.changePassword)
	usr("GET /api/media/{id}", s.getMedia)
	usr("GET /api/media/{id}/play", s.playInfo)
	mux.Handle("GET /api/media/{id}/file", s.authOrToken(s.serveFile))
	mux.Handle("GET /api/media/{id}/hls/{file}", s.authOrToken(s.serveHLS))
	mux.Handle("GET /api/media/{id}/subtitle/{n}", s.authOrToken(s.serveSub))
	mux.Handle("GET /api/media/{id}/thumb", s.authOrToken(s.thumb))
	pub("OPTIONS /api/media/{id}/{rest...}", preflight)
	mux.Handle("GET /api/media/{id}/embsub/{n}", s.authOrToken(s.embSub))
	usr("GET /api/media/{id}/subtitles", s.listSubs)
	usr("GET /api/media/{id}/streams", s.streams)
	usr("GET /api/media/{id}/cast", s.castInfo)
	usr("GET /api/media/{id}/next", s.nextEpisode)
	adm("GET /api/stats", s.stats)
	adm("GET /api/dashboard", s.dashboard)
	adm("GET /api/devices", s.listDevices)
	adm("DELETE /api/devices/{id}", s.delDevice)
	adm("GET /api/apikeys", s.listKeys)
	adm("POST /api/apikeys", s.addKey)
	adm("DELETE /api/apikeys/{id}", s.delKey)
	adm("GET /api/tasks", s.listTasks)
	adm("POST /api/tasks/{id}/run", s.runTaskNow)
	adm("PUT /api/tasks/{id}/schedule", s.putTaskSchedule)
	adm("GET /api/backups", s.listBackups)
	adm("POST /api/backups", s.makeBackup)
	adm("POST /api/backups/upload", s.uploadBackup)
	adm("GET /api/backups/{name}", s.getBackup)
	adm("DELETE /api/backups/{name}", s.delBackup)
	adm("POST /api/backups/{name}/restore", s.restoreBackup)
	adm("GET /api/database", s.databaseInfo)
	adm("GET /api/logs", s.getLogs)
	adm("GET /api/metadata", s.listMetadata)
	adm("PUT /api/media/{id}/meta", s.editMeta)
	adm("POST /api/users/{id}/password", s.resetPassword)
	usr("GET /api/live/channels", s.listLiveChannels)
	usr("GET /api/live/groups", s.listLiveGroups)
	usr("GET /api/live/channels/{id}/guide", s.liveGuide)
	usr("GET /api/live/channels/{id}/logo", s.liveLogo)
	usr("PUT /api/live/channels/{id}/fav", s.setLiveFav)
	usr("DELETE /api/live/channels/{id}/fav", s.setLiveFav)
	usr("GET /api/live/channels/{id}/hls/{file}", s.liveHLS)
	usr("POST /api/live/channels/{id}/stop", s.liveStop)
	usr("GET /api/live/guide", s.liveGrid)
	usr("GET /api/live/recordings", s.listRecordings)
	usr("POST /api/live/recordings", s.addRecording)
	usr("DELETE /api/live/recordings/{id}", s.delRecording)
	usr("DELETE /api/live/rules/{id}", s.delRule)
	adm("GET /api/live/dvr", s.getDVR)
	adm("PUT /api/live/dvr", s.putDVR)
	adm("GET /api/live/sources", s.listLiveSources)
	adm("POST /api/live/sources", s.addLiveSource)
	adm("DELETE /api/live/sources/{id}", s.delLiveSource)
	adm("POST /api/live/sources/{id}/refresh", s.refreshLiveSource)
	adm("GET /api/live/discover", s.discoverTuners)
	usr("GET /api/prefs", s.getPrefs)
	usr("GET /api/freetv", s.getFreeTV)
	adm("PUT /api/freetv", s.putFreeTV)
	usr("PUT /api/prefs", s.putPrefs)
	adm("GET /api/activity", s.listActivity)
	adm("POST /api/restart", s.restartServer)
	usr("POST /api/media/{id}/ping", s.ping)
	usr("POST /api/media/{id}/progress", s.saveProgress)

	adm("GET /api/users", s.listUsers)
	adm("POST /api/users", s.addUser)
	adm("DELETE /api/users/{id}", s.delUser)
	adm("GET /api/settings", s.getSettings)
	adm("PUT /api/settings", s.putSettings)
	adm("GET /api/update/check", s.updateCheck)
	adm("POST /api/update/apply", s.updateApply)

	// Aurora Requests, a separate server: what it needs from Aurora, and showing it inside Aurora
	adm("GET /api/catalog", s.catalog)
	adm("POST /api/auth/verify", s.verifyLogin)
	adm("GET /api/artworkkey", s.artworkKey)
	adm("GET /api/requestserver", s.getRequestServer)
	adm("PUT /api/requestserver", s.putRequestServer)
	adm("DELETE /api/requestserver", s.delRequestServer)
	mux.Handle("/api/rq/", s.auth(false, s.requestProxy))

	adm("GET /api/match/search", s.matchSearch)
	adm("POST /api/media/{id}/match", s.applyMatch)
	adm("GET /api/pass", s.getPass)
	adm("POST /api/pass", s.setPass)
	adm("DELETE /api/pass", s.delPass)
	adm("GET /api/remote", s.getRemote)
	adm("POST /api/remote", s.setRemote)
	adm("GET /api/encoders", s.listEncoders)
	adm("POST /api/encoders/test", s.testEncoder)
	if s.DLNA != nil {
		s.DLNA.Register(mux, s.thumb)
	}
	sub, _ := fs.Sub(webFS, "web")
	static := http.FileServer(http.FS(sub))
	// The page carries the running version, so the opening animation knows at once whether
	// Aurora was updated since this device last saw it.
	index, _ := fs.ReadFile(sub, "index.html")
	// AURORA_INTRO=off makes "never" the starting choice (automated tests, shop demos; otherwise it is
	// every time); each device's own choice under My preferences still wins.
	intro := ""
	if os.Getenv("AURORA_INTRO") == "off" {
		intro = ` data-intro="off"`
	}
	index = bytes.Replace(index, []byte(`<html lang="en">`), []byte(`<html lang="en" data-version="`+html.EscapeString(version.Current)+`"`+intro+`>`), 1)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if look.Serve(w, r) { // styles, artwork and request screens, shared with Aurora Requests
			return
		}
		if r.URL.Path == "/sw.js" || r.URL.Path == "/" || r.URL.Path == "/index.html" {
			w.Header().Set("Cache-Control", "no-cache") // always revalidate the shell and service worker
		}
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(index))
			return
		}
		static.ServeHTTP(w, r)
	})
	return webguard.Protect(mux)
}

// StartBackground launches the periodic rescan and (optional) auto-update loops.
func (s *Server) StartBackground(ctx context.Context) {
	s.started = time.Now()
	go s.runTasks(ctx)
	go s.passLoop(ctx)
	s.dvrCtx = ctx
	s.dvrInit() // recordings scheduled before a restart still start on time
	go func() {
		// Shortly after every start (including right after an update): pick up new files and
		// fill in any missing posters without waiting for the first timed rescan.
		select {
		case <-ctx.Done():
			return
		case <-time.After(10 * time.Second):
			for _, t := range s.taskDefs() {
				if t.ID == "scan" { // as a task, so the timed scans count from this one
					s.runTask(ctx, t)
				}
			}
		}
	}()
	go func() {
		t := time.NewTimer(30 * time.Second)
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
			// Every 6 hours: install the update when automatic updates are on, or when the
			// update controller says this one is required.
			if r, err := s.Upd.Check(ctx); err == nil && r.Available && r.Manual == "" && (s.Cfg.AutoUpdate || r.Required) && !version.Dev() {
				why := "automatic update"
				if r.Required && !s.Cfg.AutoUpdate {
					why = "required update"
				}
				// Applied a moment ago and still running the old version: the new one did not
				// start. Trying again at once would download it again and again.
				tried := filepath.Join(s.Cfg.DataDir, "update-tried")
				var last struct {
					Tag string
					At  int64
				}
				if b, err := os.ReadFile(tried); err == nil {
					json.Unmarshal(b, &last)
				}
				if last.Tag == r.Tag && time.Since(time.Unix(last.At, 0)) < 6*time.Hour {
					log.Printf("%s: %s was installed at %s but Aurora is still %s; not installing it again for now. Restart Aurora to start the new version.",
						why, r.Tag, time.Unix(last.At, 0).Format(time.Kitchen), r.Current)
				} else {
					s.applyUpdate(ctx, r, why, tried)
				}
			}
			t.Reset(6 * time.Hour)
		}
	}()
}

// applyUpdate installs an update the loop above decided on, notes it (so a version that does not
// start is not downloaded again and again), and restarts Aurora on it.
func (s *Server) applyUpdate(ctx context.Context, r *updater.Release, why, tried string) {
	log.Printf("%s: applying %s", why, r.Tag)
	if err := s.Upd.Apply(ctx, r); err != nil {
		log.Printf("%s failed: %v", why, err)
		return
	}
	if b, err := json.Marshal(map[string]any{"Tag": r.Tag, "At": time.Now().Unix()}); err == nil {
		os.WriteFile(tried, b, 0o644)
	}
	s.logEvent("update", "info", "", "Aurora was updated to "+r.Tag+" ("+why+")", r.Message)
	if s.Restart != nil {
		s.Restart()
	}
}

func (s *Server) scanAll() {
	rows, err := s.DB.Query(`SELECT id FROM libraries WHERE hidden=0`)
	if err != nil {
		return
	}
	var ids []int64
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		ids = append(ids, id)
	}
	rows.Close()
	for _, id := range ids {
		s.runScan(id)
	}
}

func (s *Server) runScan(id int64) {
	s.scanMu.Lock()
	if s.scanning[id] {
		s.scanMu.Unlock()
		return
	}
	s.scanning[id] = true
	s.scanMu.Unlock()
	defer func() { s.scanMu.Lock(); delete(s.scanning, id); s.scanMu.Unlock() }()
	a, r, err := s.Scan.Scan(context.Background(), id)
	log.Printf("scan library %d: +%d -%d err=%v", id, a, r, err)
	var lib string
	s.DB.QueryRow(`SELECT name FROM libraries WHERE id=?`, id).Scan(&lib)
	if err != nil {
		s.logEvent("library", "alert", "", "Scanning the library “"+lib+"” failed", err.Error())
	} else if a > 0 || r > 0 {
		s.logEvent("library", "info", "", fmt.Sprintf("Library “%s” scanned: %d new, %d removed", lib, a, r), "")
	}
}

// ---- helpers ----

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func readJSON(r *http.Request, v any) bool {
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(v) == nil
}

func userFrom(r *http.Request) user { return r.Context().Value(userKey).(user) }

func pathID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

func randToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Server) ffmpeg() string  { return transcode.Find(s.Cfg.Text(&s.Cfg.FFmpegPath), "ffmpeg") }
func (s *Server) ffprobe() string { return transcode.Find(s.Cfg.Text(&s.Cfg.FFprobePath), "ffprobe") }

func baseName(p string) string { return filepath.Base(p) }
