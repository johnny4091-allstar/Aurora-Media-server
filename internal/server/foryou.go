package server

import (
	"context"
	"hash/fnv"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/meta"
)

// For You: rows picked for the person signed in, from what they have watched. Nothing leaves the
// server: the genres and ratings come from TMDb when a library is matched, and a library with
// neither still gets rows (new to you, short films).

// fyEntry is one card on the page: a movie or a whole show.
type fyEntry struct {
	Media *mediaItem `json:"media,omitempty"`
	Show  *showCard  `json:"show,omitempty"`
}

type fyRow struct {
	Title string    `json:"title"`
	Items []fyEntry `json:"items"`
}

// fyItem is a movie or show For You may suggest, with what the person has done with it.
type fyItem struct {
	entry   fyEntry
	key     string
	name    string
	genres  []string
	rating  float64
	added   int64
	minutes float64 // movies only
	seen    int     // episodes watched, or 1 for a watched movie
	started bool    // part watched: Continue Watching and Next Up have it already
	touched int64   // when they last watched any of it
}

func splitGenres(s string) []string {
	var out []string
	for _, g := range strings.Split(s, ",") {
		if g = strings.TrimSpace(g); g != "" {
			out = append(out, g)
		}
	}
	return out
}

// fyItems reads every movie and show of the visible libraries, with the person's progress.
func (s *Server) fyItems(uid int64) ([]*fyItem, error) {
	var out []*fyItem
	rows, err := s.DB.Query(`SELECT `+mediaCols+`, m.added_at, COALESCE(p.updated_at,0) FROM media m JOIN libraries l ON l.id=m.library_id AND l.hidden=0
		LEFT JOIN progress p ON p.media_id=m.id AND p.user_id=? WHERE m.kind='movie'`, uid)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var added, touched int64
		m, err := scanItem(rows, &added, &touched)
		if err != nil {
			continue
		}
		it := &fyItem{entry: fyEntry{Media: &m}, key: "media:" + strconv.FormatInt(m.ID, 10), name: m.Title, genres: splitGenres(m.Genres), rating: m.Rating,
			added: added, minutes: m.Duration / 60, touched: touched, started: !m.Watched && m.Position > 10}
		if m.Watched {
			it.seen = 1
		}
		out = append(out, it)
	}
	rows.Close()
	rows, err = s.DB.Query(`SELECT m.show, COUNT(*), MAX(m.poster), MAX(m.overview), MIN(m.id), MAX(m.backdrop), COUNT(DISTINCT m.season), COALESCE(MIN(m.year),0),
		MAX(m.genres), MAX(m.rating), MAX(m.added_at), SUM(COALESCE(p.watched,0)), SUM(CASE WHEN COALESCE(p.watched,0)=0 AND COALESCE(p.position,0)>10 THEN 1 ELSE 0 END),
		COALESCE(MAX(p.updated_at),0)
		FROM media m JOIN libraries l ON l.id=m.library_id AND l.hidden=0 LEFT JOIN progress p ON p.media_id=m.id AND p.user_id=?
		WHERE m.kind='show' AND m.show IS NOT NULL GROUP BY m.show`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var sh showCard
		var added, touched int64
		var seen, part int
		if rows.Scan(&sh.Name, &sh.Episodes, &sh.Poster, &sh.Overview, &sh.ThumbID, &sh.Backdrop, &sh.Seasons, &sh.Year, &sh.Genres, &sh.Rating,
			&added, &seen, &part, &touched) != nil {
			continue
		}
		out = append(out, &fyItem{entry: fyEntry{Show: &sh}, key: "show:" + sh.Name, name: sh.Name, genres: splitGenres(sh.Genres), rating: sh.Rating,
			added: added, seen: seen, started: seen > 0 || part > 0, touched: touched})
	}
	return out, nil
}

func (s *Server) forYou(w http.ResponseWriter, r *http.Request) {
	uid := userFrom(r).ID
	items, err := s.fyItems(uid)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"rows": pickRows(items, uid, time.Now())})
}

