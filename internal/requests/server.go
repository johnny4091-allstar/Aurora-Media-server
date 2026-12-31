// Package requests is Aurora Requests: a separate server where people discover movies and
// series, ask for the ones that are not on Aurora Media Server yet, follow their requests and
// report problems. It runs on its own port, keeps its own database, and works with the Aurora
// Media Server it is connected to. Aurora can also show it inside its own app.
package requests

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"embed"
	"encoding/hex"
	"encoding/json"
	"github.com/johnny4091-allstar/aurora-media-server/internal/webguard"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/look"
	"github.com/johnny4091-allstar/aurora-media-server/internal/meta"
	"github.com/johnny4091-allstar/aurora-media-server/internal/updater"
	"github.com/johnny4091-allstar/aurora-media-server/internal/version"
)

//go:embed web
var webFS embed.FS

type Server struct {
	Cfg     *Config
	DB      *sql.DB
	TMDB    *meta.TMDB
	Upd     *updater.Updater
	Restart func()
	limiter limiter
	artKey  atomic.Value // the TMDb key Aurora uses
}

// AuroraTMDBKey is the TMDb key of the connected Aurora, used when this server has none.
func (s *Server) AuroraTMDBKey() string {
	k, _ := s.artKey.Load().(string)
	return k
}

func (s *Server) fetchArtKey(ctx context.Context) {
	var k struct {
		Key string `json:"key"`
	}
	if s.aurora().do(ctx, "GET", "/api/artworkkey", nil, &k) == nil {
		s.artKey.Store(k.Key)
	}
}

type user struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Admin bool   `json:"admin"`
}

type ctxKey int

const userKey ctxKey = 0

func New(cfg *Config, db *sql.DB, tm *meta.TMDB) *Server {
	return &Server{Cfg: cfg, DB: db, TMDB: tm}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	pub := func(p string, h http.HandlerFunc) { mux.HandleFunc(p, h) }
	usr := func(p string, h http.HandlerFunc) { mux.Handle(p, s.auth(false, h)) }
	adm := func(p string, h http.HandlerFunc) { mux.Handle(p, s.auth(true, h)) }

	pub("GET /api/status", s.status)
	pub("POST /api/setup", s.setup)
	pub("POST /api/login", s.login)
	usr("POST /api/logout", s.logout)
	usr("GET /api/me", s.me)
	usr("PUT /api/me/email", s.setMyEmail)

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
	usr("GET /api/issues", s.getIssues)
	usr("POST /api/issues", s.addIssue)
	usr("GET /api/issues/{id}", s.getIssue)
	usr("PUT /api/issues/{id}", s.setIssue)
	usr("DELETE /api/issues/{id}", s.delIssue)
	usr("POST /api/issues/{id}/comments", s.addComment)
	usr("GET /api/notices", s.getNotices)
	usr("POST /api/notices/seen", s.seenNotices)
	usr("DELETE /api/notices", s.clearNotices)

	adm("GET /api/requests/settings", s.getReqSettings)
	adm("PUT /api/requests/settings", s.putReqSettings)
	adm("POST /api/requests/probe", s.probeService)
	adm("POST /api/requests/notify/test", s.testAgent)
	adm("GET /api/users", s.listUsers)
	adm("PUT /api/users/{id}/access", s.setAccess)
	adm("GET /api/connection", s.getConnection)
	adm("PUT /api/connection", s.putConnection)
	adm("POST /api/connection/newkey", s.newAPIKey)
	adm("GET /api/activity", s.listActivity)
	adm("GET /api/update/check", s.updateCheck)
	adm("POST /api/update/apply", s.updateApply)

	sub, _ := fs.Sub(webFS, "web")
	static := http.FileServer(http.FS(sub))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if look.Serve(w, r) {
			return
		}
		if r.URL.Path == "/" || r.URL.Path == "/index.html" || r.URL.Path == "/shell.js" {
			w.Header().Set("Cache-Control", "no-cache")
		}
		static.ServeHTTP(w, r)
	})
	return webguard.Protect(mux)
}

