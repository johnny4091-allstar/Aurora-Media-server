package updater

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johnny4091-allstar/aurora-media-server/internal/version"
)

func fake(t *testing.T, payload []byte, sum string) *httptest.Server {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/o/r/releases/latest":
			fmt.Fprintf(w, `{"tag_name":"v9.9.9","body":"notes","html_url":"x","assets":[
			 {"name":%q,"browser_download_url":"%s/bin"},{"name":%q,"browser_download_url":"%s/sum"}]}`,
				AssetName(), srv.URL, AssetName()+".sha256", srv.URL)
		case "/bin":
			w.Write(payload)
		case "/sum":
			fmt.Fprintf(w, "%s  %s\n", sum, AssetName())
		}
	}))
	return srv
}

func TestApplyReplacesBinary(t *testing.T) {
	payload := []byte("NEW BINARY")
	h := sha256.Sum256(payload)
	srv := fake(t, payload, hex.EncodeToString(h[:]))
	defer srv.Close()
	exe := filepath.Join(t.TempDir(), "aurora")
	os.WriteFile(exe, []byte("OLD"), 0o755)
	u := &Updater{Repo: "o/r", APIBase: srv.URL, Client: srv.Client(), ExePath: exe}
	r, err := u.Check(context.Background())
	if err != nil || !r.Available || r.Tag != "v9.9.9" {
		t.Fatalf("check: %+v %v", r, err)
	}
	if err := u.Apply(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "NEW BINARY" {
		t.Fatalf("exe not replaced: %q", b)
	}
	if b, _ := os.ReadFile(exe + ".old"); string(b) != "OLD" {
		t.Fatal("old binary not kept for rollback")
	}
}

func TestApplyRejectsBadChecksum(t *testing.T) {
	srv := fake(t, []byte("EVIL"), "deadbeef")
	defer srv.Close()
	exe := filepath.Join(t.TempDir(), "aurora")
	os.WriteFile(exe, []byte("OLD"), 0o755)
	u := &Updater{Repo: "o/r", APIBase: srv.URL, Client: srv.Client(), ExePath: exe}
	r, _ := u.Check(context.Background())
	if err := u.Apply(context.Background(), r); err == nil {
		t.Fatal("expected checksum error")
	}
	if b, _ := os.ReadFile(exe); string(b) != "OLD" {
		t.Fatal("binary was modified despite bad checksum")
	}
	if _, err := os.Stat(exe + ".new"); err == nil {
		t.Fatal("temp file left behind")
	}
}

func TestNoUpdateWhenCurrent(t *testing.T) {
	old := version.Current
	version.Current = "99.0.0"
	defer func() { version.Current = old }()
	srv := fake(t, nil, "x")
	defer srv.Close()
	u := &Updater{Repo: "o/r", APIBase: srv.URL, Client: srv.Client()}
	r, _ := u.Check(context.Background())
	if r.Available {
		t.Fatal("should not be available")
	}
}

func TestFetchFFmpeg(t *testing.T) {
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	for _, n := range []string{"ffmpeg.exe", "ffprobe.exe", "sub/avcodec-61.dll", "../../evil.dll"} {
		w, _ := zw.Create(n)
		w.Write([]byte("bin:" + n))
	}
	zw.Close()
	sum := sha256.Sum256(zb.Bytes())
	good := hex.EncodeToString(sum[:])
	served := good
	var ts *httptest.Server
	ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/o/r/releases/latest":
			fmt.Fprintf(w, `{"tag_name":"v9","assets":[{"name":%q,"browser_download_url":%q},{"name":%q,"browser_download_url":%q}]}`,
				FFmpegAsset, ts.URL+"/z", FFmpegAsset+".sha256", ts.URL+"/s")
		case "/z":
			w.Write(zb.Bytes())
		case "/s":
			fmt.Fprint(w, served+"  "+FFmpegAsset)
		}
	}))
	defer ts.Close()
	u := New("o/r")
	u.APIBase = ts.URL
	root := t.TempDir()
	dir := filepath.Join(root, "data", "ffmpeg")
	if err := u.FetchFFmpeg(context.Background(), dir); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"ffmpeg.exe", "ffprobe.exe", "avcodec-61.dll", "evil.dll"} {
		if _, err := os.Stat(filepath.Join(dir, n)); err != nil {
			t.Errorf("%s was not installed", n)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "evil.dll")); err == nil {
		t.Fatal("a file escaped the converter folder")
	}
	if FFmpegStatus() != "installed" {
		t.Errorf("status = %q", FFmpegStatus())
	}
	served = strings.Repeat("0", 64)
	dir2 := filepath.Join(root, "data2", "ffmpeg")
	if err := u.FetchFFmpeg(context.Background(), dir2); err == nil {
		t.Fatal("a download with the wrong checksum must be refused")
	}
	if _, err := os.Stat(dir2); err == nil {
		t.Fatal("nothing may be installed after a failed integrity check")
	}
}

