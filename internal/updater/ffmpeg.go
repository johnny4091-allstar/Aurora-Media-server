package updater

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// FFmpegAsset is the release file holding ffmpeg, ffprobe and their libraries. The installer
// ships them, but a server that updated itself in place only ever replaced aurora.exe, so the
// server fetches them on its own when they are missing.
const FFmpegAsset = "ffmpeg-windows-amd64.zip"

var (
	ffMu     sync.Mutex
	ffStatus = ""
)

// FFmpegStatus describes the converter download for the settings page ("" = nothing to report).
func FFmpegStatus() string {
	ffMu.Lock()
	defer ffMu.Unlock()
	return ffStatus
}

func setFF(s string) {
	ffMu.Lock()
	ffStatus = s
	ffMu.Unlock()
}

// FetchFFmpeg downloads the converter from the latest release into dir (verified by SHA-256).
func (u *Updater) FetchFFmpeg(ctx context.Context, dir string) (err error) {
	setFF("downloading")
	defer func() {
		if err != nil {
			setFF("failed: " + err.Error())
		} else {
			setFF("installed")
		}
	}()
	req, _ := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/repos/%s/releases/latest", u.APIBase, u.repo()), nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "aurora-media-server")
	resp, err := u.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("release lookup: %s", resp.Status)
	}
	var gh struct {
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&gh); err != nil {
		return err
	}
	var zipURL, sumURL string
	for _, a := range gh.Assets {
		switch a.Name {
		case FFmpegAsset:
			zipURL = a.URL
		case FFmpegAsset + ".sha256":
			sumURL = a.URL
		}
	}
	if zipURL == "" || sumURL == "" {
		return errors.New("the latest release does not include the converter")
	}
	sum, err := u.fetchString(ctx, sumURL)
	if err != nil {
		return err
	}
	want := strings.ToLower(strings.Fields(sum + " x")[0])
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return err
	}
	tmpZip := dir + ".download.zip"
	defer os.Remove(tmpZip)
	got, err := u.download(ctx, zipURL, tmpZip)
	if err != nil {
		return err
	}
	if got != want {
		return errors.New("converter download failed its integrity check")
	}
	tmpDir := dir + ".new"
	os.RemoveAll(tmpDir)
	if err := unzipFlat(tmpZip, tmpDir); err != nil {
		os.RemoveAll(tmpDir)
		return err
	}
	os.RemoveAll(dir)
	return os.Rename(tmpDir, dir)
}

// unzipFlat extracts the archive's files into one directory, ignoring any paths inside it.
func unzipFlat(src, dir string) error {
	z, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer z.Close()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	n := 0
	for _, f := range z.File {
		name := filepath.Base(strings.ReplaceAll(f.Name, "\\", "/"))
		if f.FileInfo().IsDir() || name == "." || name == ".." || strings.ContainsAny(name, `/\:`) {
			continue
		}
		in, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			in.Close()
			return err
		}
		_, err = io.Copy(out, io.LimitReader(in, 1<<30))
		in.Close()
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
		n++
	}
	if n == 0 {
		return errors.New("the converter archive was empty")
	}
	return nil
}
