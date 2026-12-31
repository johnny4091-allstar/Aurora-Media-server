package livetv

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/transcode"
)

type session struct {
	dir     string
	cancel  context.CancelFunc
	clients map[string]time.Time
	done    chan struct{}
	errTail *tail
	mode    string
}

// tail keeps the last few hundred bytes ffmpeg wrote, to explain a stream that will not start.
type tail struct {
	mu sync.Mutex
	b  []byte
}

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	t.b = append(t.b, p...)
	if len(t.b) > 1200 {
		t.b = t.b[len(t.b)-1200:]
	}
	t.mu.Unlock()
	return len(p), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	lines := strings.Split(strings.TrimSpace(string(t.b)), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// Streams turns channels into HLS, one ffmpeg per channel shared by everyone watching it.
type Streams struct {
	Dir     string
	FFmpeg  func() string
	FFprobe func() string
	Encoder func() string

	Max int // channels converted at once, for everyone together; 0 = MaxStreams

	mu   sync.Mutex
	subs map[int64]*session
}

// MaxStreams is how many channels are converted at once when Max is not set: each one is an
// ffmpeg and a connection to the provider (or a tuner).
const MaxStreams = 6

// ErrBusy is returned when that many channels are already being watched.
var ErrBusy = errors.New("too many channels are being watched at once on this server: stop one, then try again")

func NewStreams(dir string, ffmpeg, ffprobe, encoder func() string) *Streams {
	os.RemoveAll(dir)
	os.MkdirAll(dir, 0o755)
	m := &Streams{Dir: dir, FFmpeg: ffmpeg, FFprobe: ffprobe, Encoder: encoder, subs: map[int64]*session{}}
	go m.reaper()
	return m
}

// Layout is what a quick look at a stream found.
type Layout struct {
	Video      string
	Interlaced bool
	HasVideo   bool
	OK         bool
}

func (m *Streams) probe(ctx context.Context, input string) Layout {
	bin := m.FFprobe()
	if bin == "" {
		return Layout{}
	}
	c, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	args := []string{"-v", "error"}
	if isHTTP(input) {
		args = append(args, "-user_agent", UserAgent)
	}
	args = append(args, "-analyzeduration", "3000000", "-probesize", "3000000", "-show_entries", "stream=codec_type,codec_name,field_order", "-of", "json", "-i", input) // -i: never read as an option
	out, err := exec.CommandContext(c, bin, args...).Output()
	if err != nil {
		return Layout{}
	}
	var r struct {
		Streams []struct {
			Type  string `json:"codec_type"`
			Name  string `json:"codec_name"`
			Field string `json:"field_order"`
		} `json:"streams"`
	}
	if json.Unmarshal(out, &r) != nil || len(r.Streams) == 0 {
		return Layout{}
	}
	l := Layout{OK: true}
	for _, s := range r.Streams {
		if s.Type == "video" && !l.HasVideo {
			l.HasVideo, l.Video = true, s.Name
			l.Interlaced = s.Field != "" && s.Field != "progressive" && s.Field != "unknown"
		}
	}
	return l
}

func isHTTP(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// Streamable reports whether a channel address from a playlist is a network stream. The playlist
// comes from the provider (and over plain http, from anyone in between): an address that is a
// file on this PC, a Windows share or one of ffmpeg's special inputs is not used.
func Streamable(u string) bool {
	l := strings.ToLower(strings.TrimSpace(u))
	for _, p := range []string{"http://", "https://", "udp://", "rtp://", "rtsp://", "rtmp://", "rtmps://", "srt://"} {
		if strings.HasPrefix(l, p) {
			return true
		}
	}
	return false
}

// Args builds the ffmpeg command line for one channel. H.264 that is not interlaced is passed
// through untouched; anything else (MPEG-2 from an antenna, HEVC) is converted so every browser plays it.
func Args(input, dir string, l Layout, encoder string) (args []string, mode string) {
	a := []string{"-hide_banner", "-loglevel", "error"}
	if isHTTP(input) {
		// rw_timeout: a source that stays silent for 20 seconds counts as dropped, not as playing
		a = append(a, "-user_agent", UserAgent, "-rw_timeout", "20000000", "-reconnect", "1", "-reconnect_streamed", "1", "-reconnect_delay_max", "4")
	}
	a = append(a, "-fflags", "+genpts+discardcorrupt", "-i", input, "-sn", "-dn")
	switch {
	case l.OK && !l.HasVideo:
		mode = "audio"
		a = append(a, "-map", "0:a:0", "-vn")
	case l.OK && l.Video == "h264" && !l.Interlaced:
		mode = "copy"
		a = append(a, "-map", "0:v:0", "-map", "0:a:0?", "-c:v", "copy")
	default:
		mode = "convert"
		a = append(a, "-map", "0:v:0?", "-map", "0:a:0?")
		a = append(a, transcode.VideoArgs(encoder, "yadif=0:-1:1")...)
		a = append(a, "-g", "100")
	}
	a = append(a, "-c:a", "aac", "-ac", "2", "-b:a", "160k", "-af", "aresample=async=1",
		"-f", "hls", "-hls_time", "4", "-hls_list_size", "10", "-hls_flags", "delete_segments+temp_file",
		"-hls_segment_filename", filepath.Join(dir, "seg%05d.ts"), filepath.Join(dir, "index.m3u8"))
	return a, mode
}

// Open returns the folder holding the channel's playlist, starting the stream when nobody is watching yet.
func (m *Streams) Open(id int64, input, viewer string) (string, error) {
	bin := m.FFmpeg()
	if bin == "" {
		return "", errors.New("the sound and video converter is not installed yet")
	}
	if !Streamable(input) {
		return "", errors.New("this channel's address is not a network stream")
	}
	m.mu.Lock()
	if s, ok := m.subs[id]; ok {
		s.clients[viewer] = time.Now()
		m.mu.Unlock()
		return s.dir, nil
	}
	m.mu.Unlock()

	layout := m.probe(context.Background(), input) // outside the lock: this takes a few seconds

	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.subs[id]; ok { // someone else started it meanwhile
		s.clients[viewer] = time.Now()
		return s.dir, nil
	}
	// A device watches one channel at a time: the channels it was watching before stop now if
	// nobody else is watching them, rather than 45 seconds later. So switching channels quickly,
	// or a script asking for every channel, never piles up converters.
	for oid, o := range m.subs {
		if _, ok := o.clients[viewer]; ok {
			delete(o.clients, viewer)
			if len(o.clients) == 0 {
				o.cancel()
				delete(m.subs, oid)
				go func(o *session) { <-o.done; os.RemoveAll(o.dir) }(o)
			}
		}
	}
	max := m.Max
	if max <= 0 {
		max = MaxStreams
	}
	if len(m.subs) >= max {
		return "", ErrBusy
	}
	dir := filepath.Join(m.Dir, fmt.Sprint(id))
	os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	enc := ""
	if m.Encoder != nil {
		enc = m.Encoder()
	}
	args, mode := Args(input, dir, layout, enc)
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, bin, args...)
	s := &session{dir: dir, cancel: cancel, clients: map[string]time.Time{viewer: time.Now()}, done: make(chan struct{}), errTail: &tail{}, mode: mode}
	cmd.Stderr = s.errTail
	if err := cmd.Start(); err != nil {
		cancel()
		return "", err
	}
	m.subs[id] = s
	go func() {
		cmd.Wait()
		close(s.done)
		m.mu.Lock()
		if m.subs[id] == s {
			delete(m.subs, id)
		}
		m.mu.Unlock()
	}()
	return dir, nil
}

// StopAll ends every channel stream, when the server stops or restarts, so no converter keeps
// a provider connection or tuner busy.
func (m *Streams) StopAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, s := range m.subs {
		s.cancel()
		delete(m.subs, id)
	}
}