// pickRows builds the page. The order is the same all day, so coming back to the page (or a TV
// redrawing it) does not move the cards about, and changes from one day to the next.
func pickRows(items []*fyItem, uid int64, now time.Time) []fyRow {
	day := now.Format("2006-01-02")
	jitter := func(it *fyItem) float64 {
		h := fnv.New32a()
		h.Write([]byte(day + "|" + strconv.FormatInt(uid, 10) + "|" + it.key))
		return float64(h.Sum32()) / math.MaxUint32
	}
	// What they like: the genres of what they watched, the recent more than the old.
	taste := map[string]float64{}
	var history []*fyItem
	for _, it := range items {
		if it.seen == 0 && !it.started {
			continue
		}
		history = append(history, it)
		wgt := 1.0
		if it.entry.Show != nil {
			wgt = math.Min(3, 1+math.Log1p(float64(it.seen)))
		} else if it.seen == 0 {
			wgt = 0.5 // started, not finished
		}
		if age := float64(now.Unix()-it.touched) / 86400; age > 0 {
			wgt /= 1 + age/90
		}
		for i, g := range it.genres {
			f := 1.0
			if i > 0 {
				f = 0.7
			}
			taste[g] += wgt * f
		}
	}
	top := 0.0
	for _, v := range taste {
		top = math.Max(top, v)
	}
	var fresh []*fyItem // new to them
	for _, it := range items {
		if it.seen == 0 && !it.started {
			fresh = append(fresh, it)
		}
	}
	score := map[*fyItem]float64{}
	for _, it := range fresh {
		match := 0.0
		if top > 0 {
			for i, g := range it.genres {
				f := 1.0
				if i > 0 {
					f = 0.7
				}
				match += taste[g] * f / top
			}
		}
		rate := it.rating / 10
		if it.rating == 0 {
			rate = 0.55 // not rated: neither pushed up nor down
		}
		sc := 2*math.Min(match, 1.5) + rate + 0.35*jitter(it)
		if now.Unix()-it.added < 30*86400 {
			sc += 0.25
		}
		score[it] = sc
	}
	byScore := func(list []*fyItem) []*fyItem {
		out := append([]*fyItem(nil), list...)
		sort.SliceStable(out, func(i, j int) bool { return score[out[i]] > score[out[j]] })
		return out
	}

	var rows []fyRow
	used := map[string]int{}
	titles := map[string]bool{}
	add := func(title string, list []*fyItem, min int) {
		if titles[title] {
			return
		}
		var entries []fyEntry
		var keys []string
		for _, it := range list {
			if len(entries) == 20 {
				break
			}
			if used[it.key] >= 2 { // seen in two rows already
				continue
			}
			entries = append(entries, it.entry)
			keys = append(keys, it.key)
		}
		if len(entries) < min {
			return
		}
		for _, k := range keys {
			used[k]++
		}
		titles[title] = true
		rows = append(rows, fyRow{Title: title, Items: entries})
	}
	has := func(it *fyItem, g string) bool {
		for _, x := range it.genres {
			if x == g {
				return true
			}
		}
		return false
	}

	if len(taste) > 0 {
		add("Picked for you", byScore(fresh), 1)
	} else {
		add("Good places to start", byScore(fresh), 1)
	}

	// "Because you watched …": the two most recent titles they watched that have genres.
	sort.SliceStable(history, func(i, j int) bool { return history[i].touched > history[j].touched })
	because := 0
	for _, h := range history {
		if because == 2 {
			break
		}
		if len(h.genres) == 0 {
			continue
		}
		like := map[*fyItem]float64{}
		var list []*fyItem
		for _, it := range fresh {
			n := 0.0
			for _, g := range h.genres {
				if has(it, g) {
					n++
				}
			}
			if n == 0 {
				continue
			}
			if len(it.genres) > 0 && it.genres[0] == h.genres[0] {
				n += 1
			}
			like[it] = n + it.rating/10 + 0.2*jitter(it)
			list = append(list, it)
		}
		sort.SliceStable(list, func(i, j int) bool { return like[list[i]] > like[list[j]] })
		before := len(rows)
		add("Because you watched "+h.name, list, 3)
		if len(rows) > before {
			because++
		}
	}

	// A row for each genre they watch most, or, with nothing watched yet, the library's commonest.
	type gw struct {
		g string
		w float64
	}
	var genres []gw
	if len(taste) > 0 {
		for g, v := range taste {
			genres = append(genres, gw{g, v})
		}
	} else {
		count := map[string]float64{}
		for _, it := range fresh {
			for _, g := range it.genres {
				count[g]++
			}
		}
		for g, v := range count {
			genres = append(genres, gw{g, v})
		}
	}
	sort.Slice(genres, func(i, j int) bool {
		if genres[i].w != genres[j].w {
			return genres[i].w > genres[j].w
		}
		return genres[i].g < genres[j].g
	})
	shown := 0
	for _, x := range genres {
		if shown == 3 {
			break
		}
		var list []*fyItem
		for _, it := range fresh {
			if has(it, x.g) {
				list = append(list, it)
			}
		}
		title := x.g
		if len(taste) > 0 {
			title = "More " + x.g
		}
		before := len(rows)
		add(title, byScore(list), 4)
		if len(rows) > before {
			shown++
		}
	}

	var rated, short, shows []*fyItem
	for _, it := range fresh {
		if it.rating >= 7 {
			rated = append(rated, it)
		}
		if it.entry.Media != nil && it.minutes > 0 && it.minutes <= 100 {
			short = append(short, it)
		}
		if it.entry.Show != nil {
			shows = append(shows, it)
		}
	}
	sort.SliceStable(rated, func(i, j int) bool { return rated[i].rating > rated[j].rating })
	add("Top rated you haven't seen", rated, 4)
	add("Under 100 minutes", byScore(short), 4)
	add("Series to start", byScore(shows), 4)
	if len(rows) < 3 {
		recent := append([]*fyItem(nil), fresh...)
		sort.SliceStable(recent, func(i, j int) bool { return recent[i].added > recent[j].added })
		add("Added lately", recent, 4)
	}
	if rows == nil {
		rows = []fyRow{}
	}
	return rows
}

