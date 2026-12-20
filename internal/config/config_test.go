package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPortMigration(t *testing.T) {
	for _, tc := range []struct {
		name, saved string
		port, https int
	}{
		{"fresh install", ``, 2026, 2027},
		{"v1.0.0 defaults", `{"port":8096,"httpsPort":8920}`, 2026, 2027},
		{"v1.0.2 defaults", `{"port":2026,"httpsPort":8920,"schema":1}`, 2026, 2027},
		{"custom ports kept", `{"port":9000,"httpsPort":9443}`, 9000, 9443},
		{"https off kept", `{"port":2026,"httpsPort":0,"schema":1}`, 2026, 0},
		{"chosen again after migration", `{"port":8096,"httpsPort":8920,"schema":2}`, 8096, 8920},
	} {
		dir := t.TempDir()
		if tc.saved != "" {
			os.WriteFile(filepath.Join(dir, "config.json"), []byte(tc.saved), 0o644)
		}
		c, err := Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if c.Port != tc.port || c.HTTPSPort != tc.https {
			t.Errorf("%s: ports %d/%d, want %d/%d", tc.name, c.Port, c.HTTPSPort, tc.port, tc.https)
		}
		if c2, _ := Load(dir); c2.Port != tc.port || c2.HTTPSPort != tc.https {
			t.Errorf("%s: ports changed on second load", tc.name)
		}
	}
}

func TestRestoreKeepsThisPC(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"port":3000,"httpsPort":3001,"dlnaUuid":"this-pc","serverName":"Now","pass":{"server":"srv-this","key":"K"},"tasks":{"scan":{"mode":"off"}}}`), 0o644)
	restore := []byte(`{"port":4000,"httpsPort":4001,"dlnaUuid":"other-pc","serverName":"Then","dvrAfter":7,"pass":{"server":"srv-other"},"tasks":{"backup":{"mode":"daily","at":"03:00"}}}`)
	os.WriteFile(filepath.Join(dir, "config.json.restore"), restore, 0o644)
	// Without a database restore the settings file is a leftover and is ignored.
	c, err := Load(dir)
	if err != nil || c.ServerName != "Now" {
		t.Fatalf("applied without a database restore: %+v %v", c, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.json.restore")); err == nil {
		t.Fatal("leftover kept")
	}
	os.WriteFile(filepath.Join(dir, "config.json.restore"), restore, 0o644)
	os.WriteFile(filepath.Join(dir, "aurora.db.restore"), []byte("x"), 0o644)
	if c, err = Load(dir); err != nil {
		t.Fatal(err)
	}
	if c.ServerName != "Then" || c.DVRAfter != 7 || c.Tasks["backup"].Mode != "daily" || c.Tasks["scan"].Mode != "" {
		t.Fatalf("settings not restored: %+v", c)
	}
	if c.Port != 3000 || c.HTTPSPort != 3001 || c.DLNAUUID != "this-pc" || c.Pass.Server != "srv-this" || c.Pass.Key != "K" {
		t.Fatalf("this PC's own settings were replaced: %+v", c)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.json.restore")); err == nil {
		t.Fatal("restore file not removed")
	}
	if c, _ = Load(dir); c.ServerName != "Then" {
		t.Fatalf("restored settings not saved: %q", c.ServerName)
	}
}
