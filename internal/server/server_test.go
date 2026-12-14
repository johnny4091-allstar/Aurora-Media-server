package server_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johnny4091-allstar/aurora-media-server/internal/config"
	"github.com/johnny4091-allstar/aurora-media-server/internal/db"
	"github.com/johnny4091-allstar/aurora-media-server/internal/scanner"
	"github.com/johnny4091-allstar/aurora-media-server/internal/server"
	"github.com/johnny4091-allstar/aurora-media-server/internal/transcode"
	"github.com/johnny4091-allstar/aurora-media-server/internal/updater"
)

type env struct {
	t   *testing.T
	ts  *httptest.Server
	c   *http.Client
	lib string
}

func setup(t *testing.T) *env {
	data, lib := t.TempDir(), t.TempDir()
	cfg, _ := config.Load(data)
	d, err := db.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	ff := func() string { return transcode.Find("", "ffmpeg") }
	s := server.New(cfg, d, &scanner.Scanner{DB: d, FFprobePath: func() string { return transcode.Find("", "ffprobe") }},
		transcode.New(filepath.Join(data, "tc"), ff), updater.New("o/r"))
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	jar, _ := cookiejar.New(nil)
	return &env{t, ts, &http.Client{Jar: jar}, lib}
}

func (e *env) do(method, path string, body any, out any) int {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.ts.URL+path, rd)
	resp, err := e.c.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	if out != nil {
		json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode
}

func TestAuthFlow(t *testing.T) {
	e := setup(t)
	if c := e.do("GET", "/api/me", nil, nil); c != 401 {
		t.Fatalf("unauthenticated /me = %d", c)
	}
	if c := e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "short"}, nil); c != 400 {
		t.Fatalf("weak password accepted: %d", c)
	}
	if c := e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil); c != 200 {
		t.Fatalf("setup = %d", c)
	}
	if c := e.do("POST", "/api/setup", map[string]string{"name": "evil", "password": "secret123"}, nil); c != 409 {
		t.Fatalf("second setup allowed: %d", c)
	}
	var me struct{ Admin bool }
	e.do("GET", "/api/me", nil, &me)
	if !me.Admin {
		t.Fatal("first user should be admin")
	}
	// A normal user must not reach admin endpoints.
	e.do("POST", "/api/users", map[string]any{"name": "kid", "password": "kidpass1"}, nil)
	e.do("POST", "/api/logout", nil, nil)
	if c := e.do("POST", "/api/login", map[string]string{"name": "kid", "password": "wrong"}, nil); c != 401 {
		t.Fatalf("bad login = %d", c)
	}
	e.do("POST", "/api/login", map[string]string{"name": "kid", "password": "kidpass1"}, nil)
	if c := e.do("GET", "/api/settings", nil, nil); c != 403 {
		t.Fatalf("non-admin reached settings: %d", c)
	}
}

func TestLibraryStreamAndTranscode(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	dir := filepath.Join(e.lib, "Show", "Season 1")
	os.MkdirAll(dir, 0o755)
	mkv := filepath.Join(dir, "Show.S01E01.720p.mkv")
	mp4 := filepath.Join(e.lib, "Cool Movie (2020).mp4")
	for _, f := range []string{mkv, mp4} {
		out, err := exec.Command("ffmpeg", "-y", "-f", "lavfi", "-i", "testsrc=size=160x120:rate=10:duration=3", "-f", "lavfi", "-i", "sine=duration=3",
			"-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest", f).CombinedOutput()
		if err != nil {
			t.Fatalf("ffmpeg: %v\n%s", err, out)
		}
	}
	os.WriteFile(strings.TrimSuffix(mp4, ".mp4")+".en.srt", []byte("1\n00:00:01,000 --> 00:00:02,000\nHello\n"), 0o644)

	if c := e.do("POST", "/api/libraries", map[string]string{"name": "All", "kind": "movie", "path": "/nonexistent"}, nil); c != 400 {
		t.Fatalf("bogus path accepted: %d", c)
	}
	var lib struct{ ID int64 }
	e.do("POST", "/api/libraries", map[string]string{"name": "Movies", "kind": "movie", "path": e.lib}, &lib)
	var items []struct {
		ID       int64
		Title    string
		Year     int
		Duration float64
	}
	for i := 0; i < 50 && len(items) < 2; i++ {
		e.do("GET", "/api/media", nil, &items)
		if len(items) < 2 {
			exec.Command("sleep", "0.1").Run()
		}
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %+v", items)
	}
	var movie, ep int64
	for _, it := range items {
		if it.Year == 2020 {
			movie = it.ID
			if it.Title != "Cool Movie" || it.Duration < 2 {
				t.Fatalf("bad metadata: %+v", it)
			}
		} else {
			ep = it.ID
		}
	}

	// Range request must give 206 for seeking.
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/media/"+itoa(movie)+"/file", nil)
	req.Header.Set("Range", "bytes=0-99")
	resp, _ := e.c.Do(req)
	if resp.StatusCode != 206 {
		t.Fatalf("range => %d", resp.StatusCode)
	}
	resp.Body.Close()

	// Subtitles converted to VTT.
	resp, _ = e.c.Get(e.ts.URL + "/api/media/" + itoa(movie) + "/subtitle/0")
	b, _ := io.ReadAll(resp.Body)
	if !strings.HasPrefix(string(b), "WEBVTT") || !strings.Contains(string(b), "00:00:01.000 --> 00:00:02.000") {
		t.Fatalf("bad vtt: %q", b)
	}

	// mkv => needs HLS; check playlist + a segment arrive.
	var info struct {
		Direct bool
		URL    string
	}
	e.do("GET", "/api/media/"+itoa(ep)+"/play", nil, &info)
	if info.Direct {
		t.Fatal("mkv should transcode")
	}
	resp, _ = e.c.Get(e.ts.URL + info.URL)
	pl, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || !strings.Contains(string(pl), "#EXTM3U") {
		t.Fatalf("playlist: %d %q", resp.StatusCode, pl)
	}

	// Path traversal in HLS file name must not escape.
	resp, _ = e.c.Get(e.ts.URL + "/api/media/" + itoa(ep) + "/hls/..%2f..%2fconfig.json")
	if resp.StatusCode == 200 {
		t.Fatal("traversal served a file")
	}

	// Progress + continue watching.
	e.do("POST", "/api/media/"+itoa(movie)+"/progress", map[string]any{"position": 1.5, "duration": 3}, nil)
	var cont []struct{ ID int64 }
	e.do("GET", "/api/continue", nil, &cont)
	// position<=10s is deliberately not "continue"; verify stored via media endpoint.
	var m struct{ Position float64 }
	e.do("GET", "/api/media/"+itoa(movie), nil, &m)
	if m.Position != 1.5 {
		t.Fatalf("position = %v", m.Position)
	}
}

