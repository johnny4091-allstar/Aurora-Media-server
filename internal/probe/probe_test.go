package probe

import "testing"

// HDR pictures and Dolby Atmos sound are recognised, for the badges under a title.
func TestHDRAndAtmos(t *testing.T) {
	in, err := Parse([]byte(`{"format":{"format_name":"matroska,webm","duration":"60"},"streams":[
		{"codec_type":"video","codec_name":"hevc","width":3840,"height":2160,"pix_fmt":"yuv420p10le","color_transfer":"smpte2084"},
		{"codec_type":"audio","codec_name":"truehd","channels":8,"profile":"Dolby TrueHD + Dolby Atmos"}]}`))
	if err != nil || in.HDR != "HDR10" || in.Audio[0].Profile != "Dolby TrueHD + Dolby Atmos" {
		t.Fatalf("%+v %v", in, err)
	}
	in, _ = Parse([]byte(`{"format":{"format_name":"mp4"},"streams":[{"codec_type":"video","codec_name":"hevc","color_transfer":"smpte2084","side_data_list":[{"side_data_type":"DOVI configuration record"}]}]}`))
	if in.HDR != "Dolby Vision" {
		t.Fatalf("dolby vision: %q", in.HDR)
	}
	in, _ = Parse([]byte(`{"format":{"format_name":"mp4"},"streams":[{"codec_type":"video","codec_name":"h264","color_transfer":"bt709"}]}`))
	if in.HDR != "" {
		t.Fatalf("an ordinary picture is not HDR: %q", in.HDR)
	}
}
