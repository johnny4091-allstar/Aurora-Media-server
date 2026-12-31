package scanner

import (
	"context"
	"database/sql"
	"encoding/json"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/meta"
)

type Scanner struct {
	DB          *sql.DB
	FFprobePath func() string // resolved lazily so config changes apply
	// Enrich is the optional TMDb hook. Empty results mean "no match"; an error means the
	// lookup could not run (no key, offline) and should be retried on a later scan.
	Enrich func(ctx context.Context, kind, title string, year int) (meta.Found, error)
}

// Scan syncs one library with disk: adds new files, updates changed ones, removes vanished ones.
func (s *Scanner) Scan(ctx context.Context, libID int64) (added, removed int, err error) {
	var root, kind string
	if err = s.DB.QueryRow(`SELECT path, kind FROM libraries WHERE id=?`, libID).Scan(&root, &kind); err != nil {
		return
	}
	roots := []string{}
	if rows, e := s.DB.Query(`SELECT path FROM library_paths WHERE library_id=? ORDER BY rowid`, libID); e == nil {
		for rows.Next() {
			var p string
			rows.Scan(&p)
			roots = append(roots, p)
		}
		rows.Close()
	}
	if len(roots) == 0 {
		roots = []string{root}
	}
	seen := map[string]bool{}
	// A folder that cannot be read right now (an unplugged drive, a network share that is asleep)
	// keeps its films and their watch history; only files missing from a readable folder are removed.
	var offline []string
	for _, root := range roots {
		if _, e := os.ReadDir(root); e != nil {
			offline = append(offline, root)
			log.Printf("scan: folder %s cannot be read, keeping its items: %v", root, e)
			continue
		}
		if err = s.walk(ctx, libID, kind, root, seen, &offline, &added); err != nil {
			return
		}
	}
	rows, qerr := s.DB.Query(`SELECT id,path FROM media WHERE library_id=?`, libID)
	if qerr != nil {
		return added, 0, qerr
	}
	var gone []int64
	for rows.Next() {
		var id int64
		var p string
		rows.Scan(&id, &p)
		if !seen[p] && !under(p, offline) {
			gone = append(gone, id)
		}
	}
	rows.Close()
	for _, id := range gone {
		s.DB.Exec(`DELETE FROM media WHERE id=?`, id)
		removed++
	}
	s.Match(ctx, libID, false)
	return
}

