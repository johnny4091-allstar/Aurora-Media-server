// Package meta fetches posters and overviews from TMDb when an API key is configured.
package meta

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type TMDB struct {
	Key    func() string
	Client *http.Client
	Base   string // default https://api.themoviedb.org/3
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
	q := url.Values{"api_key": {key}, "query": {title}}
	if year > 0 {
		q.Set(yearParam, strconv.Itoa(year))
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", t.Base+endpoint+"?"+q.Encode(), nil)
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
