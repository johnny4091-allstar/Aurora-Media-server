// Package db wraps the SQLite store.
package db

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func Open(dataDir string) (*sql.DB, error) {
	// A restore asked for in the admin panel: swap the restored database in before opening it.
	live, restored := filepath.Join(dataDir, "aurora.db"), filepath.Join(dataDir, "aurora.db.restore")
	swapped := false
	if _, err := os.Stat(restored); err == nil {
		swapped = true
		// The copy kept from before keeps its write-ahead log, which may hold the latest changes.
		before := live + ".before-restore"
		os.Remove(before + "-wal")
		os.Remove(before + "-shm")
		os.Rename(live, before)
		os.Rename(live+"-wal", before+"-wal")
		os.Remove(live + "-shm")
		if err := os.Rename(restored, live); err != nil {
			os.Rename(before, live)
			os.Rename(before+"-wal", live+"-wal")
			swapped = false
		}
	}
	d, err := open(dataDir)
	if err != nil && swapped {
		// The restored copy does not open: put back the database from before, so Aurora starts.
		before := live + ".before-restore"
		os.Rename(live, live+".bad-restore")
		os.Remove(live + "-wal")
		os.Remove(live + "-shm")
		os.Rename(before, live)
		os.Rename(before+"-wal", live+"-wal")
		d, err = open(dataDir)
	}
	if err != nil {
		return nil, err
	}
	// A library can have several folders; libraries made before that have just the one.
	d.Exec("INSERT OR IGNORE INTO library_paths(library_id,path) SELECT id,path FROM libraries l WHERE NOT EXISTS(SELECT 1 FROM library_paths p WHERE p.library_id=l.id)")
	// The hidden library holds finished live TV recordings; it is never scanned or listed.
	d.Exec("ALTER TABLE libraries ADD COLUMN hidden INTEGER NOT NULL DEFAULT 0")
	// Columns added after the first release; "duplicate column" on later starts is expected.
	for _, col := range []string{
		"match_at INTEGER NOT NULL DEFAULT 0", // when automatic matching last looked this item up
		"manual INTEGER NOT NULL DEFAULT 0",   // an admin picked the match by hand; never overwrite it
	} {
		d.Exec("ALTER TABLE media ADD COLUMN " + col)
	}
	// What each signed-in device is, for the Devices page.
	for _, col := range []string{"app TEXT NOT NULL DEFAULT ''", "device TEXT NOT NULL DEFAULT ''", "ip TEXT NOT NULL DEFAULT ''",
		"created_at INTEGER NOT NULL DEFAULT 0", "last_seen INTEGER NOT NULL DEFAULT 0"} {
		d.Exec("ALTER TABLE sessions ADD COLUMN " + col)
	}
	// Wide artwork for the home screen. When the column is new, existing items are looked up
	// once more so they get theirs.
	if _, err := d.Exec("ALTER TABLE media ADD COLUMN backdrop TEXT NOT NULL DEFAULT ''"); err == nil {
		d.Exec("UPDATE media SET match_at=0 WHERE manual=0")
	}
	// The TMDb number of each movie and show, so requests know what is already on the server.
	// When the column is new, existing items are looked up once more to get theirs.
	if _, err := d.Exec("ALTER TABLE media ADD COLUMN tmdb_id INTEGER NOT NULL DEFAULT 0"); err == nil {
		d.Exec("UPDATE media SET match_at=0 WHERE manual=0 AND kind IN('movie','show')")
	}
	d.Exec("CREATE INDEX IF NOT EXISTS media_tmdb ON media(tmdb_id)")
	// Genres and audience rating, shown under each title. When the columns are new, existing
	// movies and shows are looked up once more to get theirs.
	d.Exec("ALTER TABLE media ADD COLUMN rating REAL NOT NULL DEFAULT 0")
	if _, err := d.Exec("ALTER TABLE media ADD COLUMN genres TEXT NOT NULL DEFAULT ''"); err == nil {
		d.Exec("UPDATE media SET match_at=0 WHERE manual=0 AND kind IN('movie','show')")
	}
	return d, nil
}

const schema = `
CREATE TABLE IF NOT EXISTS users(
  id INTEGER PRIMARY KEY, name TEXT UNIQUE NOT NULL COLLATE NOCASE,
  hash TEXT NOT NULL, admin INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS sessions(
  token TEXT PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, expires INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS libraries(
  id INTEGER PRIMARY KEY, name TEXT NOT NULL, kind TEXT NOT NULL CHECK(kind IN('movie','show','music')), path TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS library_paths(
  library_id INTEGER NOT NULL REFERENCES libraries(id) ON DELETE CASCADE, path TEXT NOT NULL, PRIMARY KEY(library_id, path));
CREATE TABLE IF NOT EXISTS media(
  id INTEGER PRIMARY KEY, library_id INTEGER NOT NULL REFERENCES libraries(id) ON DELETE CASCADE,
  path TEXT UNIQUE NOT NULL, kind TEXT NOT NULL, title TEXT NOT NULL, year INTEGER, show TEXT,
  season INTEGER, episode INTEGER, artist TEXT, album TEXT, duration REAL DEFAULT 0, size INTEGER, mtime INTEGER,
  overview TEXT DEFAULT '', poster TEXT DEFAULT '', added_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS media_lib ON media(library_id);
CREATE INDEX IF NOT EXISTS media_show ON media(show);
CREATE TABLE IF NOT EXISTS progress(
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  media_id INTEGER NOT NULL REFERENCES media(id) ON DELETE CASCADE,
  position REAL NOT NULL DEFAULT 0, watched INTEGER NOT NULL DEFAULT 0, updated_at INTEGER NOT NULL,
  PRIMARY KEY(user_id, media_id));
CREATE TABLE IF NOT EXISTS activity(
  id INTEGER PRIMARY KEY AUTOINCREMENT, at INTEGER NOT NULL, kind TEXT NOT NULL, level TEXT NOT NULL DEFAULT 'info',
  user TEXT NOT NULL DEFAULT '', text TEXT NOT NULL, detail TEXT NOT NULL DEFAULT '');
CREATE TABLE IF NOT EXISTS api_keys(
  id INTEGER PRIMARY KEY, name TEXT NOT NULL, hash TEXT NOT NULL UNIQUE, hint TEXT NOT NULL, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at INTEGER NOT NULL, last_used INTEGER NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS prefs(user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE, data TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS task_runs(id TEXT PRIMARY KEY, last_at INTEGER NOT NULL, last_ms INTEGER NOT NULL, ok INTEGER NOT NULL, result TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS show_alias(
  library_id INTEGER NOT NULL REFERENCES libraries(id) ON DELETE CASCADE, name TEXT NOT NULL, canonical TEXT NOT NULL,
  PRIMARY KEY(library_id, name));
CREATE TABLE IF NOT EXISTS mylist(
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  kind TEXT NOT NULL CHECK(kind IN('media','show')), ref TEXT NOT NULL, added_at INTEGER NOT NULL,
  PRIMARY KEY(user_id, kind, ref));
`

// open opens the database and makes sure its tables exist.
func open(dataDir string) (*sql.DB, error) {
	d, err := sql.Open("sqlite", "file:"+filepath.ToSlash(filepath.Join(dataDir, "aurora.db"))+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	d.SetMaxOpenConns(4)
	if _, err := d.Exec(schema); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}
