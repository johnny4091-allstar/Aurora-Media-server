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
			show := showFromFolder(path, CanonShow(clean(reTag.ReplaceAllString(m[1], ""))))
			return Info{Show: show, Season: season, Episode: ep, Title: show + " S" + pad(season) + "E" + pad(ep)}
		}
		return Info{Show: showFromFolder(path, ""), Title: clean(base)}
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

var (
	reSeasonDir = regexp.MustCompile(`(?i)^(season|series|staffel|saison|temporada)?[ ._-]*\d{1,3}$|^s\d{1,3}$|^specials?$|^extras?$`)
	reShowYear  = regexp.MustCompile(`^(.+?)(?:[ ._-]+|[ ._-]*[\(\[])((?:19[3-9]|20\d)\d)[\)\]]?$`)
	reShowLand  = regexp.MustCompile(`(?i)^(.+?)(?:[ ._-]+|[ ._-]*([\(\[]))(US|UK|AU|CA|NZ|IE)[\)\]]?$`)
)

// landCode tells a country code at the end of a show's name from a word: "Ghosts (US)",
// "Ghosts US" and "Ghosts.us" have one, "This Is Us" does not.
func landCode(name string, bracketed bool, code string) bool {
	if bracketed || code == strings.ToUpper(code) {
		return true
	}
	return code == strings.ToLower(code) && name != strings.ToLower(name)
}

// CanonShow writes the different ways people name the same show one way, so episodes named
// "Ghosts.US", "Ghosts (US)" and "Ghosts us" land in "Ghosts (US)", and "Ghosts 2021" and
// "Ghosts (2021)" both in "Ghosts (2021)". A name that is only a year ("1923") stays as it is.
func CanonShow(s string) string {
	s = clean(s)
	if m := reShowLand.FindStringSubmatch(s); m != nil && strings.TrimSpace(m[1]) != "" && landCode(m[1], m[2] != "", m[3]) {
		return CanonShow(m[1]) + " (" + strings.ToUpper(m[3]) + ")"
	}
	if m := reShowYear.FindStringSubmatch(s); m != nil && strings.TrimSpace(clean(m[1])) != "" {
		if y, _ := strconv.Atoi(m[2]); y <= time.Now().Year()+1 {
			return clean(m[1]) + " (" + m[2] + ")"
		}
	}
	return s
}

// ShowKey is a show's name without year or country, letters and digits only: the part every
// spelling of one show has in common.
func ShowKey(s string) string {
	s = CanonShow(s)
	for {
		t := strings.TrimSpace(regexp.MustCompile(`\s*\([^()]*\)$`).ReplaceAllString(s, ""))
		if t == s || t == "" {
			break
		}
		s = t
	}
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r > 127 {
			b.WriteRune(r)
		}
	}
	return strings.TrimPrefix(b.String(), "the")
}

// showFromFolder prefers the show's folder ("Ghosts (US)/Season 1/Ghosts.2021.S01E01.mkv"),
// as people name folders with care and files often not. The folder only wins when it is
// clearly the same show as the file name says, so a "New downloads" folder never does.
func showFromFolder(path, fromFile string) string {
	dir := filepath.Dir(path)
	for i := 0; i < 3 && reSeasonDir.MatchString(clean(filepath.Base(dir))); i++ {
		dir = filepath.Dir(dir)
	}
	folder := CanonShow(reTag.ReplaceAllString(filepath.Base(dir), ""))
	if d := filepath.Base(dir); d == "." || d == string(filepath.Separator) || d == "" || strings.HasSuffix(d, ":") {
		folder = ""
	}
	if fromFile == "" {
		return folder
	}
	if folder != "" && ShowKey(folder) == ShowKey(fromFile) {
		return folder
	}
	return fromFile
}

// RealMedia reports whether p, following any links, is a video or audio file. A link in a media
// folder named like a film but leading somewhere else (Aurora's database, say) is not one, so it
// is neither listed nor served. Links to films on another drive still work.
func RealMedia(p string) bool {
	return realExt(p, func(e string) bool { return VideoExt[e] || AudioExt[e] })
}

// RealSubtitle is RealMedia for subtitle files next to a film.
func RealSubtitle(p string) bool {
	return realExt(p, func(e string) bool { return e == ".srt" || e == ".vtt" })
}

func realExt(p string, ok func(string) bool) bool {
	t, err := filepath.EvalSymlinks(p)
	if err != nil {
		return false
	}
	return ok(strings.ToLower(filepath.Ext(t)))
}
