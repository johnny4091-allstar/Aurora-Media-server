// Package arr talks to Radarr and Sonarr, the programs that fetch the movies and series
// people request. Both speak the same v3 web interface.
package arr

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/johnny4091-allstar/aurora-media-server/internal/webguard"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	URL, Key string
	HTTP     *http.Client
}

func New(url, key string) *Client {
	return &Client{URL: strings.TrimRight(strings.TrimSpace(url), "/"), Key: strings.TrimSpace(key), HTTP: &http.Client{Timeout: 20 * time.Second, CheckRedirect: webguard.SameHostRedirects}}
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	if c.URL == "" {
		return errors.New("no address set")
	}
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.URL+path, rd)
	if err != nil {
		return fmt.Errorf("the address %q is not valid", c.URL)
	}
	req.Header.Set("X-Api-Key", c.Key)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach %s", c.URL)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return errors.New("the API key was not accepted")
	}
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		return fmt.Errorf("%s%s", resp.Status, explain(b))
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return errors.New("the answer was not what Radarr or Sonarr sends; check the address")
	}
	return nil
}

// explain pulls the reason out of a refusal: [{"errorMessage": ...}] or {"message": ...}.
func explain(b []byte) string {
	var list []struct {
		ErrorMessage string `json:"errorMessage"`
	}
	if json.Unmarshal(b, &list) == nil && len(list) > 0 && list[0].ErrorMessage != "" {
		return ": " + list[0].ErrorMessage
	}
	var one struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(b, &one) == nil && one.Message != "" {
		return ": " + one.Message
	}
	return ""
}

type Status struct {
	AppName string `json:"appName"`
	Version string `json:"version"`
}

func (c *Client) Status(ctx context.Context) (Status, error) {
	var s Status
	err := c.do(ctx, "GET", "/api/v3/system/status", nil, &s)
	return s, err
}

type Profile struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (c *Client) Profiles(ctx context.Context) ([]Profile, error) {
	var p []Profile
	err := c.do(ctx, "GET", "/api/v3/qualityprofile", nil, &p)
	return p, err
}

type Folder struct {
	ID   int    `json:"id"`
	Path string `json:"path"`
	Free int64  `json:"freeSpace"`
}

func (c *Client) Folders(ctx context.Context) ([]Folder, error) {
	var f []Folder
	err := c.do(ctx, "GET", "/api/v3/rootfolder", nil, &f)
	return f, err
}

type Tag struct {
	ID    int    `json:"id"`
	Label string `json:"label"`
}

func (c *Client) Tags(ctx context.Context) ([]Tag, error) {
	var t []Tag
	err := c.do(ctx, "GET", "/api/v3/tag", nil, &t)
	return t, err
}

type MovieOpts struct {
	TMDBID   int64
	Profile  int
	Root     string
	MinAvail string
	Tags     []int
	Search   bool
}

// AddMovie hands a movie to Radarr. One Radarr already knows is switched to monitored and,
// when asked, searched for again.
func (c *Client) AddMovie(ctx context.Context, o MovieOpts) error {
	var have []map[string]any
	if err := c.do(ctx, "GET", "/api/v3/movie?tmdbId="+strconv.FormatInt(o.TMDBID, 10), nil, &have); err != nil {
		return err
	}
	if len(have) > 0 {
		m := have[0]
		id := num(m["id"])
		if m["monitored"] != true {
			m["monitored"] = true
			if err := c.do(ctx, "PUT", "/api/v3/movie/"+strconv.FormatInt(id, 10), m, nil); err != nil {
				return err
			}
		}
		if o.Search {
			return c.do(ctx, "POST", "/api/v3/command", map[string]any{"name": "MoviesSearch", "movieIds": []int64{id}}, nil)
		}
		return nil
	}
	var m map[string]any
	if err := c.do(ctx, "GET", "/api/v3/movie/lookup/tmdb?tmdbId="+strconv.FormatInt(o.TMDBID, 10), nil, &m); err != nil {
		return err
	}
	if m == nil || num(m["tmdbId"]) == 0 {
		return errors.New("Radarr could not find this movie")
	}
	minAvail := o.MinAvail
	if minAvail == "" {
		minAvail = "released"
	}
	m["qualityProfileId"] = o.Profile
	m["rootFolderPath"] = o.Root
	m["monitored"] = true
	m["minimumAvailability"] = minAvail
	m["tags"] = nonNil(o.Tags)
	m["addOptions"] = map[string]any{"searchForMovie": o.Search}
	delete(m, "id")
	return c.do(ctx, "POST", "/api/v3/movie", m, nil)
}

type SeriesOpts struct {
	TVDBID        int64
	Seasons       []int
	Profile       int
	Root          string
	SeasonFolders bool
	Anime         bool
	Tags          []int
	Search        bool
}

