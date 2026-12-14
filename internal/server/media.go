package server

import (
	"bufio"
	"database/sql"
	"fmt"
	"net/http"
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
	Position float64 `json:"position"`
	Watched  bool    `json:"watched"`
}

const mediaCols = `m.id,m.library_id,m.kind,m.title,COALESCE(m.year,0),COALESCE(m.show,''),COALESCE(m.season,0),COALESCE(m.episode,0),
 COALESCE(m.artist,''),COALESCE(m.album,''),m.duration,m.overview,m.poster,COALESCE(p.position,0),COALESCE(p.watched,0)`

func scanItem(sc interface{ Scan(...any) error }) (mediaItem, error) {
	var m mediaItem
	var w int
	err := sc.Scan(&m.ID, &m.Library, &m.Kind, &m.Title, &m.Year, &m.Show, &m.Season, &m.Episode, &m.Artist, &m.Album, &m.Duration, &m.Overview, &m.Poster, &m.Position, &w)
	m.Watched = w == 1
	return m, err
}

func (s *Server) queryItems(w http.ResponseWriter, uid int64, where string, args []any, order string, limit int) {
	q := `SELECT ` + mediaCols + ` FROM media m LEFT JOIN progress p ON p.media_id=m.id AND p.user_id=? WHERE ` + where + ` ORDER BY ` + order + ` LIMIT ?`
	rows, err := s.DB.Query(q, append(append([]any{uid}, args...), limit)...)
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
	if v := q.Get("show"); v != "" {
		where, args = append(where, "m.show=?"), append(args, v)
	}
	if v := strings.TrimSpace(q.Get("q")); v != "" {
		like := "%" + strings.NewReplacer("%", "", "_", "").Replace(v) + "%"
		where, args = append(where, "(m.title LIKE ? OR m.show LIKE ? OR m.artist LIKE ? OR m.album LIKE ?)"), append(args, like, like, like, like)
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 2000 {
		limit = 500
	}
	order := "m.title COLLATE NOCASE"
	switch q.Get("sort") {
	case "recent":
		order = "m.added_at DESC"
	case "episode":
		order = "m.season, m.episode"
	case "track":
		order = "m.artist, m.album, m.title"
	}
	s.queryItems(w, userFrom(r).ID, strings.Join(where, " AND "), args, order, limit)
}

func (s *Server) listShows(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(`SELECT show, COUNT(*), MAX(poster), MAX(overview) FROM media WHERE kind='show' AND show IS NOT NULL GROUP BY show ORDER BY show COLLATE NOCASE`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	type show struct {
		Name     string `json:"name"`
		Episodes int    `json:"episodes"`
		Poster   string `json:"poster"`
		Overview string `json:"overview"`
	}
	out := []show{}
	for rows.Next() {
		var sh show
		rows.Scan(&sh.Name, &sh.Episodes, &sh.Poster, &sh.Overview)
		out = append(out, sh)
	}
	writeJSON(w, 200, out)
}

func (s *Server) continueWatching(w http.ResponseWriter, r *http.Request) {
	s.queryItems(w, userFrom(r).ID, "p.watched=0 AND p.position>10 AND p.user_id=?", []any{userFrom(r).ID}, "p.updated_at DESC", 20)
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
	return p, err == nil
}

var directExt = map[string]bool{".mp4": true, ".m4v": true, ".webm": true, ".mp3": true, ".m4a": true, ".ogg": true, ".opus": true, ".wav": true, ".flac": true, ".aac": true}

// playInfo tells the player whether to direct-play the file or use an HLS transcode.
func (s *Server) playInfo(w http.ResponseWriter, r *http.Request) {
	p, ok := s.mediaPath(r)
	if !ok {
		fail(w, 404, "not found")
		return
	}
	id := pathID(r)
	direct := directExt[strings.ToLower(filepath.Ext(p))] && r.URL.Query().Get("transcode") != "1"
	if !direct && s.ffmpeg() == "" {
		direct = true // best effort: let the browser try
	}
	resp := map[string]any{"direct": direct}
	if direct {
		resp["url"] = fmt.Sprintf("/api/media/%d/file", id)
	} else {
		resp["url"] = fmt.Sprintf("/api/media/%d/hls/index.m3u8", id)
	}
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
	key := strconv.FormatInt(pathID(r), 10)
	dir, err := s.TC.Dir(key, p, 0)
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
	} else {
		w.Header().Set("Content-Type", "video/mp2t")
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, full)
}

func (s *Server) saveProgress(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Position float64 `json:"position"`
		Duration float64 `json:"duration"`
		Watched  *bool   `json:"watched"`
	}
	if !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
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
	base := strings.TrimSuffix(video, filepath.Ext(video))
	var out []string
	matches, _ := filepath.Glob(escapeGlob(base) + "*")
	for _, m := range matches {
		ext := strings.ToLower(filepath.Ext(m))
		if ext == ".srt" || ext == ".vtt" {
			out = append(out, m)
		}
	}
	return out
}

func escapeGlob(s string) string { return regexp.MustCompile(`[\[\]*?\\]`).ReplaceAllString(s, `\$0`) }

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
		out = append(out, sub{i, strings.TrimPrefix(strings.TrimSuffix(filepath.Base(f), filepath.Ext(f)), strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)))})
		if out[i].Label == "" {
			out[i].Label = "Subtitles"
		}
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
