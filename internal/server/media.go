package server

import (
	"bufio"
	"database/sql"
	"fmt"
	"github.com/johnny4091-allstar/aurora-media-server/internal/probe"
	"github.com/johnny4091-allstar/aurora-media-server/internal/scanner"
	"github.com/johnny4091-allstar/aurora-media-server/internal/transcode"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type mediaItem struct {
	ID       int64   `json:"id"`
	Library  int64   `json:"library"`
	Kind     string  `json:"kind"`
	Title    string  `json:"title"`
	Year     int     `json:"year,omitempty"`
	Show     string  `json:"show,omitempty"`
	Season   int     `json:"season,omitempty"`
	Episode  int     `json:"episode,omitempty"`
	Artist   string  `json:"artist,omitempty"`
	Album    string  `json:"album,omitempty"`
	Duration float64 `json:"duration"`
	Overview string  `json:"overview,omitempty"`
	Poster   string  `json:"poster,omitempty"`
	Backdrop string  `json:"backdrop,omitempty"`
	TMDB     int64   `json:"tmdbId,omitempty"`
	Genres   string  `json:"genres,omitempty"`
	Rating   float64 `json:"rating,omitempty"`
	Position float64 `json:"position"`
	Watched  bool    `json:"watched"`
}

const mediaCols = `m.id,m.library_id,m.kind,m.title,COALESCE(m.year,0),COALESCE(m.show,''),COALESCE(m.season,0),COALESCE(m.episode,0),
 COALESCE(m.artist,''),COALESCE(m.album,''),m.duration,m.overview,m.poster,m.backdrop,m.tmdb_id,m.genres,m.rating,COALESCE(p.position,0),COALESCE(p.watched,0)`

func scanItem(sc interface{ Scan(...any) error }, more ...any) (mediaItem, error) {
	var m mediaItem
	var w int
	err := sc.Scan(append([]any{&m.ID, &m.Library, &m.Kind, &m.Title, &m.Year, &m.Show, &m.Season, &m.Episode, &m.Artist, &m.Album, &m.Duration, &m.Overview, &m.Poster, &m.Backdrop, &m.TMDB, &m.Genres, &m.Rating, &m.Position, &w}, more...)...)
	m.Watched = w == 1
	return m, err
}

func (s *Server) queryItems(w http.ResponseWriter, uid int64, where string, args []any, order string, limit, offset int) {
	q := `SELECT ` + mediaCols + ` FROM media m LEFT JOIN progress p ON p.media_id=m.id AND p.user_id=? WHERE ` + where + ` ORDER BY ` + order + ` LIMIT ? OFFSET ?`
	rows, err := s.DB.Query(q, append(append([]any{uid}, args...), limit, offset)...)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := []mediaItem{}
	for rows.Next() {
		if m, err := scanItem(rows); err == nil {
			out = append(out, m)
		}
	}
	writeJSON(w, 200, out)
}

func (s *Server) listMedia(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	where, args := []string{"1=1"}, []any{}
	if v := q.Get("library"); v != "" {
		where, args = append(where, "m.library_id=?"), append(args, v)
	}
	if v := q.Get("kind"); v != "" {
		where, args = append(where, "m.kind=?"), append(args, v)
	}
	if v := q.Get("ids"); v != "" { // e.g. the movies on My List
		var marks []string
		for _, id := range strings.Split(v, ",") {
			if n, err := strconv.ParseInt(id, 10, 64); err == nil && len(marks) < 500 {
				marks, args = append(marks, "?"), append(args, n)
			}
		}
		if len(marks) == 0 {
			marks = []string{"NULL"}
		}
		where = append(where, "m.id IN ("+strings.Join(marks, ",")+")")
	}
	if v := q.Get("show"); v != "" {
		where, args = append(where, "m.show=?"), append(args, v)
	}
	if v := strings.TrimSpace(q.Get("q")); v != "" {
		like := "%" + strings.NewReplacer("%", "", "_", "").Replace(v) + "%"
		where, args = append(where, "(m.title LIKE ? OR m.show LIKE ? OR m.artist LIKE ? OR m.album LIKE ?)"), append(args, like, like, like, like)
	}
	if q.Get("unwatched") == "1" {
		where = append(where, "COALESCE(p.watched,0)=0")
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 2000 {
		limit = 500
	}
	order := "m.title COLLATE NOCASE"
	switch q.Get("sort") {
	case "recent":
		order = "m.added_at DESC"
	case "year":
		order = "m.year DESC, m.title COLLATE NOCASE"
	case "episode":
		order = "m.season, m.episode"
	case "track":
		order = "m.artist, m.album, m.title"
	}
	s.queryItems(w, userFrom(r).ID, strings.Join(where, " AND "), args, order, limit, offset)
}

// showCard is a show as the app draws it: one card for all its episodes.
type showCard struct {
	Name     string  `json:"name"`
	Episodes int     `json:"episodes"`
	Poster   string  `json:"poster"`
	Overview string  `json:"overview"`
	ThumbID  int64   `json:"thumbId"`
	Backdrop string  `json:"backdrop"`
	Seasons  int     `json:"seasons"`
	Year     int     `json:"year,omitempty"`
	Genres   string  `json:"genres,omitempty"`
	Rating   float64 `json:"rating,omitempty"`
}

func (s *Server) listShows(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(`SELECT show, COUNT(*), MAX(poster), MAX(overview), MIN(id), MAX(backdrop), COUNT(DISTINCT season), COALESCE(MIN(year),0), MAX(genres), MAX(rating) FROM media WHERE kind='show' AND show IS NOT NULL GROUP BY show ORDER BY show COLLATE NOCASE`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := []showCard{}
	for rows.Next() {
		var sh showCard
		rows.Scan(&sh.Name, &sh.Episodes, &sh.Poster, &sh.Overview, &sh.ThumbID, &sh.Backdrop, &sh.Seasons, &sh.Year, &sh.Genres, &sh.Rating)
		out = append(out, sh)
	}
	writeJSON(w, 200, out)
}

func (s *Server) continueWatching(w http.ResponseWriter, r *http.Request) {
	s.queryItems(w, userFrom(r).ID, "p.watched=0 AND p.position>10 AND p.user_id=?", []any{userFrom(r).ID}, "p.updated_at DESC", 20, 0)
}

func (s *Server) getMedia(w http.ResponseWriter, r *http.Request) {
	row := s.DB.QueryRow(`SELECT `+mediaCols+` FROM media m LEFT JOIN progress p ON p.media_id=m.id AND p.user_id=? WHERE m.id=?`, userFrom(r).ID, pathID(r))
	m, err := scanItem(row)
	if err != nil {
		fail(w, 404, "not found")
		return
	}
	writeJSON(w, 200, m)
}

func (s *Server) mediaPath(r *http.Request) (string, bool) {
	var p string
	err := s.DB.QueryRow(`SELECT path FROM media WHERE id=?`, pathID(r)).Scan(&p)
	return p, err == nil && scanner.RealMedia(p) // a link changed since the scan to lead elsewhere is not served
}

var hlsName = regexp.MustCompile(`^(index\.m3u8|init\.mp4|seg\d{5}\.(ts|m4s))$`)

var directExt = map[string]bool{".mp4": true, ".m4v": true, ".webm": true, ".mp3": true, ".m4a": true, ".ogg": true, ".opus": true, ".wav": true, ".flac": true, ".aac": true}

func set(csv string) map[string]bool {
	m := map[string]bool{}
	for _, v := range strings.Split(csv, ",") {
		if v = strings.TrimSpace(strings.ToLower(v)); v != "" {
			m[v] = true
		}
	}
	return m
}

// readCaps reads what the player says it can decode (vc, ac, ct lists). Players that send
// nothing (casting, older apps) are treated as a plain browser.
func readCaps(r *http.Request) (probe.Caps, bool) {
	q := r.URL.Query()
	if q.Get("vc") == "" && q.Get("ac") == "" {
		return probe.Caps{}, false
	}
	return probe.Caps{Video: set(q.Get("vc")), Audio: set(q.Get("ac")), Container: set(q.Get("ct")), Native: q.Get("native") == "1"}, true
}

// hlsOpts reads the audio-track (a), burn-in subtitle (s) and pass-through (v, au) selections.
func (s *Server) hlsOpts(r *http.Request, path string) transcode.Options {
	q := r.URL.Query()
	o := transcode.Options{BurnSub: -1}
	if v, err := strconv.Atoi(q.Get("a")); err == nil && v > 0 {
		o.Audio = v
	}
	if v, err := strconv.Atoi(q.Get("s")); err == nil && v >= 0 {
		o.BurnSub = v
	}
	in := s.probeInfo(path)
	if in == nil {
		return o
	}
	o.NoVideo = in.VCodec == ""
	switch q.Get("v") {
	case "": // players that did not say what they support: pass plain H.264 through
		o.CopyVideo = in.CanCopyVideo()
	case "copy": // only ever honoured for streams HLS can carry
		o.CopyVideo = in.CanCopyVideo() || in.VCodec == "hevc"
		o.FMP4 = in.VCodec == "hevc"
	}
	if q.Get("au") == "copy" && o.Audio < len(in.Audio) {
		switch in.Audio[o.Audio].Codec {
		case "aac", "ac3", "eac3":
			o.CopyAudio = true
		}
	}
	return o
}

// needsTranscode decides between direct play and HLS for a file and the requested options.
func (s *Server) needsTranscode(r *http.Request, path string) bool {
	q := r.URL.Query()
	if q.Get("transcode") == "1" || q.Get("s") != "" {
		return true
	}
	a, _ := strconv.Atoi(q.Get("a"))
	in := s.probeInfo(path)
	if c, ok := readCaps(r); ok && in != nil {
		return !in.PlayableBy(c, max(a, 0))
	}
	if a > 0 {
		return true
	}
	if in != nil {
		return !in.DirectPlayable()
	}
	return !directExt[strings.ToLower(filepath.Ext(path))]
}

// playInfo tells the player whether to play the file as it is ("direct"), have it repackaged
// with the video untouched ("remux"), or have it converted ("transcode").
func (s *Server) playInfo(w http.ResponseWriter, r *http.Request) {
	p, ok := s.mediaPath(r)
	if !ok {
		fail(w, 404, "not found")
		return
	}
	id := pathID(r)
	direct := !s.needsTranscode(r, p)
	resp := map[string]any{"direct": direct, "mode": "direct"}
	copyAudio := false
	if !direct && s.ffmpeg() == "" {
		direct = true // best effort: let the player try
		resp["direct"] = true
		resp["warning"] = "This file needs converting, but the converter (ffmpeg) is not installed on the server, so it may play without sound or not at all. The server downloads it by itself; try again in a few minutes."
	}
	if direct {
		resp["url"] = fmt.Sprintf("/api/media/%d/file", id)
	} else {
		q := r.URL.Query()
		qs := url.Values{}
		for _, k := range []string{"a", "s"} {
			if q.Get(k) != "" {
				qs.Set(k, q.Get(k))
			}
		}
		mode := "transcode"
		in := s.probeInfo(p)
		// Asked to convert because playing the file as it is failed (or "Always convert"): the
		// picture is converted too, unless the player says only the sound was the problem. A
		// 4K or 10-bit picture its decoder turned down must not be sent back unchanged.
		force := q.Get("transcode") == "1" && q.Get("keep") != "video"
		if c, ok := readCaps(r); ok && in != nil {
			a, _ := strconv.Atoi(q.Get("a"))
			v, au := in.CopyFor(c, max(a, 0))
			v = v && q.Get("s") == "" && !force
			qs.Set("v", map[bool]string{true: "copy", false: "enc"}[v])
			if au {
				qs.Set("au", "copy")
			}
			if v && in.VCodec != "" {
				mode = "remux"
			}
		} else if in != nil && in.CanCopyVideo() && q.Get("s") == "" && !force {
			mode = "remux"
		} else if force {
			qs.Set("v", "enc")
		}
		resp["mode"] = mode
		resp["url"] = fmt.Sprintf("/api/media/%d/hls/index.m3u8", id)
		if len(qs) > 0 {
			resp["url"] = resp["url"].(string) + "?" + qs.Encode()
		}
		copyAudio = qs.Get("au") == "copy"
	}
	ai, _ := strconv.Atoi(r.URL.Query().Get("a"))
	s.notePlay(r, id, p, resp["mode"].(string), max(ai, 0), copyAudio)
	writeJSON(w, 200, resp)
}

func (s *Server) serveFile(w http.ResponseWriter, r *http.Request) {
	p, ok := s.mediaPath(r)
	if !ok {
		fail(w, 404, "not found")
		return
	}
	http.ServeFile(w, r, p) // handles Range requests for seeking
}

func (s *Server) serveHLS(w http.ResponseWriter, r *http.Request) {
	p, ok := s.mediaPath(r)
	if !ok {
		fail(w, 404, "not found")
		return
	}
	if !hlsName.MatchString(r.PathValue("file")) {
		fail(w, 404, "not found")
		return
	}
	opts := s.hlsOpts(r, p)
	key := opts.Key(pathID(r))
	dir, err := s.TC.Dir(opts.Key(pathID(r)), p, opts)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	name := filepath.Base(r.PathValue("file"))
	full := filepath.Join(dir, name)
	// ffmpeg writes asynchronously; wait briefly for the first playlist/segment.
	for i := 0; i < 100; i++ {
		if _, err := os.Stat(full); err == nil {
			break
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(150 * time.Millisecond):
		}
	}
	s.TC.Touch(key)
	if strings.HasSuffix(name, ".m3u8") {
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		if rq := r.URL.RawQuery; rq != "" { // segments must carry the token and track selection too
			b, err := os.ReadFile(full)
			if err != nil {
				fail(w, 404, "not ready")
				return
			}
			lines := strings.Split(string(b), "\n")
			for i, l := range lines {
				if l != "" && !strings.HasPrefix(l, "#") {
					lines[i] = l + "?" + rq
				} else if strings.HasPrefix(l, "#EXT-X-MAP:") {
					lines[i] = strings.Replace(l, `init.mp4"`, `init.mp4?`+rq+`"`, 1)
				}
			}
			w.Header().Set("Cache-Control", "no-cache")
			w.Write([]byte(strings.Join(lines, "\n")))
			return
		}
	} else if strings.HasSuffix(name, ".ts") {
		w.Header().Set("Content-Type", "video/mp2t")
	} else {
		w.Header().Set("Content-Type", "video/mp4")
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, full)
}

func (s *Server) saveProgress(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Position float64 `json:"position"`
		Duration float64 `json:"duration"`
		Watched  *bool   `json:"watched"`
		Paused   bool    `json:"paused"`
		Stopped  bool    `json:"stopped"`
	}
	if !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
	s.touchPlay(r, pathID(r), b.Position, b.Duration, b.Paused, b.Stopped || (b.Watched != nil && *b.Watched))
	watched := 0
	if b.Watched != nil && *b.Watched || (b.Duration > 0 && b.Position/b.Duration > 0.92) {
		watched = 1
	}
	if b.Watched != nil && !*b.Watched {
		watched = 0
	}
	pos := b.Position
	if watched == 1 {
		pos = 0
	}
	_, err := s.DB.Exec(`INSERT INTO progress(user_id,media_id,position,watched,updated_at) VALUES(?,?,?,?,?)
		ON CONFLICT(user_id,media_id) DO UPDATE SET position=excluded.position,watched=excluded.watched,updated_at=excluded.updated_at`,
		userFrom(r).ID, pathID(r), pos, watched, time.Now().Unix())
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- sidecar subtitles (.srt / .vtt next to the video) ----

func sidecarSubs(video string) []string {
	dir := filepath.Dir(video)
	stem := strings.TrimSuffix(filepath.Base(video), filepath.Ext(video)) + "."
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() || len(n) <= len(stem) || !strings.EqualFold(n[:len(stem)], stem) {
			continue
		}
		if ext := strings.ToLower(filepath.Ext(n)); (ext == ".srt" || ext == ".vtt") && scanner.RealSubtitle(filepath.Join(dir, n)) {
			out = append(out, filepath.Join(dir, n))
		}
	}
	return out
}

func (s *Server) listSubs(w http.ResponseWriter, r *http.Request) {
	p, ok := s.mediaPath(r)
	if !ok {
		fail(w, 404, "not found")
		return
	}
	type sub struct {
		Index int    `json:"index"`
		Label string `json:"label"`
	}
	out := []sub{}
	for i, f := range sidecarSubs(p) {
		out = append(out, sub{i, subLabel(p, f)})
	}
	writeJSON(w, 200, out)
}

var srtTime = regexp.MustCompile(`(\d{2}:\d{2}:\d{2}),(\d{3})`)

func (s *Server) serveSub(w http.ResponseWriter, r *http.Request) {
	p, ok := s.mediaPath(r)
	n, _ := strconv.Atoi(r.PathValue("n"))
	subs := sidecarSubs(p)
	if !ok || n < 0 || n >= len(subs) {
		fail(w, 404, "not found")
		return
	}
	f, err := os.Open(subs[n])
	if err != nil {
		fail(w, 404, "not found")
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "text/vtt; charset=utf-8")
	if !strings.EqualFold(filepath.Ext(subs[n]), ".vtt") {
		fmt.Fprint(w, "WEBVTT\n\n")
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	first := true
	for sc.Scan() {
		line := sc.Text()
		if first {
			line = strings.TrimPrefix(line, "\xef\xbb\xbf")
			first = false
		}
		fmt.Fprintln(w, srtTime.ReplaceAllString(line, "$1.$2"))
	}
}

var _ = sql.ErrNoRows

func subLabel(video, sub string) string {
	l := strings.TrimPrefix(strings.TrimSuffix(filepath.Base(sub), filepath.Ext(sub)), strings.TrimSuffix(filepath.Base(video), filepath.Ext(video)))
	l = strings.Trim(l, ". _-")
	if l == "" {
		return "Subtitles"
	}
	return l
}

// nextEpisode returns the following episode of the same show (id 0 if none).
func (s *Server) nextEpisode(w http.ResponseWriter, r *http.Request) {
	var show sql.NullString
	var season, episode int
	if s.DB.QueryRow(`SELECT show,COALESCE(season,0),COALESCE(episode,0) FROM media WHERE id=? AND kind='show'`, pathID(r)).Scan(&show, &season, &episode) != nil || !show.Valid {
		writeJSON(w, 200, map[string]int64{"id": 0})
		return
	}
	var next int64
	s.DB.QueryRow(`SELECT id FROM media WHERE show=? AND (season>? OR (season=? AND episode>?)) ORDER BY season,episode LIMIT 1`, show.String, season, season, episode).Scan(&next)
	writeJSON(w, 200, map[string]int64{"id": next})
}

func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{}
	for _, k := range []string{"movie", "show", "music"} {
		var n int
		var dur float64
		s.DB.QueryRow(`SELECT COUNT(*),COALESCE(SUM(duration),0) FROM media WHERE kind=?`, k).Scan(&n, &dur)
		out[k] = map[string]any{"count": n, "hours": dur / 3600}
	}
	var u int
	s.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&u)
	out["users"] = u
	writeJSON(w, 200, out)
}

// nextUp lists, per recently watched show, the next unwatched episode.
func (s *Server) nextUp(w http.ResponseWriter, r *http.Request) {
	uid := userFrom(r).ID
	rows, err := s.DB.Query(`SELECT m.show,m.season,m.episode FROM progress p JOIN media m ON m.id=p.media_id
		WHERE p.user_id=? AND p.watched=1 AND m.kind='show' AND m.show IS NOT NULL ORDER BY p.updated_at DESC LIMIT 200`, uid)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	type last struct {
		show       string
		season, ep int
	}
	var lasts []last
	seen := map[string]bool{}
	for rows.Next() {
		var l last
		rows.Scan(&l.show, &l.season, &l.ep)
		if !seen[l.show] && len(lasts) < 12 {
			seen[l.show] = true
			lasts = append(lasts, l)
		}
	}
	rows.Close()
	out := []mediaItem{}
	for _, l := range lasts {
		row := s.DB.QueryRow(`SELECT `+mediaCols+` FROM media m LEFT JOIN progress p ON p.media_id=m.id AND p.user_id=?
			WHERE m.show=? AND (m.season>? OR (m.season=? AND m.episode>?)) AND COALESCE(p.watched,0)=0 AND COALESCE(p.position,0)<=10
			ORDER BY m.season,m.episode LIMIT 1`, uid, l.show, l.season, l.season, l.ep)
		if m, err := scanItem(row); err == nil {
			out = append(out, m)
		}
	}
	writeJSON(w, 200, out)
}
