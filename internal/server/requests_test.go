package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeTMDb answers the few TMDb calls the request tests make.
func fakeTMDb(t *testing.T) *httptest.Server {
	pages := map[string]string{
		"/movie/603": `{"id":603,"title":"The Matrix","release_date":"1999-03-30","poster_path":"/m.jpg","backdrop_path":"/mb.jpg","overview":"Neo wakes up.",
			"genres":[{"id":28,"name":"Action"}],"credits":{"cast":[{"id":6384,"name":"Keanu Reeves","character":"Neo","profile_path":"/k.jpg"}],"crew":[{"id":9339,"name":"Lana Wachowski","job":"Director"}]},
			"recommendations":{"results":[{"id":604,"title":"The Matrix Reloaded","release_date":"2003-05-15"}]},"similar":{"results":[]},
			"videos":{"results":[{"key":"vKQi3bBA1y8","site":"YouTube","type":"Trailer","official":true}]},
			"release_dates":{"results":[{"iso_3166_1":"US","release_dates":[{"certification":"R","type":3}]}]},"external_ids":{"imdb_id":"tt0133093"}}`,
		"/tv/1396": `{"id":1396,"name":"Breaking Bad","first_air_date":"2008-01-20","poster_path":"/bb.jpg","original_language":"en","genres":[{"id":18,"name":"Drama"}],
			"seasons":[{"season_number":0,"episode_count":5},{"season_number":1,"episode_count":2},{"season_number":2,"episode_count":2},{"season_number":3,"episode_count":2}],
			"last_episode_to_air":{"season_number":3,"episode_number":1},"external_ids":{"tvdb_id":81189},
			"aggregate_credits":{"cast":[{"id":17419,"name":"Bryan Cranston","roles":[{"character":"Walter White"}]}]},"recommendations":{"results":[]},"similar":{"results":[]}}`,
		"/trending/all/week": `{"page":1,"total_pages":1,"results":[{"id":603,"media_type":"movie","title":"The Matrix","release_date":"1999-03-30"},
			{"id":1396,"media_type":"tv","name":"Breaking Bad","first_air_date":"2008-01-20"},{"id":999,"media_type":"movie","title":"Blocked Film"},
			{"id":5,"media_type":"person","name":"Someone"}]}`,
		"/tv/1396/season/2": `{"episodes":[{"episode_number":1,"name":"Seven Thirty-Seven"},{"episode_number":2,"name":"Grilled"}]}`,
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("api_key") != "k" {
			w.WriteHeader(401)
			return
		}
		if b, ok := pages[r.URL.Path]; ok {
			w.Write([]byte(b))
			return
		}
		w.WriteHeader(404)
	}))
	t.Cleanup(ts.Close)
	return ts
}

// fakeArr is a minimal Radarr and Sonarr that records what it was sent.
type fakeArr struct {
	mu     sync.Mutex
	movies []map[string]any
	series []map[string]any
}

func (f *fakeArr) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("X-Api-Key") != "secret-api-key-1234" {
		w.WriteHeader(401)
		return
	}
	send := func(v any) { json.NewEncoder(w).Encode(v) }
	read := func() map[string]any {
		var m map[string]any
		json.NewDecoder(r.Body).Decode(&m)
		return m
	}
	switch p := r.URL.Path; {
	case p == "/api/v3/system/status":
		send(map[string]any{"appName": "Radarr", "version": "5.0"})
	case p == "/api/v3/qualityprofile":
		send([]map[string]any{{"id": 4, "name": "HD-1080p"}})
	case p == "/api/v3/rootfolder":
		send([]map[string]any{{"id": 1, "path": "/media", "freeSpace": 1 << 40}})
	case p == "/api/v3/tag":
		send([]any{})
	case (p == "/api/v3/movie" || p == "/api/v3/series") && r.Method == "GET":
		send([]any{})
	case p == "/api/v3/movie/lookup/tmdb":
		send(map[string]any{"title": "The Matrix", "tmdbId": 603})
	case p == "/api/v3/series/lookup":
		send([]map[string]any{{"title": "Breaking Bad", "tvdbId": 81189, "seasons": []any{map[string]any{"seasonNumber": 1}, map[string]any{"seasonNumber": 2}}}})
	case p == "/api/v3/movie" && r.Method == "POST":
		f.movies = append(f.movies, read())
		send(map[string]any{"id": 1})
	case p == "/api/v3/series" && r.Method == "POST":
		f.series = append(f.series, read())
		send(map[string]any{"id": 1})
	case p == "/api/v3/queue":
		send(map[string]any{"records": []any{map[string]any{"size": 100.0, "sizeleft": 40.0, "timeleft": "00:05:00", "status": "downloading", "series": map[string]any{"tvdbId": 81189}}}})
	default:
		w.WriteHeader(404)
	}
}

