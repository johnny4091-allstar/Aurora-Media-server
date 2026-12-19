package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/meta"
	"github.com/johnny4091-allstar/aurora-media-server/internal/scanner"
)

// Discover: browse TMDb for movies and series, each marked with whether it is on the server,
// requested or on its way.

type tmItem struct {
	ID          int64   `json:"id"`
	MediaType   string  `json:"media_type"`
	Title       string  `json:"title"`
	Name        string  `json:"name"`
	ReleaseDate string  `json:"release_date"`
	FirstAir    string  `json:"first_air_date"`
	Poster      string  `json:"poster_path"`
	Backdrop    string  `json:"backdrop_path"`
	Profile     string  `json:"profile_path"`
	Overview    string  `json:"overview"`
	Vote        float64 `json:"vote_average"`
	VoteCount   int     `json:"vote_count"`
	Popularity  float64 `json:"popularity"`
	Character   string  `json:"character"`
	Job         string  `json:"job"`
	Department  string  `json:"known_for_department"`
	Adult       bool    `json:"adult"`
}

type tmPage struct {
	Page       int      `json:"page"`
	Results    []tmItem `json:"results"`
	TotalPages int      `json:"total_pages"`
}

// dItem is one poster on a Discover page.
type dItem struct {
	Kind     string  `json:"kind"` // movie | tv | person
	ID       int64   `json:"id"`
	Title    string  `json:"title"`
	Year     int     `json:"year,omitempty"`
	Date     string  `json:"date,omitempty"`
	Poster   string  `json:"poster,omitempty"`
	Backdrop string  `json:"backdrop,omitempty"`
	Overview string  `json:"overview,omitempty"`
	Rating   float64 `json:"rating,omitempty"`
	Status   string  `json:"status,omitempty"` // available | partial | requested | processing
	Role     string  `json:"role,omitempty"`   // a person's character or job
	pop      float64
	votes    int
}

func toItem(kind string, x tmItem) dItem {
	if x.MediaType != "" {
		kind = x.MediaType
	}
	it := dItem{Kind: kind, ID: x.ID, Title: x.Title, Overview: x.Overview, Rating: x.Vote, pop: x.Popularity, votes: x.VoteCount}
	if it.Title == "" {
		it.Title = x.Name
	}
	it.Date = x.ReleaseDate
	if it.Date == "" {
		it.Date = x.FirstAir
	}
	it.Year = yearOf(it.Date)
	if kind == "person" {
		it.Poster = meta.Img("w185", x.Profile)
	} else {
		it.Poster = meta.Img("w342", x.Poster)
		it.Backdrop = meta.Img("w780", x.Backdrop)
	}
	it.Role = x.Character
	if it.Role == "" {
		it.Role = x.Job
	}
	return it
}

func yearOf(date string) int {
	if len(date) < 4 {
		return 0
	}
	y, _ := strconv.Atoi(date[:4])
	return y
}

// ---- what is on the server ----

// libIndex maps TMDb numbers (and, for titles matched before Aurora kept numbers, simplified
// titles) to what is on the server.
type libIndex struct {
	sig       string           // changes whenever items are added, removed or matched
	movies    map[int64]int64  // TMDb number -> a library item
	shows     map[int64]string // TMDb number -> show name
	movieKeys map[string]int64 // simplified title|year -> a library item
	showKeys  map[string]string
}

var libCache struct {
	sync.Mutex
	idx *libIndex
}

// forgetLibrary drops the cached index after a scan or a match.
func forgetLibrary() { libCache.Lock(); libCache.idx = nil; libCache.Unlock() }

func (s *Server) library() *libIndex {
	var n, top, matched int64
	s.DB.QueryRow(`SELECT COUNT(*), COALESCE(MAX(id),0), COALESCE(MAX(match_at),0) FROM media`).Scan(&n, &top, &matched)
	sig := fmt.Sprint(n, top, matched)
	libCache.Lock()
	defer libCache.Unlock()
	if libCache.idx != nil && libCache.idx.sig == sig {
		return libCache.idx
	}
	x := &libIndex{sig: sig, movies: map[int64]int64{}, shows: map[int64]string{}, movieKeys: map[string]int64{}, showKeys: map[string]string{}}
	if rows, err := s.DB.Query(`SELECT tmdb_id, MIN(id) FROM media WHERE kind='movie' AND tmdb_id>0 GROUP BY tmdb_id`); err == nil {
		for rows.Next() {
			var t, id int64
			rows.Scan(&t, &id)
			x.movies[t] = id
		}
		rows.Close()
	}
	if rows, err := s.DB.Query(`SELECT tmdb_id, MIN(show) FROM media WHERE kind='show' AND tmdb_id>0 AND show IS NOT NULL GROUP BY tmdb_id`); err == nil {
		for rows.Next() {
			var t int64
			var name string
			rows.Scan(&t, &name)
			x.shows[t] = name
		}
		rows.Close()
	}
	if rows, err := s.DB.Query(`SELECT title, COALESCE(year,0), MIN(id) FROM media WHERE kind='movie' AND tmdb_id=0 GROUP BY title, year`); err == nil {
		for rows.Next() {
			var title string
			var year int
			var id int64
			rows.Scan(&title, &year, &id)
			x.movieKeys[scanner.ShowKey(title)+"|"+strconv.Itoa(year)] = id
		}
		rows.Close()
	}
	if rows, err := s.DB.Query(`SELECT DISTINCT show FROM media WHERE kind='show' AND tmdb_id=0 AND show IS NOT NULL`); err == nil {
		for rows.Next() {
			var name string
			rows.Scan(&name)
			x.showKeys[scanner.ShowKey(name)] = name
		}
		rows.Close()
	}
	libCache.idx = x
	return x
}

