package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/johnny4091-allstar/aurora-media-server/internal/webguard"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/config"
)

// Aurora Requests is a separate server. It asks Aurora what is in the libraries and checks
// sign-ins with Aurora's accounts. Aurora can in turn show its Discover and requests inside
// Aurora's own app, once an administrator connects it under Settings → Aurora Requests.

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	rs := s.Cfg.Requests
	out := map[string]any{"id": u.ID, "name": u.Name, "admin": u.Admin, "requests": rs.On && rs.URL != "" && rs.Key != ""}
	if u.Admin && rs.URL != "" {
		out["requestsUrl"] = rs.URL
	}
	writeJSON(w, 200, out)
}

// catalog lists what is in the libraries, by TMDb number where known. With ?sig= of the last
// answer and nothing changed since, it only says so.
func (s *Server) catalog(w http.ResponseWriter, r *http.Request) {
	var n, top, matched int64
	s.DB.QueryRow(`SELECT COUNT(*), COALESCE(MAX(id),0), COALESCE(MAX(match_at),0) FROM media`).Scan(&n, &top, &matched)
	sig := fmt.Sprint(n, "-", top, "-", matched)
	if r.URL.Query().Get("sig") == sig {
		writeJSON(w, 200, map[string]any{"sig": sig, "same": true})
		return
	}
	type movie struct {
		ID    int64  `json:"id"`
		TMDB  int64  `json:"tmdb"`
		Title string `json:"title"`
		Year  int    `json:"year"`
	}
	type show struct {
		Name string                      `json:"name"`
		TMDB int64                       `json:"tmdb"`
		Eps  map[string]map[string]int64 `json:"eps"`
	}
	movies := []movie{}
	rows, err := s.DB.Query(`SELECT MIN(m.id), m.tmdb_id, m.title, COALESCE(m.year,0) FROM media m JOIN libraries l ON l.id=m.library_id
		WHERE m.kind='movie' AND l.hidden=0 GROUP BY m.tmdb_id, CASE WHEN m.tmdb_id=0 THEN m.title||'|'||COALESCE(m.year,0) ELSE '' END`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	for rows.Next() {
		var m movie
		rows.Scan(&m.ID, &m.TMDB, &m.Title, &m.Year)
		movies = append(movies, m)
	}
	rows.Close()
	byName := map[string]*show{}
	var order []string
	rows, err = s.DB.Query(`SELECT m.show, MAX(m.tmdb_id), COALESCE(m.season,0), COALESCE(m.episode,0), MIN(m.id) FROM media m JOIN libraries l ON l.id=m.library_id
		WHERE m.kind='show' AND l.hidden=0 AND m.show IS NOT NULL GROUP BY m.show, m.season, m.episode`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	for rows.Next() {
		var name string
		var tmdb, id int64
		var sn, en int
		rows.Scan(&name, &tmdb, &sn, &en, &id)
		sh := byName[name]
		if sh == nil {
			sh = &show{Name: name, Eps: map[string]map[string]int64{}}
			byName[name] = sh
			order = append(order, name)
		}
		if tmdb > sh.TMDB {
			sh.TMDB = tmdb
		}
		k := strconv.Itoa(sn)
		if sh.Eps[k] == nil {
			sh.Eps[k] = map[string]int64{}
		}
		sh.Eps[k][strconv.Itoa(en)] = id
	}
	rows.Close()
	shows := []*show{}
	for _, n := range order {
		shows = append(shows, byName[n])
	}
	writeJSON(w, 200, map[string]any{"sig": sig, "movies": movies, "shows": shows})
}

// verifyLogin checks a name and password for Aurora Requests, which signs people in with
// their Aurora accounts. Failed guesses count against the account, as at Aurora's own sign-in.
func (s *Server) verifyLogin(w http.ResponseWriter, r *http.Request) {
	var c struct {
		creds
		IP string `json:"ip"` // where the person signing in at Aurora Requests is (sent from 1.0.31 on)
	}
	if !readJSON(r, &c) {
		fail(w, 400, "bad request")
		return
	}
	who := strings.ToLower(strings.TrimSpace(c.Name))
	// Counted per address too, like Aurora's own sign-in: wrong guesses from somewhere else must
	// not lock the person out of Aurora Requests everywhere.
	key := "requests:" + who
	if ip := net.ParseIP(c.IP); ip != nil {
		key = "requests:" + limitKey(ip.String()) + "|" + who
	}
	if !s.limiter.take(key, 10) {
		fail(w, 429, "too many failed attempts — try again in 15 minutes")
		return
	}
	var u user
	var hash string
	var adm int
	if !s.checkPassword(c.creds, &u, &hash, &adm) {
		if len(who) > 40 {
			who = who[:40]
		}
		s.logEvent("signin_failed", "alert", who, "Failed sign-in attempt for "+who, "At Aurora Requests")
		fail(w, 401, "wrong name or password")
		return
	}
	s.limiter.reset(key)
	u.Admin = adm == 1
	writeJSON(w, 200, u)
}

// artworkKey gives Aurora Requests the TMDb key Aurora uses, so it needs none of its own.
func (s *Server) artworkKey(w http.ResponseWriter, r *http.Request) {
	k := ""
	if s.TMDB != nil {
		k = strings.TrimSpace(s.TMDB.Key())
	}
	writeJSON(w, 200, map[string]string{"key": k})
}

// ---- reaching the request server ----

var rqHTTP = &http.Client{Timeout: 30 * time.Second, CheckRedirect: webguard.SameHostRedirects} // its key never goes to another server

func rqCall(ctx context.Context, base, key, method, path string, body, out any) (int, error) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, rd)
	if err != nil {
		return 0, fmt.Errorf("the address %q is not valid", base)
	}
	if key != "" {
		req.Header.Set("X-Api-Key", key)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := rqHTTP.Do(req)
	if err != nil {
		return 0, fmt.Errorf("nothing answered at %s; check the address and that Aurora Requests is running", base)
	}
	defer resp.Body.Close()
	if out != nil {
		json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode, nil
}

func cleanBase(u string) string {
	u = strings.TrimRight(strings.TrimSpace(u), "/")
	if u != "" && !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		u = "http://" + u
	}
	return u
}

// checkRequestServer makes sure the address is Aurora Requests, that the key works, and that
// it belongs to this Aurora (its people are this server's accounts).
func (s *Server) checkRequestServer(ctx context.Context, base, key string) (string, error) {
	var st struct {
		App     string `json:"app"`
		Version string `json:"version"`
	}
	if _, err := rqCall(ctx, base, "", "GET", "/api/status", nil, &st); err != nil {
		return "", err
	}
	if st.App != "Aurora Requests" {
		return "", fmt.Errorf("%s is not Aurora Requests", base)
	}
	var c struct {
		AuroraID string `json:"auroraId"`
		Problem  string `json:"problem"`
	}
	code, err := rqCall(ctx, base, key, "GET", "/api/connection", nil, &c)
	if err != nil {
		return "", err
	}
	if code == 401 || code == 403 {
		return "", errors.New("Aurora Requests did not accept that API key")
	}
	if code != 200 {
		return "", fmt.Errorf("Aurora Requests answered %d", code)
	}
	if c.AuroraID != "" && c.AuroraID != s.Cfg.DLNAUUID {
		return "", errors.New("that request server is connected to a different Aurora Media Server")
	}
	if c.Problem != "" && c.AuroraID == "" {
		return "", errors.New("that request server cannot reach this Aurora: " + c.Problem)
	}
	return st.Version, nil
}

func (s *Server) getRequestServer(w http.ResponseWriter, r *http.Request) {
	rs := s.Cfg.Requests
	out := map[string]any{"url": rs.URL, "on": rs.On, "hasKey": rs.Key != ""}
	if rs.URL != "" && rs.Key != "" {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		if v, err := s.checkRequestServer(ctx, rs.URL, rs.Key); err != nil {
			out["problem"] = err.Error()
		} else {
			out["version"] = v
		}
	}
	writeJSON(w, 200, out)
}

// putRequestServer connects Aurora Requests: its address, and either its API key or the
// name and password of an administrator (Aurora's own accounts work there).
func (s *Server) putRequestServer(w http.ResponseWriter, r *http.Request) {
	var b struct {
		URL      string `json:"url"`
		Key      string `json:"key"`
		Name     string `json:"name"`
		Password string `json:"password"`
		On       *bool  `json:"on"`
	}
	if !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	s.Cfg.Lock()
	cur := s.Cfg.Requests
	s.Cfg.Unlock()
	base, key := cleanBase(b.URL), strings.TrimSpace(b.Key)
	if base == "" {
		base = cur.URL
	}
	if key == "" && b.Name == "" && base == cur.URL {
		key = cur.Key
	}
	if b.Name != "" { // sign in there and fetch its key
		jar, _ := cookiejar.New(nil)
		c := &http.Client{Timeout: 30 * time.Second, Jar: jar}
		js, _ := json.Marshal(map[string]string{"name": b.Name, "password": b.Password})
		req, err := http.NewRequestWithContext(ctx, "POST", base+"/api/login", bytes.NewReader(js))
		if err != nil {
			fail(w, 400, "the address is not valid")
			return
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := c.Do(req)
		if err != nil {
			fail(w, 502, "nothing answered at "+base+"; check the address and that Aurora Requests is running")
			return
		}
		resp.Body.Close()
		if resp.StatusCode != 200 {
			fail(w, 400, "Aurora Requests did not accept that name and password")
			return
		}
		req, _ = http.NewRequestWithContext(ctx, "GET", base+"/api/connection", nil)
		resp, err = c.Do(req)
		if err != nil {
			fail(w, 502, err.Error())
			return
		}
		var conn struct {
			APIKey string `json:"apiKey"`
		}
		json.NewDecoder(resp.Body).Decode(&conn)
		resp.Body.Close()
		if resp.StatusCode != 200 || conn.APIKey == "" {
			fail(w, 400, "sign in with an administrator of Aurora Requests")
			return
		}
		key = conn.APIKey
		req, _ = http.NewRequestWithContext(ctx, "POST", base+"/api/logout", nil)
		if resp, err := c.Do(req); err == nil {
			resp.Body.Close()
		}
	}
	if base == "" || key == "" {
		fail(w, 400, "enter the address of Aurora Requests, and its API key or an administrator's name and password")
		return
	}
	if _, err := s.checkRequestServer(ctx, base, key); err != nil {
		fail(w, 400, err.Error())
		return
	}
	on := true
	if b.On != nil {
		on = *b.On
	}
	s.Cfg.Lock()
	s.Cfg.Requests.URL, s.Cfg.Requests.Key, s.Cfg.Requests.On = base, key, on
	s.Cfg.Unlock()
	if err := s.Cfg.Save(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.logEvent("server", "info", userFrom(r).Name, "Aurora Requests was connected at "+base, "")
	s.getRequestServer(w, r)
}

func (s *Server) delRequestServer(w http.ResponseWriter, r *http.Request) {
	s.Cfg.Lock()
	s.Cfg.Requests = config.RequestServer{}
	s.Cfg.Unlock()
	s.Cfg.Save()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// requestProxy passes /api/rq/... on to the request server's /api/..., on behalf of whoever
// is signed in here. The request server's key never leaves this server.
func (s *Server) requestProxy(w http.ResponseWriter, r *http.Request) {
	s.Cfg.Lock()
	rs := s.Cfg.Requests
	s.Cfg.Unlock()
	if !rs.On || rs.URL == "" || rs.Key == "" {
		fail(w, 404, "no request server is connected")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/rq")
	if !strings.HasPrefix(path, "/") || strings.Contains(path, "..") {
		fail(w, 400, "bad request")
		return
	}
	target := rs.URL + "/api" + path
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		fail(w, 413, "too large")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, r.Method, target, bytes.NewReader(body))
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	req.Header.Set("X-Api-Key", rs.Key)
	u := userFrom(r)
	req.Header.Set("X-Api-User", strconv.FormatInt(u.ID, 10))
	// Who the number belongs to now: a number freed by deleting someone can be given to a new
	// person, and Aurora Requests must not take them for the one before.
	req.Header.Set("X-Api-User-Name", url.QueryEscape(u.Name))
	req.Header.Set("X-Api-User-Admin", strconv.FormatBool(u.Admin))
	if ct := r.Header.Get("Content-Type"); ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	if ip, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		req.Header.Set("X-Forwarded-For", ip)
	}
	resp, err := rqHTTP.Do(req)
	if err != nil {
		fail(w, 502, "Aurora Requests could not be reached")
		return
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, io.LimitReader(resp.Body, 32<<20))
}
