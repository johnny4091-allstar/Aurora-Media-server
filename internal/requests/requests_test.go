package requests_test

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

	"bytes"
	"io"

	"github.com/johnny4091-allstar/aurora-media-server/internal/meta"
	"github.com/johnny4091-allstar/aurora-media-server/internal/requests"
)

// fakeAurora stands in for Aurora Media Server: three accounts, an access key, and a library
// the test fills in.
type fakeAurora struct {
	mu     sync.Mutex
	movies []map[string]any
	shows  map[string]map[string]any // name -> {tmdb, eps}
	sig    int
}

var auroraUsers = []map[string]any{{"id": 1, "name": "admin", "admin": true, "pw": "secret1"}, {"id": 2, "name": "Sam", "admin": false, "pw": "secret2"}, {"id": 3, "name": "Kim", "admin": false, "pw": "secret3"}}

func (f *fakeAurora) addMovie(id, tmdb int, title string, year int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.movies = append(f.movies, map[string]any{"id": id, "tmdb": tmdb, "title": title, "year": year})
	f.sig++
}

func (f *fakeAurora) addEpisode(show string, tmdb, season, ep, id int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.shows == nil {
		f.shows = map[string]map[string]any{}
	}
	sh := f.shows[show]
	if sh == nil {
		sh = map[string]any{"name": show, "tmdb": tmdb, "eps": map[string]map[string]int{}}
		f.shows[show] = sh
	}
	eps := sh["eps"].(map[string]map[string]int)
	sn := strconv.Itoa(season)
	if eps[sn] == nil {
		eps[sn] = map[string]int{}
	}
	eps[sn][strconv.Itoa(ep)] = id
	f.sig++
}

func (f *fakeAurora) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	send := func(code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(v)
	}
	keyed := r.Header.Get("X-Aurora-Key") == "aur_testkey"
	switch r.URL.Path {
	case "/api/status":
		send(200, map[string]any{"version": "1.0.22", "id": "aurora-1"})
	case "/api/login":
		var b map[string]string
		json.NewDecoder(r.Body).Decode(&b)
		if b["name"] == "admin" && b["password"] == "secret1" {
			http.SetCookie(w, &http.Cookie{Name: "aurora_session", Value: "s1", Path: "/"})
			send(200, map[string]any{"id": 1, "name": "admin", "admin": true})
			return
		}
		send(401, map[string]string{"error": "wrong name or password"})
	case "/api/apikeys":
		if c, err := r.Cookie("aurora_session"); err != nil || c.Value != "s1" {
			send(401, map[string]string{"error": "not signed in"})
			return
		}
		send(201, map[string]string{"key": "aur_testkey"})
	case "/api/logout":
		send(200, map[string]bool{"ok": true})
	default:
		if !keyed {
			send(401, map[string]string{"error": "not signed in"})
			return
		}
		switch r.URL.Path {
		case "/api/me":
			send(200, map[string]any{"id": 1, "name": "admin", "admin": true})
		case "/api/users":
			out := []map[string]any{}
			for _, u := range auroraUsers {
				out = append(out, map[string]any{"id": u["id"], "name": u["name"], "admin": u["admin"]})
			}
			send(200, out)
		case "/api/auth/verify":
			var b map[string]string
			json.NewDecoder(r.Body).Decode(&b)
			for _, u := range auroraUsers {
				if u["name"] == b["name"] && u["pw"] == b["password"] {
					send(200, map[string]any{"id": u["id"], "name": u["name"], "admin": u["admin"]})
					return
				}
			}
			send(401, map[string]string{"error": "wrong name or password"})
		case "/api/catalog":
			f.mu.Lock()
			defer f.mu.Unlock()
			sig := strconv.Itoa(f.sig)
			if r.URL.Query().Get("sig") == sig {
				send(200, map[string]any{"sig": sig, "same": true})
				return
			}
			shows := []any{}
			for _, sh := range f.shows {
				shows = append(shows, sh)
			}
			movies := append([]map[string]any{}, f.movies...)
			send(200, map[string]any{"sig": sig, "movies": movies, "shows": shows})
		default:
			send(404, map[string]string{"error": "not found"})
		}
	}
}

