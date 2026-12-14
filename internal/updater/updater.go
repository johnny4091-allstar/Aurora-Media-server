// Package updater checks GitHub Releases and replaces the running executable in place.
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
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/version"
)

type Updater struct {
	Repo    string
	APIBase string // default https://api.github.com
	Client  *http.Client
	ExePath string // default os.Executable()
}

type Release struct {
	Tag       string `json:"tag"`
	Notes     string `json:"notes"`
	URL       string `json:"url"`
	Available bool   `json:"available"`
	Current   string `json:"current"`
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

func (u *Updater) Check(ctx context.Context) (*Release, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/repos/%s/releases/latest", u.APIBase, u.Repo), nil)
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
	r := &Release{Tag: gh.Tag, Notes: gh.Body, URL: gh.URL, Current: version.Current}
	want := AssetName()
	for _, a := range gh.Assets {
		switch a.Name {
		case want:
			r.assetURL = a.URL
		case want + ".sha256":
			r.sumURL = a.URL
		}
	}
	r.Available = version.Compare(gh.Tag, version.Current) > 0 && r.assetURL != "" && r.sumURL != ""
	return r, nil
}

// Apply downloads, verifies and swaps in the new binary. The caller must then restart the process.
func (u *Updater) Apply(ctx context.Context, r *Release) error {
	if !r.Available {
		return errors.New("no update available")
	}
	exe := u.ExePath
	if exe == "" {
		var err error
		if exe, err = os.Executable(); err != nil {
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
	if exe, err := os.Executable(); err == nil {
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