// ---- background work ----

func (s *Server) StartBackground(ctx context.Context) {
	go func() {
		s.syncUsers(ctx)
		s.fetchArtKey(ctx)
		s.library()
		tick := time.NewTicker(time.Minute)
		defer tick.Stop()
		n := 0
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			n++
			before := s.library().sig
			forgetLibrary()
			changed := s.library().sig != before
			if changed || n%15 == 0 { // new files may be something someone asked for
				s.syncRequests(ctx)
			}
			if n%30 == 0 || s.AuroraTMDBKey() == "" { // also soon after a start when Aurora was not up yet
				s.syncUsers(ctx)
				s.fetchArtKey(ctx)
			}
			if n%360 == 0 {
				s.autoUpdate(ctx)
			}
		}
	}()
}

func (s *Server) autoUpdate(ctx context.Context) {
	if s.Upd == nil {
		return
	}
	r, err := s.Upd.Check(ctx)
	if err != nil || !r.Available || r.Manual != "" || !(s.Cfg.AutoUpdate || r.Required) || version.Dev() { // a build from source does not replace itself
		return
	}
	log.Printf("updating Aurora Requests to %s", r.Tag)
	if err := s.Upd.Apply(ctx, r); err != nil {
		log.Printf("update failed: %v", err)
		return
	}
	s.logEvent("update", "info", "", "Aurora Requests was updated to "+r.Tag, r.Message)
	if s.Restart != nil {
		s.Restart()
	}
}

func (s *Server) logEvent(kind, level, who, text, detail string) {
	s.DB.Exec(`INSERT INTO activity(at,level,user,text,detail) VALUES(?,?,?,?,?)`, time.Now().Unix(), level, who, text, detail)
	s.DB.Exec(`DELETE FROM activity WHERE id <= (SELECT MAX(id) FROM activity) - 2000`)
	if level == "alert" {
		log.Printf("%s: %s %s", kind, text, detail)
	}
}

func (s *Server) listActivity(w http.ResponseWriter, r *http.Request) {
	type ev struct {
		At     int64  `json:"at"`
		Level  string `json:"level"`
		User   string `json:"user"`
		Text   string `json:"text"`
		Detail string `json:"detail"`
	}
	out := []ev{}
	rows, err := s.DB.Query(`SELECT at,level,user,text,detail FROM activity ORDER BY id DESC LIMIT 100`)
	if err == nil {
		for rows.Next() {
			var e ev
			rows.Scan(&e.At, &e.Level, &e.User, &e.Text, &e.Detail)
			out = append(out, e)
		}
		rows.Close()
	}
	writeJSON(w, 200, out)
}

// ---- signing in ----

