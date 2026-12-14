// Package meta fetches posters and overviews from TMDb when an API key is configured.
package meta

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type TMDB struct {
	Key    func() string
	Client *http.Client
	Base   string // default https://api.themoviedb.org/3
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

// Lookup returns (overview, posterURL); both empty when no key or no match.
func (t *TMDB) Lookup(ctx context.Context, kind, title string, year int) (string, string) {
	key := t.Key()
	if key == "" || title == "" || kind == "music" {
		return "", ""
	}
	endpoint, yearParam := "/search/movie", "year"
	if kind == "show" {
		endpoint, yearParam = "/search/tv", "first_air_date_year"
	}
	q := url.Values{"query": {title}}
	if year > 0 {
		q.Set(yearParam, strconv.Itoa(year))
	}
	req := t.request(ctx, key, endpoint, q)
	resp, err := t.Client.Do(req)
	if err != nil {
		return "", ""
	}
	defer resp.Body.Close()
	var r struct {
		Results []struct {
			Overview string `json:"overview"`
			Poster   string `json:"poster_path"`
		} `json:"results"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&r) != nil || len(r.Results) == 0 {
		return "", ""
	}
	poster := ""
	if p := r.Results[0].Poster; p != "" {
		poster = "https://image.tmdb.org/t/p/w342" + p
	}
	return r.Results[0].Overview, poster
}

type Candidate struct {
	Title    string `json:"title"`
	Year     int    `json:"year"`
	Overview string `json:"overview"`
	Poster   string `json:"poster"`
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
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("TMDb: %s", resp.Status)
	}
	var r struct {
		Results []struct {
			Title, Name  string
			ReleaseDate  string `json:"release_date"`
			FirstAirDate string `json:"first_air_date"`
			Overview     string
			Poster       string `json:"poster_path"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	out := []Candidate{}
	for _, x := range r.Results {
		c := Candidate{Title: x.Title, Overview: x.Overview}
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
		out = append(out, c)
		if len(out) == 8 {
			break
		}
	}
	return out, nil
}

var errNoKey = fmt.Errorf("add a TMDb API key in Admin → Settings first")