// under reports whether file p lies inside one of the folders.
func under(p string, folders []string) bool {
	for _, f := range folders {
		if rel, err := filepath.Rel(f, p); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// walk adds and updates the files of one folder.
// A subfolder or file that cannot be read is added to offline, so its items are kept.
func (s *Scanner) walk(ctx context.Context, libID int64, kind, root string, seen map[string]bool, offline *[]string, count *int) error {
	added := 0
	defer func() { *count += added }()
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, werr error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if werr != nil {
			log.Printf("scan: %s cannot be read, keeping its items: %v", p, werr)
			*offline = append(*offline, p)
			return nil
		}
		if d.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(p))
		if (kind == "music" && !AudioExt[ext]) || (kind != "music" && !VideoExt[ext]) {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 && !RealMedia(p) {
			log.Printf("scan: %s is a link to something that is not a video or audio file; skipped", p)
			return nil
		}
		seen[p] = true
		fi, e := d.Info()
		if e != nil {
			return nil
		}
		var oldMtime, oldSize int64
		row := s.DB.QueryRow(`SELECT mtime,size FROM media WHERE path=?`, p)
		exists := row.Scan(&oldMtime, &oldSize) == nil
		var info Info
		if kind == "music" {
			info = ParseAudio(p)
		} else {
			info = ParseVideo(p, kind)
			if info.Show != "" {
				var c string
				if s.DB.QueryRow(`SELECT canonical FROM show_alias WHERE library_id=? AND name=?`, libID, info.Show).Scan(&c) == nil && c != "" {
					info.Show = c
				}
			}
		}
		if exists && oldMtime == fi.ModTime().Unix() && oldSize == fi.Size() {
			// Unchanged file. If a newer version reads its name better, adopt the new title
			// and look it up again, unless an admin already fixed this item by hand.
			if kind != "music" {
				s.DB.Exec(`UPDATE media SET title=?,year=?,show=?,season=?,episode=?,match_at=0 WHERE path=? AND manual=0
					AND (title<>? OR COALESCE(year,0)<>? OR COALESCE(show,'')<>?)`,
					info.Title, nz(info.Year), ns(info.Show), nz(info.Season), nz(info.Episode), p, info.Title, info.Year, info.Show)
			}
			return nil
		}
		dur := s.probeDuration(ctx, p)
		if exists {
			_, e = s.DB.Exec(`UPDATE media SET title=?,year=?,show=?,season=?,episode=?,artist=?,album=?,duration=?,size=?,mtime=? WHERE path=?`,
				info.Title, nz(info.Year), ns(info.Show), nz(info.Season), nz(info.Episode), ns(info.Artist), ns(info.Album), dur, fi.Size(), fi.ModTime().Unix(), p)
			return nil
		}
		_, e = s.DB.Exec(`INSERT INTO media(library_id,path,kind,title,year,show,season,episode,artist,album,duration,size,mtime,added_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, libID, p, kind, info.Title, nz(info.Year), ns(info.Show), nz(info.Season), nz(info.Episode),
			ns(info.Artist), ns(info.Album), dur, fi.Size(), fi.ModTime().Unix(), time.Now().Unix())
		if e != nil {
			log.Printf("scan insert %s: %v", p, e)
		} else {
			added++
		}
		return nil
	})
}

// retryUnmatched is how long to wait before looking up again something TMDb did not know.
const retryUnmatched = 24 * time.Hour

// Match fills in posters and overviews for a library. It looks up everything that has never
// been looked up (including items scanned before a TMDb key existed, or by an older version),
// and retries unmatched items once a day. With all set, it looks everything up again.
// Matches an admin picked by hand are never touched.
func (s *Scanner) Match(ctx context.Context, libID int64, all bool) (matched int) {
	if s.Enrich == nil {
		return 0
	}
	if all {
		s.DB.Exec(`UPDATE media SET match_at=0 WHERE library_id=? AND manual=0`, libID)
	}
	now := time.Now().Unix()
	const due = `library_id=? AND manual=0 AND (match_at=0 OR (poster='' AND overview='' AND match_at<?))`
	retry := now - int64(retryUnmatched.Seconds())

	type job struct {
		id          int64
		title, show string
		year        int
	}
	var jobs []job
	rows, err := s.DB.Query(`SELECT id,title,COALESCE(year,0) FROM media WHERE kind='movie' AND `+due, libID, retry)
	if err != nil {
		return 0
	}
	for rows.Next() {
		var j job
		rows.Scan(&j.id, &j.title, &j.year)
		jobs = append(jobs, j)
	}
	rows.Close()
	// One lookup per show, not per episode.
	rows, err = s.DB.Query(`SELECT DISTINCT show FROM media WHERE kind='show' AND show IS NOT NULL AND `+due, libID, retry)
	if err != nil {
		return 0
	}
	for rows.Next() {
		var j job
		rows.Scan(&j.show)
		jobs = append(jobs, j)
	}
	rows.Close()

	for _, j := range jobs {
		if ctx.Err() != nil {
			return
		}
		kind, q, year := "movie", j.title, j.year
		if j.show != "" {
			kind = "show"
			q, year = SplitYear(j.show)
			if m := reShowLand.FindStringSubmatch(j.show); m != nil && landCode(m[1], m[2] != "", m[3]) { // keep "(US)" for the lookup
				t, y := SplitYear(m[1])
				q, year = t+" ("+strings.ToUpper(m[3])+")", y
			}
		}
		f, err := s.Enrich(ctx, kind, q, year)
		if err != nil {
			log.Printf("metadata lookup stopped: %v", err)
			return // no key or offline: leave the rest for the next scan
		}
		found := f.Overview != "" || f.Poster != "" || f.ID != 0
		if found {
			matched++
		}
		switch {
		case j.show != "" && found:
			s.DB.Exec(`UPDATE media SET overview=?,poster=?,backdrop=?,tmdb_id=?,genres=?,rating=?,match_at=? WHERE library_id=? AND kind='show' AND show=? AND manual=0`, f.Overview, f.Poster, f.Backdrop, f.ID, f.Genres, f.Rating, now, libID, j.show)
		case j.show != "":
			s.DB.Exec(`UPDATE media SET match_at=? WHERE library_id=? AND kind='show' AND show=? AND manual=0`, now, libID, j.show)
		case found:
			s.DB.Exec(`UPDATE media SET overview=?,poster=?,backdrop=?,tmdb_id=?,genres=?,rating=?,match_at=? WHERE id=?`, f.Overview, f.Poster, f.Backdrop, f.ID, f.Genres, f.Rating, now, j.id)
		default:
			s.DB.Exec(`UPDATE media SET match_at=? WHERE id=?`, now, j.id)
		}
	}
	s.mergeShows(libID)
	if len(jobs) > 0 {
		log.Printf("metadata: library %d, looked up %d, matched %d", libID, len(jobs), matched)
	}
	return
}

func (s *Scanner) probeDuration(ctx context.Context, path string) float64 {
	if s.FFprobePath == nil {
		return 0
	}
	bin := s.FFprobePath()
	if bin == "" {
		return 0
	}
	c, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(c, bin, "-v", "quiet", "-print_format", "json", "-show_format", path).Output()
	if err != nil {
		return 0
	}
	var r struct{ Format struct{ Duration string } }
	if json.Unmarshal(out, &r) != nil {
		return 0
	}
	f, _ := strconv.ParseFloat(r.Format.Duration, 64)
	return f
}

func nz(n int) any {
	if n == 0 {
		return nil
	}
	return n
}
func ns(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// mergeShows joins shows that turned out to be the same one: differently spelled names
// ("Ghosts (US)" and "Ghosts (2021)") that the artwork lookup matched to the very same show.
// The name with the most episodes wins, and the choice is remembered so later scans keep it.
func (s *Scanner) mergeShows(libID int64) {
	rows, err := s.DB.Query(`SELECT poster, show, COUNT(*) FROM media WHERE library_id=? AND kind='show' AND show IS NOT NULL AND poster<>''
		GROUP BY poster, show ORDER BY poster, COUNT(*) DESC, LENGTH(show)`, libID)
	if err != nil {
		return
	}
	groups := map[string][]string{}
	var order []string
	for rows.Next() {
		var poster, show string
		var n int
		rows.Scan(&poster, &show, &n)
		if _, ok := groups[poster]; !ok {
			order = append(order, poster)
		}
		groups[poster] = append(groups[poster], show)
	}
	rows.Close()
	for _, poster := range order {
		names := groups[poster]
		if len(names) < 2 {
			continue
		}
		keep := names[0]
		for _, other := range names[1:] {
			if ShowKey(other) != ShowKey(keep) {
				continue // the same artwork on two different titles: leave them apart
			}
			s.DB.Exec(`UPDATE media SET show=? WHERE library_id=? AND kind='show' AND show=?`, keep, libID, other)
			s.DB.Exec(`INSERT OR REPLACE INTO show_alias(library_id,name,canonical) VALUES(?,?,?)`, libID, other, keep)
			s.DB.Exec(`UPDATE show_alias SET canonical=? WHERE library_id=? AND canonical=?`, keep, libID, other)
			s.DB.Exec(`UPDATE OR IGNORE mylist SET ref=? WHERE kind='show' AND ref=?`, keep, other)
			log.Printf("library %d: %q and %q are the same show; showing them as one", libID, other, keep)
		}
	}
}
