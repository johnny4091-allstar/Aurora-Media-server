package server_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fyEntry struct {
	Media *struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
	} `json:"media"`
	Show *struct {
		Name string `json:"name"`
	} `json:"show"`
}

func (f fyEntry) name() string {
	if f.Media != nil {
		return f.Media.Title
	}
	if f.Show != nil {
		return f.Show.Name
	}
	return ""
}

func TestForYou(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret1"}, nil)
	var me struct{ ID int64 }
	e.do("GET", "/api/me", nil, &me)
	now := time.Now().Unix()
	e.db.Exec(`INSERT INTO libraries(id,name,kind,path) VALUES(1,'Movies','movie','/m'),(2,'TV','show','/t')`)
	e.db.Exec(`INSERT INTO libraries(id,name,kind,path,hidden) VALUES(3,'Recordings','movie','/r',1)`)
	e.db.Exec(`INSERT INTO media(id,library_id,path,kind,title,added_at,duration,genres,rating) VALUES
		(1,1,'/m/1','movie','Space Trip',?,7200,'Science Fiction, Adventure',8.0),
		(2,1,'/m/2','movie','Star Ships',?,5400,'Science Fiction',7.5),
		(3,1,'/m/3','movie','Robots Rising',?,6600,'Science Fiction, Action',6.9),
		(4,1,'/m/4','movie','Love Story',?,5400,'Romance',8.5),
		(5,1,'/m/5','movie','Moon Base',?,5000,'Science Fiction',7.1),
		(6,1,'/m/6','movie','Half Done',?,5000,'Science Fiction',7.0),
		(7,3,'/r/7','movie','News at Ten',?,1800,'Science Fiction',9.0)`, now, now, now, now, now, now, now)
	e.db.Exec(`INSERT INTO media(id,library_id,path,kind,title,show,season,episode,added_at,genres,rating) VALUES
		(10,2,'/t/1','show','Pilot','Galaxy Patrol',1,1,?,'Sci-Fi & Fantasy',8.2)`, now)
	// They finished Space Trip and are part way through Half Done.
	e.db.Exec(`INSERT INTO progress(user_id,media_id,position,watched,updated_at) VALUES(?,1,7000,1,?),(?,6,1200,0,?)`, me.ID, now, me.ID, now)

	var out struct {
		Rows []struct {
			Title string
			Items []fyEntry
		}
	}
	if c := e.do("GET", "/api/foryou", nil, &out); c != 200 || len(out.Rows) == 0 {
		t.Fatalf("for you = %d %+v", c, out)
	}
	if out.Rows[0].Title != "Picked for you" {
		t.Fatalf("first row %q", out.Rows[0].Title)
	}
	var because bool
	for _, r := range out.Rows {
		for _, it := range r.Items {
			switch it.name() {
			case "Space Trip", "Half Done":
				t.Fatalf("row %q suggests %q, which they have watched or started", r.Title, it.name())
			case "News at Ten":
				t.Fatalf("row %q shows a recording from the hidden library", r.Title)
			}
		}
		if r.Title == "Because you watched Space Trip" {
			because = true
			if r.Items[0].name() == "Love Story" {
				t.Fatalf("because-you-watched starts with a romance: %+v", r.Items)
			}
		}
	}
	if !because {
		t.Fatalf("no because-you-watched row: %+v", out.Rows)
	}
	if first := out.Rows[0].Items[0].name(); first == "Love Story" {
		t.Fatalf("a science fiction fan's top pick is %q", first)
	}

	// The same page twice in a day is in the same order (a TV redrawing it keeps its place).
	order := func(rows []struct {
		Title string
		Items []fyEntry
	}) string {
		var b strings.Builder
		for _, r := range rows {
			b.WriteString(r.Title + ":")
			for _, it := range r.Items {
				b.WriteString(it.name() + ",")
			}
		}
		return b.String()
	}
	var again struct {
		Rows []struct {
			Title string
			Items []fyEntry
		}
	}
	e.do("GET", "/api/foryou", nil, &again)
	if order(again.Rows) != order(out.Rows) {
		t.Fatalf("For You changed order between two loads:\n%s\n%s", order(out.Rows), order(again.Rows))
	}

	// Someone who has watched nothing gets rows too.
	e.do("POST", "/api/users", map[string]any{"name": "kid", "password": "kidpass1"}, nil)
	e.do("POST", "/api/logout", nil, nil)
	e.do("POST", "/api/login", map[string]string{"name": "kid", "password": "kidpass1"}, nil)
	var fresh struct{ Rows []struct{ Title string } }
	e.do("GET", "/api/foryou", nil, &fresh)
	if len(fresh.Rows) == 0 || fresh.Rows[0].Title != "Good places to start" {
		t.Fatalf("new person's rows: %+v", fresh.Rows)
	}
}

