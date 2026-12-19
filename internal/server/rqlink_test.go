package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestRequestServerLink(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret1"}, nil)
	e.db.Exec(`INSERT INTO libraries(id,name,kind,path) VALUES(1,'Movies','movie','/m'),(2,'TV','show','/t')`)
	e.db.Exec(`INSERT INTO media(library_id,path,kind,title,year,added_at,tmdb_id) VALUES(1,'/m/a.mkv','movie','The Matrix',1999,1,603),(1,'/m/b.mkv','movie','Home Video',2020,1,0)`)
	e.db.Exec(`INSERT INTO media(library_id,path,kind,title,show,season,episode,added_at,tmdb_id) VALUES(2,'/t/1','show','Pilot','Breaking Bad',1,1,1,1396),(2,'/t/2','show','Two','Breaking Bad',1,2,1,1396)`)

	// What Aurora Requests reads: the library by TMDb number.
	var cat struct {
		Sig    string `json:"sig"`
		Same   bool   `json:"same"`
		Movies []struct {
			ID    int64  `json:"id"`
			TMDB  int64  `json:"tmdb"`
			Title string `json:"title"`
		} `json:"movies"`
		Shows []struct {
			Name string                      `json:"name"`
			TMDB int64                       `json:"tmdb"`
			Eps  map[string]map[string]int64 `json:"eps"`
		} `json:"shows"`
	}
	e.do("GET", "/api/catalog", nil, &cat)
	if len(cat.Movies) != 2 || len(cat.Shows) != 1 || cat.Shows[0].TMDB != 1396 || len(cat.Shows[0].Eps["1"]) != 2 {
		t.Fatalf("catalog %+v", cat)
	}
	var again struct {
		Same bool `json:"same"`
	}
	e.do("GET", "/api/catalog?sig="+cat.Sig, nil, &again)
	if !again.Same {
		t.Fatal("unchanged library sent again")
	}
	var u struct {
		ID    int64 `json:"id"`
		Admin bool  `json:"admin"`
	}
	if code := e.do("POST", "/api/auth/verify", map[string]string{"name": "admin", "password": "secret1"}, &u); code != 200 || !u.Admin {
		t.Fatalf("verify: %d %+v", code, u)
	}
	if code := e.do("POST", "/api/auth/verify", map[string]string{"name": "admin", "password": "nope"}, nil); code != 401 {
		t.Fatalf("verify with a wrong password: %d", code)
	}

	// A stand-in Aurora Requests.
	var st struct {
		ID string `json:"id"`
	}
	e.do("GET", "/api/status", nil, &st)
	var mu sync.Mutex
	var seen []string
	owner := st.ID
	rq := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		send := func(code int, v any) { w.WriteHeader(code); json.NewEncoder(w).Encode(v) }
		keyed := r.Header.Get("X-Api-Key") == "rq-key"
		switch r.URL.Path {
		case "/api/status":
			send(200, map[string]any{"app": "Aurora Requests", "version": "1.0.22"})
		case "/api/login":
			http.SetCookie(w, &http.Cookie{Name: "aurora_requests", Value: "x", Path: "/"})
			send(200, map[string]any{"id": 1})
		case "/api/connection":
			if c, err := r.Cookie("aurora_requests"); !keyed && (err != nil || c.Value != "x") {
				send(401, map[string]string{"error": "no"})
				return
			}
			mu.Lock()
			o := owner
			mu.Unlock()
			send(200, map[string]any{"apiKey": "rq-key", "auroraId": o})
		default:
			if !keyed {
				send(401, map[string]string{"error": "no"})
				return
			}
			mu.Lock()
			seen = append(seen, r.Method+" "+r.URL.RequestURI()+" user="+r.Header.Get("X-Api-User"))
			mu.Unlock()
			send(200, map[string]any{"items": []any{}, "page": 1})
		}
	}))
	defer rq.Close()

	var me struct {
		Requests bool `json:"requests"`
	}
	e.do("GET", "/api/me", nil, &me)
	if me.Requests {
		t.Fatal("requests shown before a request server was connected")
	}
	if code := e.do("GET", "/api/rq/discover/list/trending", nil, nil); code != 404 {
		t.Fatalf("proxy without a request server: %d", code)
	}
	if code := e.do("PUT", "/api/requestserver", map[string]any{"url": rq.URL, "key": "wrong"}, nil); code != 400 {
		t.Fatalf("connect with a wrong key: %d", code)
	}
	// With an administrator's name and password, Aurora fetches the key itself.
	var got struct {
		URL     string `json:"url"`
		Version string `json:"version"`
		HasKey  bool   `json:"hasKey"`
	}
	if code := e.do("PUT", "/api/requestserver", map[string]any{"url": strings.TrimPrefix(rq.URL, "http://"), "name": "admin", "password": "secret1"}, &got); code != 200 || got.Version != "1.0.22" || !got.HasKey {
		t.Fatalf("connect: %d %+v", code, got)
	}
	var raw map[string]any
	e.do("GET", "/api/requestserver", nil, &raw)
	if b, _ := json.Marshal(raw); strings.Contains(string(b), "rq-key") {
		t.Fatalf("the request server's key was sent to the browser: %s", b)
	}
	e.do("GET", "/api/me", nil, &me)
	if !me.Requests {
		t.Fatal("requests not shown after connecting")
	}
	if code := e.do("GET", "/api/rq/discover/list/trending?page=2", nil, nil); code != 200 {
		t.Fatalf("proxy: %d", code)
	}
	e.do("POST", "/api/rq/requests", map[string]any{"kind": "movie", "tmdbId": 603}, nil)
	mu.Lock()
	if len(seen) != 2 || seen[0] != "GET /api/discover/list/trending?page=2 user=1" || seen[1] != "POST /api/requests user=1" {
		t.Fatalf("request server saw %v", seen)
	}
	mu.Unlock()
	// A request server that belongs to another Aurora is refused.
	mu.Lock()
	owner = "someone-else"
	mu.Unlock()
	if code := e.do("PUT", "/api/requestserver", map[string]any{"url": rq.URL, "key": "rq-key"}, nil); code != 400 {
		t.Fatalf("request server of another Aurora: %d", code)
	}
	e.do("DELETE", "/api/requestserver", nil, nil)
	e.do("GET", "/api/me", nil, &me)
	if me.Requests {
		t.Fatal("requests still shown after disconnecting")
	}
}