// auth lets in people signed in here, and programs holding this server's API key. With the
// key, the X-Api-User header names the Aurora account to act as (Aurora Media Server sends it
// for whoever is using its app); without it, the key acts as an administrator.
func (s *Server) auth(admin bool, h http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var u user
		if k := r.Header.Get("X-Api-Key"); k != "" {
			s.Cfg.Lock()
			want := s.Cfg.APIKey
			s.Cfg.Unlock()
			if want == "" || subtle.ConstantTimeCompare([]byte(k), []byte(want)) != 1 {
				fail(w, 401, "wrong API key")
				return
			}
			found := false
			if id, _ := strconv.ParseInt(r.Header.Get("X-Api-User"), 10, 64); id > 0 {
				found = s.userByID(id, &u)
				// Aurora says who has that number now: someone else than the one remembered
				// (a number freed by deleting someone, given to a new person) means looking again.
				name, _ := url.QueryUnescape(r.Header.Get("X-Api-User-Name"))
				adm := r.Header.Get("X-Api-User-Admin")
				stale := found && (name != "" && !strings.EqualFold(name, u.Name) || adm != "" && adm != strconv.FormatBool(u.Admin))
				if !found || stale { // someone new in Aurora, or changed
					s.syncUsers(r.Context())
					found = s.userByID(id, &u)
					if found && name != "" && !strings.EqualFold(name, u.Name) {
						found = false // still not the same person: refuse rather than guess
					}
				}
			} else {
				found = s.DB.QueryRow(`SELECT id,name,admin FROM users WHERE admin=1 ORDER BY id LIMIT 1`).Scan(&u.ID, &u.Name, &u.Admin) == nil
			}
			if !found {
				fail(w, 401, "unknown user")
				return
			}
		} else {
			c, err := r.Cookie("aurora_requests")
			if err != nil {
				fail(w, 401, "not signed in")
				return
			}
			var exp int64
			if s.DB.QueryRow(`SELECT u.id,u.name,u.admin,s.expires FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token=?`, c.Value).Scan(&u.ID, &u.Name, &u.Admin, &exp) != nil || exp < time.Now().Unix() {
				fail(w, 401, "session expired")
				return
			}
		}
		if admin && !u.Admin {
			fail(w, 403, "admin only")
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), userKey, u)))
	})
}

func (s *Server) userByID(id int64, u *user) bool {
	return s.DB.QueryRow(`SELECT id,name,admin FROM users WHERE id=?`, id).Scan(&u.ID, &u.Name, &u.Admin) == nil
}

func (s *Server) connected() bool {
	u, k, _ := s.Cfg.aurora()
	return u != "" && k != ""
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	_, _, public := s.Cfg.aurora()
	writeJSON(w, 200, map[string]any{"app": "Aurora Requests", "version": version.Current, "needsSetup": !s.connected(), "auroraUrl": public})
}

