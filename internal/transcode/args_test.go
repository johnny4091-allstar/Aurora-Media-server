package transcode

import (
	"strings"
	"testing"
)

func TestVideoArgs(t *testing.T) {
	join := func(a []string) string { return strings.Join(a, " ") }
	cases := []struct {
		enc, filter, want string
	}{
		{"", "", "-c:v libx264 -preset veryfast -pix_fmt yuv420p"},
		{"h264_nvenc", "yadif=0:-1:1", "-vf yadif=0:-1:1 -c:v h264_nvenc -pix_fmt yuv420p -b:v 6M"},
		{"h264_vaapi", "", "-vf format=nv12,hwupload -vaapi_device /dev/dri/renderD128 -c:v h264_vaapi -b:v 6M"},
		{"h264_vaapi", "yadif=0:-1:1", "-vf yadif=0:-1:1,format=nv12,hwupload -vaapi_device /dev/dri/renderD128 -c:v h264_vaapi -b:v 6M"},
	}
	for _, c := range cases {
		if got := join(VideoArgs(c.enc, c.filter)); got != c.want {
			t.Errorf("VideoArgs(%q, %q) = %q, want %q", c.enc, c.filter, got, c.want)
		}
	}
	// Burned-in subtitles come from a filter graph, which hands the frames over itself.
	a := join(BuildArgs("in.mkv", "out", Options{BurnSub: 0, Encoder: "h264_vaapi"}))
	if !strings.Contains(a, "-filter_complex [0:v:0][0:s:0]overlay,format=nv12,hwupload[v] -map [v]") || strings.Contains(a, "-vf") {
		t.Errorf("burned subtitles with VA-API: %s", a)
	}
	a = join(BuildArgs("in.mkv", "out", Options{BurnSub: -1, Encoder: "h264_nvenc"}))
	if !strings.Contains(a, "-map 0:v:0? -map 0:a:0? -c:v h264_nvenc") {
		t.Errorf("plain encode: %s", a)
	}
}
