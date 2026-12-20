package livetv

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const sampleM3U = "\ufeff#EXTM3U url-tvg=\"http://guide.example/epg.xml.gz\"\r\n" +
	"#EXTINF:-1 tvg-id=\"news.one\" tvg-name=\"News One HD\" tvg-logo=\"http://logo.example/n1.png\" group-title=\"News\" tvg-chno=\"101\",News One, HD\r\n" +
	"http://tv.example/live/u/p/1.ts\r\n" +
	"#EXTINF:-1,Plain Channel\n" +
	"#EXTGRP:Local\n" +
	"#EXTVLCOPT:http-user-agent=x\n" +
	"http://tv.example/plain.m3u8\n" +
	"#EXTINF:-1 group-title=\"Movies\",Some Film (2020)\n" +
	"http://tv.example/movie/u/p/55.mkv\n" +
	"#EXTINF:-1,News One again\n" +
	"http://tv.example/live/u/p/1.ts\n" +
	"http://tv.example/bare.ts\n"

func TestParseM3U(t *testing.T) {
	ch, epg, err := ParseM3U(strings.NewReader(sampleM3U))
	if err != nil {
		t.Fatal(err)
	}
	if epg != "http://guide.example/epg.xml.gz" {
		t.Errorf("guide address: %q", epg)
	}
	if len(ch) != 3 {
		t.Fatalf("want 3 channels (film and duplicate left out), got %d: %+v", len(ch), ch)
	}
	a := ch[0]
	if a.Name != "News One, HD" || a.TvgID != "news.one" || a.Group != "News" || a.Number != "101" || a.Logo == "" || a.URL != "http://tv.example/live/u/p/1.ts" {
		t.Errorf("first channel: %+v", a)
	}
	if ch[1].Name != "Plain Channel" || ch[1].Group != "Local" {
		t.Errorf("second channel: %+v", ch[1])
	}
	if ch[2].Name == "" || ch[2].Key == ch[1].Key {
		t.Errorf("bare address: %+v", ch[2])
	}
	if _, _, err := ParseM3U(strings.NewReader("<html>Not found</html>")); err == nil {
		t.Error("a web page was accepted as a playlist")
	}
}

func TestXtream(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/player_api.php" {
			http.NotFound(w, r)
			return
		}
		if q.Get("username") != "sam" || q.Get("password") != "p@ss" {
			fmt.Fprint(w, `{"user_info":{"auth":0}}`)
			return
		}
		switch q.Get("action") {
		case "":
			fmt.Fprint(w, `{"user_info":{"auth":1,"status":"Active"}}`)
		case "get_live_categories":
			fmt.Fprint(w, `[{"category_id":"7","category_name":"Sports"}]`)
		case "get_live_streams":
			fmt.Fprint(w, `[{"num":1,"name":"Sport 1","stream_id":4401,"stream_icon":"http://i/1.png","epg_channel_id":"sport1.uk","category_id":"7"},
			{"num":"2","name":"Sport 2","stream_id":"4402","stream_icon":null,"epg_channel_id":null,"category_id":7}]`)
		}
	}))
	defer ts.Close()
	ch, epg, err := Fetch(context.Background(), Source{Kind: "xtream", URL: ts.URL + "/some/path", Username: "sam", Password: "p@ss"})
	if err != nil {
		t.Fatal(err)
	}
	if len(ch) != 2 || ch[0].Group != "Sports" || ch[1].Group != "Sports" || ch[0].TvgID != "sport1.uk" || ch[1].Number != "2" {
		t.Fatalf("channels: %+v", ch)
	}
	if ch[0].URL != ts.URL+"/live/sam/p@ss/4401.ts" {
		t.Errorf("stream address: %s", ch[0].URL)
	}
	if !strings.HasPrefix(epg, ts.URL+"/xmltv.php?username=sam") {
		t.Errorf("guide address: %s", epg)
	}
	if _, _, err := Fetch(context.Background(), Source{Kind: "xtream", URL: ts.URL, Username: "sam", Password: "wrong"}); err == nil || !strings.Contains(err.Error(), "username and password") {
		t.Errorf("a wrong password should be explained, got %v", err)
	}
}

