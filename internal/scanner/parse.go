// Package scanner discovers media files and derives metadata from file names.
package scanner

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	VideoExt = map[string]bool{".mkv": true, ".mp4": true, ".avi": true, ".mov": true, ".m4v": true, ".wmv": true, ".webm": true, ".ts": true, ".mpg": true, ".mpeg": true,
		".m2ts": true, ".mts": true, ".vob": true, ".flv": true, ".3gp": true, ".ogv": true, ".asf": true, ".divx": true, ".m2v": true}
	AudioExt = map[string]bool{".mp3": true, ".flac": true, ".m4a": true, ".aac": true, ".ogg": true, ".opus": true, ".wav": true, ".wma": true,
		".oga": true, ".mka": true, ".aiff": true, ".aif": true, ".ape": true, ".wv": true, ".ac3": true, ".eac3": true, ".dts": true, ".mp2": true}

	reEpisode = regexp.MustCompile(`(?i)^(.*?)[ ._\-\[\(]*s(\d{1,2})[ ._\-]*e(\d{1,3})`)
	reAltEp   = regexp.MustCompile(`(?i)^(.*?)[ ._\-\[\(]*(\d{1,2})x(\d{2,3})`)
	reYear    = regexp.MustCompile(`[\(\[. _-]((?:19|20)\d{2})`)
	// reTech: release tags that are never part of a title. reJunk adds words that are only
	// noise when no year separates them from the title ("Movie.Extended.4K.mkv"); with a year,
	// everything before it is the title, so a film called "Multi" or "The Web" keeps its name.
	reTech = regexp.MustCompile(`(?i)[ ._\-\[\(]+(2160p|1080p|720p|480p|bluray|brrip|bdrip|web-?dl|webrip|hdtv|x264|x265|h\.?264|h\.?265|hevc|dvdrip|remux|hdrip|bdremux|10bit|8bit)\b.*$`)
	reJunk = regexp.MustCompile(`(?i)[ ._\-\[\(]+(2160p|1080p|720p|480p|bluray|brrip|bdrip|web-?dl|webrip|hdtv|x264|x265|h\.?264|h\.?265|hevc|dvdrip|remux|hdrip|bdremux|10bit|8bit|proper|repack|4k|uhd|hdr10?|dts|ac3|aac|atmos|extended|unrated|remastered|theatrical|imax|director'?s[ ._-]?cut)\b.*$`)
	reTag  = regexp.MustCompile(`^\s*\[[^\]]*\]\s*`) // leading "[ReleaseGroup] "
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
	info := parseMovieName(base)
	// "Inception (2010)/movie.mkv": when the file name alone carries no year, the folder
	// usually holds the real title.
	if info.Year == 0 {
		if dir := parseMovieName(filepath.Base(filepath.Dir(path))); dir.Year != 0 && dir.Title != "" {
			return dir
		}
	}
	if info.Title == "" {
		info.Title = clean(base)
	}
	return info
}

func parseMovieName(base string) Info {
	base = reTag.ReplaceAllString(base, "")
	title, year := SplitYear(base)
	if year != 0 {
		return Info{Title: title, Year: year}
	}
	return Info{Title: clean(reJunk.ReplaceAllString(base, ""))}
}

// SplitYear separates "Blade Runner 2049 (2017) 1080p" into ("Blade Runner 2049", 2017).
// The last plausible year wins, and a year that starts the name is part of the title.
func SplitYear(name string) (string, int) {
	ms := reYear.FindAllStringSubmatchIndex(name, -1)
	for i := len(ms) - 1; i >= 0; i-- {
		m := ms[i]
		if m[3] < len(name) && name[m[3]] >= '0' && name[m[3]] <= '9' {
			continue // part of a longer number
		}
		y, _ := strconv.Atoi(name[m[2]:m[3]])
		if title := clean(reTech.ReplaceAllString(name[:m[0]], "")); title != "" && y <= time.Now().Year()+1 {
			return title, y
		}
	}
	return clean(name), 0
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
