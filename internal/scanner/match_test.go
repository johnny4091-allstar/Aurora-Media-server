package scanner_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/johnny4091-allstar/aurora-media-server/internal/db"
	"github.com/johnny4091-allstar/aurora-media-server/internal/meta"
	"github.com/johnny4091-allstar/aurora-media-server/internal/scanner"
)

func TestAutomaticMatching(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	movies, shows := t.TempDir(), t.TempDir()
	touch := func(p string) {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
	}
	touch(filepath.Join(movies, "Dune (1984).mkv"))
	touch(filepath.Join(movies, "Home Video (2003).mkv"))
	for _, ep := range []string{"S01E01", "S01E02", "S01E03"} {
		touch(filepath.Join(shows, "Doctor Who (2005)", "Season 1", "Doctor.Who.2005."+ep+".mkv"))
	}
	d.Exec(`INSERT INTO libraries(id,name,kind,path) VALUES(1,'M','movie',?),(2,'T','show',?)`, movies, shows)

	haveKey := false
	version := "v1"
	var calls []string
	sc := &scanner.Scanner{DB: d, Enrich: func(_ context.Context, kind, title string, year int) (meta.Found, error) {
		if !haveKey {
			return meta.Found{}, errors.New("no key")
		}
		calls = append(calls, kind+":"+title)
		if title == "Home Video" {
			return meta.Found{}, nil // TMDb does not know it
		}
		if title == "Doctor Who" && year != 2005 {
			t.Errorf("show year not passed: %d", year)
		}
		return meta.Found{ID: 7, Overview: title + " overview " + version, Poster: "http://img/" + title + "-" + version + ".jpg", Backdrop: "http://img/" + title + "-wide.jpg"}, nil
	}}
	ctx := context.Background()
	count := func(where string) (n int) {
		d.QueryRow(`SELECT COUNT(*) FROM media WHERE ` + where).Scan(&n)
		return
	}

	// 1. Scanned before any key existed: nothing matched, nothing marked as tried.
	sc.Scan(ctx, 1)
	sc.Scan(ctx, 2)
	if count("1=1") != 5 || count("poster<>''") != 0 || count("match_at<>0") != 0 {
		t.Fatalf("after keyless scan: items=%d posters=%d tried=%d", count("1=1"), count("poster<>''"), count("match_at<>0"))
	}

	// 2. A key appears. The next ordinary scan fixes everything on its own.
	haveKey = true
	sc.Scan(ctx, 1)
	sc.Scan(ctx, 2)
	if count("kind='movie' AND poster<>''") != 1 || count("kind='show' AND poster<>'' AND overview<>''") != 3 {
		t.Fatalf("not matched on rescan: movies=%d episodes=%d", count("kind='movie' AND poster<>''"), count("kind='show' AND poster<>''"))
	}
	if count("backdrop='http://img/Dune-wide.jpg'") != 1 || count("kind='show' AND backdrop<>''") != 3 {
		t.Fatal("wide artwork not stored")
	}
	if len(calls) != 3 { // Dune, Home Video, and ONE lookup for the three episodes
		t.Fatalf("lookups = %v, want 3", calls)
	}

	// 3. Further scans do not look anything up again (the unmatched one waits a day).
	sc.Scan(ctx, 1)
	sc.Scan(ctx, 2)
	if len(calls) != 3 {
		t.Fatalf("repeated lookups: %v", calls)
	}
	d.Exec(`UPDATE media SET match_at=1 WHERE title='Home Video'`) // "more than a day ago"
	sc.Scan(ctx, 1)
	if len(calls) != 4 || calls[3] != "movie:Home Video" {
		t.Fatalf("unmatched item not retried after a day: %v", calls)
	}

	// 4. A new file added later is matched by the next scan.
	touch(filepath.Join(movies, "Alien (1979).mkv"))
	sc.Scan(ctx, 1)
	if count("title='Alien' AND poster<>''") != 1 {
		t.Fatal("new file not matched")
	}

	// 5. "Refresh posters" redoes everything except a match picked by hand.
	d.Exec(`UPDATE media SET poster='http://img/hand.jpg', manual=1 WHERE title='Dune'`)
	version = "v2"
	sc.Match(ctx, 1, true)
	if count("title='Dune' AND poster='http://img/hand.jpg'") != 1 {
		t.Fatal("hand-picked match was overwritten")
	}
	if count("title='Alien' AND poster='http://img/Alien-v2.jpg'") != 1 {
		t.Fatal("refresh did not re-match")
	}

	// 6. An item matched by an older version (no match_at) is re-checked once, then left alone.
	d.Exec(`UPDATE media SET match_at=0, poster='http://img/wrong.jpg' WHERE title='Alien'`)
	sc.Scan(ctx, 1)
	if count("title='Alien' AND poster='http://img/Alien-v2.jpg'") != 1 {
		t.Fatal("old wrong match was not corrected")
	}

	// 7. A title an older version read badly is re-read from the file name and re-matched.
	d.Exec(`UPDATE media SET title='Alien 1979', year=NULL, poster='http://img/wrong.jpg' WHERE title='Alien'`)
	sc.Scan(ctx, 1)
	if count("title='Alien' AND year=1979 AND poster='http://img/Alien-v2.jpg'") != 1 {
		t.Fatal("badly read title was not corrected")
	}
	// ...but not one an admin renamed by hand.
	d.Exec(`UPDATE media SET title='Dune: Special Cut' WHERE title='Dune'`)
	sc.Scan(ctx, 1)
	if count("title='Dune: Special Cut'") != 1 {
		t.Fatal("hand-fixed title was overwritten")
	}
}

