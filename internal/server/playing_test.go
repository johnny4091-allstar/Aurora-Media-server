package server

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/db"
)

// A player that stops reporting must leave Now Playing quickly, paused or not,
// and come back if it turns out to be alive after all.
func TestNowPlayingExpires(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	s := &Server{DB: d}
	r := httptest.NewRequest("POST", "/api/media/7/progress", nil)
	key, now := playKey(r), time.Now()
	add := func(paused bool, quiet time.Duration) {
		s.play.list = map[string]*nowPlaying{key: {Key: key, MediaID: 7, Paused: paused, updated: now.Add(-quiet)}}
	}
	for _, c := range []struct {
		paused bool
		quiet  time.Duration
		stays  bool
	}{{false, 60 * time.Second, true}, {false, 80 * time.Second, false}, {true, 2 * time.Minute, true}, {true, 3 * time.Minute, false}} {
		add(c.paused, c.quiet)
		s.reapOnce(now)
		if got := len(s.play.list) == 1; got != c.stays {
			t.Errorf("paused=%v quiet for %v: still listed=%v, want %v", c.paused, c.quiet, got, c.stays)
		}
	}
	// the dropped player reports again: it is watching after all
	s.touchPlay(r, 7, 120, 600, false, false)
	if n := s.play.list[key]; n == nil || n.Position != 120 {
		t.Fatalf("a player that came back was not listed again: %+v", s.play.list)
	}
	// and a stop removes it for good
	s.touchPlay(r, 7, 130, 600, false, true)
	s.touchPlay(r, 7, 131, 600, false, false)
	if len(s.play.list) != 0 {
		t.Fatalf("a stopped player is still listed: %+v", s.play.list)
	}
}
