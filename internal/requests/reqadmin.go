package requests

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/arr"
)

// Secrets (API keys, passwords, tokens) are never sent back to the browser: it gets a few
// last characters to recognise them by, and sends that back to mean "keep the saved one".
const maskMark = "••••"

func mask(v string) string {
	if v == "" {
		return ""
	}
	if len(v) <= 8 {
		return maskMark
	}
	return maskMark + v[len(v)-4:]
}

func keep(sent, saved string) string {
	if strings.HasPrefix(sent, maskMark) {
		return saved
	}
	return strings.TrimSpace(sent)
}

// keepIf is keep, but a saved key or password only stays with the same kind of thing at the same
// place: changing the address (or the kind) must not send the saved secret somewhere else.
func keepIf(same bool, sent, saved string) string {
	if !same && strings.HasPrefix(sent, maskMark) {
		return ""
	}
	return keep(sent, saved)
}

// sameHost reports whether two addresses lead to the same server.
func sameHost(a, b string) bool {
	pa, ea := url.Parse(strings.TrimSpace(a))
	pb, eb := url.Parse(strings.TrimSpace(b))
	return ea == nil && eb == nil && pa.Host != "" && strings.EqualFold(pa.Scheme, pb.Scheme) && strings.EqualFold(pa.Host, pb.Host)
}

// sameAgent reports whether a channel in the form goes where the saved one went.
func sameAgent(a, was Agent) bool {
	if a.ID == "" || a.ID != was.ID || a.Kind != was.Kind {
		return false
	}
	switch a.Kind {
	case "email":
		return strings.EqualFold(strings.TrimSpace(a.Host), strings.TrimSpace(was.Host))
	case "gotify", "ntfy", "webhook":
		return sameHost(a.URL, was.URL)
	}
	return true // the address is fixed (Telegram, Pushover) or is itself the secret (Discord, Slack)
}