// as signs in as someone else, with their own cookies.
func (e *env) as(name, pw string) *env {
	jar, _ := cookiejar.New(nil)
	e2 := *e
	e2.c = &http.Client{Jar: jar}
	if code := e2.do("POST", "/api/login", map[string]string{"name": name, "password": pw}, nil); code != 200 {
		e.t.Fatalf("login %s: %d", name, code)
	}
	return &e2
}

type reqItem struct {
	ID       int64  `json:"id"`
	Status   string `json:"status"`
	Seasons  []int  `json:"seasons"`
	User     string `json:"user"`
	Note     string `json:"note"`
	MediaID  int64  `json:"mediaId"`
	Download *struct {
		Pct int `json:"pct"`
	} `json:"download"`
}

func (e *env) requests(filter string) []reqItem {
	var out struct {
		Items []reqItem `json:"items"`
	}
	e.do("GET", "/api/requests?filter="+filter, nil, &out)
	return out.Items
}

func (e *env) waitStatus(id int64, want string) reqItem {
	for i := 0; i < 100; i++ {
		for _, it := range e.requests("") {
			if it.ID == id && it.Status == want {
				return it
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	e.t.Fatalf("request %d never became %s: %+v", id, want, e.requests(""))
	return reqItem{}
}

func (e *env) notices() []string {
	var out []struct {
		Text string `json:"text"`
	}
	e.do("GET", "/api/notices", nil, &out)
	var t []string
	for _, n := range out {
		t = append(t, n.Text)
	}
	return t
}

func TestRequestFlow(t *testing.T) {
	e := setup(t)
	tm := fakeTMDb(t)
	e.tm.Base = tm.URL
	fa := &fakeArr{}
	arrSrv := httptest.NewServer(fa)
	defer arrSrv.Close()
	hooks := make(chan map[string]any, 20)
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m map[string]any
		json.NewDecoder(r.Body).Decode(&m)
		hooks <- m
	}))
	defer hook.Close()

	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret1"}, nil)
	e.do("POST", "/api/users", map[string]any{"name": "Sam", "password": "secret2"}, nil)
	sam := e.as("Sam", "secret2")
	var me struct {
		Perms int `json:"perms"`
	}
	sam.do("GET", "/api/me", nil, &me)
	if me.Perms != 1|2|16 {
		t.Fatalf("default permissions %d", me.Perms)
	}

	// A movie: requested, approved, sent to Radarr, and ready once it is in a library.
	var r1 reqItem
	if code := sam.do("POST", "/api/requests", map[string]any{"kind": "movie", "tmdbId": 603}, &r1); code != 201 || r1.Status != "pending" {
		t.Fatalf("request: %d %+v", code, r1)
	}
	if code := sam.do("POST", "/api/requests", map[string]any{"kind": "movie", "tmdbId": 603}, nil); code != 409 {
		t.Fatalf("second request for the same movie: %d", code)
	}
	if code := sam.do("POST", "/api/requests/"+i64(r1.ID)+"/approve", nil, nil); code != 403 {
		t.Fatalf("a viewer approved a request: %d", code)
	}
	var count map[string]int
	e.do("GET", "/api/requests/count", nil, &count)
	if count["pending"] != 1 || count["notices"] != 1 {
		t.Fatalf("counts %v", count)
	}
	if n := e.notices(); len(n) != 1 || !strings.Contains(n[0], "Sam requested The Matrix (1999)") {
		t.Fatalf("admin notices %v", n)
	}
	settings := map[string]any{
		"movieQuota": 0, "tvQuota": 1, "tvDays": 7,
		"services": []map[string]any{{"kind": "radarr", "name": "Movies", "url": arrSrv.URL, "apiKey": "secret-api-key-1234", "profile": 4, "root": "/media", "search": true, "default": true},
			{"kind": "sonarr", "name": "TV", "url": arrSrv.URL, "apiKey": "secret-api-key-1234", "profile": 4, "root": "/media"}},
		"notify": []map[string]any{{"kind": "webhook", "name": "Hook", "on": true, "url": hook.URL, "events": []string{"approved", "available"}}},
	}
	var saved struct {
		Settings struct {
			Services []struct {
				ID     string `json:"id"`
				APIKey string `json:"apiKey"`
			} `json:"services"`
			Notify []any `json:"notify"`
		} `json:"settings"`
	}
	if code := e.do("PUT", "/api/requests/settings", settings, &saved); code != 200 || len(saved.Settings.Services) != 2 || saved.Settings.Services[0].APIKey != "••••1234" || saved.Settings.Notify != nil {
		t.Fatalf("settings: %d %+v", code, saved)
	}
	// Secrets never come back to the browser.
	var raw map[string]any
	e.do("GET", "/api/requests/settings", nil, &raw)
	if b, _ := json.Marshal(raw); strings.Contains(string(b), "secret-api-key") {
		t.Fatalf("a secret was sent back: %s", b)
	}
	// Saving the masked key back keeps the real one.
	settings["services"].([]map[string]any)[0]["id"] = saved.Settings.Services[0].ID
	settings["services"].([]map[string]any)[0]["apiKey"] = "••••1234"
	settings["services"].([]map[string]any)[1]["id"] = saved.Settings.Services[1].ID
	settings["services"].([]map[string]any)[1]["apiKey"] = "••••1234"
	e.do("PUT", "/api/requests/settings", settings, nil)
	var probe struct {
		Profiles []struct {
			Name string `json:"name"`
		} `json:"profiles"`
	}
	if code := e.do("POST", "/api/requests/probe", map[string]any{"id": saved.Settings.Services[0].ID, "kind": "radarr", "url": arrSrv.URL, "apiKey": "••••1234"}, &probe); code != 200 || len(probe.Profiles) != 1 {
		t.Fatalf("probe: %d %+v", code, probe)
	}

	e.do("POST", "/api/requests/"+i64(r1.ID)+"/approve", nil, nil)
	e.waitStatus(r1.ID, "processing")
	fa.mu.Lock()
	if len(fa.movies) != 1 || fa.movies[0]["rootFolderPath"] != "/media" || fa.movies[0]["qualityProfileId"].(float64) != 4 {
		t.Fatalf("Radarr got %+v", fa.movies)
	}
	fa.mu.Unlock()
	if h := <-hooks; h["event"] != "approved" || h["subject"] != "The Matrix" {
		t.Fatalf("webhook %+v", h)
	}
	e.db.Exec(`INSERT INTO libraries(id,name,kind,path) VALUES(1,'Movies','movie','/m'),(2,'TV','show','/t')`)
	e.db.Exec(`INSERT INTO media(library_id,path,kind,title,year,added_at,tmdb_id) VALUES(1,'/m/matrix.mkv','movie','The Matrix',1999,1,603)`)
	e.do("POST", "/api/tasks/requests/run", nil, nil)
	done := e.waitStatus(r1.ID, "available")
	if done.MediaID == 0 {
		t.Fatalf("no link to the library item: %+v", done)
	}
	if h := <-hooks; h["event"] != "available" {
		t.Fatalf("webhook %+v", h)
	}
	if n := sam.notices(); len(n) < 2 || !strings.Contains(n[0], "ready to watch") || !strings.Contains(n[1], "was approved") {
		t.Fatalf("Sam's notices %v", n)
	}

	// A series: season 1 is on the server, so only the rest can be asked for, within the limit.
	for _, ep := range []string{"1|1", "1|2"} {
		e.db.Exec(`INSERT INTO media(library_id,path,kind,title,show,season,episode,added_at,tmdb_id) VALUES(2,?,'show','Pilot','Breaking Bad',?,?,1,1396)`,
			"/t/bb"+ep, ep[:1], ep[2:])
	}
	if code := sam.do("POST", "/api/requests", map[string]any{"kind": "tv", "tmdbId": 1396}, nil); code != 429 {
		t.Fatalf("two seasons over a limit of one: %d", code)
	}
	var r2 reqItem
	if code := sam.do("POST", "/api/requests", map[string]any{"kind": "tv", "tmdbId": 1396, "seasons": []int{1, 2}}, &r2); code != 201 || len(r2.Seasons) != 1 || r2.Seasons[0] != 2 {
		t.Fatalf("season request: %d %+v", code, r2)
	}
	var tv struct {
		Status  string `json:"status"`
		Seasons []struct {
			Number int    `json:"number"`
			Status string `json:"status"`
		} `json:"seasons"`
		Cast []struct {
			Role string `json:"role"`
		} `json:"cast"`
	}
	sam.do("GET", "/api/discover/tv/1396", nil, &tv)
	if tv.Status != "partial" || len(tv.Seasons) != 3 || tv.Seasons[0].Status != "available" || tv.Seasons[1].Status != "requested" || tv.Seasons[2].Status != "" ||
		len(tv.Cast) != 1 || tv.Cast[0].Role != "Walter White" {
		t.Fatalf("series page %+v", tv)
	}
	e.do("POST", "/api/requests/"+i64(r2.ID)+"/approve", nil, nil)
	e.waitStatus(r2.ID, "processing")
	fa.mu.Lock()
	if len(fa.series) != 1 || fa.series[0]["tvdbId"].(float64) != 81189 {
		t.Fatalf("Sonarr got %+v", fa.series)
	}
	fa.mu.Unlock()
	if it := e.waitStatus(r2.ID, "processing"); it.Download == nil || it.Download.Pct != 60 {
		t.Fatalf("download progress %+v", it.Download)
	}

	// Discover marks what is on the server and what is asked for, and hides blocked titles.
	e.do("PUT", "/api/blocklist", map[string]any{"kind": "movie", "id": 999, "title": "Blocked Film"}, nil)
	var page struct {
		Items []struct {
			ID     int64  `json:"id"`
			Kind   string `json:"kind"`
			Status string `json:"status"`
		} `json:"items"`
	}
	sam.do("GET", "/api/discover/list/trending", nil, &page)
	if len(page.Items) != 2 || page.Items[0].Status != "available" || page.Items[1].Status != "partial" {
		t.Fatalf("trending %+v", page.Items)
	}
	if code := sam.do("POST", "/api/requests", map[string]any{"kind": "movie", "tmdbId": 999}, nil); code != 403 {
		t.Fatalf("blocked title requested: %d", code)
	}

	// Without the right to request series, there is no asking.
	var users []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	e.do("GET", "/api/users", nil, &users)
	for _, u := range users {
		if u.Name == "Sam" {
			e.do("PUT", "/api/users/"+i64(u.ID)+"/access", map[string]any{"perms": 1, "movieQuota": -1, "movieDays": -1, "tvQuota": -1, "tvDays": -1}, nil)
		}
	}
	if code := sam.do("POST", "/api/requests", map[string]any{"kind": "tv", "tmdbId": 1396, "seasons": []int{3}}, nil); code != 403 {
		t.Fatalf("request without permission: %d", code)
	}
	// Sam sees only Sam's requests; there are two.
	if l := sam.requests(""); len(l) != 2 {
		t.Fatalf("Sam sees %d requests", len(l))
	}
}