// Loose files that spell one show three ways end up as one show once the lookup says so.
func TestSameShowMerged(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	dir := t.TempDir()
	for _, f := range []string{"Ghosts.US.S01E01.mkv", "Ghosts (US) S01E02.mkv", "Ghosts.2021.S01E03.mkv", "Ghosts (2021) S01E04.mkv", "Ghosts 2021 S01E05.mkv", "Ghosts.UK.S01E01.mkv"} {
		os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644)
	}
	d.Exec(`INSERT INTO libraries(id,name,kind,path) VALUES(1,'T','show',?)`, dir)
	var queries []string
	sc := &scanner.Scanner{DB: d, Enrich: func(_ context.Context, kind, title string, year int) (meta.Found, error) {
		queries = append(queries, title)
		if title == "Ghosts (UK)" {
			return meta.Found{ID: 2, Overview: "uk", Poster: "http://img/uk.jpg"}, nil
		}
		return meta.Found{ID: 1, Overview: "us", Poster: "http://img/us.jpg"}, nil // "Ghosts (US)" and "Ghosts" 2021 are the same show
	}}
	ctx := context.Background()
	shows := func() (out []string) {
		rows, _ := d.Query(`SELECT show||':'||COUNT(*) FROM media GROUP BY show ORDER BY show`)
		defer rows.Close()
		for rows.Next() {
			var s string
			rows.Scan(&s)
			out = append(out, s)
		}
		return
	}
	sc.Scan(ctx, 1)
	if got := shows(); len(got) != 2 || got[0] != "Ghosts (2021):5" || got[1] != "Ghosts (UK):1" {
		t.Fatalf("after first scan: %v (lookups %v)", got, queries)
	}
	// Each show remembers its TMDb number, so requests know it is on the server.
	var us, uk int
	d.QueryRow(`SELECT COUNT(*) FROM media WHERE show='Ghosts (2021)' AND tmdb_id=1`).Scan(&us)
	d.QueryRow(`SELECT COUNT(*) FROM media WHERE show='Ghosts (UK)' AND tmdb_id=2`).Scan(&uk)
	if us != 5 || uk != 1 {
		t.Fatalf("TMDb numbers: US %d of 5, UK %d of 1", us, uk)
	}
	// A later scan keeps them together and does not look them up again.
	queries = nil
	sc.Scan(ctx, 1)
	if got := shows(); len(got) != 2 || got[0] != "Ghosts (2021):5" || len(queries) != 0 {
		t.Fatalf("after second scan: %v, lookups %v", got, queries)
	}
}

func TestUnreadableSubfolderKeepsItems(t *testing.T) {
	if os.Geteuid() <= 0 { // root reads anything; Windows has no chmod
		t.Skip("needs an ordinary user on Linux or macOS")
	}
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	shows := t.TempDir()
	sub := filepath.Join(shows, "Doctor Who (2005)")
	os.MkdirAll(sub, 0o755)
	os.WriteFile(filepath.Join(sub, "Doctor.Who.2005.S01E01.mkv"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(shows, "Ghosts.US.S01E01.mkv"), []byte("x"), 0o644)
	d.Exec(`INSERT INTO libraries(id,name,kind,path) VALUES(1,'T','show',?)`, shows)
	sc := &scanner.Scanner{DB: d}
	if a, _, err := sc.Scan(context.Background(), 1); err != nil || a != 2 {
		t.Fatalf("first scan: %d %v", a, err)
	}
	os.Chmod(sub, 0)
	defer os.Chmod(sub, 0o755)
	if _, r, err := sc.Scan(context.Background(), 1); err != nil || r != 0 {
		t.Fatalf("a folder that cannot be read lost %d items (%v)", r, err)
	}
}
