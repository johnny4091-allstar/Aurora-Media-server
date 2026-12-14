package server

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"mime"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// A Chromecast fetches media itself and has no login cookie, so cast URLs carry a
// short-lived HMAC token scoped to a single media id.

func (s *Server) sign(id, exp int64) string {
	m := hmac.New(sha256.New, []byte(s.Cfg.StreamSecret))
	fmt.Fprintf(m, "%d:%d", id, exp)
	return fmt.Sprintf("%d.%s", exp, hex.EncodeToString(m.Sum(nil)))
}

func (s *Server) validToken(id int64, tok string) bool {
	i := strings.IndexByte(tok, '.')
	if i < 0 {
		return false
	}
	exp, err := strconv.ParseInt(tok[:i], 10, 64)
	if err != nil || exp < time.Now().Unix() {
		return false
	}
	return hmac.Equal([]byte(tok), []byte(s.sign(id, exp)))
}

func setCORS(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Headers", "Range, Content-Type")
	h.Set("Access-Control-Expose-Headers", "Content-Length, Content-Range, Accept-Ranges")
}

// authOrToken accepts either a normal session cookie or a valid ?t= stream token for this media.
func (s *Server) authOrToken(h http.HandlerFunc) http.Handler {
	cookie := s.auth(false, h)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if t := r.URL.Query().Get("t"); t != "" {
			if !s.validToken(pathID(r), t) {
				fail(w, 403, "invalid or expired stream token")
				return
			}
			setCORS(w)
			h(w, r)
			return
		}
		cookie.ServeHTTP(w, r)
	})
}

func preflight(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	w.WriteHeader(204)
}

// lanBase is the URL a Chromecast on the LAN can use to reach us (always plain http on the main port).
func (s *Server) lanBase(r *http.Request) (base string, lan bool) {
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}
	ip := net.ParseIP(host)
	if host == "localhost" || (ip != nil && ip.IsLoopback()) {
		if ips := lanIPs(); len(ips) > 0 {
			host = ips[0].String()
		} else {
			return fmt.Sprintf("http://%s:%d", host, s.Cfg.Port), false
		}
	}
	return fmt.Sprintf("http://%s:%d", host, s.Cfg.Port), true
}

func (s *Server) castInfo(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	var path, title, poster, kind, show string
	var season, episode int
	err := s.DB.QueryRow(`SELECT path,title,poster,kind,COALESCE(show,''),COALESCE(season,0),COALESCE(episode,0) FROM media WHERE id=?`, id).Scan(&path, &title, &poster, &kind, &show, &season, &episode)
	if err != nil {
		fail(w, 404, "not found")
		return
	}
	base, lan := s.lanBase(r)
	tok := s.sign(id, time.Now().Add(12*time.Hour).Unix())
	direct := !s.needsTranscode(r, path)
	if !direct && s.ffmpeg() == "" {
		direct = true
	}
	resp := map[string]any{"title": title, "kind": kind, "lan": lan, "direct": direct}
	if kind == "show" {
		resp["title"] = fmt.Sprintf("%s — S%02dE%02d", show, season, episode)
	}
	if direct {
		ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(path)))
		if ct == "" {
			ct = "video/mp4"
		}
		resp["contentType"] = ct
		resp["url"] = fmt.Sprintf("%s/api/media/%d/file?t=%s", base, id, tok)
	} else {
		resp["contentType"] = "application/x-mpegURL"
		extra := ""
		for _, k := range []string{"a", "s"} {
			if v := r.URL.Query().Get(k); v != "" {
				extra += "&" + k + "=" + v
			}
		}
		resp["url"] = fmt.Sprintf("%s/api/media/%d/hls/index.m3u8?t=%s%s", base, id, tok, extra)
	}
	switch {
	case poster != "":
		resp["image"] = poster
	case kind != "music":
		resp["image"] = fmt.Sprintf("%s/api/media/%d/thumb?t=%s", base, id, tok)
	}
	subs := []map[string]string{}
	_, tracks := s.tracks(id, path)
	for _, t := range tracks {
		if t.URL != "" {
			subs = append(subs, map[string]string{"label": t.Label, "url": base + t.URL + "?t=" + tok})
		}
	}
	resp["subtitles"] = subs
	writeJSON(w, 200, resp)
}

// castTargets lists the addresses a TV could use, for the admin UI.
func (s *Server) castTargets() []string {
	var out []string
	for _, ip := range lanIPs() {
		out = append(out, fmt.Sprintf("http://%s:%d", ip, s.Cfg.Port))
	}
	return out
}
