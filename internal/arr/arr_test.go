package arr

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fake is a tiny Radarr and Sonarr: it knows one movie and one series and records what it is sent.
type fake struct {
	mu       sync.Mutex
	movies   []map[string]any
	series   []map[string]any
	commands []map[string]any
	updates  int
	sonarrV3 bool
	wrongKey bool
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("X-Api-Key") != "key" || f.wrongKey {
		w.WriteHeader(401)
		return
	}
	read := func() map[string]any {
		var m map[string]any
		json.NewDecoder(r.Body).Decode(&m)
		return m
	}
	send := func(v any) { json.NewEncoder(w).Encode(v) }
	p := r.URL.Path
	switch {
	case p == "/api/v3/system/status":
		send(map[string]any{"appName": "Radarr", "version": "5.1.0"})
	case p == "/api/v3/qualityprofile":
		send([]map[string]any{{"id": 4, "name": "HD-1080p"}})
	case p == "/api/v3/rootfolder":
		send([]map[string]any{{"id": 1, "path": "D:\\Movies", "freeSpace": 1 << 40}})
	case p == "/api/v3/movie" && r.Method == "GET":
		out := []map[string]any{}
		for _, m := range f.movies {
			if int64(m["tmdbId"].(float64)) == 603 && r.URL.Query().Get("tmdbId") == "603" {
				out = append(out, m)
			}
		}
		send(out)
	case p == "/api/v3/movie/lookup/tmdb":
		send(map[string]any{"title": "The Matrix", "tmdbId": 603, "year": 1999, "images": []any{}})
	case p == "/api/v3/movie" && r.Method == "POST":
		m := read()
		m["id"] = float64(11)
		f.movies = append(f.movies, m)
		send(m)
	case strings.HasPrefix(p, "/api/v3/movie/") && r.Method == "PUT":
		f.updates++
		send(read())
	case p == "/api/v3/series" && r.Method == "GET":
		out := []map[string]any{}
		for _, s := range f.series {
			if r.URL.Query().Get("tvdbId") == "81189" {
				out = append(out, s)
			}
		}
		send(out)
	case p == "/api/v3/series/lookup":
		send([]map[string]any{{"title": "Breaking Bad", "tvdbId": 81189, "seasons": []any{
			map[string]any{"seasonNumber": 0, "monitored": true}, map[string]any{"seasonNumber": 1, "monitored": true}, map[string]any{"seasonNumber": 2, "monitored": true}}}})
	case p == "/api/v3/languageprofile":
		if !f.sonarrV3 {
			w.WriteHeader(404)
			return
		}
		send([]map[string]any{{"id": 1, "name": "English"}})
	case p == "/api/v3/series" && r.Method == "POST":
		s := read()
		s["id"] = float64(21)
		f.series = append(f.series, s)
		send(s)
	case strings.HasPrefix(p, "/api/v3/series/") && r.Method == "PUT":
		f.updates++
		s := read()
		f.series[0] = s
		send(s)
	case p == "/api/v3/command":
		f.commands = append(f.commands, read())
		send(map[string]any{"id": 1})
	case p == "/api/v3/queue":
		send(map[string]any{"records": []any{
			map[string]any{"size": 1000.0, "sizeleft": 250.0, "timeleft": "00:12:30", "status": "downloading", "movie": map[string]any{"tmdbId": 603}},
			map[string]any{"size": 500.0, "sizeleft": 500.0, "timeleft": "1.02:00:00", "status": "queued", "series": map[string]any{"tvdbId": 81189}, "episode": map[string]any{"seasonNumber": 2}},
		}})
	default:
		w.WriteHeader(404)
	}
}

func TestRadarr(t *testing.T) {
	f := &fake{}
	ts := httptest.NewServer(f)
	defer ts.Close()
	c := New(ts.URL+"/", "key")
	ctx := context.Background()
	if st, err := c.Status(ctx); err != nil || st.Version != "5.1.0" {
		t.Fatalf("status %+v %v", st, err)
	}
	if p, err := c.Profiles(ctx); err != nil || len(p) != 1 || p[0].Name != "HD-1080p" {
		t.Fatalf("profiles %+v %v", p, err)
	}
	if err := c.AddMovie(ctx, MovieOpts{TMDBID: 603, Profile: 4, Root: "D:\\Movies", Search: true}); err != nil {
		t.Fatal(err)
	}
	if len(f.movies) != 1 {
		t.Fatal("movie not added")
	}
	m := f.movies[0]
	if m["qualityProfileId"].(float64) != 4 || m["rootFolderPath"] != "D:\\Movies" || m["minimumAvailability"] != "released" || m["monitored"] != true ||
		m["addOptions"].(map[string]any)["searchForMovie"] != true {
		t.Fatalf("sent %+v", m)
	}
	// Asking again for a movie Radarr already has: monitored again and searched, not added twice.
	f.movies[0]["monitored"] = false
	if err := c.AddMovie(ctx, MovieOpts{TMDBID: 603, Profile: 4, Root: "D:\\Movies", Search: true}); err != nil {
		t.Fatal(err)
	}
	if len(f.movies) != 1 || f.updates != 1 || len(f.commands) != 1 || f.commands[0]["name"] != "MoviesSearch" {
		t.Fatalf("second add: %d movies, %d updates, commands %v", len(f.movies), f.updates, f.commands)
	}
	q, err := c.Queue(ctx, "radarr")
	if err != nil || len(q) != 2 || q[0].TMDBID != 603 || q[0].Left != 250 || q[0].ETA != 12*time.Minute+30*time.Second || q[1].ETA != 26*time.Hour || q[1].Season != 2 {
		t.Fatalf("queue %+v %v", q, err)
	}
	f.wrongKey = true
	if _, err := c.Status(ctx); err == nil || !strings.Contains(err.Error(), "API key") {
		t.Fatalf("wrong key: %v", err)
	}
}

func TestSonarr(t *testing.T) {
	f := &fake{sonarrV3: true}
	ts := httptest.NewServer(f)
	defer ts.Close()
	c := New(ts.URL, "key")
	ctx := context.Background()
	if err := c.AddSeries(ctx, SeriesOpts{TVDBID: 81189, Seasons: []int{2}, Profile: 4, Root: "D:\\TV", SeasonFolders: true, Search: true}); err != nil {
		t.Fatal(err)
	}
	s := f.series[0]
	mon := map[float64]bool{}
	for _, x := range s["seasons"].([]any) {
		m := x.(map[string]any)
		mon[m["seasonNumber"].(float64)] = m["monitored"].(bool)
	}
	if mon[0] || mon[1] || !mon[2] || s["seriesType"] != "standard" || s["languageProfileId"].(float64) != 1 || s["seasonFolder"] != true {
		t.Fatalf("sent %+v", s)
	}
	// Season 1 later: Sonarr keeps season 2 and adds season 1, and looks for it.
	if err := c.AddSeries(ctx, SeriesOpts{TVDBID: 81189, Seasons: []int{1}, Search: true}); err != nil {
		t.Fatal(err)
	}
	mon = map[float64]bool{}
	for _, x := range f.series[0]["seasons"].([]any) {
		m := x.(map[string]any)
		mon[m["seasonNumber"].(float64)] = m["monitored"].(bool)
	}
	if len(f.series) != 1 || !mon[1] || !mon[2] || mon[0] || len(f.commands) != 1 || f.commands[0]["name"] != "SeasonSearch" || f.commands[0]["seasonNumber"].(float64) != 1 {
		t.Fatalf("second add: %v, commands %v", mon, f.commands)
	}
}
