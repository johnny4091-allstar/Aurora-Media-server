package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
