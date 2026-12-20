package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/version"
	"golang.org/x/crypto/bcrypt"
)

func (s *Server) auth(admin bool, h http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, ok := s.keyUser(r); ok { // scripts and other programs: an API key acts as its administrator
			h(w, r.WithContext(context.WithValue(r.Context(), userKey, u)))
			return
		}
		c, err := r.Cookie("aurora_session")
		if err != nil {
			fail(w, 401, "not signed in")
			return
		}
		var u user
		var admInt int
		var exp int64
		err = s.DB.QueryRow(`SELECT u.id,u.name,u.admin,s.expires FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token=?`, c.Value).Scan(&u.ID, &u.Name, &admInt, &exp)
		if err != nil || exp < time.Now().Unix() {
			fail(w, 401, "session expired")
			return
		}
		u.Admin = admInt == 1
		s.seen(c.Value, r)
		if admin && !u.Admin {
			fail(w, 403, "admin only")
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), userKey, u)))
	})
}

func (s *Server) userCount() int {
	var n int
	s.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"version": version.Current, "id": s.Cfg.DLNAUUID, "needsSetup": s.userCount() == 0, "ffmpeg": s.ffmpeg() != "", "castTargets": s.castTargets(), "httpsPort": s.Cfg.HTTPSPort, "pass": s.PassOK(), "passRequired": s.passRequired()})
}

type creds struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (s *Server) setup(w http.ResponseWriter, r *http.Request) {
	var c creds
	if !readJSON(r, &c) || strings.TrimSpace(c.Name) == "" || len(c.Password) < 6 {
		fail(w, 400, "name required and password must be at least 6 characters")
		return
	}
	if s.userCount() > 0 {
		fail(w, 409, "already set up")
		return
	}
	if err := s.createUser(c, true); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.login(w, r2(r, c))
}

func (s *Server) createUser(c creds, admin bool) error {
	h, err := bcrypt.GenerateFromPassword([]byte(c.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	a := 0
	if admin {
		a = 1
	}
	_, err = s.DB.Exec(`INSERT INTO users(name,hash,admin,created_at) VALUES(?,?,?,?)`, strings.TrimSpace(c.Name), string(h), a, time.Now().Unix())
	return err
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var c creds
	if cached, ok := r.Context().Value(credsKey).(creds); ok {
		c = cached
	} else if !readJSON(r, &c) {
		fail(w, 400, "bad request")
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if !s.limiter.allow(ip) {
		fail(w, 429, "too many failed attempts — try again in 15 minutes")
		return
	}
	var u user
	var hash string
	var adm int
	err := s.DB.QueryRow(`SELECT id,name,hash,admin FROM users WHERE name=?`, strings.TrimSpace(c.Name)).Scan(&u.ID, &u.Name, &hash, &adm)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(c.Password)) != nil {
		s.limiter.fail(ip)
		app, device := clientOf(r)
		who := strings.TrimSpace(c.Name)
		if len(who) > 40 {
			who = who[:40]
		}
		s.logEvent("signin_failed", "alert", who, "Failed sign-in attempt for "+who, fmt.Sprintf("From %s, %s on %s", ip, app, device))
		fail(w, 401, "wrong name or password")
		return
	}
	s.limiter.reset(ip)
	u.Admin = adm == 1
	tok := randToken()
	exp := time.Now().Add(30 * 24 * time.Hour)
	s.DB.Exec(`DELETE FROM sessions WHERE expires<?`, time.Now().Unix())
	app0, device0 := clientOf(r)
	s.DB.Exec(`INSERT INTO sessions(token,user_id,expires,app,device,ip,created_at,last_seen) VALUES(?,?,?,?,?,?,?,?)`, tok, u.ID, exp.Unix(), app0, device0, ip, time.Now().Unix(), time.Now().Unix())
	http.SetCookie(w, &http.Cookie{Name: "aurora_session", Value: tok, Path: "/", Expires: exp, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	app, device := clientOf(r)
	s.logEvent("signin", "info", u.Name, fmt.Sprintf("%s signed in on %s", u.Name, device), app+" · "+ip)
	writeJSON(w, 200, u)
}

type credsCtx int

const credsKey credsCtx = 0

// r2 hands already-parsed credentials to login after setup.
func r2(r *http.Request, c creds) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), credsKey, c))
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("aurora_session"); err == nil {
		s.DB.Exec(`DELETE FROM sessions WHERE token=?`, c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "aurora_session", Value: "", Path: "/", MaxAge: -1})
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Old string `json:"old"`
		New string `json:"new"`
	}
	if !readJSON(r, &b) || len(b.New) < 6 {
		fail(w, 400, "new password must be at least 6 characters")
		return
	}
	var hash string
	u := userFrom(r)
	s.DB.QueryRow(`SELECT hash FROM users WHERE id=?`, u.ID).Scan(&hash)
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(b.Old)) != nil {
		fail(w, 403, "current password is wrong")
		return
	}
	nh, _ := bcrypt.GenerateFromPassword([]byte(b.New), bcrypt.DefaultCost)
	s.DB.Exec(`UPDATE users SET hash=? WHERE id=?`, string(nh), u.ID)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// limiter blocks an IP after 10 failed logins within 15 minutes.
type limiter struct {
	mu sync.Mutex
	m  map[string][]time.Time
}

func (l *limiter) recent(ip string) []time.Time {
	var keep []time.Time
	for _, t := range l.m[ip] {
		if time.Since(t) < 15*time.Minute {
			keep = append(keep, t)
		}
	}
	l.m[ip] = keep
	return keep
}
func (l *limiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.m == nil {
		l.m = map[string][]time.Time{}
	}
	return len(l.recent(ip)) < 10
}
func (l *limiter) fail(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.m == nil {
		l.m = map[string][]time.Time{}
	}
	l.m[ip] = append(l.recent(ip), time.Now())
}
func (l *limiter) reset(ip string) {
	l.mu.Lock()
	delete(l.m, ip)
	l.mu.Unlock()
}