// movieOnServer returns the library item of a movie, or 0.
func (x *libIndex) movie(id int64, title string, year int) int64 {
	if m := x.movies[id]; m != 0 {
		return m
	}
	return x.movieKeys[scanner.ShowKey(title)+"|"+strconv.Itoa(year)]
}

// show returns the library show name of a series, or "".
func (x *libIndex) show(id int64, title string) string {
	if n := x.shows[id]; n != "" {
		return n
	}
	return x.showKeys[scanner.ShowKey(title)]
}

var statusRank = map[string]int{"failed": 1, "pending": 2, "approved": 3, "processing": 4, "partial": 5, "available": 6}

// requestStates gives the furthest-along open request for each title, keyed "movie:603".
func (s *Server) requestStates() map[string]string {
	out := map[string]string{}
	rows, err := s.DB.Query(`SELECT kind, tmdb_id, status FROM requests WHERE status<>'declined'`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var kind, st string
		var id int64
		rows.Scan(&kind, &id, &st)
		k := kind + ":" + strconv.FormatInt(id, 10)
		if statusRank[st] > statusRank[out[k]] {
			out[k] = st
		}
	}
	return out
}

// shown turns a request's own state into what a poster shows.
func shown(st string) string {
	switch st {
	case "pending", "failed":
		return "requested"
	case "approved", "processing":
		return "processing"
	}
	return st
}

// annotate marks each poster with whether it is on the server or requested, and leaves out
// people and anything blocked (except for those who manage requests).
func (s *Server) annotate(items []dItem, r *http.Request, discover bool) []dItem {
	lib, reqs := s.library(), s.requestStates()
	blocked := map[string]bool{}
	manage := s.perms(userFrom(r))&PermManage != 0
	if rows, err := s.DB.Query(`SELECT kind, tmdb_id FROM blocklist`); err == nil {
		for rows.Next() {
			var k string
			var id int64
			rows.Scan(&k, &id)
			blocked[k+":"+strconv.FormatInt(id, 10)] = true
		}
		rows.Close()
	}
	hide := discover && s.Cfg.Requests.HideAvailable
	out := items[:0]
	seen := map[string]bool{}
	for _, it := range items {
		key := it.Kind + ":" + strconv.FormatInt(it.ID, 10)
		if seen[key] || (blocked[key] && !manage) {
			continue
		}
		seen[key] = true
		switch it.Kind {
		case "movie":
			if lib.movie(it.ID, it.Title, it.Year) != 0 {
				it.Status = "available"
			} else {
				it.Status = shown(reqs[key])
			}
		case "tv":
			if lib.show(it.ID, it.Title) != "" {
				it.Status = "available"
				if st := reqs[key]; st == "partial" || st == "pending" || st == "approved" || st == "processing" {
					it.Status = "partial"
				}
			} else {
				it.Status = shown(reqs[key])
			}
		}
		if hide && it.Status == "available" {
			continue
		}
		out = append(out, it)
	}
	return out
}

// ---- TMDb settings ----

func (s *Server) tmLang() string {
	if l := strings.TrimSpace(s.Cfg.Requests.Language); l != "" {
		return l
	}
	return "en-US"
}

func (s *Server) tmRegion() string {
	if r := strings.ToUpper(strings.TrimSpace(s.Cfg.Requests.Region)); len(r) == 2 {
		return r
	}
	return "US"
}

func (s *Server) tmGet(ctx context.Context, endpoint string, q url.Values, ttl time.Duration, out any) error {
	if s.TMDB == nil {
		return meta.ErrNoKey
	}
	if q == nil {
		q = url.Values{}
	}
	if q.Get("language") == "" {
		q.Set("language", s.tmLang())
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return s.TMDB.Get(ctx, endpoint, q, ttl, out)
}

func (s *Server) tmFail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, meta.ErrNoKey):
		fail(w, 503, "Discover needs an artwork key. An administrator can add one under Settings → General.")
	case errors.Is(err, meta.ErrNotFound):
		fail(w, 404, "TMDb does not know this title")
	default:
		fail(w, 502, "TMDb could not be reached: "+err.Error())
	}
}