// setup connects a fresh install to Aurora Media Server. The Aurora administrator who does
// it is signed in here at once.
func (s *Server) setup(w http.ResponseWriter, r *http.Request) {
	if s.connected() {
		fail(w, 409, "already set up")
		return
	}
	if !localSetup(r) {
		fail(w, 403, "For safety, Aurora Requests is set up on the PC it runs on: open http://localhost:"+strconv.Itoa(s.Cfg.Port)+" there.")
		return
	}
	if !webguard.ThisPC(r) { // a website's own name pointed at this PC (DNS rebinding)
		fail(w, 403, "To set Aurora Requests up, open it by this PC's address, such as http://localhost:"+strconv.Itoa(s.Cfg.Port)+".")
		return
	}
	var b struct {
		URL      string `json:"url"`
		Name     string `json:"name"`
		Password string `json:"password"`
		Key      string `json:"key"`
	}
	if !readJSON(r, &b) || strings.TrimSpace(b.URL) == "" {
		fail(w, 400, "enter the address of Aurora Media Server")
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if !s.limiter.take(ip, 10) {
		fail(w, 429, "too many failed attempts: try again in 15 minutes")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	key, me, err := linkAurora(ctx, b.URL, b.Name, b.Password, b.Key)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	s.limiter.reset(ip)
	s.Cfg.Lock()
	s.Cfg.AuroraURL, s.Cfg.AuroraKey = normURL(b.URL), key
	s.Cfg.Unlock()
	if err := s.Cfg.Save(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	forgetLibrary()
	s.syncUsers(ctx)
	s.fetchArtKey(ctx)
	s.upsertUser(me)
	s.logEvent("setup", "info", me.Name, "Aurora Requests was connected to "+normURL(b.URL), "")
	s.startSession(w, r, me.ID)
	writeJSON(w, 200, user{me.ID, me.Name, me.Admin})
}

func normURL(u string) string {
	u = strings.TrimRight(strings.TrimSpace(u), "/")
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		u = "http://" + u
	}
	return u
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	who := ip + "|" + strings.ToLower(strings.TrimSpace(b.Name))
	if !s.limiter.take(who, 10) {
		fail(w, 429, "too many failed attempts: try again in 15 minutes")
		return
	}
	if !s.limiter.take("ip|"+ip, 50) {
		s.limiter.undo(who)
		fail(w, 429, "too many failed attempts: try again in 15 minutes")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	u, err := s.aurora().verify(ctx, strings.TrimSpace(b.Name), b.Password, ip)
	if err != nil {
		if err == errWrongLogin {
			fail(w, 401, "wrong name or password")
		} else { // Aurora could not be asked: not a wrong guess
			s.limiter.undo(who)
			s.limiter.undo("ip|" + ip)
			fail(w, 502, err.Error())
		}
		return
	}
	s.limiter.reset(who)
	s.limiter.undo("ip|" + ip)
	s.upsertUser(u)
	s.startSession(w, r, u.ID)
	writeJSON(w, 200, user{u.ID, u.Name, u.Admin})
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, uid int64) {
	b := make([]byte, 32)
	rand.Read(b)
	tok := hex.EncodeToString(b)
	exp := time.Now().Add(30 * 24 * time.Hour)
	s.DB.Exec(`DELETE FROM sessions WHERE expires<?`, time.Now().Unix())
	s.DB.Exec(`INSERT INTO sessions(token,user_id,expires) VALUES(?,?,?)`, tok, uid, exp.Unix())
	http.SetCookie(w, &http.Cookie{Name: "aurora_requests", Value: tok, Path: "/", Expires: exp, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("aurora_requests"); err == nil {
		s.DB.Exec(`DELETE FROM sessions WHERE token=?`, c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "aurora_requests", Value: "", Path: "/", MaxAge: -1})
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- the connection to Aurora, this server's key and updates ----

func (s *Server) getConnection(w http.ResponseWriter, r *http.Request) {
	s.Cfg.Lock()
	c := map[string]any{"auroraUrl": s.Cfg.AuroraURL, "auroraPublic": s.Cfg.AuroraPublic, "apiKey": s.Cfg.APIKey, "tmdbKey": mask(s.Cfg.TMDBKey),
		"tmdbBuiltin": meta.BuiltinKey != "", "tmdbFromAurora": s.AuroraTMDBKey() != "", "autoUpdate": s.Cfg.AutoUpdate, "port": s.Cfg.Port, "version": version.Current}
	s.Cfg.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	var st struct {
		Version string `json:"version"`
		ID      string `json:"id"`
	}
	a := s.aurora()
	if err := a.do(ctx, "GET", "/api/status", nil, &st); err != nil {
		c["problem"] = err.Error()
	} else if err := a.do(ctx, "GET", "/api/me", nil, nil); err != nil {
		c["problem"] = err.Error()
	} else {
		c["auroraVersion"], c["auroraId"] = st.Version, st.ID
	}
	var n int
	s.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	c["users"] = n
	writeJSON(w, 200, c)
}

func (s *Server) putConnection(w http.ResponseWriter, r *http.Request) {
	var b struct {
		AuroraURL    *string `json:"auroraUrl"`
		AuroraPublic *string `json:"auroraPublic"`
		Name         string  `json:"name"`
		Password     string  `json:"password"`
		Key          string  `json:"key"`
		TMDBKey      *string `json:"tmdbKey"`
		AutoUpdate   *bool   `json:"autoUpdate"`
	}
	if !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
	if b.AuroraURL != nil && (b.Name != "" || b.Key != "") { // connect again, maybe somewhere else
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		key, _, err := linkAurora(ctx, *b.AuroraURL, b.Name, b.Password, b.Key)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		s.Cfg.Lock()
		s.Cfg.AuroraURL, s.Cfg.AuroraKey = normURL(*b.AuroraURL), key
		s.Cfg.Unlock()
		forgetLibrary()
		defer func() { s.syncUsers(context.Background()); s.fetchArtKey(context.Background()) }()
	}
	s.Cfg.Lock()
	if b.AuroraPublic != nil {
		p := strings.TrimSpace(*b.AuroraPublic)
		if p != "" {
			p = normURL(p)
		}
		s.Cfg.AuroraPublic = p
	}
	if b.TMDBKey != nil {
		s.Cfg.TMDBKey = keep(*b.TMDBKey, s.Cfg.TMDBKey)
	}
	if b.AutoUpdate != nil {
		s.Cfg.AutoUpdate = *b.AutoUpdate
	}
	s.Cfg.Unlock()
	if err := s.Cfg.Save(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.getConnection(w, r)
}

func (s *Server) newAPIKey(w http.ResponseWriter, r *http.Request) {
	s.Cfg.Lock()
	s.Cfg.APIKey = NewKey()
	k := s.Cfg.APIKey
	s.Cfg.Unlock()
	s.Cfg.Save()
	s.logEvent("key", "info", userFrom(r).Name, userFrom(r).Name+" made a new API key", "Programs using the old one must be given the new one")
	writeJSON(w, 200, map[string]string{"apiKey": k})
}

func (s *Server) updateCheck(w http.ResponseWriter, r *http.Request) {
	if s.Upd == nil {
		fail(w, 503, "updates are not available in this build")
		return
	}
	rel, err := s.Upd.Check(r.Context())
	if err != nil {
		fail(w, 502, err.Error())
		return
	}
	writeJSON(w, 200, rel)
}

func (s *Server) updateApply(w http.ResponseWriter, r *http.Request) {
	if s.Upd == nil {
		fail(w, 503, "updates are not available in this build")
		return
	}
	rel, err := s.Upd.Check(r.Context())
	if err != nil || !rel.Available {
		fail(w, 409, "no update available")
		return
	}
	if err := s.Upd.Apply(r.Context(), rel); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "tag": rel.Tag})
	if s.Restart != nil {
		go func() { time.Sleep(time.Second); s.Restart() }()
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

// limiter counts sign-in attempts per key over 15 minutes. An attempt is counted before the
// password is checked, so many guesses sent at once cannot all slip in before the first failure
// is written down; undo takes back an attempt that turned out not to be a wrong guess.
type limiter struct {
	mu sync.Mutex
	m  map[string][]time.Time
}

func (l *limiter) recent(key string) []time.Time {
	var keep []time.Time
	for _, t := range l.m[key] {
		if time.Since(t) < 15*time.Minute {
			keep = append(keep, t)
		}
	}
	if keep == nil {
		delete(l.m, key)
	} else {
		l.m[key] = keep
	}
	return keep
}

// take counts an attempt, or reports false when the key already used its n attempts.
func (l *limiter) take(key string, n int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.m == nil {
		l.m = map[string][]time.Time{}
	}
	if len(l.m) > 10000 { // forget keys with nothing recent
		for k := range l.m {
			l.recent(k)
		}
	}
	r := l.recent(key)
	if len(r) >= n {
		return false
	}
	l.m[key] = append(r, time.Now())
	return true
}

func (l *limiter) undo(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if r := l.m[key]; len(r) > 0 {
		l.m[key] = r[:len(r)-1]
	}
}

func (l *limiter) reset(key string) {
	l.mu.Lock()
	delete(l.m, key)
	l.mu.Unlock()
}

// localSetup reports whether a first-time setup request may claim this server. On Windows the
// installer opens the setup page on the PC itself, and nobody else on the network (a café's
// Wi-Fi, say) may make themselves the administrator first. Elsewhere servers are often set up
// from another computer at home, so addresses on the local network are allowed too.
func localSetup(r *http.Request) bool {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(host)
	if ip == nil || webguard.Proxied(r) { // through a proxy on this PC, anyone on the internet looks local
		return false
	}
	return ip.IsLoopback() || runtime.GOOS != "windows" && (ip.IsPrivate() || ip.IsLinkLocalUnicast())
}
