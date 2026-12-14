package transcode

import (
	"fmt"
	"path/filepath"
)

// Options select which streams go into an HLS transcode.
type Options struct {
	Audio     int    // audio stream order (0 = first)
	BurnSub   int    // bitmap subtitle stream order to burn into the video, -1 = none
	CopyVideo bool   // remux H.264 instead of re-encoding (much cheaper)
	Encoder   string // "" = libx264; else e.g. h264_nvenc, h264_qsv, h264_amf
}

// Key identifies one HLS variant of a media item.
func (o Options) Key(id int64) string { return fmt.Sprintf("%d-a%d-s%d", id, o.Audio, o.BurnSub) }

// EncoderArgs returns the video-encoder arguments for a (possibly hardware) H.264 encoder.
func EncoderArgs(enc string) []string {
	switch enc {
	case "", "libx264":
		return []string{"-c:v", "libx264", "-preset", "veryfast", "-pix_fmt", "yuv420p"}
	default: // hardware encoders: keep arguments minimal for compatibility between ffmpeg builds
		return []string{"-c:v", enc, "-pix_fmt", "yuv420p", "-b:v", "6M"}
	}
}

// BuildArgs assembles the ffmpeg command line for an HLS transcode.
func BuildArgs(input, dir string, o Options) []string {
	a := []string{"-hide_banner", "-loglevel", "error", "-i", input}
	if o.BurnSub >= 0 {
		a = append(a, "-filter_complex", fmt.Sprintf("[0:v:0][0:s:%d]overlay[v]", o.BurnSub), "-map", "[v]")
	} else {
		a = append(a, "-map", "0:v:0?")
	}
	a = append(a, "-map", fmt.Sprintf("0:a:%d?", o.Audio))
	if o.CopyVideo && o.BurnSub < 0 {
		a = append(a, "-c:v", "copy")
	} else {
		a = append(a, EncoderArgs(o.Encoder)...)
	}
	a = append(a, "-c:a", "aac", "-ac", "2", "-b:a", "192k",
		"-f", "hls", "-hls_time", "4", "-hls_list_size", "0", "-hls_playlist_type", "event", "-hls_flags", "temp_file",
		"-hls_segment_filename", filepath.Join(dir, "seg%05d.ts"), filepath.Join(dir, "index.m3u8"))
	return a
}
