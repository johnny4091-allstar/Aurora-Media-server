package probe

import "testing"

func set(v ...string) map[string]bool {
	m := map[string]bool{}
	for _, s := range v {
		m[s] = true
	}
	return m
}

func TestPlayableBy(t *testing.T) {
	browser := Caps{Video: set("h264", "vp9", "av1"), Audio: set("aac", "mp3", "opus", "flac", "pcm"), Container: set("mp4", "webm", "mkv", "wav", "mp3")}
	app := Caps{Video: set("h264", "hevc", "vp9", "av1", "mpeg4"), Audio: set("aac", "ac3", "eac3", "dts", "truehd", "flac", "opus", "pcm", "alac"),
		Container: set("mp4", "mkv", "webm", "ts", "avi"), Native: true}
	a := func(c ...string) []Stream {
		var s []Stream
		for _, x := range c {
			s = append(s, Stream{Codec: x})
		}
		return s
	}
	cases := []struct {
		name         string
		in           Info
		audio        int
		browser, app bool
	}{
		{"h264+aac mp4", Info{Container: "mov,mp4,m4a,3gp,3g2,mj2", VCodec: "h264", PixFmt: "yuv420p", Audio: a("aac")}, 0, true, true},
		{"hevc+truehd mkv", Info{Container: "matroska,webm", VCodec: "hevc", PixFmt: "yuv420p10le", Audio: a("truehd")}, 0, false, true},
		{"h264+dts mkv", Info{Container: "matroska,webm", VCodec: "h264", PixFmt: "yuv420p", Audio: a("dts")}, 0, false, true},
		{"h264+aac mkv", Info{Container: "matroska,webm", VCodec: "h264", PixFmt: "yuv420p", Audio: a("aac")}, 0, true, true},
		{"second audio track", Info{Container: "matroska,webm", VCodec: "h264", Audio: a("aac", "ac3")}, 1, false, true},
		{"10-bit h264", Info{Container: "matroska,webm", VCodec: "h264", PixFmt: "yuv420p10le", Audio: a("aac")}, 0, false, false},
		{"vc1 in mkv", Info{Container: "matroska,webm", VCodec: "vc1", Audio: a("ac3")}, 0, false, false},
		{"wmv file", Info{Container: "asf", VCodec: "wmv3", Audio: a("wmav2")}, 0, false, false},
		{"vp9+opus webm", Info{Container: "matroska,webm", VCodec: "vp9", Audio: a("opus")}, 0, true, true},
		{"pcm inside mkv", Info{Container: "matroska,webm", VCodec: "h264", Audio: a("pcm_s16le")}, 0, false, true},
		{"wav music", Info{Container: "wav", Audio: a("pcm_s16le")}, 0, true, false},
		{"alac music", Info{Container: "mov,mp4,m4a,3gp,3g2,mj2", Audio: a("alac")}, 0, false, true},
		{"mpeg2 ts", Info{Container: "mpegts", VCodec: "mpeg2video", Audio: a("ac3")}, 0, false, false},
	}
	for _, c := range cases {
		if got := c.in.PlayableBy(browser, c.audio); got != c.browser {
			t.Errorf("%s: browser direct = %v, want %v", c.name, got, c.browser)
		}
		if got := c.in.PlayableBy(app, c.audio); got != c.app {
			t.Errorf("%s: app direct = %v, want %v", c.name, got, c.app)
		}
	}
	if f := (&Info{Container: "matroska,webm", VCodec: "vp9", Audio: a("opus")}).Family(); f != "webm" {
		t.Errorf("family = %q", f)
	}
	hevc := Info{Container: "matroska,webm", VCodec: "hevc", Audio: a("truehd", "ac3")}
	if v, au := hevc.CopyFor(browser, 0); v || au {
		t.Errorf("a browser without HEVC must get converted video")
	}
	if v, au := hevc.CopyFor(app, 1); !v || !au {
		t.Errorf("the app should get HEVC and AC3 passed through, got %v %v", v, au)
	}
	if VideoName("mpeg2video") != "mpeg2" || AudioName("dca") != "dts" || AudioName("pcm_s24le") != "pcm" || AudioName("wmav2") != "wma" {
		t.Error("codec names")
	}
}
