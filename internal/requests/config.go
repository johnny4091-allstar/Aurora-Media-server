package requests

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/johnny4091-allstar/aurora-media-server/internal/safefile"
)

// Config is Aurora Requests' own settings, kept in config.json in its data folder.
type Config struct {
	Port         int      `json:"port"`         // default 2028
	AuroraURL    string   `json:"auroraUrl"`    // how this server reaches Aurora Media Server, like http://localhost:2026
	AuroraPublic string   `json:"auroraPublic"` // the address people open Aurora at, for Play links; empty = AuroraURL
	AuroraKey    string   `json:"auroraKey"`    // an access key made in Aurora for this server
	APIKey       string   `json:"apiKey"`       // this server's own key, for Aurora and other programs
	TMDBKey      string   `json:"tmdbKey"`      // optional; releases carry one
	AutoUpdate   bool     `json:"autoUpdate"`
	UpdateRepo   string   `json:"updateRepo"`
	Requests     Settings `json:"requests"`
	Schema       int      `json:"schema"`
	DataDir      string   `json:"-"`
	mu           sync.Mutex
}

// DefaultDataDir is where Aurora Requests keeps its database and settings.
func DefaultDataDir() string {
	if d := os.Getenv("AURORA_REQUESTS_DATA"); d != "" {
		return d
	}
	if runtime.GOOS == "windows" {
		if pd := os.Getenv("ProgramData"); pd != "" {
			return filepath.Join(pd, "Aurora Requests")
		}
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".aurora-requests")
}

func LoadConfig(dataDir string) (*Config, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	c := &Config{Port: 2028, UpdateRepo: "johnny4091-allstar/Aurora-Media-server", DataDir: dataDir}
	b, err := os.ReadFile(filepath.Join(dataDir, "config.json"))
	if err == nil {
		if err := json.Unmarshal(b, c); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if c.Schema < 1 { // a new install keeps itself up to date
		c.AutoUpdate, c.Schema = true, 1
	}
	if c.Port == 0 {
		c.Port = 2028
	}
	if c.APIKey == "" {
		c.APIKey = NewKey()
	}
	return c, c.Save()
}

// NewKey makes a fresh API key.
func NewKey() string {
	b := make([]byte, 24)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (c *Config) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	b, _ := json.MarshalIndent(c, "", "  ")
	return safefile.Write(filepath.Join(c.DataDir, "config.json"), b, 0o600)
}

func (c *Config) Lock()   { c.mu.Lock() }
func (c *Config) Unlock() { c.mu.Unlock() }

// aurora returns how to reach Aurora Media Server, read under the lock.
func (c *Config) aurora() (url, key, public string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	url = strings.TrimRight(c.AuroraURL, "/")
	public = strings.TrimRight(c.AuroraPublic, "/")
	if public == "" {
		public = url
	}
	return url, c.AuroraKey, public
}

// Settings holds how people ask for movies and series that are not on the server yet.
type Settings struct {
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
