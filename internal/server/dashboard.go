package server

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/probe"
	"github.com/johnny4091-allstar/aurora-media-server/internal/version"
)

// ---- activity log ----

type event struct {
	ID     int64  `json:"id"`
	At     int64  `json:"at"`
	Kind   string `json:"kind"`  // signin, signin_failed, play, stop, finish, library, user, update, server
	Level  string `json:"level"` // info | alert
	User   string `json:"user"`
	Text   string `json:"text"`
	Detail string `json:"detail"`
}

// logEvent records something an administrator may want to see later.
func (s *Server) logEvent(kind, level, user, text, detail string) {
	s.DB.Exec(`INSERT INTO activity(at,kind,level,user,text,detail) VALUES(?,?,?,?,?,?)`, time.Now().Unix(), kind, level, user, text, detail)
	s.DB.Exec(`DELETE FROM activity WHERE id <= (SELECT MAX(id) FROM activity) - 3000`)
}

func (s *Server) events(level string, limit int) []event {
	out := []event{}
	q, args := `SELECT id,at,kind,level,user,text,detail FROM activity`, []any{}
	if level != "" {
		q += ` WHERE level=?`
		args = append(args, level)
	}
	rows, err := s.DB.Query(q+` ORDER BY id DESC LIMIT ?`, append(args, limit)...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var e event
		rows.Scan(&e.ID, &e.At, &e.Kind, &e.Level, &e.User, &e.Text, &e.Detail)
		out = append(out, e)
	}
	return out
}

func (s *Server) listActivity(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	level := r.URL.Query().Get("level")
	if level != "alert" && level != "info" {
		level = ""
	}
	writeJSON(w, 200, s.events(level, limit))
}

// ---- who is on the other end ----

var (
	reModel  = regexp.MustCompile(`Android [\d.]+; ([^;)]+?)(?: Build/[^;)]*)?[;)]`)
	reFireTV = regexp.MustCompile(`\bAFT[A-Z0-9]+\b`)
)

// clientOf describes the player and device behind a request, for the dashboard.
func clientOf(r *http.Request) (app, device string) {
	ua := r.UserAgent()
	app, device = strings.TrimSpace(r.Header.Get("X-Aurora-Client")), strings.TrimSpace(r.Header.Get("X-Aurora-Device"))
	if len(app) > 60 {
		app = app[:60]
	}
	if len(device) > 60 {
		device = device[:60]
	}
	if device == "" {
		switch {
		case reFireTV.MatchString(ua):
			device = "Amazon Fire TV (" + reFireTV.FindString(ua) + ")"
		case strings.Contains(ua, "Android"):
			if m := reModel.FindStringSubmatch(ua); m != nil && m[1] != "K" {
				device = strings.TrimSpace(m[1])
			} else {
				device = "Android device"
			}
		case strings.Contains(ua, "iPhone"):
			device = "iPhone"
		case strings.Contains(ua, "iPad"):
			device = "iPad"
		case strings.Contains(ua, "Windows"):
			device = "Windows PC"
		case strings.Contains(ua, "Macintosh"):
			device = "Mac"
		case strings.Contains(ua, "CrOS"):
			device = "Chromebook"
		case strings.Contains(ua, "Linux"):
			device = "Linux PC"
		default:
			device = "Unknown device"
		}
	}
	if app == "" {
		switch {
		case strings.Contains(ua, "; wv)"):
			app = "Aurora for Android"
		case strings.Contains(ua, "Edg/"):
			app = "Edge browser"
		case strings.Contains(ua, "OPR/"):
			app = "Opera browser"
		case strings.Contains(ua, "Firefox/"):
			app = "Firefox browser"
		case strings.Contains(ua, "Chrome/"):
			app = "Chrome browser"
		case strings.Contains(ua, "Safari/"):
			app = "Safari browser"
		default:
			app = "Unknown player"
		}
	}
	return app, device
}

