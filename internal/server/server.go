// Package server exposes the REST API and embedded web UI.
package server

import (
	"context"
	"crypto/rand"
	"database/sql"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/johnny4091-allstar/aurora-media-server/internal/dlna"
	"github.com/johnny4091-allstar/aurora-media-server/internal/livetv"
	"github.com/johnny4091-allstar/aurora-media-server/internal/meta"
	"github.com/johnny4091-allstar/aurora-media-server/internal/remote"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/config"
	"github.com/johnny4091-allstar/aurora-media-server/internal/scanner"
	"github.com/johnny4091-allstar/aurora-media-server/internal/transcode"
	"github.com/johnny4091-allstar/aurora-media-server/internal/updater"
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
	usr("PUT /api/me/email", s.setMyEmail)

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

	// Discover and requests
	usr("GET /api/discover/list/{name}", s.discoverList)
	usr("GET /api/discover/browse", s.discoverBrowse)
	usr("GET /api/discover/search", s.discoverSearch)
	usr("GET /api/discover/genres", s.discoverGenres)
	usr("GET /api/discover/companies", s.discoverCompanies)
	usr("GET /api/discover/movie/{id}", s.discoverMovie)
	usr("GET /api/discover/tv/{id}", s.discoverTV)
	usr("GET /api/discover/tv/{id}/season/{n}", s.discoverSeason)
	usr("GET /api/discover/person/{id}", s.discoverPerson)
	usr("GET /api/discover/collection/{id}", s.discoverCollection)
	usr("GET /api/watchlist", s.getWatchlist)
	usr("PUT /api/watchlist", s.setWatchlist)
	usr("DELETE /api/watchlist", s.setWatchlist)
	usr("GET /api/blocklist", s.getBlocklist)
	usr("PUT /api/blocklist", s.setBlocklist)
	usr("DELETE /api/blocklist", s.setBlocklist)
	usr("GET /api/requests", s.getRequests)
	usr("POST /api/requests", s.addRequest)
	usr("GET /api/requests/count", s.requestCount)
	usr("GET /api/requests/quota", s.requestQuota)
	usr("GET /api/requests/options", s.requestOptions)
	usr("PUT /api/requests/{id}", s.editRequest)
	usr("DELETE /api/requests/{id}", s.delRequest)
	usr("POST /api/requests/{id}/{action}", s.requestAction)
	adm("GET /api/requests/settings", s.getReqSettings)
	adm("PUT /api/requests/settings", s.putReqSettings)
	adm("POST /api/requests/probe", s.probeService)
	adm("POST /api/requests/notify/test", s.testAgent)
	adm("PUT /api/users/{id}/access", s.setAccess)
	usr("GET /api/issues", s.getIssues)
	usr("POST /api/issues", s.addIssue)
	usr("GET /api/issues/{id}", s.getIssue)
	usr("PUT /api/issues/{id}", s.setIssue)
	usr("DELETE /api/issues/{id}", s.delIssue)
	usr("POST /api/issues/{id}/comments", s.addComment)
	usr("GET /api/notices", s.getNotices)
	usr("POST /api/notices/seen", s.seenNotices)
	usr("DELETE /api/notices", s.clearNotices)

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
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sw.js" || r.URL.Path == "/" || r.URL.Path == "/index.html" {
			w.Header().Set("Cache-Control", "no-cache") // always revalidate the shell and service worker
		}
		static.ServeHTTP(w, r)
	})
	return mux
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
			if r, err := s.Upd.Check(ctx); err == nil && r.Available && (s.Cfg.AutoUpdate || r.Required) {
				why := "automatic update"
				if r.Required && !s.Cfg.AutoUpdate {
					why = "required update"
				}
				log.Printf("%s: applying %s", why, r.Tag)
				if err := s.Upd.Apply(ctx, r); err != nil {
					log.Printf("%s failed: %v", why, err)
				} else {
					s.logEvent("update", "info", "", "Aurora was updated to "+r.Tag+" ("+why+")", r.Message)
					if s.Restart != nil {
						s.Restart()
					}
				}
			}
			t.Reset(6 * time.Hour)
		}
	}()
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
	forgetLibrary()
	if err == nil && (a > 0 || r > 0) { // new files may be something someone asked for
		go s.syncRequests(context.Background())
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

func (s *Server) ffmpeg() string  { return transcode.Find(s.Cfg.FFmpegPath, "ffmpeg") }
func (s *Server) ffprobe() string { return transcode.Find(s.Cfg.FFprobePath, "ffprobe") }

func baseName(p string) string { return filepath.Base(p) }