// AddSeries hands seasons of a series to Sonarr. For a series Sonarr already has, the asked-for
// seasons are switched to monitored and searched for.
func (c *Client) AddSeries(ctx context.Context, o SeriesOpts) error {
	want := map[int]bool{}
	for _, n := range o.Seasons {
		want[n] = true
	}
	var have []map[string]any
	if err := c.do(ctx, "GET", "/api/v3/series?tvdbId="+strconv.FormatInt(o.TVDBID, 10), nil, &have); err != nil {
		return err
	}
	if len(have) > 0 {
		s := have[0]
		id := num(s["id"])
		markSeasons(s, want, true)
		s["monitored"] = true
		if err := c.do(ctx, "PUT", "/api/v3/series/"+strconv.FormatInt(id, 10), s, nil); err != nil {
			return err
		}
		if o.Search {
			for _, n := range o.Seasons {
				if err := c.do(ctx, "POST", "/api/v3/command", map[string]any{"name": "SeasonSearch", "seriesId": id, "seasonNumber": n}, nil); err != nil {
					return err
				}
			}
		}
		return nil
	}
	var found []map[string]any
	if err := c.do(ctx, "GET", "/api/v3/series/lookup?term=tvdb:"+strconv.FormatInt(o.TVDBID, 10), nil, &found); err != nil {
		return err
	}
	if len(found) == 0 {
		return errors.New("Sonarr could not find this series")
	}
	s := found[0]
	markSeasons(s, want, false)
	kind := "standard"
	if o.Anime {
		kind = "anime"
	}
	s["qualityProfileId"] = o.Profile
	s["rootFolderPath"] = o.Root
	s["seasonFolder"] = o.SeasonFolders
	s["monitored"] = true
	s["seriesType"] = kind
	s["tags"] = nonNil(o.Tags)
	s["addOptions"] = map[string]any{"ignoreEpisodesWithFiles": true, "searchForMissingEpisodes": o.Search}
	// Sonarr 3 also needs a language profile; Sonarr 4 has none and ignores it.
	var langs []Profile
	if c.do(ctx, "GET", "/api/v3/languageprofile", nil, &langs) == nil && len(langs) > 0 {
		s["languageProfileId"] = langs[0].ID
	}
	delete(s, "id")
	return c.do(ctx, "POST", "/api/v3/series", s, nil)
}

// markSeasons sets which seasons Sonarr watches for. keep leaves seasons already watched alone.
func markSeasons(s map[string]any, want map[int]bool, keep bool) {
	list, _ := s["seasons"].([]any)
	for _, x := range list {
		season, ok := x.(map[string]any)
		if !ok {
			continue
		}
		n := int(num(season["seasonNumber"]))
		if want[n] {
			season["monitored"] = true
		} else if !keep {
			season["monitored"] = false
		}
	}
}

// Download is one movie, or one season, that Radarr or Sonarr is downloading right now.
type Download struct {
	TMDBID int64 // movies
	TVDBID int64 // series
	Season int
	Size   int64
	Left   int64
	ETA    time.Duration
	State  string
}

// Queue lists what is downloading.
func (c *Client) Queue(ctx context.Context, kind string) ([]Download, error) {
	path := "/api/v3/queue?page=1&pageSize=200&includeMovie=true"
	if kind == "sonarr" {
		path = "/api/v3/queue?page=1&pageSize=200&includeSeries=true&includeEpisode=true"
	}
	var r struct {
		Records []struct {
			Size     float64 `json:"size"`
			Sizeleft float64 `json:"sizeleft"`
			Timeleft string  `json:"timeleft"`
			Status   string  `json:"status"`
			Movie    *struct {
				TMDBID int64 `json:"tmdbId"`
			} `json:"movie"`
			Series *struct {
				TVDBID int64 `json:"tvdbId"`
			} `json:"series"`
			Episode *struct {
				SeasonNumber int `json:"seasonNumber"`
			} `json:"episode"`
			SeasonNumber int `json:"seasonNumber"`
		} `json:"records"`
	}
	if err := c.do(ctx, "GET", path, nil, &r); err != nil {
		return nil, err
	}
	var out []Download
	for _, x := range r.Records {
		d := Download{Size: int64(x.Size), Left: int64(x.Sizeleft), ETA: parseLeft(x.Timeleft), State: x.Status, Season: x.SeasonNumber}
		if x.Movie != nil {
			d.TMDBID = x.Movie.TMDBID
		}
		if x.Series != nil {
			d.TVDBID = x.Series.TVDBID
		}
		if x.Episode != nil {
			d.Season = x.Episode.SeasonNumber
		}
		out = append(out, d)
	}
	return out, nil
}

// parseLeft reads Radarr's and Sonarr's time left: "01:02:03" or, past a day, "1.01:02:03".
func parseLeft(s string) time.Duration {
	if s == "" {
		return 0
	}
	days := 0
	if i := strings.IndexByte(s, '.'); i > 0 && i < strings.IndexByte(s, ':') {
		days, _ = strconv.Atoi(s[:i])
		s = s[i+1:]
	}
	p := strings.Split(s, ":")
	if len(p) != 3 {
		return 0
	}
	h, _ := strconv.Atoi(p[0])
	m, _ := strconv.Atoi(p[1])
	sec, _ := strconv.ParseFloat(p[2], 64)
	return time.Duration(days)*24*time.Hour + time.Duration(h)*time.Hour + time.Duration(m)*time.Minute + time.Duration(sec*float64(time.Second))
}

func num(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int:
		return int64(n)
	case int64:
		return n
	case json.Number:
		i, _ := n.Int64()
		return i
	}
	return 0
}

func nonNil(t []int) []int {
	if t == nil {
		return []int{}
	}
	return t
}
