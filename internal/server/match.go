package server

import (
	"context"
	"github.com/johnny4091-allstar/aurora-media-server/internal/transcode"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func (s *Server) matchSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		fail(w, 400, "query required")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	res, err := s.TMDB.Search(ctx, r.URL.Query().Get("kind"), q)
	if err != nil {
		fail(w, 502, err.Error())
		return
	}
	writeJSON(w, 200, res)
}

// applyMatch stores a chosen TMDb result on one item, or on every episode of its show.
func (s *Server) applyMatch(w http.ResponseWriter, r *http.Request) {
	var b struct {
		TMDBID   int64   `json:"tmdbId"`
		Title    string  `json:"title"`
		Year     int     `json:"year"`
		Overview string  `json:"overview"`
		Poster   string  `json:"poster"`
		Backdrop string  `json:"backdrop"`
		Genres   string  `json:"genres"`
		Rating   float64 `json:"rating"`
		Scope    string  `json:"scope"` // "show" applies overview+poster to all episodes
	}
	if !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
	if !pictureURL(b.Poster) || !pictureURL(b.Backdrop) {
		fail(w, 400, "a picture must be a web address (https://…)")
		return
	}
	id := pathID(r)
	var kind, show string
	if s.DB.QueryRow(`SELECT kind,COALESCE(show,'') FROM media WHERE id=?`, id).Scan(&kind, &show) != nil {
		fail(w, 404, "not found")
		return
	}
	if kind == "show" && b.Scope == "show" && show != "" {
		s.DB.Exec(`UPDATE media SET overview=?,poster=?,backdrop=?,tmdb_id=?,genres=?,rating=?,manual=1 WHERE kind='show' AND show=?`, b.Overview, b.Poster, b.Backdrop, b.TMDBID, b.Genres, b.Rating, show)
	} else if kind == "movie" && strings.TrimSpace(b.Title) != "" {
		s.DB.Exec(`UPDATE media SET title=?,year=?,overview=?,poster=?,backdrop=?,tmdb_id=?,genres=?,rating=?,manual=1 WHERE id=?`, strings.TrimSpace(b.Title), nz(b.Year), b.Overview, b.Poster, b.Backdrop, b.TMDBID, b.Genres, b.Rating, id)
	} else {
		s.DB.Exec(`UPDATE media SET overview=?,poster=?,backdrop=?,genres=?,rating=?,manual=1 WHERE id=?`, b.Overview, b.Poster, b.Backdrop, b.Genres, b.Rating, id)
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func nz(n int) any {
	if n == 0 {
		return nil
	}
	return n
}

var hwEncoders = []string{"h264_nvenc", "h264_qsv", "h264_amf", "h264_vaapi", "h264_videotoolbox"}

// encoderHere reports whether an encoder can exist on this operating system at all.
func encoderHere(e string) bool {
	switch e {
	case "h264_vaapi":
		return runtime.GOOS == "linux"
	case "h264_videotoolbox":
		return runtime.GOOS == "darwin"
	case "h264_amf":
		return runtime.GOOS == "windows"
	}
	return true
}

// listEncoders reports which hardware H.264 encoders this ffmpeg build contains.
func (s *Server) listEncoders(w http.ResponseWriter, r *http.Request) {
	out := []string{}
	if bin := s.ffmpeg(); bin != "" {
		b, _ := exec.Command(bin, "-hide_banner", "-encoders").Output()
		for _, e := range hwEncoders {
			if encoderHere(e) && strings.Contains(string(b), e) {
				out = append(out, e)
			}
		}
	}
	writeJSON(w, 200, out)
}

// testEncoder tries a 5-frame encode: being compiled in does not prove the GPU supports it.
func (s *Server) testEncoder(w http.ResponseWriter, r *http.Request) {
	var b struct{ Encoder string }
	ok := false
	if readJSON(r, &b) { // the body can be read only once
		for _, e := range hwEncoders {
			ok = ok || b.Encoder == e
		}
	}
	if !ok || s.ffmpeg() == "" {
		fail(w, 400, "unknown encoder or ffmpeg missing")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	args := append([]string{"-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc=size=640x360:rate=15", "-frames:v", "10"}, transcode.VideoArgs(b.Encoder, "")...)
	out, err := exec.CommandContext(ctx, s.ffmpeg(), append(args, "-f", "null", "-")...).CombinedOutput()
	if err != nil {
		writeJSON(w, 200, map[string]any{"ok": false, "error": strings.TrimSpace(string(out))})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// pictureURL accepts a poster or backdrop address: empty, a web address, or one of Aurora's own
// (/api/…). Nothing that could break out of the page's markup or styles where it is shown.
func pictureURL(u string) bool {
	if u == "" {
		return true
	}
	if strings.ContainsAny(u, "\"'\\()<> \t\r\n") || len(u) > 2000 {
		return false
	}
	return strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "/api/")
}
