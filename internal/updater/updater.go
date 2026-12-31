// Package updater checks GitHub Releases and replaces the running executable in place.
//
// Before it looks, it asks the update controller on the Aurora website which version this
// install may have: the newest release, one held version, or none for now (paused, or not
// yet in a gradual rollout); and whether the update is required. If the website cannot be
// reached it follows the newest release, as before.
//
// Release contract: each release carries an asset named aurora-<goos>-<goarch>[.exe]
// plus a "<asset>.sha256" file whose first field is the hex SHA-256. Updates without a
// matching checksum are refused.
package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/version"
)

type Updater struct {
	Repo    string
	APIBase string // default https://api.github.com
	Client  *http.Client
	ExePath string // default os.Executable()

	Controller string // the Aurora website, e.g. https://aurora-media-server.org ("" = none)
	InstallID  string // anonymous id of this install, for gradual rollouts and version counts
	App        string // which program the update controller is asked about: server (default) or requests
	Asset      string // the release file to install; default AssetName()
	Manual     string // set when this install cannot replace itself (in Docker): how to update it instead

	repoMu sync.Mutex // Repo changes from Settings while a check may be reading it
}

func (u *Updater) asset() string {
	if u.Asset != "" {
		return u.Asset
	}
	return AssetName()
}

func (u *Updater) app() string {
	if u.App != "" {
		return u.App
	}
	return "server"
}

type Release struct {
	Tag       string `json:"tag"`
	Notes     string `json:"notes"`
	URL       string `json:"url"`
	Available bool   `json:"available"`
	Current   string `json:"current"`
	Required  bool   `json:"required"`         // the owner made this update required: it installs by itself
	Waiting   bool   `json:"waiting"`          // updates are paused, or this install is not in the rollout yet
	Message   string `json:"message"`          // the owner's note about the update
	Manual    string `json:"manual,omitempty"` // how to update this install by hand (it cannot replace itself)
	assetURL  string
	sumURL    string
}

func New(repo string) *Updater {
	return &Updater{Repo: repo, APIBase: "https://api.github.com", Client: &http.Client{Timeout: 10 * time.Minute}}
}

func AssetName() string {
	n := "aurora-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		n += ".exe"
	}
	return n
}

// Policy is the update controller's answer for this install.
type Policy struct {
	Mode     string `json:"mode"`    // latest | hold | paused | wait
	Version  string `json:"version"` // with hold: the version to have
	Required bool   `json:"required"`
	Message  string `json:"message"`
}

// policy asks the update controller. nil means "no answer": follow the newest release.
func (u *Updater) policy(ctx context.Context) *Policy {
	if u.Controller == "" {
		return nil
	}
	c, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	q := url.Values{"app": {u.app()}, "version": {strings.TrimPrefix(version.Current, "v")}, "id": {u.InstallID}}
	req, _ := http.NewRequestWithContext(c, "GET", strings.TrimRight(u.Controller, "/")+"/api/updates/check?"+q.Encode(), nil)
	req.Header.Set("User-Agent", "aurora-media-server")
	resp, err := u.Client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	var p struct {
		OK bool `json:"ok"`
		Policy
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&p) != nil || !p.OK {
		return nil
	}
	switch p.Mode {
	case "latest", "paused", "wait":
	case "hold":
		if version.Compare("v"+strings.TrimPrefix(p.Version, "v"), "v0.0.1") < 0 {
			return nil
		}
	default:
		return nil
	}
	return &p.Policy
}