func TestIssues(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret1"}, nil)
	e.do("POST", "/api/users", map[string]any{"name": "Sam", "password": "secret2"}, nil)
	e.do("POST", "/api/users", map[string]any{"name": "Kim", "password": "secret3"}, nil)
	sam, kim := e.as("Sam", "secret2"), e.as("Kim", "secret3")
	e.db.Exec(`INSERT INTO libraries(id,name,kind,path) VALUES(1,'TV','show','/t')`)
	res, _ := e.db.Exec(`INSERT INTO media(library_id,path,kind,title,show,season,episode,added_at) VALUES(1,'/t/x.mkv','show','Pilot','Severance',1,1,1)`)
	mid, _ := res.LastInsertId()
	var is struct {
		ID      int64  `json:"id"`
		Kind    string `json:"kind"`
		Title   string `json:"title"`
		Season  int    `json:"season"`
		Episode int    `json:"episode"`
	}
	if code := sam.do("POST", "/api/issues", map[string]any{"mediaId": mid, "type": "audio", "text": "Sound is out of sync"}, &is); code != 201 || is.Kind != "tv" || is.Title != "Severance" || is.Season != 1 || is.Episode != 1 {
		t.Fatalf("report: %d %+v", code, is)
	}
	if n := e.notices(); len(n) != 1 || !strings.Contains(n[0], "Sound is out of sync") {
		t.Fatalf("admin notices %v", n)
	}
	if code := kim.do("GET", "/api/issues/"+i64(is.ID), nil, nil); code != 404 {
		t.Fatalf("someone else's problem was visible: %d", code)
	}
	e.do("POST", "/api/issues/"+i64(is.ID)+"/comments", map[string]string{"text": "Fixed the file, try again"}, nil)
	e.do("PUT", "/api/issues/"+i64(is.ID), map[string]string{"status": "resolved"}, nil)
	var full struct {
		Status string `json:"status"`
		Thread []struct {
			User string `json:"user"`
			Text string `json:"text"`
		} `json:"thread"`
	}
	sam.do("GET", "/api/issues/"+i64(is.ID), nil, &full)
	if full.Status != "resolved" || len(full.Thread) != 3 || full.Thread[1].User != "admin" {
		t.Fatalf("thread %+v", full)
	}
	if n := sam.notices(); len(n) != 2 || !strings.Contains(n[0], "fixed") || !strings.Contains(n[1], "replied") {
		t.Fatalf("Sam's notices %v", n)
	}
}

func i64(n int64) string { return strconv.FormatInt(n, 10) }