// Wait blocks until the channel's playlist exists. It fails when the stream ends first.
func (m *Streams) Wait(id int64, max time.Duration) error {
	m.mu.Lock()
	s := m.subs[id]
	m.mu.Unlock()
	if s == nil {
		return errors.New("the channel did not start")
	}
	deadline := time.After(max)
	for {
		if b, err := os.ReadFile(filepath.Join(s.dir, "index.m3u8")); err == nil && bytes.Contains(b, []byte(".ts")) {
			return nil
		}
		select {
		case <-s.done:
			// a very short stream can finish between two looks at the playlist
			if b, err := os.ReadFile(filepath.Join(s.dir, "index.m3u8")); err == nil && bytes.Contains(b, []byte(".ts")) {
				return nil
			}
			if msg := s.errTail.String(); msg != "" {
				return errors.New("the channel could not be played: " + msg)
			}
			return errors.New("the channel is not sending anything right now")
		case <-deadline:
			m.kill(id, s)
			return errors.New("the channel took too long to start")
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func (m *Streams) kill(id int64, s *session) {
	s.cancel()
	m.mu.Lock()
	if m.subs[id] == s {
		delete(m.subs, id)
	}
	m.mu.Unlock()
	go func() { <-s.done; os.RemoveAll(s.dir) }()
}

// Touch records that a viewer is still watching.
func (m *Streams) Touch(id int64, viewer string) {
	m.mu.Lock()
	if s := m.subs[id]; s != nil {
		s.clients[viewer] = time.Now()
	}
	m.mu.Unlock()
}

// Leave is called when a viewer closes the channel; the stream stops once nobody else is watching,
// which matters for tuners that can only show a few channels at once.
func (m *Streams) Leave(id int64, viewer string) {
	m.mu.Lock()
	s := m.subs[id]
	if s == nil {
		m.mu.Unlock()
		return
	}
	delete(s.clients, viewer)
	others := false
	for _, t := range s.clients {
		others = others || time.Since(t) < 15*time.Second
	}
	m.mu.Unlock()
	if !others {
		m.kill(id, s)
	}
}

// Stop ends every stream whose channel id the filter accepts (used when a source is removed).
func (m *Streams) Stop(match func(id int64) bool) {
	m.mu.Lock()
	var gone []int64
	for id := range m.subs {
		if match(id) {
			gone = append(gone, id)
		}
	}
	subs := m.subs
	m.mu.Unlock()
	for _, id := range gone {
		m.mu.Lock()
		s := subs[id]
		m.mu.Unlock()
		if s != nil {
			m.kill(id, s)
		}
	}
}

// Watching lists the channels being streamed and how many people are on each.
func (m *Streams) Watching() map[int64]int {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[int64]int{}
	for id, s := range m.subs {
		for _, t := range s.clients {
			if time.Since(t) < 30*time.Second {
				out[id]++
			}
		}
	}
	return out
}

// Mode says how a running channel is handled: copy, convert or audio.
func (m *Streams) Mode(id int64) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s := m.subs[id]; s != nil {
		return s.mode
	}
	return ""
}

func (m *Streams) reaper() {
	for range time.Tick(10 * time.Second) {
		m.mu.Lock()
		var idle []int64
		for id, s := range m.subs {
			last := time.Time{}
			for _, t := range s.clients {
				if t.After(last) {
					last = t
				}
			}
			if time.Since(last) > 45*time.Second {
				idle = append(idle, id)
			}
		}
		m.mu.Unlock()
		for _, id := range idle {
			m.mu.Lock()
			s := m.subs[id]
			m.mu.Unlock()
			if s != nil {
				m.kill(id, s)
			}
		}
	}
}
