// Package transcode runs ffmpeg to produce HLS streams on demand.
package transcode

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type session struct {
	dir      string
	cancel   context.CancelFunc
	lastUsed time.Time
}

type Manager struct {
	FFmpeg  func() string
	Encoder func() string // optional hardware encoder name
	TempDir string
	mu      sync.Mutex
	subs    map[string]*session
}

// How many conversions may run at once, in all and for one video. Asking for more ends the
// one used least recently; a video's player keeps its own alive (see TouchMedia).
const (
	maxSessions  = 8
	maxPerMedia  = 3
	idleTimeout  = 5 * time.Minute
	busyRecently = 20 * time.Second
)

func New(tempDir string, ffmpeg func() string) *Manager {
	os.RemoveAll(tempDir)
	os.MkdirAll(tempDir, 0o755)
	m := &Manager{FFmpeg: ffmpeg, TempDir: tempDir, subs: map[string]*session{}}
	go m.reaper()
	return m
}

// Dir returns the directory holding the HLS playlist/segments for key, starting ffmpeg if needed.
func (m *Manager) Dir(key, input string, o Options) (string, error) {
	bin := m.FFmpeg()
	if bin == "" {
		return "", errors.New("ffmpeg not found: place ffmpeg.exe next to aurora.exe or set ffmpegPath")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.subs[key]; ok {
		s.lastUsed = time.Now()
		return s.dir, nil
	}
	if err := m.makeRoom(key); err != nil {
		return "", err
	}
	dir := filepath.Join(m.TempDir, key)
	os.RemoveAll(dir) // what a conversion that failed left behind
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if m.Encoder != nil {
		o.Encoder = m.Encoder()
	}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, bin, BuildArgs(input, dir, o)...)
	if err := cmd.Start(); err != nil {
		cancel()
		return "", err
	}
	s := &session{dir: dir, cancel: cancel, lastUsed: time.Now()}
	m.subs[key] = s
	go func() {
		// A conversion that failed by itself (not one Aurora stopped) is forgotten, so asking
		// again starts it afresh instead of waiting on one that will never produce anything.
		if err := cmd.Wait(); err != nil && ctx.Err() == nil {
			m.mu.Lock()
			if m.subs[key] == s {
				delete(m.subs, key)
			}
			m.mu.Unlock()
		}
	}()
	return dir, nil
}

// makeRoom ends conversions so a new one fits within the limits. Called with m.mu held.
func (m *Manager) makeRoom(key string) error {
	media := mediaOf(key)
	same := 0
	for k := range m.subs {
		if mediaOf(k) == media {
			same++
		}
	}
	if same >= maxPerMedia { // other sound or subtitle choices of this video: drop the oldest
		m.stopOldest(func(k string, s *session) bool { return mediaOf(k) == media })
	}
	for len(m.subs) >= maxSessions {
		if !m.stopOldest(func(k string, s *session) bool { return time.Since(s.lastUsed) > busyRecently }) {
			return errors.New("too many videos are being converted right now; try again in a minute")
		}
	}
	return nil
}

func (m *Manager) stopOldest(ok func(string, *session) bool) bool {
	var oldest string
	for k, s := range m.subs {
		if ok(k, s) && (oldest == "" || s.lastUsed.Before(m.subs[oldest].lastUsed)) {
			oldest = k
		}
	}
	if oldest == "" {
		return false
	}
	m.subs[oldest].cancel()
	os.RemoveAll(m.subs[oldest].dir)
	delete(m.subs, oldest)
	return true
}

// mediaOf is the video a session key belongs to: keys start with its number ("12-a0-s-1").
func mediaOf(key string) string {
	if i := strings.IndexByte(key, '-'); i > 0 {
		return key[:i]
	}
	return key
}

// TouchMedia keeps a video's conversions alive while its player is open, even when paused.
func (m *Manager) TouchMedia(id int64) {
	media := strconv.FormatInt(id, 10)
	m.mu.Lock()
	for k, s := range m.subs {
		if mediaOf(k) == media {
			s.lastUsed = time.Now()
		}
	}
	m.mu.Unlock()
}

// StopAll ends every conversion, when the server stops or restarts.
func (m *Manager) StopAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, s := range m.subs {
		s.cancel()
		os.RemoveAll(s.dir)
		delete(m.subs, k)
	}
}

// Active is the number of conversions running right now.
func (m *Manager) Active() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.subs)
}

// Clean deletes leftover conversion folders that no running conversion owns.
func (m *Manager) Clean() (removed int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	live := map[string]bool{}
	for _, s := range m.subs {
		live[filepath.Base(s.dir)] = true
	}
	entries, _ := os.ReadDir(m.TempDir)
	for _, e := range entries {
		if !live[e.Name()] {
			if os.RemoveAll(filepath.Join(m.TempDir, e.Name())) == nil {
				removed++
			}
		}
	}
	return removed
}

// Touch marks a session active (called per segment request).
func (m *Manager) Touch(key string) {
	m.mu.Lock()
	if s := m.subs[key]; s != nil {
		s.lastUsed = time.Now()
	}
	m.mu.Unlock()
}

func (m *Manager) reaper() {
	for range time.Tick(30 * time.Second) {
		m.mu.Lock()
		for k, s := range m.subs {
			if time.Since(s.lastUsed) > idleTimeout {
				s.cancel()
				os.RemoveAll(s.dir)
				delete(m.subs, k)
			}
		}
		m.mu.Unlock()
	}
}

// ExtraDir is one more place to look for ffmpeg: where the server downloads it by itself.
var ExtraDir string

// Find locates a binary: configured path, next to our exe, the downloaded copy, then PATH.
func Find(configured, name string) string {
	if configured != "" {
		return configured
	}
	if exe, err := os.Executable(); err == nil {
		for _, n := range []string{name + ".exe", name} {
			p := filepath.Join(filepath.Dir(exe), n)
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	if ExtraDir != "" {
		for _, n := range []string{name + ".exe", name} {
			p := filepath.Join(ExtraDir, n)
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	return ""
}
