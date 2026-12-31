package server_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/johnny4091-allstar/aurora-media-server/internal/dlna"
	"github.com/johnny4091-allstar/aurora-media-server/internal/meta"
	"github.com/johnny4091-allstar/aurora-media-server/internal/remote"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/config"
	"github.com/johnny4091-allstar/aurora-media-server/internal/db"
	"github.com/johnny4091-allstar/aurora-media-server/internal/look"
	"github.com/johnny4091-allstar/aurora-media-server/internal/scanner"
	"github.com/johnny4091-allstar/aurora-media-server/internal/server"
	"github.com/johnny4091-allstar/aurora-media-server/internal/transcode"
	"github.com/johnny4091-allstar/aurora-media-server/internal/updater"
	"github.com/johnny4091-allstar/aurora-media-server/internal/version"
)

type env struct {
	t   *testing.T
	db  *sql.DB
	tm  *meta.TMDB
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
	t.Cleanup(func() { d.Close() }) // Windows cannot delete the temp dir while the database file is open
	ff := func() string { return transcode.Find("", "ffmpeg") }
	s := server.New(cfg, d, &scanner.Scanner{DB: d, FFprobePath: func() string { return transcode.Find("", "ffprobe") }},
		transcode.New(filepath.Join(data, "tc"), ff), updater.New("o/r"))
	tm := meta.New(func() string { return "k" })
	s.TMDB = tm
	s.DLNA = &dlna.Server{DB: d, Enabled: func() bool { return true }, Name: func() string { return "Test" }, UUID: "u-u-i-d", Version: "1", Port: func() int { return 2026 },
		FFmpeg: ff, VideoArgs: func() []string { return transcode.EncoderArgs("") }}
	s.Remote = &remote.Manager{Enabled: func() bool { return cfg.RemoteAccess }, Port: func() int { return 0 }}
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	jar, _ := cookiejar.New(nil)
	return &env{t, d, tm, ts, &http.Client{Jar: jar}, lib}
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
	var ra struct {
		Enabled bool
		State   string
	}
	if c := e.do("GET", "/api/remote", nil, &ra); c != 200 || ra.Enabled || ra.State != "off" {
		t.Fatalf("remote access should start off: %d %+v", c, ra)
	}
	if c := e.do("POST", "/api/remote", map[string]bool{"enabled": true}, &ra); c != 200 || !ra.Enabled {
		t.Fatalf("enable remote access: %d %+v", c, ra)
	}
	// A normal user must not reach admin endpoints.
	e.do("POST", "/api/users", map[string]any{"name": "kid", "password": "kidpass1"}, nil)
	e.do("POST", "/api/logout", nil, nil)
	if c := e.do("GET", "/api/remote", nil, nil); c != 401 {
		t.Fatalf("signed-out remote status = %d", c)
	}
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

func mkFile(t *testing.T, args ...string) {
	t.Helper()
	if out, err := exec.Command("ffmpeg", append([]string{"-y", "-loglevel", "error"}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg: %v\n%s", err, out)
	}
}

func waitItems(e *env, n int) []struct {
	ID    int64
	Title string
	Kind  string
} {
	var items []struct {
		ID    int64
		Title string
		Kind  string
	}
	for i := 0; i < 80 && len(items) < n; i++ {
		e.do("GET", "/api/media", nil, &items)
		exec.Command("sleep", "0.1").Run()
	}
	return items
}

func TestEmbeddedTracks(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	srt := filepath.Join(e.lib, "s.srt")
	os.WriteFile(srt, []byte("1\n00:00:00,500 --> 00:00:01,500\nEmbedded hello\n"), 0o644)
	mkFile(t, "-f", "lavfi", "-i", "testsrc=size=160x120:rate=10:duration=3", "-f", "lavfi", "-i", "sine=frequency=300:duration=3", "-f", "lavfi", "-i", "sine=frequency=900:duration=3", "-i", srt,
		"-map", "0:v", "-map", "1:a", "-map", "2:a", "-map", "3:s", "-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-c:s", "srt",
		"-metadata:s:a:0", "language=eng", "-metadata:s:a:1", "language=spa", "-metadata:s:s:0", "language=fre", filepath.Join(e.lib, "Multi (2020).mkv"))
	mkFile(t, "-f", "lavfi", "-i", "testsrc=size=160x120:rate=10:duration=3", "-f", "lavfi", "-i", "sine=duration=3", "-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", filepath.Join(e.lib, "Plain (2021).mp4"))
	e.do("POST", "/api/libraries", map[string]string{"name": "M", "kind": "movie", "path": e.lib}, nil)
	items := waitItems(e, 2)
	ids := map[string]int64{}
	for _, it := range items {
		ids[it.Title] = it.ID
	}
	var st struct {
		Audio []struct {
			Index int
			Label string
			Lang  string
		}
		Subs []struct {
			ID, Label, URL string
			Burn           int
		}
		Video struct{ DirectPlayable bool }
	}
	e.do("GET", "/api/media/"+itoa(ids["Multi"])+"/streams", nil, &st)
	if len(st.Audio) != 2 || st.Audio[1].Lang != "spa" || !strings.Contains(st.Audio[1].Label, "Spanish") {
		t.Fatalf("audio tracks: %+v", st.Audio)
	}
	if len(st.Subs) != 1 || st.Subs[0].URL == "" || st.Subs[0].Burn != -1 || !strings.Contains(st.Subs[0].Label, "French") || st.Video.DirectPlayable {
		t.Fatalf("subs/video: %+v", st)
	}
	resp, _ := e.c.Get(e.ts.URL + st.Subs[0].URL)
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || !strings.HasPrefix(string(b), "WEBVTT") || !strings.Contains(string(b), "Embedded hello") {
		t.Fatalf("embedded sub vtt: %d %q", resp.StatusCode, b)
	}
	// Direct-play decision now uses codecs: plain h264/aac mp4 plays directly, mkv does not.
	var pi struct {
		Direct bool
		URL    string
	}
	e.do("GET", "/api/media/"+itoa(ids["Plain"])+"/play", nil, &pi)
	if !pi.Direct {
		t.Fatalf("mp4 h264/aac should direct play: %+v", pi)
	}
	e.do("GET", "/api/media/"+itoa(ids["Plain"])+"/play?a=1", nil, &pi)
	if pi.Direct || !strings.Contains(pi.URL, "a=1") {
		t.Fatalf("explicit audio track must transcode with a=1: %+v", pi)
	}
	// A native app that could not play the file as it is asks for a conversion: the picture is
	// converted too, even if the app said it knows the codec (a 4K or 10-bit picture its decoder
	// turned down must not come back unchanged), unless it says only the sound was the problem.
	native := "/play?native=1&vc=h264&ac=aac&ct=mp4,mkv&transcode=1"
	e.do("GET", "/api/media/"+itoa(ids["Plain"])+native, nil, &pi)
	if pi.Direct || !strings.Contains(pi.URL, "v=enc") {
		t.Fatalf("a failed direct play must convert the picture: %+v", pi)
	}
	e.do("GET", "/api/media/"+itoa(ids["Plain"])+native+"&keep=video", nil, &pi)
	if pi.Direct || !strings.Contains(pi.URL, "v=copy") {
		t.Fatalf("a sound-only problem keeps the picture: %+v", pi)
	}
	// HLS with the second audio track: playlist is produced and segments inherit ?a=1.
	e.do("GET", "/api/media/"+itoa(ids["Multi"])+"/play?a=1", nil, &pi)
	r, _ := e.c.Get(e.ts.URL + pi.URL)
	pl, _ := io.ReadAll(r.Body)
	if r.StatusCode != 200 || !strings.Contains(string(pl), ".ts?a=1") {
		t.Fatalf("hls a=1: %d %q", r.StatusCode, pl)
	}
}

func TestBuildArgs(t *testing.T) {
	join := func(o transcode.Options) string { return strings.Join(transcode.BuildArgs("in.mkv", "/tmp/x", o), " ") }
	if a := join(transcode.Options{BurnSub: -1, CopyVideo: true}); !strings.Contains(a, "-c:v copy") || strings.Contains(a, "libx264") {
		t.Fatal("copy mode should remux video: " + a)
	}
	if a := join(transcode.Options{BurnSub: 2, CopyVideo: true, Audio: 1}); !strings.Contains(a, "[0:v:0][0:s:2]overlay") || strings.Contains(a, "-c:v copy") || !strings.Contains(a, "0:a:1?") {
		t.Fatal("burn-in must re-encode with overlay: " + a)
	}
	if a := join(transcode.Options{BurnSub: -1, CopyVideo: true, FMP4: true, CopyAudio: true}); !strings.Contains(a, "-tag:v hvc1") || !strings.Contains(a, "-c:a copy") || !strings.Contains(a, "fmp4") || !strings.Contains(a, "seg%05d.m4s") {
		t.Fatalf("hevc pass-through args: %s", a)
	}
	if a := join(transcode.Options{BurnSub: -1, NoVideo: true}); !strings.Contains(a, "-vn") || strings.Contains(a, "libx264") || strings.Contains(a, "0:v:0") {
		t.Fatalf("audio-only args: %s", a)
	}
	if k1, k2 := (transcode.Options{BurnSub: -1}).Key(1), (transcode.Options{BurnSub: -1, CopyVideo: true}).Key(1); k1 == k2 {
		t.Fatal("different conversions must not share a cache key")
	}
	if a := join(transcode.Options{BurnSub: -1, Encoder: "h264_nvenc"}); !strings.Contains(a, "h264_nvenc") || strings.Contains(a, "libx264") {
		t.Fatal("hardware encoder not used: " + a)
	}
}

func TestDLNA(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	os.MkdirAll(filepath.Join(e.lib, "Show"), 0o755)
	for _, f := range []string{"Film (2019).mkv", "Show/Show.S01E01.mkv"} {
		os.WriteFile(filepath.Join(e.lib, f), []byte("not really video"), 0o644)
	}
	e.do("POST", "/api/libraries", map[string]string{"name": "All", "kind": "movie", "path": e.lib}, nil)
	waitItems(e, 2)
	soap := func(path, svc, action, body string) (int, string) {
		req, _ := http.NewRequest("POST", e.ts.URL+path, strings.NewReader(`<?xml version="1.0"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:`+action+` xmlns:u="`+svc+`">`+body+`</u:`+action+`></s:Body></s:Envelope>`))
		req.Header.Set("SOAPACTION", `"`+svc+"#"+action+`"`)
		resp, err := http.DefaultClient.Do(req) // no cookie: DLNA clients are anonymous
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	const cds = "urn:schemas-upnp-org:service:ContentDirectory:1"
	code, out := soap("/dlna/cds/control", cds, "Browse", "<ObjectID>0</ObjectID><BrowseFlag>BrowseDirectChildren</BrowseFlag><Filter>*</Filter><StartingIndex>0</StartingIndex><RequestedCount>0</RequestedCount><SortCriteria></SortCriteria>")
	if code != 200 || !strings.Contains(out, "Movies") || !strings.Contains(out, "&lt;container") {
		t.Fatalf("root browse: %d %s", code, out)
	}
	code, out = soap("/dlna/cds/control", cds, "Browse", "<ObjectID>movies</ObjectID><BrowseFlag>BrowseDirectChildren</BrowseFlag><Filter>*</Filter><StartingIndex>0</StartingIndex><RequestedCount>10</RequestedCount><SortCriteria></SortCriteria>")
	if !strings.Contains(out, "Film") || !strings.Contains(out, "/dlna/media/") || !strings.Contains(out, "video/x-matroska") || !strings.Contains(out, "TotalMatches>2<") {
		t.Fatalf("movies browse: %d %s", code, out)
	}
	if code, _ = soap("/dlna/cds/control", cds, "Browse", "<ObjectID>nope</ObjectID><BrowseFlag>BrowseDirectChildren</BrowseFlag>"); code != 500 {
		t.Fatalf("unknown object should fault, got %d", code)
	}
	// Description + media served anonymously, with ranges.
	r, _ := http.Get(e.ts.URL + "/dlna/desc.xml")
	d, _ := io.ReadAll(r.Body)
	if !strings.Contains(string(d), "MediaServer:1") || !strings.Contains(string(d), "uuid:u-u-i-d") {
		t.Fatalf("desc: %s", d)
	}
	req, _ := http.NewRequest("GET", e.ts.URL+"/dlna/media/1/x.mkv", nil)
	req.Header.Set("Range", "bytes=0-3")
	if r, _ := http.DefaultClient.Do(req); r.StatusCode != 206 {
		t.Fatalf("dlna range: %d", r.StatusCode)
	}
	// SSDP message building / parsing.
	ds := &dlna.Server{UUID: "abc", Version: "1", Port: func() int { return 2026 }}
	resp := ds.SearchResponses("ssdp:all", "192.168.1.5")
	if len(resp) != 5 || !strings.Contains(string(resp[2]), "LOCATION: http://192.168.1.5:2026/dlna/desc.xml") {
		t.Fatalf("ssdp responses: %d", len(resp))
	}
	if r := ds.SearchResponses("urn:schemas-upnp-org:device:MediaServer:1", "10.0.0.2"); len(r) != 1 {
		t.Fatal("targeted search should match once")
	}
	if st, mx, ok := dlna.ParseSearch([]byte("M-SEARCH * HTTP/1.1\r\nHOST: 239.255.255.250:1900\r\nMAN: \"ssdp:discover\"\r\nMX: 2\r\nST: ssdp:all\r\n\r\n")); !ok || st != "ssdp:all" || mx != 2 {
		t.Fatalf("parse: %q %d %v", st, mx, ok)
	}
	if n := ds.NotifyMessages("ssdp:byebye", "1.1.1.1"); len(n) != 5 || strings.Contains(string(n[0]), "LOCATION") {
		t.Fatal("byebye notify malformed")
	}
}

func TestManualMatchAndLimits(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	tmdb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"results":[{"title":"The Right Movie","release_date":"2001-05-04","overview":"Correct.","poster_path":"/p.jpg"}]}`)
	}))
	defer tmdb.Close()
	e.tm.Base = tmdb.URL
	os.WriteFile(filepath.Join(e.lib, "wrong name (1999).mkv"), []byte("x"), 0o644)
	e.do("POST", "/api/libraries", map[string]string{"name": "M", "kind": "movie", "path": e.lib}, nil)
	items := waitItems(e, 1)
	var cands []struct {
		Title, Overview, Poster string
		Year                    int
	}
	e.do("GET", "/api/match/search?kind=movie&q=right", nil, &cands)
	if len(cands) != 1 || cands[0].Year != 2001 || !strings.HasSuffix(cands[0].Poster, "/p.jpg") {
		t.Fatalf("search: %+v", cands)
	}
	e.do("POST", "/api/media/"+itoa(items[0].ID)+"/match", map[string]any{"title": cands[0].Title, "year": cands[0].Year, "overview": cands[0].Overview, "poster": cands[0].Poster}, nil)
	var m struct {
		Title, Overview string
		Year            int
	}
	e.do("GET", "/api/media/"+itoa(items[0].ID), nil, &m)
	if m.Title != "The Right Movie" || m.Year != 2001 || m.Overview != "Correct." {
		t.Fatalf("match not applied: %+v", m)
	}
	// Brute force protection.
	anon := &http.Client{}
	var last int
	for i := 0; i < 12; i++ {
		b, _ := json.Marshal(map[string]string{"name": "admin", "password": "wrong" + itoa(int64(i))})
		r, _ := anon.Post(e.ts.URL+"/api/login", "application/json", bytes.NewReader(b))
		last = r.StatusCode
	}
	if last != 429 {
		t.Fatalf("expected lockout (429), got %d", last)
	}
	b, _ := json.Marshal(map[string]string{"name": "admin", "password": "secret123"})
	if r, _ := anon.Post(e.ts.URL+"/api/login", "application/json", bytes.NewReader(b)); r.StatusCode != 429 {
		t.Fatalf("locked-out IP must stay blocked even with the right password: %d", r.StatusCode)
	}
}

func TestLoginLimitParallel(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	var wg sync.WaitGroup
	var mu sync.Mutex
	codes := map[int]int{}
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			b, _ := json.Marshal(map[string]string{"name": "admin", "password": "wrong" + itoa(int64(i))})
			r, err := http.Post(e.ts.URL+"/api/login", "application/json", bytes.NewReader(b))
			if err != nil {
				return
			}
			r.Body.Close()
			mu.Lock()
			codes[r.StatusCode]++
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	if codes[401] > 10 || codes[429] < 20 {
		t.Fatalf("30 guesses at once: %v (at most 10 may be checked)", codes)
	}
}

func TestCertGeneration(t *testing.T) {
	dir := t.TempDir()
	cfg, err := server.EnsureCert(dir, "", "")
	if err != nil || len(cfg.Certificates) != 1 {
		t.Fatalf("cert: %v", err)
	}
	if _, err := server.EnsureCert(dir, "/nonexistent.pem", "/nonexistent.key"); err == nil {
		t.Fatal("custom cert paths must be honoured (and fail when missing)")
	}
}

func TestMyList(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	os.WriteFile(filepath.Join(e.lib, "One (2001).mkv"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(e.lib, "Two (2002).mkv"), []byte("x"), 0o644)
	e.do("POST", "/api/libraries", map[string]string{"name": "M", "kind": "movie", "path": e.lib}, nil)
	items := waitItems(e, 2)
	type entry struct{ Kind, Ref string }
	var list []entry
	one := itoa(items[0].ID)
	if c := e.do("PUT", "/api/mylist", entry{"media", one}, nil); c != 200 {
		t.Fatalf("add = %d", c)
	}
	e.do("PUT", "/api/mylist", entry{"media", one}, nil)           // adding twice is harmless
	e.do("PUT", "/api/mylist", entry{"media", "999999"}, nil)      // not in any library: never listed
	e.do("PUT", "/api/mylist", entry{"show", "No Such Show"}, nil) // same
	if c := e.do("PUT", "/api/mylist", entry{"bogus", "1"}, nil); c != 400 {
		t.Fatalf("bad kind accepted: %d", c)
	}
	e.do("GET", "/api/mylist", nil, &list)
	if len(list) != 1 || list[0].Ref != one {
		t.Fatalf("list = %+v", list)
	}
	var got []struct{ ID int64 }
	e.do("GET", "/api/media?ids="+one+",junk", nil, &got)
	if len(got) != 1 || got[0].ID != items[0].ID {
		t.Fatalf("ids filter = %+v", got)
	}
	e.do("GET", "/api/media?ids=junk", nil, &got)
	if len(got) != 0 {
		t.Fatalf("ids filter with nothing valid returned %d items", len(got))
	}
	e.do("DELETE", "/api/mylist", entry{"media", one}, nil)
	list = nil
	e.do("GET", "/api/mylist", nil, &list)
	if len(list) != 0 {
		t.Fatalf("not removed: %+v", list)
	}
	// Another user's list is separate, and signed-out requests are refused.
	e.do("PUT", "/api/mylist", entry{"media", one}, nil)
	e.do("POST", "/api/users", map[string]any{"name": "kid", "password": "kidpass1"}, nil)
	e.do("POST", "/api/logout", nil, nil)
	if c := e.do("GET", "/api/mylist", nil, nil); c != 401 {
		t.Fatalf("signed-out list = %d", c)
	}
	e.do("POST", "/api/login", map[string]string{"name": "kid", "password": "kidpass1"}, nil)
	list = nil
	e.do("GET", "/api/mylist", nil, &list)
	if len(list) != 0 {
		t.Fatalf("kid sees admin's list: %+v", list)
	}
}

func TestDashboard(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	os.WriteFile(filepath.Join(e.lib, "One (2001).mkv"), []byte("x"), 0o644)
	e.do("POST", "/api/libraries", map[string]string{"name": "M", "kind": "movie", "path": e.lib}, nil)
	items := waitItems(e, 1)
	// a failed sign-in becomes an alert
	bad, _ := http.Post(e.ts.URL+"/api/login", "application/json", strings.NewReader(`{"name":"intruder","password":"nope-nope"}`))
	bad.Body.Close()
	var d struct {
		Name       string
		HTTPPort   int `json:"httpPort"`
		Alerts     []struct{ Text, Detail, Level string }
		Activity   []struct{ Text, Kind string }
		NowPlaying []struct {
			User, Title, StreamHow, App, Device string
			MediaID                             int64 `json:"mediaId"`
			Position                            float64
			Paused                              bool
		} `json:"nowPlaying"`
	}
	d.NowPlaying, d.Activity, d.Alerts = nil, nil, nil
	e.do("GET", "/api/dashboard", nil, &d)
	if d.Name == "" || d.HTTPPort == 0 {
		t.Fatalf("server details missing: %+v", d)
	}
	if len(d.Alerts) != 1 || !strings.Contains(d.Alerts[0].Text, "intruder") || !strings.Contains(d.Alerts[0].Detail, "127.0.0.1") {
		t.Fatalf("alerts: %+v", d.Alerts)
	}
	if len(d.NowPlaying) != 0 {
		t.Fatalf("nothing should be playing yet: %+v", d.NowPlaying)
	}
	id := itoa(items[0].ID)
	req := func(method, path, body string) {
		r, _ := http.NewRequest(method, e.ts.URL+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Aurora-Client", "Aurora for Android 9.9")
		r.Header.Set("X-Aurora-Device", "Test TV")
		resp, err := e.c.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	req("GET", "/api/media/"+id+"/play?vc=h264&ac=aac&ct=mp4,mkv", "")
	req("POST", "/api/media/"+id+"/progress", `{"position":42,"duration":100,"paused":true}`)
	d.NowPlaying, d.Activity, d.Alerts = nil, nil, nil
	e.do("GET", "/api/dashboard", nil, &d)
	if len(d.NowPlaying) != 1 {
		t.Fatalf("now playing: %+v", d.NowPlaying)
	}
	n := d.NowPlaying[0]
	if n.MediaID != items[0].ID || n.Position != 42 || !n.Paused || n.App != "Aurora for Android 9.9" || n.Device != "Test TV" || n.User == "" || n.StreamHow == "" {
		t.Fatalf("session: %+v", n)
	}
	req("POST", "/api/media/"+id+"/progress", `{"position":95,"duration":100,"stopped":true}`)
	d.NowPlaying, d.Activity, d.Alerts = nil, nil, nil
	e.do("GET", "/api/dashboard", nil, &d)
	if len(d.NowPlaying) != 0 {
		t.Fatalf("a stopped session must leave the dashboard: %+v", d.NowPlaying)
	}
	var started, finished bool
	for _, a := range d.Activity {
		started = started || strings.Contains(a.Text, "started playing")
		finished = finished || strings.Contains(a.Text, "finished playing")
	}
	if !started || !finished {
		t.Fatalf("activity should record the start and the finish: %+v", d.Activity)
	}
	// viewers may not read the dashboard
	anon, _ := http.Get(e.ts.URL + "/api/dashboard")
	anon.Body.Close()
	if anon.StatusCode != 401 {
		t.Fatalf("dashboard without sign-in: %d", anon.StatusCode)
	}
}

func TestManagement(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	os.WriteFile(filepath.Join(e.lib, "One (2001).mkv"), []byte("x"), 0o644)
	e.do("POST", "/api/libraries", map[string]string{"name": "M", "kind": "movie", "path": e.lib}, nil)
	items := waitItems(e, 1)

	// devices: this browser is listed and marked as the current one
	var devs []struct {
		ID      int64
		User    string
		Current bool
	}
	e.do("GET", "/api/devices", nil, &devs)
	if len(devs) != 1 || !devs[0].Current || devs[0].User != "admin" {
		t.Fatalf("devices: %+v", devs)
	}

	// API keys: shown once, work without a cookie, stop working when deleted
	var made struct{ Key string }
	if c := e.do("POST", "/api/apikeys", map[string]string{"name": "script"}, &made); c != 201 || !strings.HasPrefix(made.Key, "aur_") {
		t.Fatalf("create key: %d %q", c, made.Key)
	}
	withKey := func(k string) int {
		r, _ := http.NewRequest("GET", e.ts.URL+"/api/stats", nil)
		r.Header.Set("X-Aurora-Key", k)
		resp, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if c := withKey(made.Key); c != 200 {
		t.Fatalf("a valid key was refused: %d", c)
	}
	if c := withKey("aur_wrong"); c != 401 {
		t.Fatalf("a wrong key was accepted: %d", c)
	}
	var keys []struct {
		ID   int64
		Hint string
	}
	e.do("GET", "/api/apikeys", nil, &keys)
	if len(keys) != 1 || strings.Contains(keys[0].Hint, made.Key[10:30]) {
		t.Fatalf("the key list must not reveal keys: %+v", keys)
	}
	e.do("DELETE", "/api/apikeys/"+itoa(keys[0].ID), nil, nil)
	if c := withKey(made.Key); c != 401 {
		t.Fatalf("a deleted key still works: %d", c)
	}

	// preferences are per user
	e.do("PUT", "/api/prefs", map[string]any{"audioLang": "spa", "autoNext": false}, nil)
	var prefs map[string]any
	e.do("GET", "/api/prefs", nil, &prefs)
	if prefs["audioLang"] != "spa" || prefs["autoNext"] != false {
		t.Fatalf("prefs: %+v", prefs)
	}

	// metadata: edit a film by hand
	id := itoa(items[0].ID)
	if c := e.do("PUT", "/api/media/"+id+"/meta", map[string]any{"title": "Uno", "year": 1999, "overview": "x"}, nil); c != 200 {
		t.Fatalf("edit: %d", c)
	}
	var meta []struct {
		Title  string
		Year   int
		Manual bool
	}
	e.do("GET", "/api/metadata?kind=movie&unmatched=1", nil, &meta)
	if len(meta) != 1 || meta[0].Title != "Uno" || meta[0].Year != 1999 || !meta[0].Manual {
		t.Fatalf("metadata: %+v", meta)
	}

	// scheduled tasks: run one and see its result
	var tasks []struct {
		ID, Result string
		LastAt     int64
		OK         bool
	}
	if c := e.do("POST", "/api/tasks/cleanup/run", nil, nil); c != 202 {
		t.Fatalf("run task: %d", c)
	}
	for i := 0; i < 50; i++ {
		e.do("GET", "/api/tasks", nil, &tasks)
		done := false
		for _, x := range tasks {
			done = done || (x.ID == "cleanup" && x.LastAt > 0 && x.OK)
		}
		if done {
			break
		}
		if i == 49 {
			t.Fatalf("the task never finished: %+v", tasks)
		}
		time.Sleep(100 * time.Millisecond)
	}
	if c := e.do("POST", "/api/tasks/nope/run", nil, nil); c != 404 {
		t.Fatalf("unknown task: %d", c)
	}

	// backup: create, list, download, refuse odd names, restore stages the database
	var b struct{ Name string }
	if c := e.do("POST", "/api/backups", nil, &b); c != 201 || b.Name == "" {
		t.Fatalf("backup: %d", c)
	}
	var bl struct {
		Backups []struct {
			Name string
			Size int64
		}
	}
	e.do("GET", "/api/backups", nil, &bl)
	if len(bl.Backups) != 1 || bl.Backups[0].Size < 1000 {
		t.Fatalf("backups: %+v", bl)
	}
	resp, _ := e.c.Get(e.ts.URL + "/api/backups/" + b.Name)
	head := make([]byte, 2)
	io.ReadFull(resp.Body, head)
	resp.Body.Close()
	if string(head) != "PK" {
		t.Fatal("the backup download is not a zip")
	}
	if c := e.do("GET", "/api/backups/..%2f..%2fconfig.json", nil, nil); c != 404 {
		t.Fatalf("path escape: %d", c)
	}
	junk, _ := http.NewRequest("POST", e.ts.URL+"/api/backups/upload", strings.NewReader("not a zip"))
	jr, _ := e.c.Do(junk)
	jr.Body.Close()
	if jr.StatusCode != 400 {
		t.Fatalf("a junk upload was accepted: %d", jr.StatusCode)
	}
	if c := e.do("POST", "/api/backups/"+b.Name+"/restore", nil, nil); c != 200 {
		t.Fatalf("restore: %d", c)
	}

	// logs, database info, password reset
	var lg struct{ Lines []string }
	if c := e.do("GET", "/api/logs", nil, &lg); c != 200 {
		t.Fatalf("logs: %d", c)
	}
	var dbi struct {
		Size   int64
		Counts map[string]int
	}
	e.do("GET", "/api/database", nil, &dbi)
	if dbi.Size == 0 || dbi.Counts["Users"] != 1 {
		t.Fatalf("database: %+v", dbi)
	}
	e.do("POST", "/api/users", map[string]any{"name": "kid", "password": "secret123"}, nil)
	var users []struct {
		ID   int64
		Name string
	}
	e.do("GET", "/api/users", nil, &users)
	var kid int64
	for _, u := range users {
		if u.Name == "kid" {
			kid = u.ID
		}
	}
	if c := e.do("POST", "/api/users/"+itoa(kid)+"/password", map[string]string{"password": "newpass99"}, nil); c != 200 {
		t.Fatalf("reset: %d", c)
	}
	other := &http.Client{}
	lr, _ := other.Post(e.ts.URL+"/api/login", "application/json", strings.NewReader(`{"name":"kid","password":"newpass99"}`))
	lr.Body.Close()
	if lr.StatusCode != 200 {
		t.Fatalf("the new password does not work: %d", lr.StatusCode)
	}
}

func TestLiveTV(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	ff, _ := exec.LookPath("ffmpeg")
	clip := filepath.Join(t.TempDir(), "clip.ts")
	if ff != "" {
		if out, err := exec.Command(ff, "-v", "error", "-f", "lavfi", "-i", "testsrc=size=320x180:rate=25", "-f", "lavfi", "-i", "sine=frequency=440", "-t", "12",
			"-c:v", "libx264", "-preset", "ultrafast", "-g", "25", "-pix_fmt", "yuv420p", "-c:a", "mp2", "-f", "mpegts", clip).CombinedOutput(); err != nil {
			t.Fatalf("making the test clip: %v %s", err, out)
		}
	}
	now := time.Now().UTC()
	stamp := func(d time.Duration) string { return now.Add(d).Format("20060102150405 -0700") }
	var src *httptest.Server
	src = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/list.m3u":
			io.WriteString(w, "#EXTM3U url-tvg=\""+src.URL+"/guide.xml\"\n#EXTINF:-1 tvg-id=\"one\" tvg-logo=\""+src.URL+"/logo.png\" group-title=\"News\",Channel One\n"+src.URL+"/one.ts\n#EXTINF:-1 group-title=\"Kids\",Channel Two\n"+src.URL+"/two.ts\n")
		case "/guide.xml":
			io.WriteString(w, `<tv><channel id="one"><display-name>Channel One</display-name></channel><channel id="two-id"><display-name>Channel Two</display-name></channel>
			<programme start="`+stamp(-time.Hour)+`" stop="`+stamp(time.Hour)+`" channel="one"><title>On Now</title></programme>
			<programme start="`+stamp(time.Hour)+`" stop="`+stamp(2*time.Hour)+`" channel="one"><title>On Next</title></programme>
			<programme start="`+stamp(-time.Hour)+`" stop="`+stamp(time.Hour)+`" channel="two-id"><title>Cartoons</title></programme></tv>`)
		case "/logo.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write([]byte("\x89PNG fake"))
		case "/one.ts":
			http.ServeFile(w, r, clip)
		default:
			http.NotFound(w, r)
		}
	}))
	defer src.Close()

	if c := e.do("POST", "/api/live/sources", map[string]string{"kind": "m3u", "url": src.URL + "/missing.m3u"}, nil); c != 400 {
		t.Fatalf("a dead playlist address was accepted: %d", c)
	}
	var added struct{ Channels int }
	if c := e.do("POST", "/api/live/sources", map[string]string{"kind": "m3u", "name": "My list", "url": src.URL + "/list.m3u"}, &added); c != 201 || added.Channels != 2 {
		t.Fatalf("add source: %d %+v", c, added)
	}
	type prog struct{ Title string }
	var list struct {
		Total    int
		Channels []struct {
			ID        int64
			Name      string
			Group     string
			Logo, Fav bool
			Now, Next *prog
		}
	}
	for i := 0; ; i++ { // the guide loads in the background
		e.do("GET", "/api/live/channels", nil, &list)
		if len(list.Channels) == 2 && list.Channels[0].Now != nil && list.Channels[1].Now != nil {
			break
		}
		if i > 50 {
			t.Fatalf("guide never arrived: %+v", list)
		}
		time.Sleep(100 * time.Millisecond)
	}
	one, two := list.Channels[0], list.Channels[1]
	if one.Name != "Channel One" || one.Now.Title != "On Now" || one.Next == nil || one.Next.Title != "On Next" || !one.Logo {
		t.Fatalf("channel one: %+v", one)
	}
	if two.Now.Title != "Cartoons" {
		t.Fatalf("a channel without an id should be matched to the guide by name: %+v", two)
	}

	// favourites and filters
	e.do("PUT", "/api/live/channels/"+itoa(two.ID)+"/fav", nil, nil)
	e.do("GET", "/api/live/channels?fav=1", nil, &list)
	if list.Total != 1 || list.Channels[0].ID != two.ID || !list.Channels[0].Fav {
		t.Fatalf("favourites: %+v", list)
	}
	e.do("GET", "/api/live/channels?group=News&q=one", nil, &list)
	if list.Total != 1 || list.Channels[0].ID != one.ID {
		t.Fatalf("filter: %+v", list)
	}
	var groups struct {
		Total, Favourites int
		Groups            []struct{ Name string }
	}
	e.do("GET", "/api/live/groups", nil, &groups)
	if groups.Total != 2 || groups.Favourites != 1 || len(groups.Groups) != 2 || groups.Groups[0].Name != "News" {
		t.Fatalf("groups: %+v", groups)
	}
	if resp, _ := e.c.Get(e.ts.URL + "/api/live/channels/" + itoa(one.ID) + "/logo"); resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("logo: %d", resp.StatusCode)
	}

	// a refresh keeps channel ids, so favourites survive
	var sources []struct {
		ID       int64
		Channels int
		HasGuide bool
		URL      string
	}
	e.do("GET", "/api/live/sources", nil, &sources)
	if len(sources) != 1 || sources[0].Channels != 2 || !sources[0].HasGuide {
		t.Fatalf("sources: %+v", sources)
	}
	e.do("POST", "/api/live/sources/"+itoa(sources[0].ID)+"/refresh", nil, nil)
	time.Sleep(700 * time.Millisecond)
	e.do("GET", "/api/live/channels?fav=1", nil, &list)
	if list.Total != 1 || list.Channels[0].ID != two.ID {
		t.Fatalf("favourite lost after a refresh: %+v", list)
	}

	// viewers can watch but not manage
	e.do("POST", "/api/users", map[string]any{"name": "kid", "password": "secret123"}, nil)
	jar, _ := cookiejar.New(nil)
	kid := &http.Client{Jar: jar}
	lr, _ := kid.Post(e.ts.URL+"/api/login", "application/json", strings.NewReader(`{"name":"kid","password":"secret123"}`))
	lr.Body.Close()
	if r, _ := kid.Get(e.ts.URL + "/api/live/sources"); r.StatusCode != 403 {
		t.Fatalf("a viewer could read the sources: %d", r.StatusCode)
	}
	if r, _ := kid.Get(e.ts.URL + "/api/live/channels"); r.StatusCode != 200 {
		t.Fatalf("a viewer could not list channels: %d", r.StatusCode)
	}

	if ff != "" {
		resp, err := e.c.Get(e.ts.URL + "/api/live/channels/" + itoa(one.ID) + "/hls/index.m3u8")
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 || !strings.Contains(string(body), ".ts") {
			t.Fatalf("playlist: %d %s", resp.StatusCode, body)
		}
		var seg string
		for _, l := range strings.Split(string(body), "\n") {
			if strings.HasSuffix(strings.TrimSpace(l), ".ts") {
				seg = strings.TrimSpace(l)
			}
		}
		sr, _ := e.c.Get(e.ts.URL + "/api/live/channels/" + itoa(one.ID) + "/hls/" + seg)
		head := make([]byte, 1)
		io.ReadFull(sr.Body, head)
		sr.Body.Close()
		if sr.StatusCode != 200 || head[0] != 0x47 {
			t.Fatalf("segment %s: %d", seg, sr.StatusCode)
		}
		if r, _ := e.c.Get(e.ts.URL + "/api/live/channels/" + itoa(one.ID) + "/hls/..%2f..%2faurora.db"); r.StatusCode != 404 {
			t.Fatalf("path escape: %d", r.StatusCode)
		}
		e.do("POST", "/api/live/channels/"+itoa(one.ID)+"/stop", nil, nil)
		// a channel that sends nothing is reported, not left hanging
		if c := e.do("GET", "/api/live/channels/"+itoa(two.ID)+"/hls/index.m3u8", nil, nil); c != 502 {
			t.Fatalf("a dead channel should fail clearly: %d", c)
		}
	}

	e.do("DELETE", "/api/live/sources/"+itoa(sources[0].ID), nil, nil)
	e.do("GET", "/api/live/channels", nil, &list)
	if list.Total != 0 {
		t.Fatalf("channels left after removing the source: %+v", list)
	}
}

func TestLibraryFolders(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	second, third := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(e.lib, "One (2001).mkv"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(second, "Two (2002).mkv"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(third, "Three (2003).mkv"), []byte("x"), 0o644)
	e.do("POST", "/api/libraries", map[string]string{"name": "Movies", "kind": "movie", "path": e.lib}, nil)
	waitItems(e, 1)
	var libs []struct {
		ID    int64
		Paths []string
		Items int
	}
	e.do("GET", "/api/libraries", nil, &libs)
	if len(libs) != 1 || len(libs[0].Paths) != 1 {
		t.Fatalf("a new library should list its one folder: %+v", libs)
	}
	id := itoa(libs[0].ID)
	if c := e.do("POST", "/api/libraries/"+id+"/paths", map[string]string{"path": second}, nil); c != 201 {
		t.Fatalf("add folder: %d", c)
	}
	if c := e.do("POST", "/api/libraries/"+id+"/paths", map[string]string{"path": second}, nil); c != 400 {
		t.Fatalf("the same folder was added twice: %d", c)
	}
	sub := filepath.Join(second, "sub")
	os.Mkdir(sub, 0o755)
	if c := e.do("POST", "/api/libraries/"+id+"/paths", map[string]string{"path": sub}, nil); c != 400 {
		t.Fatalf("a folder inside an existing one was accepted: %d", c)
	}
	if c := e.do("POST", "/api/libraries/"+id+"/paths", map[string]string{"path": filepath.Join(second, "nope")}, nil); c != 400 {
		t.Fatalf("a missing folder was accepted: %d", c)
	}
	e.do("POST", "/api/libraries/"+id+"/paths", map[string]string{"path": third}, nil)
	items := waitItems(e, 3)
	var two int64
	for _, m := range items {
		if m.Title == "Two" {
			two = m.ID
		}
	}

	// a folder that goes offline keeps its films (and so their watch history)
	hidden := second + ".away"
	if err := os.Rename(second, hidden); err != nil {
		t.Fatal(err)
	}
	e.do("POST", "/api/libraries/"+id+"/scan", nil, nil)
	time.Sleep(600 * time.Millisecond)
	if got := waitItems(e, 3); len(got) != 3 {
		t.Fatalf("an unreachable folder lost its films: %+v", got)
	}
	os.Rename(hidden, second)

	// a file deleted from a reachable folder does go away
	os.Remove(filepath.Join(third, "Three (2003).mkv"))
	e.do("POST", "/api/libraries/"+id+"/scan", nil, nil)
	waitItems(e, 2)

	// removing a folder removes its films, and the last folder cannot be removed
	if c := e.do("DELETE", "/api/libraries/"+id+"/paths?path="+url.QueryEscape(second), nil, nil); c != 200 {
		t.Fatalf("remove folder: %d", c)
	}
	left := waitItems(e, 1)
	if left[0].ID == two {
		t.Fatal("the removed folder's film is still listed")
	}
	e.do("DELETE", "/api/libraries/"+id+"/paths?path="+url.QueryEscape(third), nil, nil)
	if c := e.do("DELETE", "/api/libraries/"+id+"/paths?path="+url.QueryEscape(e.lib), nil, nil); c != 400 {
		t.Fatalf("the last folder was removed: %d", c)
	}
}

func TestDVR(t *testing.T) {
	ff, _ := exec.LookPath("ffmpeg")
	if ff == "" {
		t.Skip("ffmpeg not installed")
	}
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	clip := filepath.Join(t.TempDir(), "clip.ts")
	if out, err := exec.Command(ff, "-v", "error", "-f", "lavfi", "-i", "testsrc=size=320x180:rate=25", "-f", "lavfi", "-i", "sine=frequency=440", "-t", "6",
		"-c:v", "libx264", "-preset", "ultrafast", "-g", "25", "-pix_fmt", "yuv420p", "-c:a", "mp2", "-f", "mpegts", clip).CombinedOutput(); err != nil {
		t.Fatalf("making the test clip: %v %s", err, out)
	}
	data, _ := os.ReadFile(clip)
	now := time.Now().UTC()
	stamp := func(d time.Duration) string { return now.Add(d).Format("20060102150405 -0700") }
	var src *httptest.Server
	src = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/list.m3u":
			io.WriteString(w, "#EXTM3U url-tvg=\""+src.URL+"/guide.xml\"\n#EXTINF:-1 tvg-id=\"one\",Channel One\n"+src.URL+"/one.ts\n")
		case "/guide.xml":
			io.WriteString(w, `<tv><programme start="`+stamp(-time.Hour)+`" stop="`+stamp(time.Hour)+`" channel="one"><title>On Now</title><desc>Live now.</desc></programme>
			<programme start="`+stamp(time.Hour)+`" stop="`+stamp(2*time.Hour)+`" channel="one"><title>The Show</title></programme>
			<programme start="`+stamp(5*time.Hour)+`" stop="`+stamp(6*time.Hour)+`" channel="one"><title>The Show</title></programme></tv>`)
		case "/one.ts": // an endless channel, sent at about the speed it plays
			w.Header().Set("Content-Type", "video/mp2t")
			step := len(data) / 60
			for {
				for i := 0; i+step <= len(data); i += step {
					if _, err := w.Write(data[i : i+step]); err != nil {
						return
					}
					w.(http.Flusher).Flush()
					select {
					case <-r.Context().Done():
						return
					case <-time.After(100 * time.Millisecond):
					}
				}
			}
		}
	}))
	defer src.Close()
	e.do("POST", "/api/live/sources", map[string]string{"kind": "m3u", "url": src.URL + "/list.m3u"}, nil)
	type prog struct {
		Title       string
		Start, Stop int64
		Rec         string
		RecID       int64
	}
	var grid struct {
		CanRecord bool
		Channels  []struct {
			ID       int64
			Name     string
			Programs []prog
		}
	}
	for i := 0; ; i++ {
		e.do("GET", "/api/live/guide?hours=8", nil, &grid)
		if len(grid.Channels) == 1 && len(grid.Channels[0].Programs) == 3 {
			break
		}
		if i > 50 {
			t.Fatalf("guide grid: %+v", grid)
		}
		time.Sleep(100 * time.Millisecond)
	}
	ch, progs := grid.Channels[0].ID, grid.Channels[0].Programs
	if !grid.CanRecord || progs[0].Title != "On Now" || progs[1].Title != "The Show" {
		t.Fatalf("grid: %+v", grid)
	}

	// record every episode of a show: both showings are scheduled
	if c := e.do("POST", "/api/live/recordings", map[string]any{"channelId": ch, "start": progs[1].Start, "stop": progs[1].Stop, "title": "The Show", "series": true}, nil); c != 201 {
		t.Fatalf("schedule series: %d", c)
	}
	type rec struct {
		ID, MediaID, Size int64
		Title, Status     string
		Series            bool
	}
	var list struct {
		Recordings []rec
		Rules      []struct{ ID int64 }
	}
	e.do("GET", "/api/live/recordings", nil, &list)
	if len(list.Recordings) != 2 || len(list.Rules) != 1 || !list.Recordings[0].Series || list.Recordings[0].Status != "scheduled" {
		t.Fatalf("series: %+v", list)
	}
	e.do("GET", "/api/live/guide?hours=8", nil, &grid)
	if grid.Channels[0].Programs[1].Rec != "scheduled" || grid.Channels[0].Programs[0].Rec != "" {
		t.Fatalf("the guide should mark what will be recorded: %+v", grid.Channels[0].Programs)
	}
	e.do("DELETE", "/api/live/rules/"+itoa(list.Rules[0].ID), nil, nil)
	e.do("GET", "/api/live/recordings", nil, &list)
	if len(list.Recordings) != 0 || len(list.Rules) != 0 {
		t.Fatalf("removing the rule should cancel its episodes: %+v", list)
	}
	if c := e.do("POST", "/api/live/recordings", map[string]any{"channelId": ch, "start": now.Add(-3 * time.Hour).Unix(), "stop": now.Add(-2 * time.Hour).Unix(), "title": "Old"}, nil); c != 400 {
		t.Fatalf("a programme that is over was accepted: %d", c)
	}

	// viewers cannot record unless the administrator allows it
	e.do("POST", "/api/users", map[string]any{"name": "kid", "password": "secret123"}, nil)
	jar, _ := cookiejar.New(nil)
	kid := &http.Client{Jar: jar}
	lr, _ := kid.Post(e.ts.URL+"/api/login", "application/json", strings.NewReader(`{"name":"kid","password":"secret123"}`))
	lr.Body.Close()
	body := fmt.Sprintf(`{"channelId":%d,"minutes":30,"title":"Kid"}`, ch)
	if r, _ := kid.Post(e.ts.URL+"/api/live/recordings", "application/json", strings.NewReader(body)); r.StatusCode != 403 {
		t.Fatalf("a viewer could record: %d", r.StatusCode)
	}

	// record what is on now, stop it early, and play the result
	folder := t.TempDir()
	if c := e.do("PUT", "/api/live/dvr", map[string]any{"folder": folder, "before": 0, "after": 0}, nil); c != 200 {
		t.Fatalf("dvr settings: %d", c)
	}
	var made struct{ ID int64 }
	if c := e.do("POST", "/api/live/recordings", map[string]any{"channelId": ch, "start": progs[0].Start, "stop": progs[0].Stop, "title": "On Now: Part 1/2", "desc": "Live now."}, &made); c != 201 {
		t.Fatalf("record now: %d", c)
	}
	find := func() rec {
		e.do("GET", "/api/live/recordings", nil, &list)
		for _, x := range list.Recordings {
			if x.ID == made.ID {
				return x
			}
		}
		t.Fatalf("recording %d is gone: %+v", made.ID, list)
		return rec{}
	}
	for i := 0; ; i++ {
		if x := find(); x.Status == "recording" && x.Size > 100000 {
			break
		} else if x.Status == "failed" || i > 150 {
			t.Fatalf("the recording never got going: %+v", x)
		}
		time.Sleep(100 * time.Millisecond)
	}
	var stopped struct{ Result string }
	e.do("DELETE", "/api/live/recordings/"+itoa(made.ID), nil, &stopped)
	if stopped.Result != "stopped" {
		t.Fatalf("stopping a running recording: %+v", stopped)
	}
	var done rec
	for i := 0; ; i++ {
		if done = find(); done.Status == "done" {
			break
		} else if i > 100 {
			t.Fatalf("the stopped recording was not kept: %+v", done)
		}
		time.Sleep(100 * time.Millisecond)
	}
	files, _ := os.ReadDir(folder)
	if len(files) != 1 || !strings.HasPrefix(files[0].Name(), "On Now Part 1 2 - ") || !strings.HasSuffix(files[0].Name(), "Channel One.ts") {
		t.Fatalf("recording file: %v", files)
	}
	var m struct {
		Kind, Title string
		Duration    float64
	}
	if c := e.do("GET", "/api/media/"+itoa(done.MediaID), nil, &m); c != 200 || m.Kind != "recording" || m.Duration < 1 {
		t.Fatalf("the recording is not playable as an item: %d %+v", c, m)
	}
	var play struct{ Mode, URL string }
	if c := e.do("GET", "/api/media/"+itoa(done.MediaID)+"/play?vc=h264&ac=aac&ct=mp4", nil, &play); c != 200 || play.URL == "" {
		t.Fatalf("play info: %d %+v", c, play)
	}
	// it stays out of the libraries and the film list
	var libs []struct{ Name string }
	e.do("GET", "/api/libraries", nil, &libs)
	var movies []struct{ ID int64 }
	e.do("GET", "/api/media?kind=movie", nil, &movies)
	if len(libs) != 0 || len(movies) != 0 {
		t.Fatalf("recordings leaked into the libraries: %+v %+v", libs, movies)
	}
	// deleting it removes the file too
	e.do("DELETE", "/api/live/recordings/"+itoa(made.ID), nil, &stopped)
	files, _ = os.ReadDir(folder)
	if stopped.Result != "deleted" || len(files) != 0 {
		t.Fatalf("delete: %+v, files left: %v", stopped, files)
	}
	if c := e.do("GET", "/api/media/"+itoa(done.MediaID), nil, nil); c != 404 {
		t.Fatalf("the deleted recording is still an item: %d", c)
	}
}

func TestTaskSchedules(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	type task struct {
		ID       string
		Schedule struct {
			Mode    string
			Minutes int
		}
		NextAt int64
	}
	find := func(id string) task {
		var list []task
		e.do("GET", "/api/tasks", nil, &list)
		for _, x := range list {
			if x.ID == id {
				return x
			}
		}
		t.Fatalf("no task %s in %+v", id, list)
		return task{}
	}
	if s := find("scan").Schedule; s.Mode != "interval" || s.Minutes != 60 {
		t.Fatalf("libraries should be scanned every hour unless changed: %+v", s)
	}
	if s := find("backup").Schedule; s.Mode != "interval" || s.Minutes != 24*60 {
		t.Fatalf("backup default: %+v", s)
	}
	if s := find("posters"); s.Schedule.Mode != "off" || s.NextAt != 0 {
		t.Fatalf("posters default: %+v", s)
	}
	if c := e.do("PUT", "/api/tasks/scan/schedule", map[string]any{"mode": "interval", "minutes": 15}, nil); c != 200 {
		t.Fatalf("set scan to every 15 minutes: %d", c)
	}
	if s := find("scan").Schedule; s.Minutes != 15 {
		t.Fatalf("scan schedule not saved: %+v", s)
	}
	if c := e.do("PUT", "/api/tasks/backup/schedule", map[string]any{"mode": "daily", "at": "03:30"}, nil); c != 200 {
		t.Fatalf("daily backup: %d", c)
	}
	b := find("backup")
	next := time.Unix(b.NextAt, 0)
	if b.Schedule.Mode != "daily" || next.Hour() != 3 || next.Minute() != 30 || !next.After(time.Now()) {
		t.Fatalf("daily backup: %+v next %v", b, next)
	}
	e.do("PUT", "/api/tasks/scan/schedule", map[string]any{"mode": "off"}, nil)
	if s := find("scan"); s.Schedule.Mode != "off" || s.NextAt != 0 {
		t.Fatalf("scan switched off: %+v", s)
	}
	if c := e.do("PUT", "/api/tasks/scan/schedule", map[string]any{"mode": "interval", "minutes": 1}, nil); c != 400 {
		t.Fatalf("every minute was accepted: %d", c)
	}
	if c := e.do("PUT", "/api/tasks/nothing/schedule", map[string]any{"mode": "off"}, nil); c != 404 {
		t.Fatalf("unknown task: %d", c)
	}
}

func TestPasswordChangeSignsOutOtherDevices(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	jar, _ := cookiejar.New(nil)
	other := &env{t, e.db, e.tm, e.ts, &http.Client{Jar: jar}, e.lib}
	if c := other.do("POST", "/api/login", map[string]string{"name": "admin", "password": "secret123"}, nil); c != 200 {
		t.Fatalf("second device sign-in = %d", c)
	}
	if c := e.do("POST", "/api/me/password", map[string]string{"old": "wrong", "new": "newsecret1"}, nil); c != 403 {
		t.Fatalf("wrong current password = %d", c)
	}
	if c := e.do("POST", "/api/me/password", map[string]string{"old": "secret123", "new": "newsecret1"}, nil); c != 200 {
		t.Fatalf("change = %d", c)
	}
	if c := e.do("GET", "/api/me", nil, nil); c != 200 {
		t.Fatalf("the device that changed it was signed out: %d", c)
	}
	if c := other.do("GET", "/api/me", nil, nil); c != 401 {
		t.Fatalf("the other device is still signed in: %d", c)
	}
}

// A sign-in that is in use renews itself, so a TV in daily use is never signed out; a fresh one
// is left alone (no new cookie on every request).
func TestSessionRenews(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	resp, err := e.c.Get(e.ts.URL + "/api/me")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("me: %v %v", err, resp)
	}
	resp.Body.Close()
	if len(resp.Cookies()) != 0 {
		t.Fatalf("a fresh sign-in must not be renewed on every request: %v", resp.Cookies())
	}
	soon := time.Now().Add(48 * time.Hour).Unix()
	e.db.Exec(`UPDATE sessions SET expires=?`, soon)
	resp, _ = e.c.Get(e.ts.URL + "/api/me")
	resp.Body.Close()
	if resp.StatusCode != 200 || len(resp.Cookies()) != 1 || resp.Cookies()[0].Name != "aurora_session" {
		t.Fatalf("an old sign-in in use must get a renewed cookie: %d %v", resp.StatusCode, resp.Cookies())
	}
	var exp int64
	e.db.QueryRow(`SELECT expires FROM sessions`).Scan(&exp)
	if time.Until(time.Unix(exp, 0)) < 29*24*time.Hour {
		t.Fatalf("expiry not renewed: %v", time.Unix(exp, 0))
	}
}

// The copy of the interface that older TV browsers get must be made from today's app.js.
func TestLegacyApp(t *testing.T) {
	if err := look.CheckLegacy("web/app.js", "web/app.legacy.js"); err != nil {
		t.Fatal(err)
	}
	if err := look.CheckCompat("../look/compat.js", "web/app.js"); err != nil {
		t.Fatal(err)
	}
}

// A key handler written "el.onkeydown = e => e.key === 'Enter' && go()" returns false for every
// other key, and a handler that returns false cancels the key: nothing can be typed in the box
// (the sign-in page had this). Handlers must use braces.
func TestKeyHandlersLetTyping(t *testing.T) {
	bad := regexp.MustCompile(`\.on(keydown|keypress)\s*=\s*\(?\w*\)?\s*=>\s*[^{\s]`)
	for _, f := range []string{"web/app.js", "../look/requests.js", "../requests/web/shell.js"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			if bad.MatchString(line) {
				t.Errorf("%s:%d: a key handler without braces blocks typing: %s", f, i+1, strings.TrimSpace(line))
			}
		}
	}
}

// The page carries the running version (the opening animation plays once after each update),
// and the animation's script is one that older TV browsers can read.
func TestIndexAndIntro(t *testing.T) {
	e := setup(t)
	resp, err := e.c.Get(e.ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Content-Type"), "text/html") ||
		!strings.Contains(string(b), `<html lang="en" data-version="`+version.Current+`"`) || !strings.Contains(string(b), `<script src="intro.js"></script>`) {
		t.Fatalf("index: %d %q %.200s", resp.StatusCode, resp.Header.Get("Content-Type"), b)
	}
	js, err := os.ReadFile("web/intro.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, re := range []string{"=>", "`", `\bconst\s`, `\blet\s`, `\?\.`, `\?\?`, `\bclass\s+\w`, `\basync\s`, `\.\.\.\w`} {
		if loc := regexp.MustCompile(re).FindIndex(js); loc != nil {
			t.Fatalf("intro.js uses %q, which older TV browsers cannot read", js[loc[0]:loc[1]])
		}
	}
}

// The Android app plays its own copy of the opening animation: it must be the server's as it is now
// (scripts/app-intro.py makes it).
func TestAppIntroCopy(t *testing.T) {
	js, _ := os.ReadFile("web/intro.js")
	appJS, err := os.ReadFile("../../android/app/src/main/assets/intro.js")
	if err != nil || !bytes.Equal(bytes.ReplaceAll(js, []byte("\r\n"), []byte("\n")), bytes.ReplaceAll(appJS, []byte("\r\n"), []byte("\n"))) {
		t.Fatal("the app's intro.js differs from web/intro.js: run python3 scripts/app-intro.py")
	}
	css, _ := os.ReadFile("../look/style.css")
	page, _ := os.ReadFile("web/index.html")
	html, err := os.ReadFile("../../android/app/src/main/assets/intro.html")
	if err != nil {
		t.Fatal(err)
	}
	s := string(css)
	a := strings.Index(s, "/* ---------- the opening animation")
	z := strings.Index(s, "/* ---------- end of the opening animation ---------- */")
	m := regexp.MustCompile(`<div id="splash".*`).Find(page)
	if a < 0 || z < a || m == nil || !strings.Contains(string(html), s[a:z]) || !strings.Contains(string(html), strings.TrimSpace(string(m))) {
		t.Fatal("the app's intro.html is not the server's opening animation as it is now: run python3 scripts/app-intro.py")
	}
}

// The Android app shows its own copy of Aurora's screens (scripts/app-ui.py makes it): it must be
// the interface as it is now.
func TestAppScreensCopy(t *testing.T) {
	b, err := os.ReadFile("../../android/app/src/main/assets/ui/screens.json")
	if err != nil {
		t.Fatal(err)
	}
	var list struct {
		NeedsServer string
		Files       []string
	}
	if err := json.Unmarshal(b, &list); err != nil || len(list.Files) < 10 || list.NeedsServer == "" {
		t.Fatalf("screens.json: %v %+v", err, list)
	}
	norm := func(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }
	for _, f := range list.Files {
		src := "web" + f
		if strings.HasPrefix(f, "/fonts/") || f == "/style.css" || f == "/compat.js" || f == "/art.js" || strings.HasPrefix(f, "/requests") {
			src = "../look" + f
		}
		want, err := os.ReadFile(src)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if f == "/index.html" {
			want = bytes.Replace(want, []byte(`<html lang="en">`), []byte(`<html lang="en" data-screens="app">`), 1)
		}
		got, err := os.ReadFile("../../android/app/src/main/assets/ui" + f)
		if err != nil || !bytes.Equal(norm(got), norm(want)) {
			t.Fatalf("the app's copy of %s is not the interface as it is now: run scripts/legacy-js.sh and python3 scripts/app-ui.py", f)
		}
	}
	// every file the page needs is in the app's copy
	for _, f := range []string{"/index.html", "/app.js", "/app.legacy.js", "/style.css", "/compat.js", "/intro.js", "/hls.min.js", "/requests.js", "/art.js"} {
		if !slices.Contains(list.Files, f) {
			t.Fatalf("the app's copy has no %s", f)
		}
	}
}

// More free TV: on, with every app, until the administrator chooses otherwise; everyone signed in
// reads it, only an administrator changes it.
func TestFreeTV(t *testing.T) {
	e := setup(t)
	if c := e.do("GET", "/api/freetv", nil, nil); c != 401 {
		t.Fatalf("signed out: %d", c)
	}
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	var f struct {
		On   bool
		Hide []string
	}
	if c := e.do("GET", "/api/freetv", nil, &f); c != 200 || !f.On || len(f.Hide) != 0 {
		t.Fatalf("default: %d %+v", c, f)
	}
	if c := e.do("PUT", "/api/freetv", map[string]any{"on": false, "hide": []string{"nasa", "redbull"}}, &f); c != 200 || f.On || len(f.Hide) != 2 {
		t.Fatalf("save: %d %+v", c, f)
	}
	if c := e.do("PUT", "/api/freetv", map[string]any{"on": true, "hide": []string{"<script>"}}, nil); c != 400 {
		t.Fatalf("a bad app id was accepted: %d", c)
	}
	e.do("GET", "/api/freetv", nil, &f)
	if f.On || len(f.Hide) != 2 || f.Hide[0] != "nasa" {
		t.Fatalf("kept: %+v", f)
	}
	e.do("POST", "/api/users", map[string]any{"name": "kid", "password": "kidpass1"}, nil)
	e.do("POST", "/api/logout", nil, nil)
	e.do("POST", "/api/login", map[string]string{"name": "kid", "password": "kidpass1"}, nil)
	if c := e.do("GET", "/api/freetv", nil, &f); c != 200 || f.On {
		t.Fatalf("a viewer reads it: %d %+v", c, f)
	}
	if c := e.do("PUT", "/api/freetv", map[string]any{"on": true}, nil); c != 403 {
		t.Fatalf("a viewer changed it: %d", c)
	}
}

// Other websites cannot use Aurora through someone's browser, set it up through a name of their
// own pointed at it, or read files through links planted in a media folder.
func TestWebsiteGuards(t *testing.T) {
	e := setup(t)
	send := func(method, path, body string, h map[string]string) int {
		req, _ := http.NewRequest(method, e.ts.URL+path, strings.NewReader(body))
		for k, v := range h {
			if k == "Host" {
				req.Host = v
			} else {
				req.Header.Set(k, v)
			}
		}
		resp, err := e.c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	setupBody := `{"name":"admin","password":"secret123"}`
	if c := send("POST", "/api/setup", setupBody, map[string]string{"Host": "rebind.attacker.example"}); c != 403 {
		t.Fatalf("setup through another name: %d", c)
	}
	if c := send("POST", "/api/setup", setupBody, map[string]string{"Origin": "https://evil.example", "Content-Type": "text/plain"}); c != 403 {
		t.Fatalf("setup from another website: %d", c)
	}
	var st map[string]any
	e.do("GET", "/api/status", nil, &st)
	if _, ok := st["castTargets"]; ok {
		t.Fatalf("the public status shows the home network's addresses: %v", st)
	}
	if c := send("POST", "/api/setup", setupBody, map[string]string{"Sec-Fetch-Site": "same-origin"}); c != 200 {
		t.Fatalf("setup from Aurora's own page: %d", c)
	}
	e.do("GET", "/api/status", nil, &st)
	if _, ok := st["castTargets"]; !ok {
		t.Fatalf("signed in, the status has no addresses: %v", st)
	}
	if c := send("POST", "/api/users", `{"name":"x","password":"secret123"}`, map[string]string{"Sec-Fetch-Site": "cross-site"}); c != 403 {
		t.Fatalf("a cross-site change was accepted: %d", c)
	}
	if c := send("POST", "/api/users", `{"name":"x","password":"`+strings.Repeat("p", 80)+`"}`, nil); c != 400 {
		t.Fatalf("a password longer than bcrypt can take: %d", c)
	}

	// a link named like a film that leads to the settings file is not listed
	real := filepath.Join(t.TempDir(), "Elsewhere (2003).mkv")
	os.WriteFile(real, []byte("x"), 0o644)
	os.WriteFile(filepath.Join(e.lib, "Plain (2001).mkv"), []byte("x"), 0o644)
	secret := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(secret, []byte(`{"secret":true}`), 0o644)
	if err := os.Symlink(secret, filepath.Join(e.lib, "Sneaky (2002).mkv")); err != nil {
		t.Skip("no symbolic links here:", err)
	}
	os.Symlink(real, filepath.Join(e.lib, "Linked (2003).mkv")) // a film on another drive still works
	e.do("POST", "/api/libraries", map[string]string{"name": "M", "kind": "movie", "path": e.lib}, nil)
	items := waitItems(e, 2)
	time.Sleep(500 * time.Millisecond)
	var list []struct{ Title string }
	e.do("GET", "/api/media?kind=movie&limit=50", nil, &list)
	for _, m := range list {
		if strings.Contains(m.Title, "Sneaky") {
			t.Fatalf("a link to a non-media file was listed: %+v", list)
		}
	}
	if len(list) != 2 || len(items) < 2 {
		t.Fatalf("want the plain and the linked film: %+v", list)
	}
}