func (u *Updater) Check(ctx context.Context) (*Release, error) {
	pol := u.policy(ctx)
	endpoint := "releases/latest"
	if pol != nil {
		switch pol.Mode {
		case "paused", "wait":
			return &Release{Current: version.Current, Waiting: true, Message: pol.Message}, nil
		case "hold":
			tag := "v" + strings.TrimPrefix(pol.Version, "v")
			if version.Compare(tag, version.Current) <= 0 {
				return &Release{Tag: tag, Current: version.Current, Message: pol.Message}, nil // already there (or newer)
			}
			endpoint = "releases/tags/" + url.PathEscape(tag)
		}
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/repos/%s/%s", u.APIBase, u.repo(), endpoint), nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "aurora-media-server")
	resp, err := u.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return &Release{Current: version.Current}, nil // no releases published yet
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("release lookup: %s", resp.Status)
	}
	var gh struct {
		Tag    string `json:"tag_name"`
		Body   string `json:"body"`
		URL    string `json:"html_url"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&gh); err != nil {
		return nil, err
	}
	r := &Release{Tag: gh.Tag, Notes: gh.Body, URL: gh.URL, Current: version.Current, Manual: u.Manual}
	want := u.asset()
	for _, a := range gh.Assets {
		switch a.Name {
		case want:
			r.assetURL = a.URL
		case want + ".sha256":
			r.sumURL = a.URL
		}
	}
	r.Available = version.Compare(gh.Tag, version.Current) > 0 && r.assetURL != "" && r.sumURL != ""
	if pol != nil {
		r.Required = pol.Required && r.Available
		r.Message = pol.Message
	}
	return r, nil
}

// startExe is the program's own file as it was when it started. Ask later and, on Linux, the
// answer follows the running program to wherever an update moved it (aurora.old), so a restart
// would start the old version again, which would want the same update again, and so on.
var startExe, _ = os.Executable()

// Executable is the program's file as it was when it started: where an update puts the new one,
// and what a restart must run.
func Executable() (string, error) {
	if startExe != "" {
		return startExe, nil
	}
	return os.Executable()
}

// SetRepo changes the GitHub repository updates come from.
func (u *Updater) SetRepo(repo string) {
	u.repoMu.Lock()
	u.Repo = repo
	u.repoMu.Unlock()
}

func (u *Updater) repo() string {
	u.repoMu.Lock()
	defer u.repoMu.Unlock()
	return u.Repo
}

// applying keeps two updates (Update now, and the automatic one) from swapping the program at once.
var applying sync.Mutex

// Apply downloads, verifies and swaps in the new binary. The caller must then restart the process.
func (u *Updater) Apply(ctx context.Context, r *Release) error {
	if !r.Available {
		return errors.New("no update available")
	}
	if !applying.TryLock() {
		return errors.New("an update is already being installed")
	}
	defer applying.Unlock()
	if u.Manual != "" {
		return errors.New(u.Manual)
	}
	exe := u.ExePath
	if exe == "" {
		var err error
		if exe, err = Executable(); err != nil {
			return err
		}
	}
	sumText, err := u.fetchString(ctx, r.sumURL)
	if err != nil {
		return fmt.Errorf("checksum: %w", err)
	}
	fields := strings.Fields(sumText)
	if len(fields) == 0 {
		return errors.New("empty checksum file")
	}
	want := strings.ToLower(fields[0])

	newPath := exe + ".new"
	got, err := u.download(ctx, r.assetURL, newPath)
	if err != nil {
		os.Remove(newPath)
		return err
	}
	if got != want {
		os.Remove(newPath)
		return fmt.Errorf("checksum mismatch: got %s want %s", got, want)
	}
	// A running .exe can be renamed but not overwritten on Windows.
	oldPath := exe + ".old"
	os.Remove(oldPath)
	if err := os.Rename(exe, oldPath); err != nil {
		os.Remove(newPath)
		if errors.Is(err, os.ErrPermission) {
			return fmt.Errorf("Aurora may not replace its own program file (%s). Update it the way it was installed: on Linux, run the install command again", exe)
		}
		return err
	}
	if err := os.Rename(newPath, exe); err != nil {
		os.Rename(oldPath, exe) // roll back
		return err
	}
	return nil
}

// CleanupOld removes the previous binary left behind by an earlier update.
func CleanupOld() {
	if exe, err := Executable(); err == nil {
		os.Remove(exe + ".old")
	}
}

func (u *Updater) fetchString(ctx context.Context, url string) (string, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	resp, err := u.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", errors.New(resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return string(b), err
}

func (u *Updater) download(ctx context.Context, url, dest string) (string, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	resp, err := u.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", errors.New("download: " + resp.Status)
	}
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(f, h), resp.Body); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