func pageOf(r *http.Request) int {
	p, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if p < 1 {
		return 1
	}
	if p > 500 { // TMDb's own limit
		return 500
	}
	return p
}

// ---- lists ----

type dPage struct {
	Items []dItem `json:"items"`
	Page  int     `json:"page"`
	Pages int     `json:"pages"`
}

func (s *Server) sendPage(w http.ResponseWriter, r *http.Request, kind string, p tmPage, discover bool) {
	items := []dItem{}
	for _, x := range p.Results {
		if x.Adult {
			continue
		}
		it := toItem(kind, x)
		if it.Kind != "movie" && it.Kind != "tv" && (it.Kind != "person" || discover) { // people only in search results
			continue
		}
		items = append(items, it)
	}
	pages := p.TotalPages
	if pages > 500 {
		pages = 500
	}
	writeJSON(w, 200, dPage{Items: s.annotate(items, r, discover), Page: p.Page, Pages: pages})
}

// discoverList serves the named rows of the Discover page.
func (s *Server) discoverList(w http.ResponseWriter, r *http.Request) {
	today := time.Now().Format("2006-01-02")
	q := url.Values{"page": {strconv.Itoa(pageOf(r))}}
	var endpoint, kind string
	switch r.PathValue("name") {
	case "trending":
		endpoint, kind = "/trending/all/week", ""
	case "movies":
		endpoint, kind = "/discover/movie", "movie"
		q.Set("sort_by", "popularity.desc")
	case "upcoming":
		endpoint, kind = "/discover/movie", "movie"
		q.Set("sort_by", "popularity.desc")
		q.Set("primary_release_date.gte", today)
		q.Set("region", s.tmRegion())
		q.Set("with_release_type", "2|3")
	case "tv":
		endpoint, kind = "/discover/tv", "tv"
		q.Set("sort_by", "popularity.desc")
	case "tvupcoming":
		endpoint, kind = "/discover/tv", "tv"
		q.Set("sort_by", "popularity.desc")
		q.Set("first_air_date.gte", today)
	case "toprated":
		endpoint, kind = "/movie/top_rated", "movie"
	case "tvtoprated":
		endpoint, kind = "/tv/top_rated", "tv"
	default:
		fail(w, 404, "no such list")
		return
	}
	var p tmPage
	if err := s.tmGet(r.Context(), endpoint, q, time.Hour, &p); err != nil {
		s.tmFail(w, err)
		return
	}
	s.sendPage(w, r, kind, p, true)
}

// discoverBrowse lists movies or series by genre, studio or network, sorted as asked.
func (s *Server) discoverBrowse(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query()
	kind := v.Get("kind")
	if kind != "tv" {
		kind = "movie"
	}
	today := time.Now().Format("2006-01-02")
	q := url.Values{"page": {strconv.Itoa(pageOf(r))}}
	date := "primary_release_date"
	if kind == "tv" {
		date = "first_air_date"
	}
	switch v.Get("sort") {
	case "rating":
		q.Set("sort_by", "vote_average.desc")
		q.Set("vote_count.gte", "250")
	case "newest":
		q.Set("sort_by", date+".desc")
		q.Set(date+".lte", today)
		q.Set("vote_count.gte", "10")
	case "oldest":
		q.Set("sort_by", date+".asc")
		q.Set("vote_count.gte", "10")
	case "title":
		if kind == "tv" {
			q.Set("sort_by", "name.asc")
		} else {
			q.Set("sort_by", "title.asc")
		}
		q.Set("vote_count.gte", "10")
	default:
		q.Set("sort_by", "popularity.desc")
	}
	digits := func(k string) string { // only numbers and | go to TMDb
		x := v.Get(k)
		for _, c := range x {
			if (c < '0' || c > '9') && c != '|' && c != ',' {
				return ""
			}
		}
		return x
	}
	if g := digits("genre"); g != "" {
		q.Set("with_genres", g)
	}
	if c := digits("studio"); c != "" && kind == "movie" {
		q.Set("with_companies", c)
	}
	if n := digits("network"); n != "" && kind == "tv" {
		q.Set("with_networks", n)
	}
	if y := digits("year"); len(y) == 4 {
		if kind == "tv" {
			q.Set("first_air_date_year", y)
		} else {
			q.Set("primary_release_year", y)
		}
	}
	var p tmPage
	if err := s.tmGet(r.Context(), "/discover/"+kind, q, time.Hour, &p); err != nil {
		s.tmFail(w, err)
		return
	}
	s.sendPage(w, r, kind, p, true)
}

