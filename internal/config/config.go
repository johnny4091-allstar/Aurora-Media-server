// Package config loads and persists server settings.
package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/johnny4091-allstar/aurora-media-server/internal/safefile"
)

type Config struct {
	Port         int                     `json:"port"`
	FFmpegPath   string                  `json:"ffmpegPath"`  // empty = look next to aurora.exe, then PATH
	FFprobePath  string                  `json:"ffprobePath"` // empty = same
	TMDBKey      string                  `json:"tmdbKey"`     // optional; enables posters/overviews
	UpdateRepo   string                  `json:"updateRepo"`  // "owner/repo" of GitHub releases
	AutoUpdate   bool                    `json:"autoUpdate"`  // download+apply updates automatically
	ScanMinutes  int                     `json:"scanMinutes"` // periodic rescan interval, 0 = off
	HTTPSPort    int                     `json:"httpsPort"`
	StreamSecret string                  `json:"streamSecret"`
	HWEncoder    string                  `json:"hwEncoder"`
	DLNAEnabled  bool                    `json:"dlnaEnabled"`
	DLNAName     string                  `json:"dlnaName"`
	ServerName   string                  `json:"serverName"` // shown on the dashboard; empty = the PC's name
	DLNAUUID     string                  `json:"dlnaUuid"`
	TLSCert      string                  `json:"tlsCert"`
	TLSKey       string                  `json:"tlsKey"`
	DVRFolder    string                  `json:"dvrFolder"`       // where live TV recordings go; empty = <data>/recordings
	DVRAllUsers  bool                    `json:"dvrAllUsers"`     // viewers may record too, not only administrators
	DVRBefore    int                     `json:"dvrBefore"`       // minutes to start early
	DVRAfter     int                     `json:"dvrAfter"`        // minutes to keep going after the end
	Tasks        map[string]TaskSchedule `json:"tasks,omitempty"` // when each scheduled task runs; missing = its default
	RemoteAccess bool                    `json:"remoteAccess"`    // ask the router (UPnP) to forward the HTTPS port
	Pass         Pass                    `json:"pass"`            // Aurora Pass: the key and the signed pass it earned
	Requests     RequestServer           `json:"requestServer"`   // the Aurora Requests server shown inside Aurora, if any
	FreeTVOff    bool                    `json:"freeTvOff"`       // hide the More free TV row in the Android and Fire TV app
	FreeTVHide   []string                `json:"freeTvHide"`      // apps left out of that row, by the app's id for them
	Schema       int                     `json:"schema"`          // settings format; bumped when a default is migrated
	DataDir      string                  `json:"-"`
	mu           sync.Mutex
}

// DataDir returns the per-machine data location.
func DefaultDataDir() string {
	if d := os.Getenv("AURORA_DATA"); d != "" {
		return d
	}
	if runtime.GOOS == "windows" {
		if pd := os.Getenv("ProgramData"); pd != "" {
			return filepath.Join(pd, "Aurora")
		}
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".aurora")
}