// The calendar: episodes of the library's shows that air soon or aired this past week (from
// TMDb), recordings planned on live TV, and what was added to the library this week.

type calEpisode struct {
	Show     string `json:"show"`
	Season   int    `json:"season"`
	Episode  int    `json:"episode"`
	Name     string `json:"name,omitempty"`
	Date     string `json:"date"`
	Still    string `json:"still,omitempty"`
	Poster   string `json:"poster,omitempty"`
	Backdrop string `json:"backdrop,omitempty"`
	ThumbID  int64  `json:"thumbId,omitempty"`
	Have     int64  `json:"have,omitempty"` // the episode's id when it is in the library
	Watched  bool   `json:"watched,omitempty"`
}

type calRecording struct {
	ID      int64  `json:"id"`
	Title   string `json:"title"`
	Channel string `json:"channel"`
	Start   int64  `json:"start"`
	Stop    int64  `json:"stop"`
	Status  string `json:"status"`
}

type calAdded struct {
	mediaItem
	AddedAt int64 `json:"addedAt"`
}

// calSem bounds the calendar's TMDb lookups across everyone opening it at once, and calBusy
// holds the shows being looked up, so opening the calendar again does not ask twice.
var (
	calSem  = make(chan struct{}, 6)
	calMu   sync.Mutex
	calBusy = map[int64]bool{}
)

