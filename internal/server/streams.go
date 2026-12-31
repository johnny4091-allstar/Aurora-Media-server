package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/probe"
)

type probeEntry struct {
	mtime int64
	info  *probe.Info
}

var (
	probeCache sync.Map                 // path -> probeEntry
	subLocks   sync.Map                 // cache file -> *sync.Mutex
	subSlots   = make(chan struct{}, 2) // subtitle extractions running at once, for everyone
)

// probeInfo returns cached ffprobe data for a file (nil if ffprobe is unavailable or fails).
func (s *Server) probeInfo(path string) *probe.Info {
	fi, err := os.Stat(path)
	if err != nil {
		return nil
	}
	if v, ok := probeCache.Load(path); ok && v.(probeEntry).mtime == fi.ModTime().Unix() {
		return v.(probeEntry).info
	}
	bin := s.ffprobe()
	if bin == "" {
		return nil
	}
	info, err := probe.Run(context.Background(), bin, path)
	if err != nil {
		return nil
	}
	probeCache.Store(path, probeEntry{fi.ModTime().Unix(), info})
	return info
}

type audioTrack struct {
	Index   int    `json:"index"`
	Label   string `json:"label"`
	Lang    string `json:"lang"`
	Default bool   `json:"default"`
	Codec   string `json:"codec"`
	Ch      int    `json:"channels"`
}
type subTrack struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	URL   string `json:"url,omitempty"` // WebVTT URL for text subtitles
	Burn  int    `json:"burn"`          // >=0: bitmap subtitle that must be burned into a transcode
	Lang  string `json:"lang"`
}

// tracks lists every audio and subtitle choice (embedded and sidecar) for a media item.
func (s *Server) tracks(id int64, path string) ([]audioTrack, []subTrack) {
	audio, subs := []audioTrack{}, []subTrack{}
	if in := s.probeInfo(path); in != nil {
		for _, a := range in.Audio {
			audio = append(audio, audioTrack{a.Index, a.Label(true), a.Lang, a.Default, probe.AudioName(a.Codec), a.Channels})
		}
		for _, st := range in.Subs {
			t := subTrack{ID: fmt.Sprintf("emb:%d", st.Index), Label: st.Label(false), Burn: -1, Lang: st.Lang}
			if st.Text {
				t.URL = fmt.Sprintf("/api/media/%d/embsub/%d", id, st.Index)
			} else {
				t.Burn = st.Index
			}
			subs = append(subs, t)
		}
	}
	for i, f := range sidecarSubs(path) {
		subs = append(subs, subTrack{ID: fmt.Sprintf("side:%d", i), Label: subLabel(path, f) + " (file)", URL: fmt.Sprintf("/api/media/%d/subtitle/%d", id, i), Burn: -1})
	}
	return audio, subs
}

func (s *Server) streams(w http.ResponseWriter, r *http.Request) {
	p, ok := s.mediaPath(r)
	if !ok {
		fail(w, 404, "not found")
		return
	}
	audio, subs := s.tracks(pathID(r), p)
	resp := map[string]any{"audio": audio, "subs": subs}
	if in := s.probeInfo(p); in != nil {
		atmos := false // Dolby Atmos rides on TrueHD or Dolby Digital Plus; ffprobe names it in the profile
		for _, a := range in.Audio {
			atmos = atmos || strings.Contains(a.Profile, "Atmos")
		}
		resp["video"] = map[string]any{"codec": probe.VideoName(in.VCodec), "width": in.Width, "height": in.Height, "container": in.Container,
			"directPlayable": in.DirectPlayable(), "hdr": in.HDR, "atmos": atmos}
	}
	writeJSON(w, 200, resp)
}

// embSub converts an embedded text subtitle stream to WebVTT (cached on disk).
func (s *Server) embSub(w http.ResponseWriter, r *http.Request) {
	p, ok := s.mediaPath(r)
	n, err := strconv.Atoi(r.PathValue("n"))
	if !ok || err != nil || n < 0 || n > 64 || s.ffmpeg() == "" {
		fail(w, 404, "not found")
		return
	}
	fi, err := os.Stat(p)
	if err != nil {
		fail(w, 404, "not found")
		return
	}
	dir := filepath.Join(s.Cfg.DataDir, "subs")
	os.MkdirAll(dir, 0o755)
	out := filepath.Join(dir, fmt.Sprintf("%d-%d-%d.vtt", pathID(r), fi.ModTime().Unix(), n))
	mu, _ := subLocks.LoadOrStore(out, &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	defer mu.(*sync.Mutex).Unlock()
	if _, err := os.Stat(out); err != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Minute)
		defer cancel()
		select { // each reads the whole film: a few at a time, however many are asked for
		case subSlots <- struct{}{}:
			defer func() { <-subSlots }()
		case <-ctx.Done():
			fail(w, 503, "busy, try again")
			return
		}
		tmp := out + ".tmp.vtt"
		if b, err := exec.CommandContext(ctx, s.ffmpeg(), "-y", "-loglevel", "error", "-i", p, "-map", fmt.Sprintf("0:s:%d", n), "-f", "webvtt", tmp).CombinedOutput(); err != nil {
			os.Remove(tmp)
			fail(w, 500, "subtitle extraction failed: "+strings.TrimSpace(string(b)))
			return
		}
		os.Rename(tmp, out)
	}
	w.Header().Set("Content-Type", "text/vtt; charset=utf-8")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	http.ServeFile(w, r, out)
}
