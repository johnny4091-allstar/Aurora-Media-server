package requests

import (
	"database/sql"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// OpenDB opens Aurora Requests' own database. People are the accounts of the Aurora Media
// Server it is connected to, under the same numbers; only their request rights live here.
func OpenDB(dataDir string) (*sql.DB, error) {
	d, err := sql.Open("sqlite", "file:"+filepath.ToSlash(filepath.Join(dataDir, "requests.db"))+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	d.SetMaxOpenConns(4)
	if _, err := d.Exec(schema); err != nil {
		return nil, err
	}
	return d, nil
}

const schema = `
CREATE TABLE IF NOT EXISTS users(
  id INTEGER PRIMARY KEY, name TEXT NOT NULL, admin INTEGER NOT NULL DEFAULT 0,
  perms INTEGER NOT NULL DEFAULT -1, movie_quota INTEGER NOT NULL DEFAULT -1, movie_days INTEGER NOT NULL DEFAULT -1,
  tv_quota INTEGER NOT NULL DEFAULT -1, tv_days INTEGER NOT NULL DEFAULT -1, email TEXT NOT NULL DEFAULT '');
CREATE TABLE IF NOT EXISTS sessions(
  token TEXT PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, expires INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS requests(
  id INTEGER PRIMARY KEY, kind TEXT NOT NULL CHECK(kind IN('movie','tv')), tmdb_id INTEGER NOT NULL, tvdb_id INTEGER NOT NULL DEFAULT 0,
  title TEXT NOT NULL, year INTEGER NOT NULL DEFAULT 0, poster TEXT NOT NULL DEFAULT '', backdrop TEXT NOT NULL DEFAULT '',
  seasons TEXT NOT NULL DEFAULT '[]', status TEXT NOT NULL, note TEXT NOT NULL DEFAULT '',
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, by_id INTEGER NOT NULL DEFAULT 0,
  service TEXT NOT NULL DEFAULT '', profile INTEGER NOT NULL DEFAULT 0, root TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL, available_at INTEGER NOT NULL DEFAULT 0);
CREATE INDEX IF NOT EXISTS requests_tmdb ON requests(kind, tmdb_id);
CREATE INDEX IF NOT EXISTS requests_user ON requests(user_id, created_at);
CREATE TABLE IF NOT EXISTS issues(
  id INTEGER PRIMARY KEY, kind TEXT NOT NULL, tmdb_id INTEGER NOT NULL DEFAULT 0, media_id INTEGER NOT NULL DEFAULT 0, show TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL, poster TEXT NOT NULL DEFAULT '', backdrop TEXT NOT NULL DEFAULT '', season INTEGER NOT NULL DEFAULT 0, episode INTEGER NOT NULL DEFAULT 0,
  type TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'open', user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS issue_comments(
  id INTEGER PRIMARY KEY, issue_id INTEGER NOT NULL REFERENCES issues(id) ON DELETE CASCADE, user_id INTEGER NOT NULL DEFAULT 0,
  text TEXT NOT NULL, created_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS notices(
  id INTEGER PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, at INTEGER NOT NULL, kind TEXT NOT NULL,
  text TEXT NOT NULL, link TEXT NOT NULL DEFAULT '', image TEXT NOT NULL DEFAULT '', seen INTEGER NOT NULL DEFAULT 0);
CREATE INDEX IF NOT EXISTS notices_user ON notices(user_id, id);
CREATE TABLE IF NOT EXISTS watchlist(
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, kind TEXT NOT NULL, tmdb_id INTEGER NOT NULL,
  title TEXT NOT NULL, year INTEGER NOT NULL DEFAULT 0, poster TEXT NOT NULL DEFAULT '', added_at INTEGER NOT NULL,
  PRIMARY KEY(user_id, kind, tmdb_id));
CREATE TABLE IF NOT EXISTS blocklist(
  kind TEXT NOT NULL, tmdb_id INTEGER NOT NULL, title TEXT NOT NULL, year INTEGER NOT NULL DEFAULT 0, poster TEXT NOT NULL DEFAULT '',
  user_id INTEGER NOT NULL DEFAULT 0, added_at INTEGER NOT NULL, PRIMARY KEY(kind, tmdb_id));
CREATE TABLE IF NOT EXISTS activity(
  id INTEGER PRIMARY KEY AUTOINCREMENT, at INTEGER NOT NULL, level TEXT NOT NULL DEFAULT 'info', user TEXT NOT NULL DEFAULT '', text TEXT NOT NULL, detail TEXT NOT NULL DEFAULT '');
`
