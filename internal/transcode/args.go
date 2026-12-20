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
	FMP4      bool   // fragmented-MP4 segments (needed to pass HEVC through)
	CopyAudio bool   // pass the audio through instead of converting it to AAC
	NoVideo   bool   // audio-only output (music; ignores embedded cover art)
}

func flag(b bool, s string) string {
	if b {
		return s
	}
	return ""
}

// Key identifies one HLS variant of a media item.
func (o Options) Key(id int64) string {
	return fmt.Sprintf("%d-a%d-s%d%s%s%s%s", id, o.Audio, o.BurnSub, flag(o.CopyVideo, "v"), flag(o.FMP4, "f"), flag(o.CopyAudio, "c"), flag(o.NoVideo, "n"))
}

// VAAPIDevice is the graphics card that VA-API (Intel and AMD graphics on Linux) encodes on.
var VAAPIDevice = "/dev/dri/renderD128"

// hwUpload is the filter that hands decoded frames to the graphics card, for the encoders
// that only take frames already in its memory ("" for the others).
func hwUpload(enc string) string {
	if enc == "h264_vaapi" {
		return "format=nv12,hwupload"
	}
	return ""
}

// codecArgs are the arguments that choose and set up the encoder itself.
func codecArgs(enc string) []string {
	switch enc {
	case "", "libx264":
		return []string{"-c:v", "libx264", "-preset", "veryfast", "-pix_fmt", "yuv420p"}
	case "h264_vaapi": // the device is a global option, so it may follow the input
		return []string{"-vaapi_device", VAAPIDevice, "-c:v", enc, "-b:v", "6M"}
	default: // hardware encoders: keep arguments minimal for compatibility between ffmpeg builds
		return []string{"-c:v", enc, "-pix_fmt", "yuv420p", "-b:v", "6M"}
	}
}

// EncoderArgs returns the video-encoder arguments for a (possibly hardware) H.264 encoder.
func EncoderArgs(enc string) []string { return VideoArgs(enc, "") }

// VideoArgs returns the arguments that encode the video with enc after the video filter the
// caller needs ("" = none), adding what the graphics card needs to receive the frames.
func VideoArgs(enc, filter string) []string {
	if up := hwUpload(enc); up != "" {
		if filter != "" {
			filter += ","
		}
		filter += up
	}
	var a []string
	if filter != "" {
		a = append(a, "-vf", filter)
	}
	return append(a, codecArgs(enc)...)
}

// BuildArgs assembles the ffmpeg command line for an HLS transcode.
func BuildArgs(input, dir string, o Options) []string {
	a := []string{"-hide_banner", "-loglevel", "error", "-i", input}
	copyV := o.CopyVideo && o.BurnSub < 0
	switch {
	case o.NoVideo:
		a = append(a, "-vn")
	case o.BurnSub >= 0:
		g := fmt.Sprintf("[0:v:0][0:s:%d]overlay", o.BurnSub)
		if up := hwUpload(o.Encoder); up != "" {
			g += "," + up // a stream made by a filter graph cannot take another -vf
		}
		a = append(a, "-filter_complex", g+"[v]", "-map", "[v]")
	default:
		a = append(a, "-map", "0:v:0?")
	}
	a = append(a, "-map", fmt.Sprintf("0:a:%d?", o.Audio))
	fmp4 := o.FMP4 && copyV
	switch {
	case o.NoVideo:
	case copyV:
		a = append(a, "-c:v", "copy")
		if fmp4 {
			a = append(a, "-tag:v", "hvc1")
		}
	case o.BurnSub >= 0:
		a = append(a, codecArgs(o.Encoder)...)
	default:
		a = append(a, EncoderArgs(o.Encoder)...)
	}
	if o.CopyAudio {
		a = append(a, "-c:a", "copy")
	} else {
		a = append(a, "-c:a", "aac", "-ac", "2", "-b:a", "192k")
	}
	a = append(a, "-f", "hls", "-hls_time", "4", "-hls_list_size", "0", "-hls_playlist_type", "event", "-hls_flags", "temp_file")
	if fmp4 {
		a = append(a, "-hls_segment_type", "fmp4", "-hls_fmp4_init_filename", "init.mp4",
			"-hls_segment_filename", filepath.Join(dir, "seg%05d.m4s"))
	} else {
		a = append(a, "-hls_segment_filename", filepath.Join(dir, "seg%05d.ts"))
	}
	return append(a, filepath.Join(dir, "index.m3u8"))
}