func itoa(n int64) string { b, _ := json.Marshal(n); return string(b) }

func TestCastTokenAccess(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	for _, f := range []string{"A (2020).mp4", "B (2021).mkv"} {
		out, err := exec.Command("ffmpeg", "-y", "-f", "lavfi", "-i", "testsrc=size=160x120:rate=10:duration=3", "-f", "lavfi", "-i", "sine=duration=3",
			"-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest", filepath.Join(e.lib, f)).CombinedOutput()
		if err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	e.do("POST", "/api/libraries", map[string]string{"name": "M", "kind": "movie", "path": e.lib}, nil)
	var items []struct {
		ID   int64
		Year int
	}
	for i := 0; i < 80 && len(items) < 2; i++ {
		e.do("GET", "/api/media", nil, &items)
		exec.Command("sleep", "0.1").Run()
	}
	ids := map[int]int64{}
	for _, it := range items {
		ids[it.Year] = it.ID
	}
	var ci struct {
		URL, ContentType string
		Direct           bool
	}
	e.do("GET", "/api/media/"+itoa(ids[2020])+"/cast", nil, &ci)
	if !ci.Direct || ci.ContentType != "video/mp4" || !strings.Contains(ci.URL, "?t=") || !strings.HasPrefix(ci.URL, "http://") {
		t.Fatalf("bad cast info: %+v", ci)
	}
	// A cookie-less client (the Chromecast) fetches with only the token.
	anon := &http.Client{}
	local := func(u string) string { return strings.Replace(u, u[:strings.Index(u[7:], "/")+7], e.ts.URL, 1) }
	req, _ := http.NewRequest("GET", local(ci.URL), nil)
	req.Header.Set("Range", "bytes=0-9")
	resp, _ := anon.Do(req)
	if resp.StatusCode != 206 || resp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("token fetch: %d cors=%q", resp.StatusCode, resp.Header.Get("Access-Control-Allow-Origin"))
	}
	// Token for media A must not open media B, and tampering is rejected.
	tok := ci.URL[strings.Index(ci.URL, "t=")+2:]
	for _, u := range []string{"/api/media/" + itoa(ids[2021]) + "/file?t=" + tok, "/api/media/" + itoa(ids[2020]) + "/file?t=" + tok + "0", "/api/media/" + itoa(ids[2020]) + "/file"} {
		if r, _ := anon.Get(e.ts.URL + u); r.StatusCode == 200 || r.StatusCode == 206 {
			t.Fatalf("%s served without valid auth: %d", u, r.StatusCode)
		}
	}
	// HLS: playlist segments inherit the token.
	e.do("GET", "/api/media/"+itoa(ids[2021])+"/cast", nil, &ci)
	if ci.Direct || ci.ContentType != "application/x-mpegURL" {
		t.Fatalf("mkv should cast via HLS: %+v", ci)
	}
	r, _ := anon.Get(local(ci.URL))
	pl, _ := io.ReadAll(r.Body)
	if !strings.Contains(string(pl), ".ts?t=") {
		t.Fatalf("segments not tokenised: %q", pl)
	}
	seg := ""
	for _, l := range strings.Split(string(pl), "\n") {
		if strings.Contains(l, ".ts?t=") {
			seg = l
			break
		}
	}
	for i := 0; i < 50; i++ {
		r, _ = anon.Get(e.ts.URL + "/api/media/" + itoa(ids[2021]) + "/hls/" + seg)
		if r.StatusCode == 200 {
			break
		}
		exec.Command("sleep", "0.2").Run()
	}
	if r.StatusCode != 200 {
		t.Fatalf("segment fetch: %d", r.StatusCode)
	}
	// Thumbnail generation.
	r, _ = e.c.Get(e.ts.URL + "/api/media/" + itoa(ids[2020]) + "/thumb")
	if b, _ := io.ReadAll(r.Body); r.StatusCode != 200 || len(b) < 100 {
		t.Fatalf("thumb: %d len=%d", r.StatusCode, len(b))
	}
}
