// Package scanner discovers media files and derives metadata from file names.
package scanner

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var (
	VideoExt = map[string]bool{".mkv": true, ".mp4": true, ".avi": true, ".mov": true, ".m4v": true, ".wmv": true, ".webm": true, ".ts": true, ".mpg": true, ".mpeg": true}
	AudioExt = map[string]bool{".mp3": true, ".flac": true, ".m4a": true, ".aac": true, ".ogg": true, ".opus": true, ".wav": true, ".wma": true}

	reEpisode = regexp.MustCompile(`(?i)^(.*?)[ ._\-\[\(]*s(\d{1,2})[ ._\-]*e(\d{1,3})`)
	reAltEp   = regexp.MustCompile(`(?i)^(.*?)[ ._\-\[\(]*(\d{1,2})x(\d{2,3})`)
	reYear    = regexp.MustCompile(`[\(\[. _-]((?:19|20)\d{2})[\)\]. _-]?`)
	reJunk    = regexp.MustCompile(`(?i)[ ._\-\[\(]*(2160p|1080p|720p|480p|bluray|brrip|bdrip|web-?dl|webrip|hdtv|x264|x265|h\.?264|h\.?265|hevc|dvdrip|remux|proper|repack)\b.*$`)
)

// Info is what we can learn from a path alone.
type Info struct {
	Title   string
	Year    int
	Show    string
	Season  int
	Episode int
	Artist  string
	Album   string
}

func clean(s string) string {
	s = strings.NewReplacer(".", " ", "_", " ").Replace(s)
	return strings.Join(strings.Fields(strings.Trim(s, " -[]()")), " ")
}

// ParseVideo handles both movie ("Name (2010).mkv") and episode ("Show.S01E02.mkv") names.
func ParseVideo(path, libKind string) Info {
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if libKind == "show" {
		m := reEpisode.FindStringSubmatch(base)
		if m == nil {
			m = reAltEp.FindStringSubmatch(base)
		}
		if m != nil {
			season, _ := strconv.Atoi(m[2])
			ep, _ := strconv.Atoi(m[3])
			show := clean(m[1])
			if show == "" { // "Season 1/S01E02.mkv" -> take show from grandparent dir
				show = clean(filepath.Base(filepath.Dir(filepath.Dir(path))))
			}
			return Info{Show: show, Season: season, Episode: ep, Title: show + " S" + pad(season) + "E" + pad(ep)}
		}
		return Info{Show: clean(filepath.Base(filepath.Dir(path))), Title: clean(base)}
	}
	info := Info{}
	if m := reYear.FindStringSubmatchIndex(base); m != nil {
		info.Year, _ = strconv.Atoi(base[m[2]:m[3]])
		base = base[:m[0]]
	}
	info.Title = clean(reJunk.ReplaceAllString(base, ""))
	if info.Title == "" {
		info.Title = clean(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	}
	return info
}

// ParseAudio expects Artist/Album/01 - Title.ext, falling back to the file name.
func ParseAudio(path string) Info {
	title := clean(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	title = strings.TrimSpace(regexp.MustCompile(`^\d{1,3}[ .\-_]+`).ReplaceAllString(title, ""))
	dir := filepath.Dir(path)
	return Info{Title: title, Album: clean(filepath.Base(dir)), Artist: clean(filepath.Base(filepath.Dir(dir)))}
}

func pad(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}
