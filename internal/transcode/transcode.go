// Package transcode runs ffmpeg to produce HLS streams on demand.
package transcode

import (
	"context"
	"errors"
	"fmt"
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
func (m *Manager) Dir(key, input string, startSec float64) (string, error) {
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
	ctx, cancel := context.WithCancel(context.Background())
	args := []string{"-hide_banner", "-loglevel", "error"}
	if startSec > 0 {
		args = append(args, "-ss", fmt.Sprint(startSec))
	}
	args = append(args, "-i", input, "-map", "0:v:0?", "-map", "0:a:0?",
		"-c:v", "libx264", "-preset", "veryfast", "-pix_fmt", "yuv420p", "-c:a", "aac", "-ac", "2",
		"-f", "hls", "-hls_time", "4", "-hls_list_size", "0", "-hls_playlist_type", "event", "-hls_flags", "temp_file",
		"-hls_segment_filename", filepath.Join(dir, "seg%05d.ts"), filepath.Join(dir, "index.m3u8"))
	cmd := exec.CommandContext(ctx, bin, args...)
	if err := cmd.Start(); err != nil {
		cancel()
		return "", err
	}
	go func() { cmd.Wait() }()
	m.subs[key] = &session{dir: dir, cancel: cancel, lastUsed: time.Now()}
	return dir, nil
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

// Find locates a binary: configured path, next to our exe, then PATH.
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
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	return ""
}
