// Package db wraps the SQLite store.
package db

import (
	"database/sql"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func Open(dataDir string) (*sql.DB, error) {
	d, err := sql.Open("sqlite", "file:"+filepath.ToSlash(filepath.Join(dataDir, "aurora.db"))+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	d.SetMaxOpenConns(4)
	if _, err := d.Exec(schema); err != nil {
		return nil, err
	}
	// Columns added after the first release; "duplicate column" on later starts is expected.
	for _, col := range []string{
		"match_at INTEGER NOT NULL DEFAULT 0", // when automatic matching last looked this item up
		"manual INTEGER NOT NULL DEFAULT 0",   // an admin picked the match by hand; never overwrite it
	} {
		d.Exec("ALTER TABLE media ADD COLUMN " + col)
	}
	// Wide artwork for the home screen. When the column is new, existing items are looked up
	// once more so they get theirs.
	if _, err := d.Exec("ALTER TABLE media ADD COLUMN backdrop TEXT NOT NULL DEFAULT ''"); err == nil {
		d.Exec("UPDATE media SET match_at=0 WHERE manual=0")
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
CREATE TABLE IF NOT EXISTS mylist(
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  kind TEXT NOT NULL CHECK(kind IN('media','show')), ref TEXT NOT NULL, added_at INTEGER NOT NULL,
  PRIMARY KEY(user_id, kind, ref));
`