func Load(dataDir string) (*Config, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	c := &Config{Port: 2026, UpdateRepo: "johnny4091-allstar/Aurora-Media-server", AutoUpdate: false, ScanMinutes: 60, HTTPSPort: 2027, DataDir: dataDir}
	b, err := os.ReadFile(filepath.Join(dataDir, "config.json"))
	if err == nil {
		if err := json.Unmarshal(b, c); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	// A restore from the admin panel brings back the settings saved with the backup, except
	// what belongs to this PC: its ports, licence, server id and file locations.
	// Only together with a database restore, which the next step of starting up swaps in.
	restore := filepath.Join(dataDir, "config.json.restore")
	if _, err := os.Stat(filepath.Join(dataDir, "aurora.db.restore")); err != nil {
		os.Remove(restore)
	} else if b, err := os.ReadFile(restore); err == nil {
		port, https, secret, uuid, pass := c.Port, c.HTTPSPort, c.StreamSecret, c.DLNAUUID, c.Pass
		repo, dvr := c.UpdateRepo, c.DVRFolder
		ffmpeg, ffprobe, cert, key, schema := c.FFmpegPath, c.FFprobePath, c.TLSCert, c.TLSKey, c.Schema
		tasks := c.Tasks
		c.Tasks = nil
		if json.Unmarshal(b, c) != nil {
			c.Tasks = tasks
		}
		c.Port, c.HTTPSPort, c.StreamSecret, c.DLNAUUID, c.Pass = port, https, secret, uuid, pass
		// Where updates come from and where recordings go belong to this PC too: a backup from
		// somewhere else must not point updates at another repository.
		c.UpdateRepo, c.DVRFolder = repo, dvr
		c.FFmpegPath, c.FFprobePath, c.TLSCert, c.TLSKey, c.Schema = ffmpeg, ffprobe, cert, key, schema
		defer os.Remove(restore) // after the merged settings are saved below
	}
	if c.Port == 0 {
		c.Port = 2026
	}
	// Earlier versions saved their default ports (8096, 8920: the ones Jellyfin and Emby use)
	// into config.json; move those installs to Aurora's own ports once.
	if c.Schema < 1 && c.Port == 8096 {
		c.Port = 2026
	}
	if c.Schema < 2 && c.HTTPSPort == 8920 {
		c.HTTPSPort = 2027
	}
	c.Schema = 2
	if c.StreamSecret == "" {
		b := make([]byte, 32)
		rand.Read(b)
		c.StreamSecret = hex.EncodeToString(b)
	}
	if c.DLNAUUID == "" {
		b := make([]byte, 16)
		rand.Read(b)
		b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
		h := hex.EncodeToString(b)
		c.DLNAUUID = h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
	}
	if c.Pass.Server == "" {
		b := make([]byte, 12)
		rand.Read(b)
		c.Pass.Server = "srv-" + hex.EncodeToString(b)
	}
	if c.DLNAName == "" {
		host, _ := os.Hostname()
		c.DLNAName = "Aurora on " + host
	}
	return c, c.Save()
}

// Text reads a text setting under the lock: a setting saved at the same moment cannot hand
// back half of the old value and half of the new one.
func (c *Config) Text(field *string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return *field
}

func (c *Config) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	b, _ := json.MarshalIndent(c, "", "  ")
	return safefile.Write(filepath.Join(c.DataDir, "config.json"), b, 0o644)
}

// Pass is this server's Aurora Pass.
type Pass struct {
	Server   string `json:"server"`   // this server's own id, made once
	Key      string `json:"key"`      // the key the owner typed in
	Token    string `json:"token"`    // signed pass from the licence server; checked on every use
	Plan     string `json:"plan"`     // monthly | yearly | lifetime
	Expires  int64  `json:"expires"`  // when the paid time ends, in milliseconds; 0 = never
	Renews   bool   `json:"renews"`   // a subscription that will renew by itself
	Checked  int64  `json:"checked"`  // when the licence server last answered
	Problem  string `json:"problem"`  // why the key stopped working, in plain words
	Required bool   `json:"required"` // Aurora Pass is on sale, so the extras need a key
}

// Lock/Unlock let the API mutate fields safely.
// TaskSchedule says when a scheduled task runs.
type TaskSchedule struct {
	Mode    string `json:"mode"`            // off | interval | daily | weekly
	Minutes int    `json:"minutes"`         // interval: how often
	At      string `json:"at"`              // daily and weekly: "HH:MM", the server's clock
	Days    []int  `json:"days"`            // weekly: 0 = Sunday ... 6 = Saturday
	Since   int64  `json:"since,omitempty"` // when this schedule was chosen: times before it are not caught up
}

func (c *Config) Lock()   { c.mu.Lock() }
func (c *Config) Unlock() { c.mu.Unlock() }

// RequestServer is the Aurora Requests server whose Discover and requests Aurora shows in its
// own app. Aurora Requests is a separate program; this is only how Aurora reaches it.
type RequestServer struct {
	URL string `json:"url"` // like http://192.168.1.20:2028
	Key string `json:"key"` // its API key; never sent to a browser
	On  bool   `json:"on"`  // show Discover and Requests in Aurora
}