func (s *Server) calendar(w http.ResponseWriter, r *http.Request) {
	uid := userFrom(r).ID
	now := time.Now()
	type show struct {
		name, poster, backdrop string
		tmdb, thumb            int64
	}
	var shows []show
	if rows, err := s.DB.Query(`SELECT m.show, MAX(m.tmdb_id), MAX(m.poster), MAX(m.backdrop), MIN(m.id) FROM media m JOIN libraries l ON l.id=m.library_id AND l.hidden=0
		WHERE m.kind='show' AND m.show IS NOT NULL GROUP BY m.show HAVING MAX(m.tmdb_id)>0`); err == nil {
		for rows.Next() {
			var sh show
			if rows.Scan(&sh.name, &sh.tmdb, &sh.poster, &sh.backdrop, &sh.thumb) == nil {
				shows = append(shows, sh)
			}
		}
		rows.Close()
	}

	// Ask TMDb about every show. A big library takes a while the first time: what is not back
	// within a few seconds is still fetched, and kept, for the next time the calendar is opened.
	from, to := now.AddDate(0, 0, -8).Format("2006-01-02"), now.AddDate(0, 0, 60).Format("2006-01-02")
	var (
		mu      sync.Mutex
		eps     []calEpisode
		keyless bool
		missing bool
		wg      sync.WaitGroup
	)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	if s.TMDB != nil {
		for _, sh := range shows {
			calMu.Lock()
			busy := calBusy[sh.tmdb]
			calBusy[sh.tmdb] = true
			calMu.Unlock()
			if busy {
				missing = true
				continue
			}
			wg.Add(1)
			go func(sh show) {
				defer wg.Done()
				defer func() { calMu.Lock(); delete(calBusy, sh.tmdb); calMu.Unlock() }()
				calSem <- struct{}{}
				defer func() { <-calSem }()
				mu.Lock()
				skip := keyless
				mu.Unlock()
				if skip || ctx.Err() != nil {
					return
				}
				a, err := s.TMDB.Airing(ctx, sh.tmdb)
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					keyless = keyless || meta.NoKey(err)
					return
				}
				for _, e := range []*meta.Episode{a.Last, a.Next} {
					if e != nil && e.Date >= from && e.Date <= to {
						eps = append(eps, calEpisode{Show: sh.name, Season: e.Season, Episode: e.Number, Name: e.Name, Date: e.Date, Still: e.Still,
							Poster: sh.poster, Backdrop: sh.backdrop, ThumbID: sh.thumb})
					}
				}
			}(sh)
		}
	}
	done := make(chan struct{})
	go func() { wg.Wait(); cancel(); close(done) }()
	select {
	case <-done:
	case <-time.After(8 * time.Second):
	case <-r.Context().Done():
		return
	}
	mu.Lock()
	upcoming := append([]calEpisode(nil), eps...)
	noKey := keyless
	mu.Unlock()
	select {
	case <-done:
	default:
		missing = true // some shows are still being looked up
	}
	for i := range upcoming {
		e := &upcoming[i]
		var watched int
		if s.DB.QueryRow(`SELECT m.id, COALESCE(p.watched,0) FROM media m LEFT JOIN progress p ON p.media_id=m.id AND p.user_id=?
			WHERE m.kind='show' AND m.show=? AND m.season=? AND m.episode=? LIMIT 1`, uid, e.Show, e.Season, e.Episode).Scan(&e.Have, &watched) == nil {
			e.Watched = watched == 1
		}
	}
	sort.SliceStable(upcoming, func(i, j int) bool {
		if upcoming[i].Date != upcoming[j].Date {
			return upcoming[i].Date < upcoming[j].Date
		}
		return upcoming[i].Show < upcoming[j].Show
	})

	recs := []calRecording{}
	if rows, err := s.DB.Query(`SELECT id, channel, title, start, stop, status FROM live_recordings WHERE status IN ('scheduled','recording') AND stop>? AND start<?
		ORDER BY start LIMIT 300`, now.Unix(), now.AddDate(0, 0, 31).Unix()); err == nil { // no table: live TV was never set up
		for rows.Next() {
			var x calRecording
			if rows.Scan(&x.ID, &x.Channel, &x.Title, &x.Start, &x.Stop, &x.Status) == nil {
				recs = append(recs, x)
			}
		}
		rows.Close()
	}

	added := []calAdded{}
	if rows, err := s.DB.Query(`SELECT `+mediaCols+`, m.added_at FROM media m JOIN libraries l ON l.id=m.library_id AND l.hidden=0
		LEFT JOIN progress p ON p.media_id=m.id AND p.user_id=? WHERE m.kind IN ('movie','show') AND m.added_at>?
		ORDER BY m.added_at DESC LIMIT 300`, uid, now.AddDate(0, 0, -8).Unix()); err == nil {
		for rows.Next() {
			var a calAdded
			if m, err := scanItem(rows, &a.AddedAt); err == nil {
				a.mediaItem = m
				added = append(added, a)
			}
		}
		rows.Close()
	}
	if upcoming == nil {
		upcoming = []calEpisode{}
	}
	writeJSON(w, 200, map[string]any{"episodes": upcoming, "recordings": recs, "added": added, "shows": len(shows),
		"tmdb": s.TMDB != nil && !noKey, "partial": missing && !noKey})
}
