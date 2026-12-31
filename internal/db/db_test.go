package db

import (
	"os"
	"path/filepath"
	"testing"
)

// A restored file that is not a database does not stop Aurora from starting: the one from
// before comes back.
func TestBadRestoreFallsBack(t *testing.T) {
	dir := t.TempDir()
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`INSERT INTO users(name,hash,admin,created_at) VALUES('kept','x',1,0)`); err != nil {
		t.Fatal(err)
	}
	d.Close()
	os.WriteFile(filepath.Join(dir, "aurora.db.restore"), []byte("this is not a database at all, not even close to one"), 0o644)
	d, err = Open(dir)
	if err != nil {
		t.Fatalf("did not start after a bad restore: %v", err)
	}
	defer d.Close()
	var name string
	if d.QueryRow(`SELECT name FROM users`).Scan(&name); name != "kept" {
		t.Fatalf("the database from before did not come back: %q", name)
	}
}