func TestHDHomeRun(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"GuideNumber":"5.1","GuideName":"WXYZ-HD","HD":1,"URL":"http://10.0.0.9:5004/auto/v5.1"},
		{"GuideNumber":"9.2","GuideName":"Locked","DRM":1,"URL":"http://10.0.0.9:5004/auto/v9.2"}]`)
	}))
	defer ts.Close()
	ch, _, err := Fetch(context.Background(), Source{Kind: "hdhr", URL: strings.TrimPrefix(ts.URL, "http://")})
	if err != nil {
		t.Fatal(err)
	}
	if len(ch) != 1 || ch[0].Number != "5.1" || ch[0].Name != "WXYZ-HD" || ch[0].Key != "h5.1" {
		t.Fatalf("channels: %+v", ch)
	}
}

func TestDiscoverPacket(t *testing.T) {
	p := discoverPacket()
	if len(p) != 20 || p[1] != 0x02 || p[3] != 12 {
		t.Fatalf("request packet: % x", p)
	}
	url := "http://192.168.1.50:80"
	reply := []byte{0x00, 0x03, 0x00, byte(6 + 2 + len(url)), 0x02, 0x04, 1, 2, 3, 4, 0x2a, byte(len(url))}
	reply = append(append(reply, url...), 0, 0, 0, 0)
	if got := parseDiscover(reply); got != url {
		t.Errorf("reply address: %q", got)
	}
	if parseDiscover([]byte{0, 3, 0, 200, 1}) != "" {
		t.Error("a cut-off reply must be ignored")
	}
}

func TestParseGuide(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	xml := `<?xml version="1.0" encoding="ISO-8859-1"?><tv>
	<channel id="news.one"><display-name>News One</display-name><display-name>News One HD</display-name></channel>
	<programme start="20261215113000 +0000" stop="20261215123000 +0000" channel="news.one"><title lang="en">Midday News</title><desc>Headlines &amp; weather.</desc></programme>
	<programme start="20261215143000 +0200" stop="20261215150000 +0200" channel="news.one"><title>Later</title></programme>
	<programme start="20261210100000 +0000" stop="20261210110000 +0000" channel="news.one"><title>Long ago</title></programme>
	<programme start="20261225100000 +0000" stop="20261225110000 +0000" channel="news.one"><title>Too far ahead</title></programme>
	</tv>`
	var zipped bytes.Buffer
	zw := gzip.NewWriter(&zipped)
	zw.Write([]byte(xml))
	zw.Close()
	for name, in := range map[string][]byte{"plain": []byte(xml), "gzip": zipped.Bytes()} {
		g, err := ParseGuide(bytes.NewReader(in), now.Add(-2*time.Hour), now.Add(48*time.Hour))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(g.Programs) != 2 {
			t.Fatalf("%s: want 2 programmes in range, got %+v", name, g.Programs)
		}
		p := g.Programs[0]
		if p.Title != "Midday News" || p.Desc != "Headlines & weather." || p.Start != now.Add(-30*time.Minute).Unix() {
			t.Errorf("%s: first programme: %+v", name, p)
		}
		if g.Programs[1].Start != now.Add(30*time.Minute).Unix() {
			t.Errorf("%s: time zone not applied: %+v", name, g.Programs[1])
		}
		if g.Names["news one hd"] != "news.one" {
			t.Errorf("%s: names: %+v", name, g.Names)
		}
	}
	if _, err := ParseGuide(strings.NewReader("<html><body>404</body></html>"), now, now.Add(time.Hour)); err == nil {
		t.Error("a web page was accepted as a guide")
	}
}

func TestArgs(t *testing.T) {
	a, mode := Args("http://x/1.ts", "/tmp/d", Layout{OK: true, HasVideo: true, Video: "h264"}, "")
	if s := strings.Join(a, " "); mode != "copy" || !strings.Contains(s, "-c:v copy") || !strings.Contains(s, "-reconnect 1") {
		t.Errorf("h264 should be passed through: %s", s)
	}
	a, mode = Args("http://x/1.ts", "/tmp/d", Layout{OK: true, HasVideo: true, Video: "mpeg2video", Interlaced: true}, "h264_nvenc")
	if s := strings.Join(a, " "); mode != "convert" || !strings.Contains(s, "h264_nvenc") || !strings.Contains(s, "yadif") {
		t.Errorf("antenna video should be converted: %s", s)
	}
	a, mode = Args("/file.ts", "/tmp/d", Layout{OK: true}, "")
	if s := strings.Join(a, " "); mode != "audio" || !strings.Contains(s, "-vn") || strings.Contains(s, "-reconnect") {
		t.Errorf("radio: %s", s)
	}
	if _, mode = Args("http://x", "/tmp/d", Layout{}, ""); mode != "convert" {
		t.Error("an unknown stream should be converted, to be safe")
	}
}

func TestXMLTVTimeLayouts(t *testing.T) {
	want := time.Date(2026, 3, 4, 20, 30, 0, 0, time.UTC).Unix()
	for _, s := range []string{"20260304203000 +0000", "20260304203000+0000", "20260304203000 +00:00", "20260304213000+01:00",
		"20260304203000", "202603042030 +0000", "202603042030+0000", "202603042030", " 20260304153000 -0500 "} {
		if got := xmltvTime(s); got != want {
			t.Errorf("xmltvTime(%q) = %d, want %d", s, got, want)
		}
	}
	if xmltvTime("not a time") != 0 {
		t.Error("garbage should give 0")
	}
}