func remoteIP(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

// ---- now playing ----

type nowPlaying struct {
	Key       string  `json:"key"`
	User      string  `json:"user"`
	MediaID   int64   `json:"mediaId"`
	Kind      string  `json:"kind"`
	Title     string  `json:"title"`
	Sub       string  `json:"sub"`
	Poster    string  `json:"poster"`
	Position  float64 `json:"position"`
	Duration  float64 `json:"duration"`
	Paused    bool    `json:"paused"`
	App       string  `json:"app"`
	Device    string  `json:"device"`
	IP        string  `json:"ip"`
	Stream    string  `json:"stream"`    // "MKV"
	StreamHow string  `json:"streamHow"` // "Direct play" | "Repackaged" | "Converting"
	Video     string  `json:"video"`     // "1080p HEVC"
	VideoHow  string  `json:"videoHow"`
	Audio     string  `json:"audio"` // "English · AAC 5.1"
	AudioHow  string  `json:"audioHow"`
	Started   int64   `json:"started"`
	updated   time.Time
	full      string // title used in the activity log
}

type playing struct {
	mu   sync.Mutex
	list map[string]*nowPlaying
	gone map[string]*nowPlaying // sessions dropped for going quiet; they come back if the player speaks again
	once sync.Once
}

func playKey(r *http.Request) string {
	id := ""
	if c, err := r.Cookie("aurora_session"); err == nil {
		id = c.Value
	}
	h := sha256.Sum256([]byte(id + "|" + r.UserAgent()))
	return hex.EncodeToString(h[:8])
}

func resLabel(w, h int) string {
	switch {
	case w >= 3800 || h >= 2000:
		return "4K"
	case w >= 1900 || h >= 1000:
		return "1080p"
	case w >= 1260 || h >= 700:
		return "720p"
	case h > 0:
		return strconv.Itoa(h) + "p"
	}
	return ""
}

func videoLabel(codec string) string {
	n := probe.VideoName(codec)
	if l, ok := map[string]string{"h264": "H.264", "mpeg4": "MPEG-4", "mpeg2": "MPEG-2", "vc1": "VC-1"}[n]; ok {
		return l
	}
	return strings.ToUpper(n)
}

// notePlay records that a player asked to play something, and how it will be delivered.
func (s *Server) notePlay(r *http.Request, id int64, path, mode string, audioIdx int, copyAudio bool) {
	u := userFrom(r)
	var title, kind, show, poster string
	var season, episode, year int
	var dur float64
	if err := s.DB.QueryRow(`SELECT title,kind,COALESCE(show,''),COALESCE(season,0),COALESCE(episode,0),COALESCE(year,0),COALESCE(poster,''),COALESCE(duration,0) FROM media WHERE id=?`, id).
		Scan(&title, &kind, &show, &season, &episode, &year, &poster, &dur); err != nil {
		return
	}
	n := &nowPlaying{Key: playKey(r), User: u.Name, MediaID: id, Kind: kind, Title: title, Poster: poster, Duration: dur, IP: remoteIP(r), Started: time.Now().Unix(), updated: time.Now(), full: title}
	n.App, n.Device = clientOf(r)
	switch kind {
	case "show":
		n.Title, n.Sub = show, fmt.Sprintf("S%d:E%d", season, episode)
		if title != "" && !strings.HasPrefix(title, show) {
			n.Sub += " - " + title
		}
		n.full = fmt.Sprintf("%s S%d:E%d", show, season, episode)
	case "movie":
		if year > 0 {
			n.Sub = strconv.Itoa(year)
		}
	}
	how := map[string]string{"direct": "Direct play", "remux": "Repackaged, picture untouched", "transcode": "Converting"}[mode]
	n.StreamHow = how
	if in := s.probeInfo(path); in != nil {
		n.Stream = strings.ToUpper(in.Family())
		if in.VCodec != "" {
			n.Video = strings.TrimSpace(resLabel(in.Width, in.Height) + " " + videoLabel(in.VCodec))
			n.VideoHow = map[string]string{"direct": "Direct play", "remux": "Direct play", "transcode": "Converting to H.264"}[mode]
		}
		if audioIdx < len(in.Audio) {
			n.Audio = in.Audio[audioIdx].Label(true)
			n.AudioHow = "Converting to AAC"
			if mode == "direct" || copyAudio {
				n.AudioHow = "Direct play"
			}
		}
	}
	s.play.mu.Lock()
	if s.play.list == nil {
		s.play.list = map[string]*nowPlaying{}
	}
	old := s.play.list[n.Key]
	if old != nil && old.MediaID == id { // same item reopened (track change, seek): keep its progress
		n.Position, n.Started = old.Position, old.Started
	}
	s.play.list[n.Key] = n
	delete(s.play.gone, n.Key)
	s.play.mu.Unlock()
	if old == nil || old.MediaID != id {
		s.logEvent("play", "info", u.Name, fmt.Sprintf("%s started playing %s on %s", u.Name, n.full, n.Device), n.App+" · "+n.IP)
	}
	s.play.once.Do(func() { go s.reapPlaying() })
}

// touchPlay updates (or ends) the session a progress report belongs to.
func (s *Server) touchPlay(r *http.Request, id int64, pos, dur float64, paused, ended bool) {
	key := playKey(r)
	s.play.mu.Lock()
	n := s.play.list[key]
	if n == nil && !ended {
		// A player that was quiet for a while (a paused tab in the background) is watching again.
		if g := s.play.gone[key]; g != nil && g.MediaID == id {
			n = g
			s.play.list[key] = g
			delete(s.play.gone, key)
		}
	}
	if n == nil || n.MediaID != id {
		s.play.mu.Unlock()
		return
	}
	n.Position, n.Paused, n.updated = pos, paused, time.Now()
	if dur > 0 {
		n.Duration = dur
	}
	if ended {
		delete(s.play.list, key)
	}
	s.play.mu.Unlock()
	if ended {
		s.endEvent(n)
	}
}

func (s *Server) endEvent(n *nowPlaying) {
	verb := "stopped playing"
	if n.Duration > 0 && n.Position/n.Duration > 0.9 {
		verb = "finished playing"
	}
	s.logEvent("stop", "info", n.User, fmt.Sprintf("%s has %s %s on %s", n.User, verb, n.full, n.Device), n.App+" · "+n.IP)
}

// reapPlaying drops sessions whose player went quiet (closed tab, lost connection, app swiped
// away). Every player reports in at least once a minute, paused or not, so a short limit is safe.
func (s *Server) reapPlaying() {
	for range time.Tick(15 * time.Second) {
		s.reapOnce(time.Now())
	}
}

func (s *Server) reapOnce(now time.Time) {
	var gone []*nowPlaying
	s.play.mu.Lock()
	for k, n := range s.play.list {
		limit := 75 * time.Second
		if n.Paused {
			limit = 150 * time.Second // background tabs may only report once a minute
		}
		if now.Sub(n.updated) > limit {
			gone = append(gone, n)
			delete(s.play.list, k)
			if s.play.gone == nil {
				s.play.gone = map[string]*nowPlaying{}
			}
			s.play.gone[k] = n
		}
	}
	for k, n := range s.play.gone {
		if now.Sub(n.updated) > 12*time.Hour {
			delete(s.play.gone, k)
		}
	}
	s.play.mu.Unlock()
	for _, n := range gone {
		s.endEvent(n)
	}
}

// ping lets players that do not save progress (music) stay on the dashboard.
func (s *Server) ping(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Position float64 `json:"position"`
		Duration float64 `json:"duration"`
		Paused   bool    `json:"paused"`
		Stopped  bool    `json:"stopped"`
	}
	if !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
	s.touchPlay(r, pathID(r), b.Position, b.Duration, b.Paused, b.Stopped)
	if !b.Stopped { // a paused player keeps its conversion
		s.TC.TouchMedia(pathID(r))
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- dashboard ----

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	name := s.serverName()
	s.play.mu.Lock()
	now := make([]nowPlaying, 0, len(s.play.list))
	for _, n := range s.play.list {
		now = append(now, *n)
	}
	s.play.mu.Unlock()
	sort.Slice(now, func(i, j int) bool { return now[i].Started < now[j].Started })
	remote := map[string]any{"enabled": s.Cfg.RemoteAccess}
	if s.Remote != nil {
		st := s.Remote.Status()
		remote["state"], remote["url"], remote["message"] = st.State, st.URL, st.Message
	}
	alerts := []event{}
	for _, e := range s.events("alert", 30) { // grouped on the Overview, so a burst of one kind does not hide the rest
		if time.Now().Unix()-e.At < 14*86400 {
			alerts = append(alerts, e)
		}
	}
	lan := s.castTargets()
	if lan == nil {
		lan = []string{}
	}
	writeJSON(w, 200, map[string]any{
		"name": name, "version": version.Current, "httpPort": s.Cfg.Port, "httpsPort": s.Cfg.HTTPSPort,
		"lan": lan, "remote": remote, "canRestart": s.Restart != nil,
		"alerts": alerts, "nowPlaying": now, "activity": s.events("info", 12),
	})
}

func (s *Server) restartServer(w http.ResponseWriter, r *http.Request) {
	if s.Restart == nil {
		fail(w, 501, "this server cannot restart itself; restart it from Windows")
		return
	}
	s.logEvent("server", "info", userFrom(r).Name, userFrom(r).Name+" restarted the server", "")
	writeJSON(w, 200, map[string]bool{"restarting": true})
	go func() { time.Sleep(500 * time.Millisecond); s.Restart() }()
}
