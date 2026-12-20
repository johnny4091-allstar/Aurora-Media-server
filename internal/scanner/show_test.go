package scanner

import (
	"path/filepath"
	"testing"
)

func TestCanonShow(t *testing.T) {
	for in, want := range map[string]string{
		"Battlestar Galactica": "Battlestar Galactica", "Spartacus": "Spartacus", "Lassie": "Lassie", "This Is Us": "This Is Us",
		"This.Is.Us": "This Is Us", "Shameless (us)": "Shameless (US)", "Ghosts[UK]": "Ghosts (UK)", "Ghosts2021": "Ghosts2021",
		"Ghosts US": "Ghosts (US)", "Ghosts (US)": "Ghosts (US)", "Ghosts.us": "Ghosts (US)",
		"Ghosts 2021": "Ghosts (2021)", "Ghosts (2021)": "Ghosts (2021)", "1923": "1923",
		"The Office UK": "The Office (UK)", "Breaking Bad": "Breaking Bad", "Doctor Who 2005": "Doctor Who (2005)",
	} {
		if got := CanonShow(in); got != want {
			t.Errorf("CanonShow(%q) = %q, want %q", in, got, want)
		}
	}
	if ShowKey("Ghosts (US)") != ShowKey("Ghosts (2021)") || ShowKey("Ghosts") == ShowKey("Ghost Story") {
		t.Error("ShowKey")
	}
}

func TestShowFolderWins(t *testing.T) {
	j := func(p ...string) string {
		return filepath.Join(append([]string{string(filepath.Separator), "tv"}, p...)...)
	}
	for p, want := range map[string]string{
		j("Ghosts (US)", "Season 1", "Ghosts.2021.S01E01.mkv"): "Ghosts (US)",
		j("Ghosts (US)", "Season 2", "Ghosts US S02E01.mkv"):   "Ghosts (US)",
		j("Ghosts (US)", "Ghosts S01E03.mkv"):                  "Ghosts (US)",
		j("New downloads", "Ghosts.2021.S01E04.mkv"):           "Ghosts (2021)",
		j("Lost", "Season 1", "S01E02.mkv"):                    "Lost",
		j("Ghosts.US.S01E05.mkv"):                              "Ghosts (US)",
	} {
		if got := ParseVideo(p, "show").Show; got != want {
			t.Errorf("%s: show %q, want %q", p, got, want)
		}
	}
}