func (s *Server) discoverSearch(w http.ResponseWriter, r *http.Request) {
	term := strings.TrimSpace(r.URL.Query().Get("q"))
	if term == "" {
		writeJSON(w, 200, dPage{Items: []dItem{}, Page: 1, Pages: 0})
		return
	}
	var p tmPage
	if err := s.tmGet(r.Context(), "/search/multi", url.Values{"query": {term}, "page": {strconv.Itoa(pageOf(r))}, "include_adult": {"false"}}, 10*time.Minute, &p); err != nil {
		s.tmFail(w, err)
		return
	}
	s.sendPage(w, r, "", p, false)
}

// discoverGenres lists genres with a picture from a popular title in each.
func (s *Server) discoverGenres(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	if kind != "tv" {
		kind = "movie"
	}
	var g struct {
		Genres []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"genres"`
	}
	if err := s.tmGet(r.Context(), "/genre/"+kind+"/list", nil, 24*time.Hour, &g); err != nil {
		s.tmFail(w, err)
		return
	}
	type genre struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Backdrop string `json:"backdrop"`
	}
	out := make([]genre, len(g.Genres))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for i, x := range g.Genres {
		out[i] = genre{ID: x.ID, Name: x.Name}
		wg.Add(1)
		go func(i, id int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			var p tmPage
			if s.tmGet(r.Context(), "/discover/"+kind, url.Values{"with_genres": {strconv.Itoa(id)}, "sort_by": {"popularity.desc"}}, 24*time.Hour, &p) == nil {
				for _, x := range p.Results {
					if x.Backdrop != "" && !x.Adult {
						out[i].Backdrop = meta.Img("w780", x.Backdrop)
						break
					}
				}
			}
		}(i, x.ID)
	}
	wg.Wait()
	writeJSON(w, 200, out)
}

// Well-known studios and networks, by their TMDb numbers; names and logos come from TMDb.
var studios = []struct {
	ID   int
	Name string
}{{2, "Walt Disney Pictures"}, {174, "Warner Bros. Pictures"}, {33, "Universal Pictures"}, {4, "Paramount"}, {34, "Sony Pictures"}, {127928, "20th Century Studios"},
	{3, "Pixar"}, {420, "Marvel Studios"}, {521, "DreamWorks Animation"}, {1632, "Lionsgate"}, {41077, "A24"}, {1, "Lucasfilm"}, {3172, "Blumhouse Productions"}, {923, "Legendary Pictures"}}

var networks = []struct {
	ID   int
	Name string
}{{213, "Netflix"}, {49, "HBO"}, {2739, "Disney+"}, {1024, "Prime Video"}, {2552, "Apple TV+"}, {453, "Hulu"}, {4330, "Paramount+"}, {3353, "Peacock"},
	{88, "FX"}, {174, "AMC"}, {4, "BBC One"}, {6, "NBC"}, {16, "CBS"}, {2, "ABC"}, {19, "FOX"}, {71, "The CW"}, {67, "Showtime"}, {318, "Starz"}, {56, "Cartoon Network"}, {80, "Adult Swim"}}

func (s *Server) discoverCompanies(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	list, endpoint := studios, "/company/"
	if kind == "network" {
		list, endpoint = networks, "/network/"
	}
	type company struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Logo string `json:"logo"`
	}
	out := make([]company, len(list))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for i, c := range list {
		out[i] = company{ID: c.ID, Name: c.Name}
		wg.Add(1)
		go func(i, id int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			var d struct {
				Name string `json:"name"`
				Logo string `json:"logo_path"`
			}
			if s.tmGet(r.Context(), endpoint+strconv.Itoa(id), url.Values{"language": {"en-US"}}, 7*24*time.Hour, &d) == nil {
				if d.Name != "" {
					out[i].Name = d.Name
				}
				// TMDb can tint a logo; white reads well on Aurora's dark tiles.
				out[i].Logo = meta.Img("w300_filter(duotone,ffffff,bababa)", d.Logo)
			}
		}(i, c.ID)
	}
	wg.Wait()
	writeJSON(w, 200, out)
}

// ---- one title ----

type named struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type credits struct {
	Cast []tmItem `json:"cast"`
	Crew []tmItem `json:"crew"`
}

type videos struct {
	Results []struct {
		Key      string `json:"key"`
		Site     string `json:"site"`
		Type     string `json:"type"`
		Official bool   `json:"official"`
	} `json:"results"`
}

func (v videos) trailer() string {
	best, score := "", -1
	for _, x := range v.Results {
		if x.Site != "YouTube" || (x.Type != "Trailer" && x.Type != "Teaser") {
			continue
		}
		sc := 0
		if x.Type == "Trailer" {
			sc += 2
		}
		if x.Official {
			sc++
		}
		if sc > score {
			best, score = x.Key, sc
		}
	}
	return best
}

type movieDetails struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Original    string  `json:"original_title"`
	ReleaseDate string  `json:"release_date"`
	Runtime     int     `json:"runtime"`
	Overview    string  `json:"overview"`
	Tagline     string  `json:"tagline"`
	Poster      string  `json:"poster_path"`
	Backdrop    string  `json:"backdrop_path"`
	Vote        float64 `json:"vote_average"`
	VoteCount   int     `json:"vote_count"`
	Status      string  `json:"status"`
	Budget      int64   `json:"budget"`
	Revenue     int64   `json:"revenue"`
	Language    string  `json:"original_language"`
	Genres      []named `json:"genres"`
	Companies   []named `json:"production_companies"`
	Countries   []struct {
		Name string `json:"name"`
	} `json:"production_countries"`
	Collection *struct {
		ID       int64  `json:"id"`
		Name     string `json:"name"`
		Poster   string `json:"poster_path"`
		Backdrop string `json:"backdrop_path"`
	} `json:"belongs_to_collection"`
	Credits         credits `json:"credits"`
	Recommendations tmPage  `json:"recommendations"`
	Similar         tmPage  `json:"similar"`
	Videos          videos  `json:"videos"`
	ReleaseDates    struct {
		Results []struct {
			Country string `json:"iso_3166_1"`
			Dates   []struct {
				Cert string `json:"certification"`
				Type int    `json:"type"`
				Date string `json:"release_date"`
			} `json:"release_dates"`
		} `json:"results"`
	} `json:"release_dates"`
	External struct {
		IMDB string `json:"imdb_id"`
	} `json:"external_ids"`
}

func (s *Server) movieInfo(ctx context.Context, id int64) (*movieDetails, error) {
	var d movieDetails
	err := s.tmGet(ctx, "/movie/"+strconv.FormatInt(id, 10), url.Values{"append_to_response": {"credits,recommendations,similar,videos,release_dates,external_ids"}}, 6*time.Hour, &d)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

type epRef struct {
	Season  int    `json:"season_number"`
	Episode int    `json:"episode_number"`
	AirDate string `json:"air_date"`
	Name    string `json:"name"`
}

type tvDetails struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Original  string  `json:"original_name"`
	FirstAir  string  `json:"first_air_date"`
	LastAir   string  `json:"last_air_date"`
	Overview  string  `json:"overview"`
	Tagline   string  `json:"tagline"`
	Poster    string  `json:"poster_path"`
	Backdrop  string  `json:"backdrop_path"`
	Vote      float64 `json:"vote_average"`
	VoteCount int     `json:"vote_count"`
	Status    string  `json:"status"`
	Language  string  `json:"original_language"`
	Runtime   []int   `json:"episode_run_time"`
	Genres    []named `json:"genres"`
	Networks  []named `json:"networks"`
	CreatedBy []named `json:"created_by"`
	NSeasons  int     `json:"number_of_seasons"`
	NEpisodes int     `json:"number_of_episodes"`
	Seasons   []struct {
		Number   int    `json:"season_number"`
		Episodes int    `json:"episode_count"`
		AirDate  string `json:"air_date"`
		Name     string `json:"name"`
		Poster   string `json:"poster_path"`
	} `json:"seasons"`
	Last            *epRef     `json:"last_episode_to_air"`
	Next            *epRef     `json:"next_episode_to_air"`
	Credits         aggCredits `json:"aggregate_credits"`
	Recommendations tmPage     `json:"recommendations"`
	Similar         tmPage     `json:"similar"`
	Videos          videos     `json:"videos"`
	Ratings         struct {
		Results []struct {
			Country string `json:"iso_3166_1"`
			Rating  string `json:"rating"`
		} `json:"results"`
	} `json:"content_ratings"`
	External struct {
		TVDB int64  `json:"tvdb_id"`
		IMDB string `json:"imdb_id"`
	} `json:"external_ids"`
	Keywords struct {
		Results []named `json:"results"`
	} `json:"keywords"`
}

func (s *Server) tvInfo(ctx context.Context, id int64) (*tvDetails, error) {
	var d tvDetails
	err := s.tmGet(ctx, "/tv/"+strconv.FormatInt(id, 10), url.Values{"append_to_response": {"aggregate_credits,recommendations,similar,videos,content_ratings,external_ids,keywords"}}, 6*time.Hour, &d)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// aggCredits is a series' cast over all its seasons; each actor's characters are in "roles".
type aggCredits struct {
	Cast []struct {
		tmItem
		Roles []struct {
			Character string `json:"character"`
		} `json:"roles"`
	} `json:"cast"`
}

func (a aggCredits) plain() credits {
	var c credits
	for _, x := range a.Cast {
		it := x.tmItem
		if len(x.Roles) > 0 {
			it.Character = x.Roles[0].Character
		}
		c.Cast = append(c.Cast, it)
	}
	return c
}

// isAnime: Japanese animation goes to Sonarr's anime profile and folder.
func (d *tvDetails) isAnime() bool {
	if d.Language != "ja" {
		return false
	}
	for _, g := range d.Genres {
		if g.ID == 16 {
			return true
		}
	}
	return false
}

// seasonInfo is one season of a series: how much has aired, how much is on the server, and
// whether it is requested.
type seasonInfo struct {
	Number   int    `json:"number"`
	Name     string `json:"name"`
	Episodes int    `json:"episodes"`
	Aired    int    `json:"aired"`
	Have     int    `json:"have"`
	AirDate  string `json:"airDate"`
	Poster   string `json:"poster,omitempty"`
	Status   string `json:"status"` // available | partial | requested | processing | ""
}

// libSeasons counts the episodes on the server for each season of a series.
func (s *Server) libSeasons(tmdbID int64, title string) (map[int]int, string) {
	show := s.library().show(tmdbID, title)
	have := map[int]int{}
	if show == "" {
		return have, ""
	}
	rows, err := s.DB.Query(`SELECT COALESCE(season,0), COUNT(DISTINCT episode) FROM media WHERE kind='show' AND (show=? OR (tmdb_id=? AND tmdb_id>0)) GROUP BY season`, show, tmdbID)
	if err != nil {
		return have, show
	}
	defer rows.Close()
	for rows.Next() {
		var n, c int
		rows.Scan(&n, &c)
		have[n] = c
	}
	return have, show
}

// seasons works out the state of every season, and of the series as a whole.
func (s *Server) seasons(d *tvDetails) (out []seasonInfo, overall, show string) {
	have, show := s.libSeasons(d.ID, d.Name)
	asked := map[int]string{}
	rows, err := s.DB.Query(`SELECT seasons, status FROM requests WHERE kind='tv' AND tmdb_id=? AND status NOT IN('declined','available')`, d.ID)
	if err == nil {
		for rows.Next() {
			var js, st string
			rows.Scan(&js, &st)
			for _, n := range parseSeasons(js) {
				if statusRank[st] > statusRank[asked[n]] {
					asked[n] = st
				}
			}
		}
		rows.Close()
	}
	airedSeasons, full, some := 0, 0, false
	for _, x := range d.Seasons {
		if x.Number == 0 { // specials are not requested
			continue
		}
		si := seasonInfo{Number: x.Number, Name: x.Name, Episodes: x.Episodes, AirDate: x.AirDate, Have: have[x.Number], Poster: meta.Img("w185", x.Poster)}
		if d.Last != nil {
			switch {
			case x.Number < d.Last.Season:
				si.Aired = x.Episodes
			case x.Number == d.Last.Season:
				si.Aired = d.Last.Episode
			}
		}
		switch {
		case si.Aired > 0 && si.Have >= si.Aired:
			si.Status = "available"
		case si.Have > 0:
			si.Status = "partial"
		default:
			si.Status = shown(asked[x.Number])
		}
		if si.Aired > 0 {
			airedSeasons++
			if si.Status == "available" {
				full++
			}
		}
		if si.Have > 0 {
			some = true
		}
		out = append(out, si)
	}
	switch {
	case airedSeasons > 0 && full == airedSeasons:
		overall = "available"
	case some:
		overall = "partial"
	default:
		st := ""
		for _, si := range out {
			if statusRank[map[string]string{"requested": "pending", "processing": "processing"}[si.Status]] > statusRank[st] {
				st = map[string]string{"requested": "pending", "processing": "processing"}[si.Status]
			}
		}
		overall = shown(st)
	}
	return out, overall, show
}

func (s *Server) peopleOf(c credits) (cast, crew []dItem) {
	cast, crew = []dItem{}, []dItem{}
	for i, x := range c.Cast {
		if i == 24 {
			break
		}
		it := toItem("person", x)
		if it.Role == "" {
			it.Role = x.Character
		}
		cast = append(cast, it)
	}
	keep := map[string]bool{"Director": true, "Screenplay": true, "Writer": true, "Novel": true, "Original Music Composer": true, "Producer": true, "Director of Photography": true}
	seen := map[int64]bool{}
	for _, x := range c.Crew {
		if !keep[x.Job] || seen[x.ID] || len(crew) == 8 {
			continue
		}
		seen[x.ID] = true
		crew = append(crew, toItem("person", x))
	}
	return
}

func (s *Server) itemsOf(kind string, p tmPage, r *http.Request) []dItem {
	items := []dItem{}
	for _, x := range p.Results {
		if !x.Adult {
			items = append(items, toItem(kind, x))
		}
	}
	return s.annotate(items, r, false)
}

// titleExtras are the parts of a title page that come from Aurora rather than TMDb.
type titleExtras struct {
	Requests  []reqOut `json:"requests"`
	Issues    int      `json:"issues"`
	Watchlist bool     `json:"watchlist"`
	Blocked   bool     `json:"blocked"`
}

func (s *Server) extras(r *http.Request, kind string, id int64) titleExtras {
	u := userFrom(r)
	p := s.perms(u)
	var x titleExtras
	x.Requests = s.listRequests(reqQuery{kind: kind, tmdbID: id, userID: ownerFilter(u, p), limit: 20, viewer: u})
	s.DB.QueryRow(`SELECT COUNT(*) FROM issues WHERE kind=? AND tmdb_id=? AND status='open'`, kind, id).Scan(&x.Issues)
	var n int
	s.DB.QueryRow(`SELECT COUNT(*) FROM watchlist WHERE user_id=? AND kind=? AND tmdb_id=?`, u.ID, kind, id).Scan(&n)
	x.Watchlist = n > 0
	s.DB.QueryRow(`SELECT COUNT(*) FROM blocklist WHERE kind=? AND tmdb_id=?`, kind, id).Scan(&n)
	x.Blocked = n > 0
	return x
}

func (s *Server) discoverMovie(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	d, err := s.movieInfo(r.Context(), id)
	if err != nil {
		s.tmFail(w, err)
		return
	}
	cert, region := "", s.tmRegion()
	for _, c := range d.ReleaseDates.Results {
		if c.Country == region || (cert == "" && c.Country == "US") {
			for _, x := range c.Dates {
				if x.Cert != "" {
					cert = x.Cert
					break
				}
			}
		}
	}
	cast, crew := s.peopleOf(d.Credits)
	year := yearOf(d.ReleaseDate)
	mediaID := s.library().movie(d.ID, d.Title, year)
	status := ""
	if mediaID != 0 {
		status = "available"
	} else {
		status = shown(s.requestStates()["movie:"+strconv.FormatInt(d.ID, 10)])
	}
	studios := []named{}
	for i, c := range d.Companies {
		if i < 4 {
			studios = append(studios, named{c.ID, c.Name})
		}
	}
	countries := []string{}
	for _, c := range d.Countries {
		countries = append(countries, c.Name)
	}
	genres := []named{}
	for _, g := range d.Genres {
		genres = append(genres, g)
	}
	out := map[string]any{
		"kind": "movie", "id": d.ID, "title": d.Title, "original": d.Original, "year": year, "date": d.ReleaseDate, "runtime": d.Runtime,
		"overview": d.Overview, "tagline": d.Tagline, "poster": meta.Img("w500", d.Poster), "backdrop": meta.Img("w1280", d.Backdrop),
		"rating": d.Vote, "votes": d.VoteCount, "release": d.Status, "budget": d.Budget, "revenue": d.Revenue, "language": d.Language,
		"genres": genres, "studios": studios, "countries": countries, "cert": cert, "trailer": d.Videos.trailer(), "imdb": d.External.IMDB,
		"cast": cast, "crew": crew, "recommendations": s.itemsOf("movie", d.Recommendations, r), "similar": s.itemsOf("movie", d.Similar, r),
		"status": status, "mediaId": mediaID, "extras": s.extras(r, "movie", d.ID),
	}
	if d.Collection != nil {
		out["collection"] = map[string]any{"id": d.Collection.ID, "name": d.Collection.Name, "poster": meta.Img("w342", d.Collection.Poster), "backdrop": meta.Img("w1280", d.Collection.Backdrop)}
	}
	writeJSON(w, 200, out)
}

func (s *Server) discoverTV(w http.ResponseWriter, r *http.Request) {
	d, err := s.tvInfo(r.Context(), pathID(r))
	if err != nil {
		s.tmFail(w, err)
		return
	}
	seasons, status, show := s.seasons(d)
	c := d.Credits.plain()
	cast, _ := s.peopleOf(c)
	cert, region := "", s.tmRegion()
	for _, x := range d.Ratings.Results {
		if x.Country == region || (cert == "" && x.Country == "US") {
			cert = x.Rating
		}
	}
	runtime := 0
	if len(d.Runtime) > 0 {
		runtime = d.Runtime[0]
	}
	var next any
	if d.Next != nil {
		next = d.Next
	}
	have := 0
	for _, si := range seasons {
		have += si.Have
	}
	writeJSON(w, 200, map[string]any{
		"kind": "tv", "id": d.ID, "title": d.Name, "original": d.Original, "year": yearOf(d.FirstAir), "date": d.FirstAir, "lastAir": d.LastAir,
		"runtime": runtime, "overview": d.Overview, "tagline": d.Tagline, "poster": meta.Img("w500", d.Poster), "backdrop": meta.Img("w1280", d.Backdrop),
		"rating": d.Vote, "votes": d.VoteCount, "release": d.Status, "language": d.Language, "genres": d.Genres, "networks": d.Networks,
		"createdBy": d.CreatedBy, "cert": cert, "trailer": d.Videos.trailer(), "imdb": d.External.IMDB, "tvdb": d.External.TVDB,
		"seasonCount": d.NSeasons, "episodeCount": d.NEpisodes, "next": next, "seasons": seasons, "have": have,
		"cast": cast, "recommendations": s.itemsOf("tv", d.Recommendations, r), "similar": s.itemsOf("tv", d.Similar, r),
		"status": status, "show": show, "anime": d.isAnime(), "extras": s.extras(r, "tv", d.ID),
	})
}

// discoverSeason lists a season's episodes and which of them are on the server.
func (s *Server) discoverSeason(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	n, _ := strconv.Atoi(r.PathValue("n"))
	var d struct {
		Episodes []struct {
			Number   int     `json:"episode_number"`
			Name     string  `json:"name"`
			AirDate  string  `json:"air_date"`
			Overview string  `json:"overview"`
			Still    string  `json:"still_path"`
			Runtime  int     `json:"runtime"`
			Vote     float64 `json:"vote_average"`
		} `json:"episodes"`
	}
	if err := s.tmGet(r.Context(), "/tv/"+strconv.FormatInt(id, 10)+"/season/"+strconv.Itoa(n), nil, 6*time.Hour, &d); err != nil {
		s.tmFail(w, err)
		return
	}
	var title string
	if t, err := s.tvInfo(r.Context(), id); err == nil {
		title = t.Name
	}
	show := s.library().show(id, title)
	onServer := map[int]int64{}
	if show != "" {
		rows, err := s.DB.Query(`SELECT episode, MIN(id) FROM media WHERE kind='show' AND show=? AND season=? GROUP BY episode`, show, n)
		if err == nil {
			for rows.Next() {
				var e int
				var mid int64
				rows.Scan(&e, &mid)
				onServer[e] = mid
			}
			rows.Close()
		}
	}
	type ep struct {
		Number   int    `json:"number"`
		Name     string `json:"name"`
		AirDate  string `json:"airDate"`
		Overview string `json:"overview"`
		Still    string `json:"still"`
		Runtime  int    `json:"runtime"`
		MediaID  int64  `json:"mediaId,omitempty"`
	}
	out := []ep{}
	for _, e := range d.Episodes {
		out = append(out, ep{e.Number, e.Name, e.AirDate, e.Overview, meta.Img("w300", e.Still), e.Runtime, onServer[e.Number]})
	}
	writeJSON(w, 200, out)
}

func (s *Server) discoverPerson(w http.ResponseWriter, r *http.Request) {
	var d struct {
		ID         int64  `json:"id"`
		Name       string `json:"name"`
		Bio        string `json:"biography"`
		Birthday   string `json:"birthday"`
		Deathday   string `json:"deathday"`
		Place      string `json:"place_of_birth"`
		Department string `json:"known_for_department"`
		Profile    string `json:"profile_path"`
		Credits    struct {
			Cast []tmItem `json:"cast"`
			Crew []tmItem `json:"crew"`
		} `json:"combined_credits"`
	}
	if err := s.tmGet(r.Context(), "/person/"+strconv.FormatInt(pathID(r), 10), url.Values{"append_to_response": {"combined_credits"}}, 6*time.Hour, &d); err != nil {
		s.tmFail(w, err)
		return
	}
	list := func(src []tmItem) []dItem {
		items := []dItem{}
		for _, x := range src {
			if x.Adult || (x.MediaType != "movie" && x.MediaType != "tv") {
				continue
			}
			items = append(items, toItem("", x))
		}
		// Best known first: by how many people rated it.
		sort.SliceStable(items, func(i, j int) bool { return items[i].votes > items[j].votes })
		return s.annotate(items, r, false)
	}
	writeJSON(w, 200, map[string]any{"id": d.ID, "name": d.Name, "bio": d.Bio, "birthday": d.Birthday, "deathday": d.Deathday, "place": d.Place,
		"department": d.Department, "photo": meta.Img("w500", d.Profile), "cast": list(d.Credits.Cast), "crew": list(d.Credits.Crew)})
}

func (s *Server) discoverCollection(w http.ResponseWriter, r *http.Request) {
	var d struct {
		ID       int64    `json:"id"`
		Name     string   `json:"name"`
		Overview string   `json:"overview"`
		Poster   string   `json:"poster_path"`
		Backdrop string   `json:"backdrop_path"`
		Parts    []tmItem `json:"parts"`
	}
	if err := s.tmGet(r.Context(), "/collection/"+strconv.FormatInt(pathID(r), 10), nil, 6*time.Hour, &d); err != nil {
		s.tmFail(w, err)
		return
	}
	items := []dItem{}
	for _, x := range d.Parts {
		if !x.Adult {
			items = append(items, toItem("movie", x))
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Date == "" || items[j].Date == "" {
			return items[j].Date == "" && items[i].Date != ""
		}
		return items[i].Date < items[j].Date
	})
	writeJSON(w, 200, map[string]any{"id": d.ID, "name": d.Name, "overview": d.Overview, "poster": meta.Img("w500", d.Poster), "backdrop": meta.Img("w1280", d.Backdrop),
		"parts": s.annotate(items, r, false)})
}
