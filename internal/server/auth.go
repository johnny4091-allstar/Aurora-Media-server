package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"runtime"
	"strconv"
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
		s.extend(w, c.Value, exp)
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
	writeJSON(w, 200, map[string]any{"version": version.Current, "os": runtime.GOOS, "id": s.Cfg.DLNAUUID, "needsSetup": s.userCount() == 0, "ffmpeg": s.ffmpeg() != "", "castTargets": s.castTargets(), "httpsPort": s.Cfg.HTTPSPort, "pass": s.PassOK(), "passRequired": s.passRequired()})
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
	if !localSetup(r) {
		fail(w, 403, fmt.Sprintf("For safety, Aurora is set up on the PC it runs on: open http://localhost:%d there.", s.Cfg.Port))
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
	who := ip + "|" + strings.ToLower(strings.TrimSpace(c.Name))
	if !s.limiter.take(who, 10) {
		fail(w, 429, "too many failed attempts — try again in 15 minutes")
		return
	}
	if !s.limiter.take("ip|"+ip, 50) {
		s.limiter.undo(who)
		fail(w, 429, "too many failed attempts — try again in 15 minutes")
		return
	}
	var u user
	var hash string
	var adm int
	err := s.DB.QueryRow(`SELECT id,name,hash,admin FROM users WHERE name=?`, strings.TrimSpace(c.Name)).Scan(&u.ID, &u.Name, &hash, &adm)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(c.Password)) != nil {
		app, device := clientOf(r)
		name := strings.TrimSpace(c.Name)
		if len(name) > 40 {
			name = name[:40]
		}
		s.logEvent("signin_failed", "alert", name, "Failed sign-in attempt for "+name, fmt.Sprintf("From %s, %s on %s", ip, app, device))
		fail(w, 401, "wrong name or password")
		return
	}
	s.limiter.reset(who)
	s.limiter.undo("ip|" + ip)
	u.Admin = adm == 1
	tok := randToken()
	exp := time.Now().Add(sessionDays * 24 * time.Hour)
	s.DB.Exec(`DELETE FROM sessions WHERE expires<?`, time.Now().Unix())
	app0, device0 := clientOf(r)
	s.DB.Exec(`INSERT INTO sessions(token,user_id,expires,app,device,ip,created_at,last_seen) VALUES(?,?,?,?,?,?,?,?)`, tok, u.ID, exp.Unix(), app0, device0, ip, time.Now().Unix(), time.Now().Unix())
	http.SetCookie(w, &http.Cookie{Name: "aurora_session", Value: tok, Path: "/", Expires: exp, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	app, device := clientOf(r)
	s.logEvent("signin", "info", u.Name, fmt.Sprintf("%s signed in on %s", u.Name, device), app+" · "+ip)
	writeJSON(w, 200, u)
}

// sessionDays is how long a sign-in lasts without being used. Every day it is used, it is
// renewed for that long again, so a TV or phone in daily use is never signed out.
const sessionDays = 30

// extend renews a session that is in use, at most once a day.
func (s *Server) extend(w http.ResponseWriter, token string, exp int64) {
	now := time.Now()
	if time.Unix(exp, 0).Sub(now) > (sessionDays-1)*24*time.Hour {
		return
	}
	nexp := now.Add(sessionDays * 24 * time.Hour)
	if _, err := s.DB.Exec(`UPDATE sessions SET expires=? WHERE token=?`, nexp.Unix(), token); err != nil {
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "aurora_session", Value: token, Path: "/", Expires: nexp, HttpOnly: true, SameSite: http.SameSiteLaxMode})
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
	key := "password|" + strconv.FormatInt(u.ID, 10)
	if !s.limiter.take(key, 10) {
		fail(w, 429, "too many failed attempts — try again in 15 minutes")
		return
	}
	s.DB.QueryRow(`SELECT hash FROM users WHERE id=?`, u.ID).Scan(&hash)
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(b.Old)) != nil {
		fail(w, 403, "current password is wrong")
		return
	}
	s.limiter.reset(key)
	nh, err := bcrypt.GenerateFromPassword([]byte(b.New), bcrypt.DefaultCost)
	if err != nil {
		fail(w, 400, "that password cannot be used")
		return
	}
	if _, err := s.DB.Exec(`UPDATE users SET hash=? WHERE id=?`, string(nh), u.ID); err != nil {
		fail(w, 500, err.Error())
		return
	}
	// Every other device signed in as this person must sign in again with the new password.
	current := ""
	if c, err := r.Cookie("aurora_session"); err == nil {
		current = c.Value
	}
	s.DB.Exec(`DELETE FROM sessions WHERE user_id=? AND token!=?`, u.ID, current)
	writeJSON(w, 200, map[string]bool{"ok": true})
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
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || runtime.GOOS != "windows" && (ip.IsPrivate() || ip.IsLinkLocalUnicast())
}
