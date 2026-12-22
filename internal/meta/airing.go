package meta

import (
	"context"
	"fmt"
	"time"
)

// Episode is one episode of a show as TMDb lists it: the season, its number, its name and the
// day it airs ("2026-12-24", the date in the country the show is made in).
type Episode struct {
	Season int    `json:"season"`
	Number int    `json:"episode"`
	Name   string `json:"name,omitempty"`
	Date   string `json:"date"`
	Still  string `json:"still,omitempty"`
}

// Airing is what TMDb knows of a show's episodes either side of today: the last one shown and
// the next one to come, if one is planned.
type Airing struct {
	Status string   `json:"status,omitempty"` // "Returning Series", "Ended", …
	Last   *Episode `json:"last,omitempty"`
	Next   *Episode `json:"next,omitempty"`
}

// Airing asks TMDb about a show by its TMDb number. Answers are kept for twelve hours: air dates
// change seldom, and a calendar opened many times a day should not ask again each time.
func (t *TMDB) Airing(ctx context.Context, id int64) (Airing, error) {
	type ep struct {
		Season int    `json:"season_number"`
		Number int    `json:"episode_number"`
		Name   string `json:"name"`
		Date   string `json:"air_date"`
		Still  string `json:"still_path"`
	}
	var raw struct {
		Status string `json:"status"`
		Last   *ep    `json:"last_episode_to_air"`
		Next   *ep    `json:"next_episode_to_air"`
	}
	if err := t.Get(ctx, fmt.Sprintf("/tv/%d", id), nil, 12*time.Hour, &raw); err != nil {
		return Airing{}, err
	}
	conv := func(e *ep) *Episode {
		if e == nil || e.Date == "" {
			return nil
		}
		if _, err := time.Parse("2006-01-02", e.Date); err != nil {
			return nil
		}
		return &Episode{Season: e.Season, Number: e.Number, Name: e.Name, Date: e.Date, Still: Img("w300", e.Still)}
	}
	return Airing{Status: raw.Status, Last: conv(raw.Last), Next: conv(raw.Next)}, nil
}

// NoKey reports whether err is the answer for a server with no TMDb key, so a page can say how
// to turn the feature on instead of showing an error.
func NoKey(err error) bool { return err == errNoKey }
