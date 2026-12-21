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
	Profile  string `json:"-"`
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
	HDR       string   `json:"hdr,omitempty"` // "HDR10", "HLG" or "Dolby Vision"; empty for an ordinary picture
	Audio     []Stream `json:"audio"`
	Subs      []Stream `json:"subs"`
}

var textSubs = map[string]bool{"subrip": true, "srt": true, "ass": true, "ssa": true, "webvtt": true, "mov_text": true, "text": true}

type raw struct {
	Streams []struct {
		CodecType string `json:"codec_type"`
		CodecName string `json:"codec_name"`
		PixFmt    string `json:"pix_fmt"`
		Width     int    `json:"width"`
		Height    int    `json:"height"`
		Channels  int    `json:"channels"`
		Profile   string `json:"profile"`
		Transfer  string `json:"color_transfer"`
		SideData  []struct {
			Type string `json:"side_data_type"`
		} `json:"side_data_list"`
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
		st := Stream{Codec: s.CodecName, Lang: strings.ToLower(tag("language")), Title: tag("title"), Channels: s.Channels, Profile: s.Profile,
			Default: s.Disposition["default"] == 1, Forced: s.Disposition["forced"] == 1}
		switch s.CodecType {
		case "video":
			if s.Disposition["attached_pic"] == 1 || in.VCodec != "" {
				continue // cover art or extra video track
			}
			in.VCodec, in.PixFmt, in.Width, in.Height = s.CodecName, s.PixFmt, s.Width, s.Height
			switch s.Transfer {
			case "smpte2084":
				in.HDR = "HDR10"
			case "arib-std-b67":
				in.HDR = "HLG"
			}
			for _, sd := range s.SideData {
				if strings.Contains(sd.Type, "DOVI") || strings.Contains(sd.Type, "Dolby Vision") {
					in.HDR = "Dolby Vision"
				}
			}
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

// Caps describes what one player can decode, as it reported to the server.
type Caps struct {
	Video, Audio, Container map[string]bool
	Native                  bool // a native player: picks audio tracks and reads embedded subtitles itself
}

// VideoName and AudioName fold ffprobe's codec names into the short names clients use.
func VideoName(c string) string {
	switch c {
	case "mpeg2video":
		return "mpeg2"
	case "mpeg1video":
		return "mpeg1"
	case "wmv3", "wmv2", "wmv1":
		return "wmv"
	case "msmpeg4v3", "msmpeg4v2":
		return "msmpeg4"
	}
	return c
}

func AudioName(c string) string {
	switch {
	case strings.HasPrefix(c, "pcm_"):
		return "pcm"
	case strings.HasPrefix(c, "wma"):
		return "wma"
	case c == "dca":
		return "dts"
	case c == "mlp":
		return "truehd"
	}
	return c
}

// Family names the container the way clients describe what they can open.
func (i *Info) Family() string {
	c := i.Container
	has := func(s string) bool { return strings.Contains(c, s) }
	switch {
	case has("mp4"):
		return "mp4"
	case has("matroska"), c == "webm":
		web := i.VCodec == "" || i.VCodec == "vp8" || i.VCodec == "vp9" || i.VCodec == "av1"
		for _, a := range i.Audio {
			web = web && (a.Codec == "opus" || a.Codec == "vorbis")
		}
		if web {
			return "webm"
		}
		return "mkv"
	case has("mpegts"):
		return "ts"
	case c == "mpeg":
		return "mpg"
	}
	return c // avi, asf, flv, ogg, wav, mp3, flac, aac, aiff ...
}

func (i *Info) eightBit() bool {
	return i.PixFmt == "" || i.PixFmt == "yuv420p" || i.PixFmt == "yuvj420p"
}

// PlayableBy reports whether a player with these capabilities can play the file as it is,
// using the given audio track.
func (i *Info) PlayableBy(c Caps, audio int) bool {
	if !c.Container[i.Family()] {
		return false
	}
	if i.VCodec == "" && len(i.Audio) == 0 {
		return false
	}
	if i.VCodec != "" && (!c.Video[VideoName(i.VCodec)] || (i.VCodec == "h264" && !i.eightBit())) {
		return false
	}
	if audio > 0 && !c.Native {
		return false // browsers cannot switch audio tracks inside a file
	}
	if audio < len(i.Audio) {
		a := AudioName(i.Audio[audio].Codec)
		if !c.Audio[a] || (a == "pcm" && !c.Native && i.Family() != "wav") {
			return false
		}
	}
	return true
}

// CopyFor says which streams can be passed through untouched when the file is repackaged
// as HLS for this player. HEVC needs fragmented-MP4 segments.
func (i *Info) CopyFor(c Caps, audio int) (video, audioCopy bool) {
	switch {
	case i.VCodec == "h264":
		video = i.eightBit()
	case i.VCodec == "hevc":
		video = c.Video["hevc"]
	}
	if audio < len(i.Audio) {
		switch a := i.Audio[audio].Codec; a {
		case "aac":
			audioCopy = c.Audio["aac"]
		case "ac3", "eac3":
			audioCopy = c.Native && c.Audio[a]
		}
	}
	return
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
