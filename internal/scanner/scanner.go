package scanner

import (
	"context"
	"database/sql"
	"encoding/json"
	"io/fs"
	"log"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Scanner struct {
	DB          *sql.DB
	FFprobePath func() string                                                                     // resolved lazily so config changes apply
	Enrich      func(ctx context.Context, kind, title string, year int) (overview, poster string) // optional TMDb hook
}

// Scan syncs one library with disk: adds new files, updates changed ones, removes vanished ones.
func (s *Scanner) Scan(ctx context.Context, libID int64) (added, removed int, err error) {
	var root, kind string
	if err = s.DB.QueryRow(`SELECT path, kind FROM libraries WHERE id=?`, libID).Scan(&root, &kind); err != nil {
		return
	}
	seen := map[string]bool{}
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, werr error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if werr != nil || d.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(p))
		if (kind == "music" && !AudioExt[ext]) || (kind != "music" && !VideoExt[ext]) {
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
		if exists && oldMtime == fi.ModTime().Unix() && oldSize == fi.Size() {
			return nil
		}
		var info Info
		if kind == "music" {
			info = ParseAudio(p)
		} else {
			info = ParseVideo(p, kind)
		}
		dur := s.probeDuration(ctx, p)
		if exists {
			_, e = s.DB.Exec(`UPDATE media SET title=?,year=?,show=?,season=?,episode=?,artist=?,album=?,duration=?,size=?,mtime=? WHERE path=?`,
				info.Title, nz(info.Year), ns(info.Show), nz(info.Season), nz(info.Episode), ns(info.Artist), ns(info.Album), dur, fi.Size(), fi.ModTime().Unix(), p)
			return nil
		}
		var overview, poster string
		if s.Enrich != nil {
			q := info.Title
			if kind == "show" {
				q = info.Show
			}
			overview, poster = s.Enrich(ctx, kind, q, info.Year)
		}
		_, e = s.DB.Exec(`INSERT INTO media(library_id,path,kind,title,year,show,season,episode,artist,album,duration,size,mtime,overview,poster,added_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, libID, p, kind, info.Title, nz(info.Year), ns(info.Show), nz(info.Season), nz(info.Episode),
			ns(info.Artist), ns(info.Album), dur, fi.Size(), fi.ModTime().Unix(), overview, poster, time.Now().Unix())
		if e != nil {
			log.Printf("scan insert %s: %v", p, e)
		} else {
			added++
		}
		return nil
	})
	if err != nil {
		return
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
		if !seen[p] {
			gone = append(gone, id)
		}
	}
	rows.Close()
	for _, id := range gone {
		s.DB.Exec(`DELETE FROM media WHERE id=?`, id)
		removed++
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
