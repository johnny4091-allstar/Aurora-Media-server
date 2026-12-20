package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/license"
	"github.com/johnny4091-allstar/aurora-media-server/internal/version"
)

// Aurora Pass unlocks live TV and recording, watching away from home and converting video with
// the graphics card. Nothing is locked until the pass is on sale.

func (s *Server) passRequired() bool {
	if v := os.Getenv("AURORA_PASS_REQUIRED"); v != "" { // for trying the locks out
		return v == "1"
	}
	s.Cfg.Lock()
	defer s.Cfg.Unlock()
	return s.Cfg.Pass.Required
}

// passValid reports whether this server holds a genuine, in-date pass.
func (s *Server) passValid() bool {
	s.Cfg.Lock()
	tok, id := s.Cfg.Pass.Token, s.Cfg.Pass.Server
	s.Cfg.Unlock()
	if tok == "" {
		return false
	}
	_, err := license.Verify(tok, id, time.Now())
	return err == nil
}

// PassOK reports whether the paid extras may be used.
func (s *Server) PassOK() bool { return !s.passRequired() || s.passValid() }

// HWEncoder is the graphics card encoder to convert with, or "" for the processor.
func (s *Server) HWEncoder() string {
	if !s.PassOK() {
		return ""
	}
	return s.Cfg.Text(&s.Cfg.HWEncoder)
}

func (s *Server) needPass(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.PassOK() {
			fail(w, 402, "Live TV and recording are part of Aurora Pass.")
			return
		}
		h(w, r)
	}
}

// passActivate asks the licence server for a fresh pass and keeps the answer.
func (s *Server) passActivate(ctx context.Context, key string, move bool) error {
	c := s.Cfg
	r, err := license.Activate(ctx, key, c.Pass.Server, s.serverName(), version.Current, move)
	var no *license.Refused
	c.Lock()
	switch {
	case err == nil:
		c.Pass.Key, c.Pass.Token, c.Pass.Problem = key, r.Token, ""
		c.Pass.Plan, c.Pass.Expires, c.Pass.Renews = r.License.Plan, r.License.Expires, r.License.Renews
		c.Pass.Checked = time.Now().Unix()
	case errors.As(err, &no) && key == c.Pass.Key && no.Code != "too_many_moves":
		// The key this server was using no longer works: say why, and stop using its pass.
		c.Pass.Token, c.Pass.Problem, c.Pass.Checked = "", no.Message, time.Now().Unix()
	}
	c.Unlock()
	c.Save()
	return err
}

// passRefresh runs once a day: is the pass on sale yet, and is our key still good?
func (s *Server) passRefresh(ctx context.Context) {
	if on, err := license.OnSale(ctx); err == nil {
		s.Cfg.Lock()
		changed := s.Cfg.Pass.Required != on
		s.Cfg.Pass.Required = on
		s.Cfg.Unlock()
		if changed {
			s.Cfg.Save()
			if on {
				s.logEvent("server", "info", "", "Aurora Pass is now on sale", "Live TV and recording, watching away from home and graphics card conversion now need an Aurora Pass key.")
			}
		}
	}
	s.Cfg.Lock()
	key := s.Cfg.Pass.Key
	s.Cfg.Unlock()
	if key == "" {
		return
	}
	had := s.passValid()
	err := s.passActivate(ctx, key, false)
	if had && !s.passValid() && err != nil {
		s.logEvent("server", "alert", "", "Aurora Pass stopped working", err.Error())
	} else if err != nil {
		log.Print("aurora pass: ", err)
	}
	if s.Remote != nil {
		s.Remote.Kick()
	}
}

func (s *Server) passLoop(ctx context.Context) {
	t := time.NewTimer(15 * time.Second)
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		s.passRefresh(ctx)
		t.Reset(12 * time.Hour)
	}
}

func maskKey(k string) string {
	if len(k) < 10 {
		return ""
	}
	return k[:5] + "•••••-•••••-•••••-" + k[len(k)-5:]
}

func (s *Server) passStatus() map[string]any {
	s.Cfg.Lock()
	p := s.Cfg.Pass
	s.Cfg.Unlock()
	out := map[string]any{"required": s.passRequired(), "active": false, "hasKey": p.Key != "", "key": maskKey(p.Key),
		"plan": p.Plan, "expires": p.Expires, "renews": p.Renews, "checked": p.Checked, "problem": p.Problem, "goodUntil": 0}
	if c, err := license.Verify(p.Token, p.Server, time.Now()); err == nil {
		out["active"], out["goodUntil"] = true, c.Exp
	} else if p.Key != "" && p.Problem == "" && p.Token != "" {
		out["problem"] = "Aurora could not reach the licence server for two weeks. Check this PC's internet connection, then press “Check again”."
	}
	return out
}

func (s *Server) getPass(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, s.passStatus()) }

// setPass activates a key (or, with no key, checks the one already here again).
func (s *Server) setPass(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Key  string `json:"key"`
		Move bool   `json:"move"`
	}
	readJSON(r, &b)
	key := strings.ToUpper(strings.TrimSpace(b.Key))
	if key == "" {
		s.Cfg.Lock()
		key = s.Cfg.Pass.Key
		s.Cfg.Unlock()
	}
	if key == "" {
		fail(w, 400, "Type your Aurora Pass key first.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	if err := s.passActivate(ctx, key, b.Move); err != nil {
		var no *license.Refused
		if errors.As(err, &no) {
			writeJSON(w, 409, map[string]any{"error": no.Message, "code": no.Code})
			return
		}
		fail(w, 502, "Aurora could not reach the licence server. Check this PC's internet connection and try again.")
		return
	}
	s.logEvent("server", "info", userFrom(r).Name, "Aurora Pass activated", "")
	if s.Remote != nil {
		s.Remote.Kick()
	}
	writeJSON(w, 200, s.passStatus())
}

// delPass takes the key off this server so it can be used on another one.
func (s *Server) delPass(w http.ResponseWriter, r *http.Request) {
	c := s.Cfg
	c.Lock()
	key, id := c.Pass.Key, c.Pass.Server
	c.Pass.Key, c.Pass.Token, c.Pass.Plan, c.Pass.Expires, c.Pass.Renews, c.Pass.Problem = "", "", "", 0, false, ""
	c.Unlock()
	c.Save()
	if key != "" {
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		if err := license.Deactivate(ctx, key, id); err != nil {
			log.Print("aurora pass: freeing the key: ", err)
		}
		s.logEvent("server", "info", userFrom(r).Name, "Aurora Pass key removed from this server", "")
	}
	if s.Remote != nil {
		s.Remote.Kick()
	}
	writeJSON(w, 200, s.passStatus())
}
