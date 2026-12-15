// Package transcode runs ffmpeg to produce HLS streams on demand.
package transcode

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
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
	dir := filepath.Join(m.TempDir, key)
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
	go func() { cmd.Wait() }()
	m.subs[key] = &session{dir: dir, cancel: cancel, lastUsed: time.Now()}
	return dir, nil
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
			if time.Since(s.lastUsed) > 2*time.Minute {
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
