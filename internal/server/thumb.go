package server

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

var thumbSem = make(chan struct{}, 2) // never run more than 2 ffmpeg frame grabs at once

// thumb returns a cached JPEG frame so libraries without TMDb posters still look good.
func (s *Server) thumb(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	var path string
	var dur float64
	var mtime int64
	var kind string
	if s.DB.QueryRow(`SELECT path,duration,mtime,kind FROM media WHERE id=?`, id).Scan(&path, &dur, &mtime, &kind) != nil || kind == "music" || s.ffmpeg() == "" {
		http.NotFound(w, r)
		return
	}
	dir := filepath.Join(s.Cfg.DataDir, "thumbs")
	os.MkdirAll(dir, 0o755)
	out := filepath.Join(dir, fmt.Sprintf("%d-%d.jpg", id, mtime))
	if _, err := os.Stat(out); err != nil {
		select {
		case thumbSem <- struct{}{}:
			defer func() { <-thumbSem }()
		case <-r.Context().Done():
			return
		}
		at := 30.0
		if dur > 0 {
			at = dur * 0.12
		}
		tmp := out + ".tmp.jpg"
		cmd := exec.Command(s.ffmpeg(), "-y", "-loglevel", "error", "-ss", fmt.Sprint(at), "-i", path, "-frames:v", "1", "-vf", "scale=480:-2", "-q:v", "5", tmp)
		done := make(chan error, 1)
		go func() { done <- cmd.Run() }()
		select {
		case err := <-done:
			if err != nil {
				os.Remove(tmp)
				http.NotFound(w, r)
				return
			}
		case <-time.After(20 * time.Second):
			cmd.Process.Kill()
			http.NotFound(w, r)
			return
		}
		os.Rename(tmp, out)
	}
	w.Header().Set("Cache-Control", "private, max-age=604800")
	http.ServeFile(w, r, out)
}