// The update controller on the website decides what this install is offered.
func TestControllerDecides(t *testing.T) {
	old := version.Current
	version.Current = "1.0.19"
	defer func() { version.Current = old }()
	answer, asked := "", ""
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/updates/check":
			asked = r.URL.RawQuery
			if answer == "down" {
				w.WriteHeader(500)
				return
			}
			fmt.Fprint(w, answer)
		case strings.HasPrefix(r.URL.Path, "/repos/o/r/releases/"):
			tag := "v1.0.21"
			if t := strings.TrimPrefix(r.URL.Path, "/repos/o/r/releases/tags/"); t != r.URL.Path {
				tag = t
			}
			fmt.Fprintf(w, `{"tag_name":%q,"assets":[{"name":%q,"browser_download_url":"%s/bin"},{"name":%q,"browser_download_url":"%s/sum"}]}`,
				tag, AssetName(), srv.URL, AssetName()+".sha256", srv.URL)
		}
	}))
	defer srv.Close()
	u := &Updater{Repo: "o/r", APIBase: srv.URL, Client: srv.Client(), Controller: srv.URL, InstallID: "abcdef0123456789"}
	check := func(a string) *Release {
		t.Helper()
		answer = a
		r, err := u.Check(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := check(`{"ok":true,"mode":"latest"}`); !r.Available || r.Tag != "v1.0.21" || r.Required {
		t.Fatalf("latest: %+v", r)
	}
	if !strings.Contains(asked, "app=server") || !strings.Contains(asked, "version=1.0.19") || !strings.Contains(asked, "id=abcdef0123456789") {
		t.Fatalf("the controller was asked %q", asked)
	}
	if r := check(`{"ok":true,"mode":"hold","version":"1.0.20","message":"steady"}`); !r.Available || r.Tag != "v1.0.20" || r.Message != "steady" {
		t.Fatalf("hold: %+v", r)
	}
	if r := check(`{"ok":true,"mode":"hold","version":"1.0.18"}`); r.Available {
		t.Fatalf("hold below the installed version must not downgrade: %+v", r)
	}
	if r := check(`{"ok":true,"mode":"paused","message":"bad build"}`); r.Available || !r.Waiting || r.Message != "bad build" {
		t.Fatalf("paused: %+v", r)
	}
	if r := check(`{"ok":true,"mode":"wait"}`); r.Available || !r.Waiting {
		t.Fatalf("not in rollout: %+v", r)
	}
	if r := check(`{"ok":true,"mode":"latest","required":true}`); !r.Available || !r.Required {
		t.Fatalf("required: %+v", r)
	}
	if r := check("down"); !r.Available || r.Tag != "v1.0.21" {
		t.Fatalf("website down: should follow the newest release, got %+v", r)
	}
}

// After an update moves the running program aside (aurora.old), a restart must start the file
// where the new version now is, not follow the running program to its new name: on Linux the
// system's answer follows it, and the old version started again would install the update again.
func TestExecutableStaysPut(t *testing.T) {
	exe, err := Executable()
	if err != nil {
		t.Skip(err)
	}
	moved := exe + ".old"
	if err := os.Rename(exe, moved); err != nil {
		t.Skip("cannot move the test program here: ", err)
	}
	defer os.Rename(moved, exe)
	if got, _ := Executable(); got != exe {
		t.Fatalf("Executable after the move = %s, want %s", got, exe)
	}
}