// fakeTMDb answers the few TMDb calls the tests make.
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
		"/tv/1396/season/1": `{"episodes":[{"episode_number":1,"name":"Pilot"},{"episode_number":2,"name":"Cat's in the Bag"}]}`,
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

type env struct {
	t      *testing.T
	ts     *httptest.Server
	c      *http.Client
	aurora *fakeAurora
	srv    *requests.Server
	hdr    map[string]string
}

func setup(t *testing.T) *env {
	dir := t.TempDir()
	cfg, err := requests.LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	d, err := requests.OpenDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	tm := meta.New(func() string { return "k" })
	tm.Base = fakeTMDb(t).URL
	fa := &fakeAurora{}
	as := httptest.NewServer(fa)
	t.Cleanup(as.Close)
	s := requests.New(cfg, d, tm)
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	jar, _ := cookiejar.New(nil)
	e := &env{t, ts, &http.Client{Jar: jar}, fa, s, nil}
	var st map[string]any
	e.do("GET", "/api/status", nil, &st)
	if st["needsSetup"] != true || st["app"] != "Aurora Requests" {
		t.Fatalf("status before setup: %v", st)
	}
	if code := e.do("POST", "/api/setup", map[string]string{"url": as.URL, "name": "admin", "password": "nope"}, nil); code != 400 {
		t.Fatalf("setup with a wrong password: %d", code)
	}
	if code := e.do("POST", "/api/setup", map[string]string{"url": as.URL, "name": "admin", "password": "secret1"}, nil); code != 200 {
		t.Fatalf("setup: %d", code)
	}
	return e
}

func (e *env) do(method, path string, body any, out any) int {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.ts.URL+path, rd)
	for k, v := range e.hdr {
		req.Header.Set(k, v)
	}
	resp, err := e.c.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	if out != nil {
		json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode
}

// as signs in as someone else (with their Aurora password), with their own cookies.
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
	Show     string `json:"show"`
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

// check runs the job that notices new files, as the timer would.
func (e *env) check() {
	time.Sleep(10 * time.Millisecond)
	requests.ForgetLibrary()
	e.srv.SyncRequests()
}

func TestSignInWithAuroraAccounts(t *testing.T) {
	e := setup(t)
	if code := e.do("POST", "/api/login", map[string]string{"name": "Sam", "password": "wrong"}, nil); code != 401 {
		t.Fatalf("wrong password: %d", code)
	}
	sam := e.as("Sam", "secret2")
	var me struct {
		ID    int64 `json:"id"`
		Admin bool  `json:"admin"`
		Perms int   `json:"perms"`
	}
	sam.do("GET", "/api/me", nil, &me)
	if me.ID != 2 || me.Admin || me.Perms != 1|2|16 {
		t.Fatalf("Sam: %+v", me)
	}
	if code := sam.do("GET", "/api/requests/settings", nil, nil); code != 403 {
		t.Fatalf("a viewer opened the settings: %d", code)
	}
	// Aurora Media Server uses this server's API key and says who is asking.
	var conn struct {
		APIKey   string `json:"apiKey"`
		AuroraID string `json:"auroraId"`
	}
	e.do("GET", "/api/connection", nil, &conn)
	if len(conn.APIKey) < 32 || conn.AuroraID != "aurora-1" {
		t.Fatalf("connection: %+v", conn)
	}
	app := *e
	app.c = &http.Client{}
	app.hdr = map[string]string{"X-Api-Key": conn.APIKey, "X-Api-User": "3"}
	app.do("GET", "/api/me", nil, &me)
	if me.ID != 3 {
		t.Fatalf("API key acting as Kim: %+v", me)
	}
	app.hdr["X-Api-Key"] = "wrong"
	if code := app.do("GET", "/api/me", nil, nil); code != 401 {
		t.Fatalf("wrong API key: %d", code)
	}
}