func TestCalendar(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret1"}, nil)
	now := time.Now()
	day := func(d int) string { return now.AddDate(0, 0, d).Format("2006-01-02") }
	tmdb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/tv/1396":
			fmt.Fprintf(w, `{"status":"Returning Series","last_episode_to_air":{"season_number":1,"episode_number":2,"name":"Two","air_date":%q},
				"next_episode_to_air":{"season_number":1,"episode_number":3,"name":"Three","air_date":%q,"still_path":"/s.jpg"}}`, day(-2), day(3))
		case "/tv/42":
			fmt.Fprint(w, `{"status":"Ended","last_episode_to_air":{"season_number":5,"episode_number":9,"air_date":"2010-01-01"},"next_episode_to_air":null}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer tmdb.Close()
	e.tm.Base = tmdb.URL
	e.db.Exec(`INSERT INTO libraries(id,name,kind,path) VALUES(1,'Movies','movie','/m'),(2,'TV','show','/t')`)
	e.db.Exec(`INSERT INTO media(library_id,path,kind,title,show,season,episode,added_at,tmdb_id) VALUES
		(2,'/t/1','show','Pilot','Breaking Bad',1,1,?,1396),(2,'/t/2','show','Two','Breaking Bad',1,2,?,1396),
		(2,'/t/3','show','Old','Old Show',5,9,1,42),(2,'/t/4','show','Home','Home Videos',1,1,1,0)`, now.Unix(), now.Unix())
	e.db.Exec(`INSERT INTO media(library_id,path,kind,title,added_at) VALUES(1,'/m/new','movie','New Film',?),(1,'/m/old','movie','Old Film',1)`, now.Unix())
	e.db.Exec(`CREATE TABLE IF NOT EXISTS live_recordings(id INTEGER PRIMARY KEY, channel_id INTEGER NOT NULL DEFAULT 0, channel TEXT NOT NULL, title TEXT NOT NULL,
		descr TEXT NOT NULL DEFAULT '', start INTEGER NOT NULL, stop INTEGER NOT NULL, status TEXT NOT NULL DEFAULT 'scheduled', file TEXT NOT NULL DEFAULT '',
		size INTEGER NOT NULL DEFAULT 0, error TEXT NOT NULL DEFAULT '', user TEXT NOT NULL DEFAULT '', rule_id INTEGER NOT NULL DEFAULT 0,
		media_id INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL)`)
	e.db.Exec(`INSERT INTO live_recordings(channel,title,start,stop,status,created_at) VALUES('BBC One','Match of the Day',?,?,'scheduled',1),('BBC One','Done',1,2,'done',1)`,
		now.Add(5*time.Hour).Unix(), now.Add(6*time.Hour).Unix())

	var cal struct {
		Episodes []struct {
			Show    string
			Season  int
			Episode int
			Name    string
			Date    string
			Still   string
			Have    int64
		}
		Recordings []struct{ Title, Channel string }
		Added      []struct {
			Title   string
			AddedAt int64
		}
		TMDB    bool
		Partial bool
	}
	if c := e.do("GET", "/api/calendar", nil, &cal); c != 200 {
		t.Fatalf("calendar = %d", c)
	}
	if !cal.TMDB || cal.Partial || len(cal.Episodes) != 2 {
		t.Fatalf("episodes %+v (tmdb %v, partial %v)", cal.Episodes, cal.TMDB, cal.Partial)
	}
	last, next := cal.Episodes[0], cal.Episodes[1]
	if last.Date != day(-2) || last.Episode != 2 || last.Have == 0 {
		t.Fatalf("aired episode %+v: it is in the library", last)
	}
	if next.Date != day(3) || next.Episode != 3 || next.Name != "Three" || next.Have != 0 || !strings.HasSuffix(next.Still, "/s.jpg") {
		t.Fatalf("next episode %+v", next)
	}
	if len(cal.Recordings) != 1 || cal.Recordings[0].Title != "Match of the Day" {
		t.Fatalf("recordings %+v", cal.Recordings)
	}
	if len(cal.Added) != 3 { // two episodes and a film this week; not the old ones
		t.Fatalf("added %+v", cal.Added)
	}

	// With no TMDb key the rest of the calendar still works, and the page can say why.
	e.do("PUT", "/api/settings", map[string]any{"tmdbKey": ""}, nil)
	e.tm.Key = func() string { return "" }
	var bare struct {
		Episodes []any
		Added    []any
		TMDB     bool
	}
	e.do("GET", "/api/calendar", nil, &bare)
	if bare.TMDB || len(bare.Episodes) != 0 || len(bare.Added) != 3 {
		t.Fatalf("no key: %+v", bare)
	}
}
