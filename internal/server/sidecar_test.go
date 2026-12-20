package server

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestSidecarSubsOddNames(t *testing.T) {
	dir := t.TempDir()
	video := filepath.Join(dir, "Film [2020] (Remastered) {1}.mkv")
	for _, n := range []string{"Film [2020] (Remastered) {1}.mkv", "Film [2020] (Remastered) {1}.en.srt", "Film [2020] (Remastered) {1}.VTT",
		"Film [2020] (Remastered) {1}.nfo", "Film [2020] (Remastered) {1} extra.srt", "Other.srt"} {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := sidecarSubs(video)
	for i := range got {
		got[i] = filepath.Base(got[i])
	}
	sort.Strings(got)
	if len(got) != 2 || got[0] != "Film [2020] (Remastered) {1}.VTT" || got[1] != "Film [2020] (Remastered) {1}.en.srt" {
		t.Fatalf("sidecarSubs = %q", got)
	}
}
