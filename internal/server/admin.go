package server

import (
	"context"
	"github.com/johnny4091-allstar/aurora-media-server/internal/meta"
	"net/http"
	"strings"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/updater"
)

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(`SELECT id,name,admin,perms,movie_quota,movie_days,tv_quota,tv_days,email FROM users ORDER BY name`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	type row struct {
		user
		Perms      int    `json:"perms"` // -1 = the server's defaults
		Effective  int    `json:"effective"`
		MovieQuota int    `json:"movieQuota"`
		MovieDays  int    `json:"movieDays"`
		TVQuota    int    `json:"tvQuota"`
		TVDays     int    `json:"tvDays"`
		Email      string `json:"email"`
		Movies     quota  `json:"movies"`
		Seasons    quota  `json:"seasons"`
	}
	out := []row{}
	for rows.Next() {
		var u row
		var a int
		rows.Scan(&u.ID, &u.Name, &a, &u.Perms, &u.MovieQuota, &u.MovieDays, &u.TVQuota, &u.TVDays, &u.Email)
		u.Admin = a == 1
		out = append(out, u)
	}
	rows.Close()
	for i := range out {
		out[i].Effective = s.perms(out[i].user)
		out[i].Movies, out[i].Seasons = s.quotas(out[i].user)
	}
	writeJSON(w, 200, out)
}

func (s *Server) addUser(w http.ResponseWriter, r *http.Request) {
	var b struct {
		creds
		Admin bool `json:"admin"`
	}
	if !readJSON(r, &b) || strings.TrimSpace(b.Name) == "" || len(b.Password) < 6 {
		fail(w, 400, "name required and password must be at least 6 characters")
		return
	}
	if err := s.createUser(b.creds, b.Admin); err != nil {
		fail(w, 409, "user already exists")
		return
	}
	writeJSON(w, 201, map[string]bool{"ok": true})
}

func (s *Server) delUser(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	if id == userFrom(r).ID {
		fail(w, 400, "you cannot delete yourself")
		return
	}
	s.DB.Exec(`DELETE FROM users WHERE id=?`, id)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

type settings struct {
	FFmpegPath  string `json:"ffmpegPath"`
	TMDBKey     string `json:"tmdbKey"`
	UpdateRepo  string `json:"updateRepo"`
	AutoUpdate  bool   `json:"autoUpdate"`
	ScanMinutes int    `json:"scanMinutes"`
	HTTPSPort   int    `json:"httpsPort"`
	HWEncoder   string `json:"hwEncoder"`
	DLNAEnabled bool   `json:"dlnaEnabled"`
	DLNAName    string `json:"dlnaName"`
	TLSCert     string `json:"tlsCert"`
	TLSKey      string `json:"tlsKey"`
	FFmpegFound bool   `json:"ffmpegFound"`
	FFmpegState string `json:"ffmpegState"` // progress of the automatic converter download, if any
	TMDBBuiltin bool   `json:"tmdbBuiltin"` // a key ships with this build; its value is never sent
	ServerName  string `json:"serverName"`
}

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	c := s.Cfg
	writeJSON(w, 200, settings{c.FFmpegPath, c.TMDBKey, c.UpdateRepo, c.AutoUpdate, c.ScanMinutes, c.HTTPSPort, c.HWEncoder, c.DLNAEnabled, c.DLNAName, c.TLSCert, c.TLSKey, s.ffmpeg() != "", updater.FFmpegStatus(), meta.BuiltinKey != "", c.ServerName})
}

func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	var b settings
	if !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
	c := s.Cfg
	c.Lock()
	keyChanged := strings.TrimSpace(b.TMDBKey) != strings.TrimSpace(c.TMDBKey)
	c.FFmpegPath, c.TMDBKey, c.UpdateRepo, c.AutoUpdate, c.ScanMinutes, c.HTTPSPort = b.FFmpegPath, b.TMDBKey, b.UpdateRepo, b.AutoUpdate, b.ScanMinutes, b.HTTPSPort
	c.HWEncoder, c.DLNAEnabled, c.TLSCert, c.TLSKey = b.HWEncoder, b.DLNAEnabled, b.TLSCert, b.TLSKey
	if n := strings.TrimSpace(b.ServerName); len(n) <= 40 {
		c.ServerName = n
	}
	if strings.TrimSpace(b.DLNAName) != "" {
		c.DLNAName = strings.TrimSpace(b.DLNAName)
	}
	c.Unlock()
	s.Upd.Repo = c.UpdateRepo
	if err := c.Save(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	if keyChanged {
		go s.scanAll() // a new key can match what the old one (or none) could not
	}
	s.getSettings(w, r)
}

func (s *Server) updateCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	rel, err := s.Upd.Check(ctx)
	if err != nil {
		fail(w, 502, err.Error())
		return
	}
	writeJSON(w, 200, rel)
}

func (s *Server) updateApply(w http.ResponseWriter, r *http.Request) {
	rel, err := s.Upd.Check(r.Context())
	if err != nil {
		fail(w, 502, err.Error())
		return
	}
	if err := s.Upd.Apply(r.Context(), rel); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.logEvent("update", "info", userFrom(r).Name, "Aurora was updated to "+rel.Tag, "")
	writeJSON(w, 200, map[string]any{"updated": rel.Tag, "restarting": s.Restart != nil})
	if s.Restart != nil {
		go func() { time.Sleep(500 * time.Millisecond); s.Restart() }()
	}
}

var _ = updater.AssetName

func (s *Server) getRemote(w http.ResponseWriter, r *http.Request) {
	if s.Remote == nil {
		fail(w, 404, "remote access is not available")
		return
	}
	writeJSON(w, 200, s.Remote.Status())
}

// setRemote turns remote access on or off; posting the current value just retries.
func (s *Server) setRemote(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Enabled bool `json:"enabled"`
	}
	if s.Remote == nil || !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
	if b.Enabled && !s.PassOK() {
		fail(w, 402, "Watching away from home is part of Aurora Pass.")
		return
	}
	c := s.Cfg
	c.Lock()
	c.RemoteAccess = b.Enabled
	c.Unlock()
	if err := c.Save(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.Remote.Kick()
	writeJSON(w, 200, s.Remote.Status())
}
