// Package meta fetches posters and overviews from TMDb when an API key is configured.
package meta

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

type TMDB struct {
	Key    func() string
	Client *http.Client
	Base   string // default https://api.themoviedb.org/3

	mu  sync.Mutex
	mem map[string]cached // answers for Discover, kept for a while so browsing stays fast
}

// BuiltinKey is a TMDb key compiled into official releases (set with -ldflags -X), so a
// fresh install shows posters without any setup. Empty in ordinary builds.
var BuiltinKey string

// request builds a TMDb GET. Both key formats TMDb hands out work: the short "API Key"
// goes in the query string, the long "API Read Access Token" in an Authorization header.
func (t *TMDB) request(ctx context.Context, key, endpoint string, q url.Values) *http.Request {
	key = strings.TrimSpace(key)
	bearer := strings.HasPrefix(key, "eyJ")
	if !bearer {
		q.Set("api_key", key)
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", t.Base+endpoint+"?"+q.Encode(), nil)
	if bearer {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	return req
}

func New(key func() string) *TMDB {
	return &TMDB{Key: key, Client: &http.Client{Timeout: 10 * time.Second}, Base: "https://api.themoviedb.org/3"}
}

// Found is TMDb's best match for a title: its number, overview, poster URL and wide backdrop
// URL, and its genres ("Drama, Mystery") and audience rating out of 10 (0: too few votes).
type Found struct {
	ID                         int64
	Overview, Poster, Backdrop string
	Genres                     string
	Rating                     float64
}

// TMDb's genre numbers, for movies and series together (they share the numbers they have in common).
var genreNames = map[int]string{
	28: "Action", 12: "Adventure", 16: "Animation", 35: "Comedy", 80: "Crime", 99: "Documentary", 18: "Drama",
	10751: "Family", 14: "Fantasy", 36: "History", 27: "Horror", 10402: "Music", 9648: "Mystery", 10749: "Romance",
	878: "Science Fiction", 10770: "TV Movie", 53: "Thriller", 10752: "War", 37: "Western", 10759: "Action & Adventure",
	10762: "Kids", 10763: "News", 10764: "Reality", 10765: "Sci-Fi & Fantasy", 10766: "Soap", 10767: "Talk", 10768: "War & Politics",
}

// genresOf names the first two genres of a result.
func genresOf(ids []int) string {
	var out []string
	for _, id := range ids {
		if n := genreNames[id]; n != "" {
			out = append(out, n)
		}
		if len(out) == 2 {
			break
		}
	}
	return strings.Join(out, ", ")
}

// ratingOf is the audience rating, rounded to one decimal; a handful of votes says too little.
func ratingOf(r result) float64 {
	if r.Votes < 20 {
		return 0
	}
	return math.Round(r.Vote*10) / 10
}

// Lookup finds the best TMDb match and returns its overview, poster URL and wide backdrop URL.
func (t *TMDB) Lookup(ctx context.Context, kind, title string, year int) (overview, poster, backdrop string, err error) {
	f, err := t.Find(ctx, kind, title, year)
	return f.Overview, f.Poster, f.Backdrop, err
}

// Find finds the best TMDb match. Everything is empty when nothing matches. An error means the
// lookup could not be done at all (no key, network down, key rejected), so the caller should
// try again later rather than record "no match".
func (t *TMDB) Find(ctx context.Context, kind, title string, year int) (Found, error) {
	key := t.Key()
	if strings.TrimSpace(key) == "" {
		return Found{}, errNoKey
	}
	if title == "" || kind == "music" {
		return Found{}, nil
	}
	endpoint, yearParam := "/search/movie", "year"
	land := ""
	if kind == "show" {
		// "Ghosts (US)": search for "Ghosts" and prefer the American one.
		if m := reLand.FindStringSubmatch(title); m != nil {
			title, land = strings.TrimSpace(m[1]), m[2]
		}
		endpoint, yearParam = "/search/tv", "first_air_date_year"
	}
	search := func(withYear bool) ([]result, error) {
		q := url.Values{"query": {title}}
		if withYear {
			q.Set(yearParam, strconv.Itoa(year))
		}
		resp, err := t.Client.Do(t.request(ctx, key, endpoint, q))
		if err != nil {
			return nil, hideURL(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("TMDb: %s", resp.Status)
		}
		var r struct {
			Results []result `json:"results"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
			return nil, err
		}
		return r.Results, nil
	}
	res, err := search(year > 0)
	if err != nil {
		return Found{}, err
	}
	if len(res) == 0 && year > 0 { // the year in the file name is often off or wrong
		if res, err = search(false); err != nil {
			return Found{}, err
		}
	}
	best := pick(res, title, year, land)
	if best == nil {
		return Found{}, nil
	}
	return Found{ID: best.ID, Overview: best.Overview, Poster: Img("w342", best.Poster), Backdrop: Img("w1280", best.Backdrop),
		Genres: genresOf(best.GenreIDs), Rating: ratingOf(*best)}, nil
}

// Img turns a TMDb picture path into its address at the given size; empty stays empty.
func Img(size, path string) string {
	if path == "" {
		return ""
	}
	return "https://image.tmdb.org/t/p/" + size + path
}

type result struct {
	ID            int64    `json:"id"`
	Title         string   `json:"title"`
	Name          string   `json:"name"`
	OriginalTitle string   `json:"original_title"`
	OriginalName  string   `json:"original_name"`
	ReleaseDate   string   `json:"release_date"`
	FirstAirDate  string   `json:"first_air_date"`
	Overview      string   `json:"overview"`
	Poster        string   `json:"poster_path"`
	Backdrop      string   `json:"backdrop_path"`
	Origin        []string `json:"origin_country"`
	GenreIDs      []int    `json:"genre_ids"`
	Vote          float64  `json:"vote_average"`
	Votes         int      `json:"vote_count"`
}

var reLand = regexp.MustCompile(`^(.+?)\s*\((US|UK|AU|CA|NZ|IE)\)$`)

// norm reduces a title to lower-case letters and digits so "Spider-Man: Homecoming"
// equals "spider man homecoming".
func norm(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return strings.TrimPrefix(b.String(), "the")
}

// pick chooses among TMDb's results (which arrive most-popular first): an exact title beats
// a partial one, the right year beats the wrong one, and ties keep TMDb's order.
func pick(res []result, title string, year int, land ...string) *result {
	var best *result
	bestScore := -1
	want := norm(title)
	for i := range res {
		r := &res[i]
		score := 0
		for _, name := range []string{r.Title, r.Name, r.OriginalTitle, r.OriginalName} {
			if name != "" && norm(name) == want {
				score = 4
			}
		}
		if len(land) > 0 && land[0] != "" {
			for _, c := range r.Origin {
				if c == land[0] || (land[0] == "UK" && c == "GB") {
					score += 3
				}
			}
		}
		date := r.ReleaseDate + r.FirstAirDate
		if y, _ := strconv.Atoi(firstN(date, 4)); year > 0 && y > 0 {
			if d := y - year; d == 0 {
				score += 2
			} else if d == 1 || d == -1 {
				score++
			}
		}
		if score > bestScore {
			best, bestScore = r, score
		}
	}
	return best
}

func firstN(s string, n int) string {
	if len(s) < n {
		return ""
	}
	return s[:n]
}

type Candidate struct {
	ID       int64   `json:"id"`
	Title    string  `json:"title"`
	Year     int     `json:"year"`
	Overview string  `json:"overview"`
	Poster   string  `json:"poster"`
	Backdrop string  `json:"backdrop"`
	Genres   string  `json:"genres,omitempty"`
	Rating   float64 `json:"rating,omitempty"`
}

// Search returns the top TMDb matches so an admin can pick the right one.
func (t *TMDB) Search(ctx context.Context, kind, query string) ([]Candidate, error) {
	key := t.Key()
	if key == "" {
		return nil, errNoKey
	}
	endpoint := "/search/movie"
	if kind == "show" {
		endpoint = "/search/tv"
	}
	req := t.request(ctx, key, endpoint, url.Values{"query": {query}})
	resp, err := t.Client.Do(req)
	if err != nil {
		return nil, hideURL(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("TMDb: %s", resp.Status)
	}
	var r struct {
		Results []result `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	out := []Candidate{}
	for _, x := range r.Results {
		c := Candidate{ID: x.ID, Title: x.Title, Overview: x.Overview, Genres: genresOf(x.GenreIDs), Rating: ratingOf(x)}
		if c.Title == "" {
			c.Title = x.Name
		}
		d := x.ReleaseDate
		if d == "" {
			d = x.FirstAirDate
		}
		if len(d) >= 4 {
			c.Year, _ = strconv.Atoi(d[:4])
		}
		if x.Poster != "" {
			c.Poster = "https://image.tmdb.org/t/p/w342" + x.Poster
		}
		if x.Backdrop != "" {
			c.Backdrop = "https://image.tmdb.org/t/p/w1280" + x.Backdrop
		}
		out = append(out, c)
		if len(out) == 8 {
			break
		}
	}
	return out, nil
}

var errNoKey = fmt.Errorf("add an artwork key under Settings → General first")

// ErrNoKey is returned when no TMDb key is set.
var ErrNoKey = errNoKey
