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
