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
	Requests     Requests                `json:"requests"`        // asking for movies and series that are not on the server yet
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

func (c *Config) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	b, _ := json.MarshalIndent(c, "", "  ")
	return os.WriteFile(filepath.Join(c.DataDir, "config.json"), b, 0o644)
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

// Requests holds how people ask for movies and series that are not on the server yet.
type Requests struct {
	Off           bool      `json:"off"`                    // requests are switched off for everyone
	DefaultPerms  *int      `json:"defaultPerms,omitempty"` // what a person may do unless an admin set it for them; nil = Aurora's default
	MovieQuota    int       `json:"movieQuota"`             // movie requests per MovieDays; 0 = no limit
	MovieDays     int       `json:"movieDays"`
	TVQuota       int       `json:"tvQuota"` // seasons per TVDays; 0 = no limit
	TVDays        int       `json:"tvDays"`
	WholeSeries   bool      `json:"wholeSeries"`   // series can only be asked for whole, not season by season
	HideAvailable bool      `json:"hideAvailable"` // Discover leaves out what is already on the server
	Region        string    `json:"region"`        // two-letter country for release dates; empty = US
	Language      string    `json:"language"`      // language for titles and descriptions; empty = English
	HiddenRows    []string  `json:"hiddenRows"`    // Discover rows switched off
	AppURL        string    `json:"appUrl"`        // the address people open Aurora at, for links in notifications
	Services      []Service `json:"services"`      // Radarr and Sonarr servers
	Notify        []Agent   `json:"notify"`        // where news about requests and problems goes
}

// Service is a Radarr (movies) or Sonarr (series) server that fetches approved requests.
type Service struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"` // radarr | sonarr
	Name          string `json:"name"`
	URL           string `json:"url"`
	APIKey        string `json:"apiKey"`
	Profile       int    `json:"profile"`
	ProfileName   string `json:"profileName"`
	Root          string `json:"root"`
	AnimeProfile  int    `json:"animeProfile"` // sonarr: Japanese animation gets its own profile and folder
	AnimeRoot     string `json:"animeRoot"`
	MinAvail      string `json:"minAvail"` // radarr: announced | inCinemas | released
	SeasonFolders bool   `json:"seasonFolders"`
	Search        bool   `json:"search"` // start looking for the files right away
	Default       bool   `json:"default"`
	Tags          []int  `json:"tags"`
}

// Agent is one place notifications go: email, a chat app, a phone push service or a web address.
type Agent struct {
	ID       string   `json:"id"`
	Kind     string   `json:"kind"` // email | discord | slack | telegram | pushover | gotify | ntfy | webhook
	Name     string   `json:"name"`
	On       bool     `json:"on"`
	Events   []string `json:"events"`
	URL      string   `json:"url,omitempty"`      // webhook, Discord and Slack address; Gotify and ntfy server
	Token    string   `json:"token,omitempty"`    // Telegram bot, Pushover app, Gotify app, ntfy access token
	To       string   `json:"to,omitempty"`       // Telegram chat, Pushover user key, ntfy topic
	Host     string   `json:"host,omitempty"`     // email
	Port     int      `json:"port,omitempty"`     // email
	User     string   `json:"user,omitempty"`     // email
	Pass     string   `json:"pass,omitempty"`     // email
	From     string   `json:"from,omitempty"`     // email
	Security string   `json:"security,omitempty"` // email: starttls | tls | none
}