func TestRequestFlow(t *testing.T) {
	e := setup(t)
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
	sam := e.as("Sam", "secret2")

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
	var raw map[string]any
	e.do("GET", "/api/requests/settings", nil, &raw)
	if b, _ := json.Marshal(raw); strings.Contains(string(b), "secret-api-key") {
		t.Fatalf("a secret was sent back: %s", b)
	}
	// Saving the masked key back keeps the real one.
	for i := range saved.Settings.Services {
		settings["services"].([]map[string]any)[i]["id"] = saved.Settings.Services[i].ID
		settings["services"].([]map[string]any)[i]["apiKey"] = "••••1234"
	}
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
	e.aurora.addMovie(77, 603, "The Matrix", 1999)
	e.check()
	done := e.waitStatus(r1.ID, "available")
	if done.MediaID != 77 {
		t.Fatalf("no link to the library item: %+v", done)
	}
	if h := <-hooks; h["event"] != "available" {
		t.Fatalf("webhook %+v", h)
	}
	if n := sam.notices(); len(n) < 2 || !strings.Contains(n[0], "ready to watch") || !strings.Contains(n[1], "was approved") {
		t.Fatalf("Sam's notices %v", n)
	}

	// A series: season 1 is on the server, so only the rest can be asked for, within the limit.
	e.aurora.addEpisode("Breaking Bad", 1396, 1, 1, 101)
	e.aurora.addEpisode("Breaking Bad", 1396, 1, 2, 102)
	requests.ForgetLibrary()
	if code := sam.do("POST", "/api/requests", map[string]any{"kind": "tv", "tmdbId": 1396}, nil); code != 429 {
		t.Fatalf("two seasons over a limit of one: %d", code)
	}
	var r2 reqItem
	if code := sam.do("POST", "/api/requests", map[string]any{"kind": "tv", "tmdbId": 1396, "seasons": []int{1, 2}}, &r2); code != 201 || len(r2.Seasons) != 1 || r2.Seasons[0] != 2 {
		t.Fatalf("season request: %d %+v", code, r2)
	}
	var tv struct {
		Status  string `json:"status"`
		Show    string `json:"show"`
		Seasons []struct {
			Number int    `json:"number"`
			Status string `json:"status"`
		} `json:"seasons"`
		Cast []struct {
			Role string `json:"role"`
		} `json:"cast"`
	}
	sam.do("GET", "/api/discover/tv/1396", nil, &tv)
	if tv.Status != "partial" || tv.Show != "Breaking Bad" || len(tv.Seasons) != 3 || tv.Seasons[0].Status != "available" || tv.Seasons[1].Status != "requested" || tv.Seasons[2].Status != "" ||
		len(tv.Cast) != 1 || tv.Cast[0].Role != "Walter White" {
		t.Fatalf("series page %+v", tv)
	}
	var eps []struct {
		Number  int   `json:"number"`
		MediaID int64 `json:"mediaId"`
	}
	sam.do("GET", "/api/discover/tv/1396/season/1", nil, &eps)
	if len(eps) != 2 || eps[1].MediaID != 102 {
		t.Fatalf("season 1 episodes %+v", eps)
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
	e.aurora.addEpisode("Breaking Bad", 1396, 2, 1, 103)
	e.check()
	e.waitStatus(r2.ID, "partial")
	e.aurora.addEpisode("Breaking Bad", 1396, 2, 2, 104)
	e.check()
	if it := e.waitStatus(r2.ID, "available"); it.Show != "Breaking Bad" {
		t.Fatalf("series request %+v", it)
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
	if len(page.Items) != 2 || page.Items[0].Status != "available" || page.Items[1].Status != "available" {
		t.Fatalf("trending %+v", page.Items)
	}
	if code := sam.do("POST", "/api/requests", map[string]any{"kind": "movie", "tmdbId": 999}, nil); code != 403 {
		t.Fatalf("blocked title requested: %d", code)
	}

	// Without the right to request series, there is no asking.
	e.do("PUT", "/api/users/2/access", map[string]any{"perms": 1, "movieQuota": -1, "movieDays": -1, "tvQuota": -1, "tvDays": -1}, nil)
	if code := sam.do("POST", "/api/requests", map[string]any{"kind": "tv", "tmdbId": 1396, "seasons": []int{3}}, nil); code != 403 {
		t.Fatalf("request without permission: %d", code)
	}
	if l := sam.requests(""); len(l) != 2 {
		t.Fatalf("Sam sees %d requests", len(l))
	}
	if l := e.as("Kim", "secret3").requests(""); len(l) != 0 {
		t.Fatalf("Kim sees %d requests", len(l))
	}
}

func TestIssues(t *testing.T) {
	e := setup(t)
	sam, kim := e.as("Sam", "secret2"), e.as("Kim", "secret3")
	e.aurora.addEpisode("Breaking Bad", 1396, 1, 1, 101)
	requests.ForgetLibrary()
	var is struct {
		ID      int64  `json:"id"`
		Kind    string `json:"kind"`
		Title   string `json:"title"`
		Show    string `json:"show"`
		MediaID int64  `json:"mediaId"`
		Season  int    `json:"season"`
		Episode int    `json:"episode"`
	}
	if code := sam.do("POST", "/api/issues", map[string]any{"kind": "tv", "tmdbId": 1396, "season": 1, "episode": 1, "type": "audio", "text": "Sound is out of sync"}, &is); code != 201 ||
		is.Kind != "tv" || is.Title != "Breaking Bad" || is.Show != "Breaking Bad" || is.MediaID != 101 || is.Season != 1 || is.Episode != 1 {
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

// Fixes from the code review: approval cannot be skipped, seasons are not asked for twice,
// quick double clicks make one request, odd input does not misbehave, and the TMDb key stays hidden.
func TestReviewFixes(t *testing.T) {
	e := setup(t)
	sam, kim := e.as("Sam", "secret2"), e.as("Kim", "secret3")
	e.aurora.addEpisode("Breaking Bad", 1396, 1, 1, 101) // season 1: 1 of 2 episodes
	requests.ForgetLibrary()
	var r1 reqItem
	if code := sam.do("POST", "/api/requests", map[string]any{"kind": "tv", "tmdbId": 1396, "seasons": []int{1}}, &r1); code != 201 || r1.Status != "pending" {
		t.Fatalf("request for a partly present season: %d %+v", code, r1)
	}
	if code := kim.do("POST", "/api/requests", map[string]any{"kind": "tv", "tmdbId": 1396, "seasons": []int{1}}, nil); code != 409 {
		t.Fatalf("the same season requested twice: %d", code)
	}
	e.check()
	if it := e.waitStatus(r1.ID, "pending"); it.Status != "pending" {
		t.Fatalf("a waiting request moved on by itself: %+v", it)
	}
	if code := e.do("POST", "/api/requests/"+i64(r1.ID)+"/approve", nil, nil); code != 200 {
		t.Fatalf("approve: %d", code)
	}
	// a whole series means the seasons that are out (3 is half out, so 1 is taken: 2 and 3)
	var r2 reqItem
	if code := kim.do("POST", "/api/requests", map[string]any{"kind": "tv", "tmdbId": 1396}, &r2); code != 201 || len(r2.Seasons) != 2 || r2.Seasons[0] != 2 {
		t.Fatalf("whole series: %d %+v", code, r2)
	}

	// ten quick clicks, one request
	var wg sync.WaitGroup
	codes := make(chan int, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes <- sam.do("POST", "/api/requests", map[string]any{"kind": "movie", "tmdbId": 603}, nil)
		}()
	}
	wg.Wait()
	close(codes)
	made := 0
	for c := range codes {
		if c == 201 {
			made++
		}
	}
	if made != 1 {
		t.Fatalf("%d requests for one movie", made)
	}

	if code := sam.do("GET", "/api/requests?filter=downloading&page=-1", nil, nil); code != 200 {
		t.Fatalf("page -1: %d", code)
	}
	if code := e.do("POST", "/api/requests/undefined/decline", nil, nil); code != 404 {
		t.Fatalf("decline of request \"undefined\": %d", code)
	}

	// when TMDb cannot be reached, the error says so without the address (and its key)
	e.srv.TMDB.Base = "http://127.0.0.1:1"
	e.srv.TMDB.Key = func() string { return "secret-tmdb-key" }
	var fail map[string]string
	if code := sam.do("GET", "/api/discover/movie/555", nil, &fail); code != 502 || strings.Contains(fail["error"], "secret-tmdb-key") {
		t.Fatalf("TMDb error: %d %v", code, fail)
	}
}