func newID() string {
	b := make([]byte, 6)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// secretURL: a Discord or Slack address is itself the password.
func secretURL(kind string) bool { return kind == "discord" || kind == "slack" }

func (s *Server) getReqSettings(w http.ResponseWriter, r *http.Request) {
	s.Cfg.Lock()
	rq := s.Cfg.Requests
	rq.Services = append([]Service(nil), rq.Services...)
	rq.Notify = append([]Agent(nil), rq.Notify...)
	s.Cfg.Unlock()
	for i := range rq.Services {
		rq.Services[i].APIKey = mask(rq.Services[i].APIKey)
	}
	type agentOut struct {
		Agent
		Problem string `json:"problem"`
	}
	agents := []agentOut{}
	agentState.Lock()
	for _, a := range rq.Notify {
		a.Token, a.Pass = mask(a.Token), mask(a.Pass)
		if secretURL(a.Kind) {
			a.URL = mask(a.URL)
		}
		agents = append(agents, agentOut{a, agentState.m[a.ID]})
	}
	agentState.Unlock()
	rq.Notify = nil // sent masked, below
	if rq.Services == nil {
		rq.Services = []Service{}
	}
	if rq.HiddenRows == nil {
		rq.HiddenRows = []string{}
	}
	dp := s.defaultPerms()
	rq.DefaultPerms = &dp
	writeJSON(w, 200, map[string]any{"settings": rq, "notify": agents, "events": eventNames, "artwork": s.TMDB != nil && strings.TrimSpace(s.TMDB.Key()) != ""})
}

func (s *Server) putReqSettings(w http.ResponseWriter, r *http.Request) {
	var b Settings
	if !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
	for _, sv := range b.Services {
		if sv.Kind != "radarr" && sv.Kind != "sonarr" {
			fail(w, 400, "a server must be Radarr or Sonarr")
			return
		}
		if u := strings.TrimSpace(sv.URL); !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			fail(w, 400, "the address of "+sv.Name+" must start with http:// or https://")
			return
		}
	}
	kinds := map[string]bool{"email": true, "discord": true, "slack": true, "telegram": true, "pushover": true, "gotify": true, "ntfy": true, "webhook": true}
	for _, a := range b.Notify {
		if !kinds[a.Kind] {
			fail(w, 400, "unknown kind of notification")
			return
		}
	}
	s.Cfg.Lock()
	old := s.Cfg.Requests
	byID := map[string]Service{}
	for _, sv := range old.Services {
		byID[sv.ID] = sv
	}
	defs := map[string]bool{}
	for i := range b.Services {
		sv := &b.Services[i]
		was := byID[sv.ID]
		if sv.ID == "" {
			sv.ID = newID()
		}
		sv.URL = strings.TrimRight(strings.TrimSpace(sv.URL), "/")
		sv.APIKey = keepIf(was.ID != "" && sv.Kind == was.Kind && sameHost(sv.URL, was.URL), sv.APIKey, was.APIKey)
		sv.Name = strings.TrimSpace(sv.Name)
		if sv.Name == "" {
			sv.Name = map[string]string{"radarr": "Movies", "sonarr": "Series"}[sv.Kind]
		}
		if sv.Default {
			if defs[sv.Kind] {
				sv.Default = false // one default of each kind
			}
			defs[sv.Kind] = true
		}
	}
	ag := map[string]Agent{}
	for _, a := range old.Notify {
		ag[a.ID] = a
	}
	for i := range b.Notify {
		a := &b.Notify[i]
		was := ag[a.ID]
		if a.ID == "" {
			a.ID = newID()
		}
		same := sameAgent(*a, was)
		a.Token, a.Pass = keepIf(same, a.Token, was.Token), keepIf(same, a.Pass, was.Pass)
		if secretURL(a.Kind) {
			a.URL = keepIf(same, a.URL, was.URL)
		} else {
			a.URL = strings.TrimSpace(a.URL)
		}
		a.Name = strings.TrimSpace(a.Name)
	}
	if b.DefaultPerms != nil {
		p := *b.DefaultPerms & PermAll
		b.DefaultPerms = &p
	}
	for _, q := range []*int{&b.MovieQuota, &b.TVQuota, &b.MovieDays, &b.TVDays} {
		*q = max(0, min(*q, 1000))
	}
	b.Region = strings.ToUpper(strings.TrimSpace(b.Region))
	b.AppURL = strings.TrimRight(strings.TrimSpace(b.AppURL), "/")
	s.Cfg.Requests = b
	s.Cfg.Unlock()
	if err := s.Cfg.Save(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	optCache.Lock()
	optCache.m = nil
	optCache.Unlock()
	s.getReqSettings(w, r)
}

// probeService checks a Radarr or Sonarr address and key, and lists its quality profiles,
// folders and tags for the settings form.
func (s *Server) probeService(w http.ResponseWriter, r *http.Request) {
	var b Service
	if !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
	if strings.HasPrefix(b.APIKey, maskMark) {
		b.APIKey = ""
		if sv := s.serviceByID(b.ID); sv != nil && sv.Kind == b.Kind && sameHost(b.URL, sv.URL) { // the saved key only to where it belongs
			b.APIKey = sv.APIKey
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	c := arr.New(b.URL, b.APIKey)
	st, err := c.Status(ctx)
	if err != nil {
		fail(w, 502, err.Error())
		return
	}
	want := map[string]string{"radarr": "Radarr", "sonarr": "Sonarr"}[b.Kind]
	if st.AppName != "" && want != "" && !strings.EqualFold(st.AppName, want) {
		fail(w, 400, "This address is "+st.AppName+", not "+want)
		return
	}
	profiles, err := c.Profiles(ctx)
	if err != nil {
		fail(w, 502, err.Error())
		return
	}
	folders, err := c.Folders(ctx)
	if err != nil {
		fail(w, 502, err.Error())
		return
	}
	tags, _ := c.Tags(ctx)
	if tags == nil {
		tags = []arr.Tag{}
	}
	writeJSON(w, 200, map[string]any{"app": st.AppName, "version": st.Version, "profiles": profiles, "folders": folders, "tags": tags})
}

func (s *Server) serviceByID(id string) *Service {
	s.Cfg.Lock()
	defer s.Cfg.Unlock()
	for _, sv := range s.Cfg.Requests.Services {
		if sv.ID == id {
			return &sv
		}
	}
	return nil
}

var optCache struct {
	sync.Mutex
	m map[string]any
}

// requestOptions lists the servers, quality profiles and folders a request can go to, for
// people allowed to choose.
func (s *Server) requestOptions(w http.ResponseWriter, r *http.Request) {
	if s.perms(userFrom(r))&(PermAdvanced|PermManage) == 0 {
		fail(w, 403, "not allowed")
		return
	}
	want := "radarr"
	if r.URL.Query().Get("kind") == "tv" {
		want = "sonarr"
	}
	optCache.Lock()
	if v, ok := optCache.m[want]; ok {
		optCache.Unlock()
		writeJSON(w, 200, v)
		return
	}
	optCache.Unlock()
	s.Cfg.Lock()
	svcs := append([]Service(nil), s.Cfg.Requests.Services...)
	s.Cfg.Unlock()
	type opt struct {
		ID       string        `json:"id"`
		Name     string        `json:"name"`
		Default  bool          `json:"default"`
		Profile  int           `json:"profile"`
		Root     string        `json:"root"`
		Profiles []arr.Profile `json:"profiles"`
		Folders  []arr.Folder  `json:"folders"`
		Problem  string        `json:"problem,omitempty"`
	}
	out := []opt{}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	for _, sv := range svcs {
		if sv.Kind != want {
			continue
		}
		o := opt{ID: sv.ID, Name: sv.Name, Default: sv.Default, Profile: sv.Profile, Root: sv.Root, Profiles: []arr.Profile{}, Folders: []arr.Folder{}}
		c := arr.New(sv.URL, sv.APIKey)
		if p, err := c.Profiles(ctx); err == nil && p != nil {
			o.Profiles = p
			if f, err := c.Folders(ctx); err == nil && f != nil {
				o.Folders = f
			}
		} else if err != nil {
			o.Problem = err.Error()
		}
		out = append(out, o)
	}
	optCache.Lock()
	if optCache.m == nil {
		optCache.m = map[string]any{}
	}
	optCache.m[want] = out
	optCache.Unlock()
	go func() { time.Sleep(2 * time.Minute); optCache.Lock(); delete(optCache.m, want); optCache.Unlock() }()
	writeJSON(w, 200, out)
}

// testAgent sends a test message through a notification channel as it stands in the form.
func (s *Server) testAgent(w http.ResponseWriter, r *http.Request) {
	var a Agent
	if !readJSON(r, &a) {
		fail(w, 400, "bad request")
		return
	}
	s.Cfg.Lock()
	for _, was := range s.Cfg.Requests.Notify {
		if was.ID == a.ID {
			same := sameAgent(a, was)
			a.Token, a.Pass = keepIf(same, a.Token, was.Token), keepIf(same, a.Pass, was.Pass)
			if secretURL(a.Kind) {
				a.URL = keepIf(same, a.URL, was.URL)
			}
		}
	}
	appURL := strings.TrimRight(strings.TrimSpace(s.Cfg.Requests.AppURL), "/")
	s.Cfg.Unlock()
	u := userFrom(r)
	var emails []string
	if a.Kind == "email" {
		if emails = s.emailsOf([]int64{u.ID}); len(emails) == 0 {
			fail(w, 400, "Add your own email address under Settings → Profile first; the test goes there.")
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	ev := news{Kind: "test", Title: "Test from Aurora", Text: "If you can read this, notifications from Aurora work.", Subject: "Test", Link: "#/requests", Data: map[string]any{"user": u.Name}}
	if err := sendAgent(ctx, a, ev, appURL, emails); err != nil {
		if a.ID != "" {
			setAgentState(a.ID, err)
		}
		fail(w, 502, err.Error())
		return
	}
	if a.ID != "" {
		setAgentState(a.ID, nil)
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- what each person may do ----

// listUsers lists Aurora's accounts with what each may do here and how much they have asked for.
func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("sync") == "1" {
		if err := s.syncUsers(r.Context()); err != nil {
			fail(w, 502, err.Error())
			return
		}
	}
	rows, err := s.DB.Query(`SELECT id,name,admin,perms,movie_quota,movie_days,tv_quota,tv_days,email FROM users ORDER BY name COLLATE NOCASE`)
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
		rows.Scan(&u.ID, &u.Name, &u.Admin, &u.Perms, &u.MovieQuota, &u.MovieDays, &u.TVQuota, &u.TVDays, &u.Email)
		out = append(out, u)
	}
	rows.Close()
	for i := range out {
		out[i].Effective = s.perms(out[i].user)
		out[i].Movies, out[i].Seasons = s.quotas(out[i].user)
	}
	writeJSON(w, 200, out)
}

func (s *Server) setAccess(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Perms      int `json:"perms"` // -1 = the server's defaults
		MovieQuota int `json:"movieQuota"`
		MovieDays  int `json:"movieDays"`
		TVQuota    int `json:"tvQuota"`
		TVDays     int `json:"tvDays"`
	}
	if !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
	clamp := func(n int) int { return max(-1, min(n, 1000)) }
	if b.Perms >= 0 {
		b.Perms &= PermAll
	} else {
		b.Perms = -1
	}
	res, err := s.DB.Exec(`UPDATE users SET perms=?,movie_quota=?,movie_days=?,tv_quota=?,tv_days=? WHERE id=?`, b.Perms, clamp(b.MovieQuota), clamp(b.MovieDays), clamp(b.TVQuota), clamp(b.TVDays), pathID(r))
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 404, "not found")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- blocklist: titles nobody can request ----

func (s *Server) getBlocklist(w http.ResponseWriter, r *http.Request) {
	if s.perms(userFrom(r))&PermManage == 0 {
		fail(w, 403, "not allowed")
		return
	}
	type entry struct {
		Kind   string `json:"kind"`
		ID     int64  `json:"id"`
		Title  string `json:"title"`
		Year   int    `json:"year"`
		Poster string `json:"poster"`
		By     string `json:"by"`
		At     int64  `json:"at"`
	}
	out := []entry{}
	rows, err := s.DB.Query(`SELECT b.kind,b.tmdb_id,b.title,b.year,b.poster,COALESCE(u.name,''),b.added_at FROM blocklist b LEFT JOIN users u ON u.id=b.user_id ORDER BY b.added_at DESC`)
	if err == nil {
		for rows.Next() {
			var e entry
			rows.Scan(&e.Kind, &e.ID, &e.Title, &e.Year, &e.Poster, &e.By, &e.At)
			out = append(out, e)
		}
		rows.Close()
	}
	writeJSON(w, 200, out)
}

type titleRef struct {
	Kind   string `json:"kind"`
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Year   int    `json:"year"`
	Poster string `json:"poster"`
}

func (t titleRef) ok() bool { return (t.Kind == "movie" || t.Kind == "tv") && t.ID > 0 }

// tmdbPicture keeps only TMDb's own picture addresses.
func tmdbPicture(u string) string {
	if strings.HasPrefix(u, "https://image.tmdb.org/") && !strings.ContainsAny(u, "\"'<> ") {
		return u
	}
	return ""
}

func (s *Server) setBlocklist(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if s.perms(u)&PermManage == 0 {
		fail(w, 403, "not allowed")
		return
	}
	var t titleRef
	if !readJSON(r, &t) || !t.ok() {
		fail(w, 400, "bad request")
		return
	}
	if r.Method == "DELETE" {
		s.DB.Exec(`DELETE FROM blocklist WHERE kind=? AND tmdb_id=?`, t.Kind, t.ID)
	} else {
		s.DB.Exec(`INSERT OR REPLACE INTO blocklist(kind,tmdb_id,title,year,poster,user_id,added_at) VALUES(?,?,?,?,?,?,?)`, t.Kind, t.ID, cleanText(t.Title, 300), t.Year, tmdbPicture(t.Poster), u.ID, time.Now().Unix())
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- watchlist: titles someone wants to keep an eye on ----

func (s *Server) getWatchlist(w http.ResponseWriter, r *http.Request) {
	items := []dItem{}
	rows, err := s.DB.Query(`SELECT kind,tmdb_id,title,year,poster FROM watchlist WHERE user_id=? ORDER BY added_at DESC`, userFrom(r).ID)
	if err == nil {
		for rows.Next() {
			var it dItem
			rows.Scan(&it.Kind, &it.ID, &it.Title, &it.Year, &it.Poster)
			items = append(items, it)
		}
		rows.Close()
	}
	writeJSON(w, 200, dPage{Items: s.annotate(items, r, false), Page: 1, Pages: 1})
}

func (s *Server) setWatchlist(w http.ResponseWriter, r *http.Request) {
	var t titleRef
	if !readJSON(r, &t) || !t.ok() {
		fail(w, 400, "bad request")
		return
	}
	u := userFrom(r)
	if r.Method == "DELETE" {
		s.DB.Exec(`DELETE FROM watchlist WHERE user_id=? AND kind=? AND tmdb_id=?`, u.ID, t.Kind, t.ID)
	} else {
		s.DB.Exec(`INSERT OR REPLACE INTO watchlist(user_id,kind,tmdb_id,title,year,poster,added_at) VALUES(?,?,?,?,?,?,?)`, u.ID, t.Kind, t.ID, cleanText(t.Title, 300), t.Year, tmdbPicture(t.Poster), time.Now().Unix())
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
