// Package probe wraps ffprobe to describe the streams inside a media file.
package probe

import (
	"context"
	"encoding/json"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type Stream struct {
	Index    int    `json:"index"` // order within its type (0 = first audio / first subtitle)
	Codec    string `json:"codec"`
	Lang     string `json:"lang"`
	Title    string `json:"title"`
	Channels int    `json:"channels,omitempty"`
	Default  bool   `json:"default"`
	Forced   bool   `json:"forced"`
	Text     bool   `json:"text"` // subtitles only: can be converted to WebVTT (false = bitmap, needs burn-in)
}

type Info struct {
	Container string   `json:"container"`
	Duration  float64  `json:"duration"`
	VCodec    string   `json:"vcodec"`
	PixFmt    string   `json:"pixFmt"`
	Width     int      `json:"width"`
	Height    int      `json:"height"`
	Audio     []Stream `json:"audio"`
	Subs      []Stream `json:"subs"`
}

var textSubs = map[string]bool{"subrip": true, "srt": true, "ass": true, "ssa": true, "webvtt": true, "mov_text": true, "text": true}

type raw struct {
	Streams []struct {
		CodecType   string            `json:"codec_type"`
		CodecName   string            `json:"codec_name"`
		PixFmt      string            `json:"pix_fmt"`
		Width       int               `json:"width"`
		Height      int               `json:"height"`
		Channels    int               `json:"channels"`
		Tags        map[string]string `json:"tags"`
		Disposition map[string]int    `json:"disposition"`
	} `json:"streams"`
	Format struct {
		Name     string `json:"format_name"`
		Duration string `json:"duration"`
	} `json:"format"`
}

func Parse(b []byte) (*Info, error) {
	var r raw
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	in := &Info{Container: r.Format.Name}
	in.Duration, _ = strconv.ParseFloat(r.Format.Duration, 64)
	for _, s := range r.Streams {
		tag := func(k string) string {
			for kk, v := range s.Tags {
				if strings.EqualFold(kk, k) {
					return v
				}
			}
			return ""
		}
		st := Stream{Codec: s.CodecName, Lang: strings.ToLower(tag("language")), Title: tag("title"), Channels: s.Channels,
			Default: s.Disposition["default"] == 1, Forced: s.Disposition["forced"] == 1}
		switch s.CodecType {
		case "video":
			if s.Disposition["attached_pic"] == 1 || in.VCodec != "" {
				continue // cover art or extra video track
			}
			in.VCodec, in.PixFmt, in.Width, in.Height = s.CodecName, s.PixFmt, s.Width, s.Height
		case "audio":
			st.Index = len(in.Audio)
			in.Audio = append(in.Audio, st)
		case "subtitle":
			st.Index = len(in.Subs)
			st.Text = textSubs[s.CodecName]
			in.Subs = append(in.Subs, st)
		}
	}
	return in, nil
}

func Run(ctx context.Context, ffprobe, path string) (*Info, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, ffprobe, "-v", "quiet", "-print_format", "json", "-show_format", "-show_streams", path).Output()
	if err != nil {
		return nil, err
	}
	return Parse(out)
}

// DirectPlayable reports whether mainstream browsers can play the file as-is.
func (i *Info) DirectPlayable() bool {
	c := i.Container
	mp4 := strings.Contains(c, "mp4")
	webm := strings.Contains(c, "webm") && !strings.Contains(c, "matroska,webm") || c == "webm"
	if i.VCodec == "" { // audio-only file
		if len(i.Audio) == 0 {
			return false
		}
		switch i.Audio[0].Codec {
		case "mp3", "aac", "flac", "opus", "vorbis", "pcm_s16le", "pcm_s24le":
			return true
		}
		return false
	}
	if !mp4 && !webm {
		return false
	}
	okV := (i.VCodec == "h264" && (i.PixFmt == "" || i.PixFmt == "yuv420p")) || i.VCodec == "vp8" || i.VCodec == "vp9" || i.VCodec == "av1"
	if !okV {
		return false
	}
	if len(i.Audio) > 0 {
		switch i.Audio[0].Codec {
		case "aac", "mp3", "opus", "vorbis", "flac":
		default:
			return false
		}
	}
	return true
}

// CanCopyVideo reports whether the video stream can be remuxed into HLS without re-encoding.
func (i *Info) CanCopyVideo() bool {
	return i.VCodec == "h264" && (i.PixFmt == "" || i.PixFmt == "yuv420p")
}

var langNames = map[string]string{"eng": "English", "en": "English", "spa": "Spanish", "es": "Spanish", "fre": "French", "fra": "French", "fr": "French", "ger": "German", "deu": "German", "de": "German",
	"ita": "Italian", "it": "Italian", "por": "Portuguese", "pt": "Portuguese", "jpn": "Japanese", "ja": "Japanese", "kor": "Korean", "ko": "Korean", "chi": "Chinese", "zho": "Chinese", "zh": "Chinese",
	"rus": "Russian", "ru": "Russian", "ara": "Arabic", "ar": "Arabic", "hin": "Hindi", "hi": "Hindi", "dut": "Dutch", "nld": "Dutch", "swe": "Swedish", "nor": "Norwegian", "dan": "Danish",
	"fin": "Finnish", "pol": "Polish", "tur": "Turkish", "heb": "Hebrew", "ces": "Czech", "cze": "Czech", "hun": "Hungarian", "tha": "Thai", "vie": "Vietnamese", "und": ""}

// Label builds a human-friendly description such as "English · AC3 5.1 (Commentary)".
func (s Stream) Label(audio bool) string {
	parts := []string{}
	name, known := langNames[s.Lang]
	if known && name != "" {
		parts = append(parts, name)
	} else if !known && s.Lang != "" {
		parts = append(parts, strings.ToUpper(s.Lang))
	}
	if parts == nil || len(parts) == 0 {
		parts = append(parts, map[bool]string{true: "Audio", false: "Subtitles"}[audio])
	}
	l := parts[0]
	if audio {
		ch := map[int]string{1: "mono", 2: "stereo", 6: "5.1", 8: "7.1"}[s.Channels]
		l += " · " + strings.ToUpper(s.Codec)
		if ch != "" {
			l += " " + ch
		}
	} else if !s.Text {
		l += " (image)"
	}
	if s.Forced {
		l += " [forced]"
	}
	if s.Title != "" && !strings.EqualFold(s.Title, name) {
		l += " — " + s.Title
	}
	return l
}
