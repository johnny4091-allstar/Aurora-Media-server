package requests

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/johnny4091-allstar/aurora-media-server/internal/webguard"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/scanner"
)

// Aurora Requests works next to an Aurora Media Server: people sign in with their Aurora
// accounts, and Aurora says what is already in its libraries.

var errNotConnected = errors.New("Aurora Requests is not connected to Aurora Media Server yet")

type auroraClient struct {
	url, key string
	http     *http.Client
}

var auroraHTTP = &http.Client{Timeout: 30 * time.Second, CheckRedirect: webguard.SameHostRedirects} // its key never goes to another server

func (s *Server) aurora() *auroraClient {
	u, k, _ := s.Cfg.aurora()
	return &auroraClient{url: u, key: k, http: auroraHTTP}
}

func (a *auroraClient) do(ctx context.Context, method, path string, body, out any) error {
	if a.url == "" || a.key == "" {
		return errNotConnected
	}
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.url+path, rd)
	if err != nil {
		return fmt.Errorf("the Aurora address %q is not valid", a.url)
	}
	req.Header.Set("X-Aurora-Key", a.key)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := a.http.Do(req)
	if err != nil {
		return fmt.Errorf("Aurora Media Server could not be reached at %s", a.url)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		var e struct {
			Error string `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&e)
		if strings.Contains(path, "/auth/verify") {
			return errWrongLogin
		}
		return errors.New("Aurora Media Server did not accept this server's access key; connect it again under Settings")
	}
	if resp.StatusCode == 429 {
		return errors.New("too many failed attempts: try again in 15 minutes")
	}
	if resp.StatusCode >= 300 {
		var e struct {
			Error string `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&e)
		if e.Error == "" {
			e.Error = resp.Status
		}
		return fmt.Errorf("Aurora Media Server: %s", e.Error)
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

var errWrongLogin = errors.New("wrong name or password")

type auroraUser struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Admin bool   `json:"admin"`
}

// verify checks a name and password with Aurora.
func (a *auroraClient) verify(ctx context.Context, name, pw, ip string) (auroraUser, error) {
	var u auroraUser
	err := a.do(ctx, "POST", "/api/auth/verify", map[string]string{"name": name, "password": pw, "ip": ip}, &u)
	return u, err
}

func (a *auroraClient) users(ctx context.Context) ([]auroraUser, error) {
	var l []auroraUser
	err := a.do(ctx, "GET", "/api/users", nil, &l)
	return l, err
}

// linkAurora checks an Aurora address and an administrator's sign-in (or an access key), and
// returns an access key for this server. With a name and password, Aurora makes the key.
func linkAurora(ctx context.Context, base, name, pw, key string) (string, auroraUser, error) {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "http://" + base
	}
	if _, err := url.Parse(base); err != nil {
		return "", auroraUser{}, fmt.Errorf("the address %q is not valid", base)
	}
	var st struct {
		Version string `json:"version"`
	}
	stReq, _ := http.NewRequestWithContext(ctx, "GET", base+"/api/status", nil)
	resp, err := auroraHTTP.Do(stReq)
	if err != nil {
		return "", auroraUser{}, fmt.Errorf("nothing answered at %s; check the address and that Aurora Media Server is running", base)
	}
	json.NewDecoder(resp.Body).Decode(&st)
	resp.Body.Close()
	if st.Version == "" {
		return "", auroraUser{}, fmt.Errorf("%s is not Aurora Media Server", base)
	}
	if key = strings.TrimSpace(key); key != "" {
		a := &auroraClient{url: base, key: key, http: auroraHTTP}
		var me auroraUser
		if err := a.do(ctx, "GET", "/api/me", nil, &me); err != nil {
			return "", me, errors.New("Aurora Media Server did not accept that access key")
		}
		if !me.Admin {
			return "", me, errors.New("that access key belongs to someone who is not an administrator")
		}
		return key, me, nil
	}
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Timeout: 30 * time.Second, Jar: jar}
	post := func(path string, body, out any) (int, error) {
		b, _ := json.Marshal(body)
		req, _ := http.NewRequestWithContext(ctx, "POST", base+path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		resp, err := c.Do(req)
		if err != nil {
			return 0, err
		}
		defer resp.Body.Close()
		if out != nil {
			json.NewDecoder(resp.Body).Decode(out)
		}
		return resp.StatusCode, nil
	}
	var me auroraUser
	code, err := post("/api/login", map[string]string{"name": name, "password": pw}, &me)
	switch {
	case err != nil:
		return "", me, err
	case code == 429:
		return "", me, errors.New("too many failed attempts: try again in 15 minutes")
	case code != 200:
		return "", me, errors.New("Aurora did not accept that name and password")
	case !me.Admin:
		return "", me, errors.New("connect with an Aurora administrator's account")
	}
	var k struct {
		Key string `json:"key"`
	}
	if code, err := post("/api/apikeys", map[string]string{"name": "Aurora Requests"}, &k); err != nil || code != 201 || k.Key == "" {
		return "", me, errors.New("Aurora did not make an access key for this server")
	}
	post("/api/logout", nil, nil)
	return k.Key, me, nil
}

// ---- what is on the server ----

type showInfo struct {
	Name string
	Eps  map[int]map[int]int64 // season -> episode -> library item
}

type libIndex struct {
	sig       string
	at        time.Time
	err       error
	movies    map[int64]int64 // TMDb number -> library item
	shows     map[int64]*showInfo
	movieKeys map[string]int64 // simplified title|year, for titles Aurora matched before it kept TMDb numbers
	showKeys  map[string]*showInfo
}

var libCache struct {
	sync.Mutex
	idx  *libIndex
	busy bool // a refresh is under way
}

func emptyIndex() *libIndex {
	return &libIndex{movies: map[int64]int64{}, shows: map[int64]*showInfo{}, movieKeys: map[string]int64{}, showKeys: map[string]*showInfo{}}
}

// library is what Aurora has, asked for again when the last answer is more than a minute old.
func (s *Server) library() *libIndex {
	libCache.Lock()
	old := libCache.idx
	if old != nil && (time.Since(old.at) < time.Minute || libCache.busy) {
		libCache.Unlock()
		return old // fresh enough, or someone is already asking Aurora
	}
	for old == nil && libCache.busy { // the very first answer: wait for it
		libCache.Unlock()
		time.Sleep(50 * time.Millisecond)
		libCache.Lock()
		old = libCache.idx
	}
	if old != nil && (time.Since(old.at) < time.Minute || libCache.busy) {
		libCache.Unlock()
		return old
	}
	libCache.busy = true
	libCache.Unlock()
	x := s.fetchLibrary(old)
	libCache.Lock()
	libCache.idx, libCache.busy = x, false
	libCache.Unlock()
	return x
}

// fetchLibrary asks Aurora what is in the libraries. On failure it keeps what was known.
func (s *Server) fetchLibrary(old *libIndex) *libIndex {
	sig := ""
	if old != nil && old.err == nil {
		sig = old.sig
	}
	var c struct {
		Sig    string `json:"sig"`
		Same   bool   `json:"same"`
		Movies []struct {
			ID    int64  `json:"id"`
			TMDB  int64  `json:"tmdb"`
			Title string `json:"title"`
			Year  int    `json:"year"`
		} `json:"movies"`
		Shows []struct {
			Name string                      `json:"name"`
			TMDB int64                       `json:"tmdb"`
			Eps  map[string]map[string]int64 `json:"eps"`
		} `json:"shows"`
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := s.aurora().do(ctx, "GET", "/api/catalog?sig="+url.QueryEscape(sig), nil, &c)
	if err != nil {
		x := emptyIndex()
		if old != nil { // keep what we knew; try again shortly
			cp := *old
			x = &cp
		}
		x.at, x.err = time.Now().Add(-45*time.Second), err
		return x
	}
	if c.Same && old != nil {
		cp := *old
		cp.at, cp.err = time.Now(), nil
		return &cp
	}
	x := emptyIndex()
	x.sig, x.at = c.Sig, time.Now()
	for _, m := range c.Movies {
		if m.TMDB > 0 {
			if _, ok := x.movies[m.TMDB]; !ok {
				x.movies[m.TMDB] = m.ID
			}
		} else {
			x.movieKeys[scanner.ShowKey(m.Title)+"|"+strconv.Itoa(m.Year)] = m.ID
		}
	}
	for _, sh := range c.Shows {
		si := &showInfo{Name: sh.Name, Eps: map[int]map[int]int64{}}
		for sn, eps := range sh.Eps {
			n, _ := strconv.Atoi(sn)
			si.Eps[n] = map[int]int64{}
			for en, id := range eps {
				e, _ := strconv.Atoi(en)
				si.Eps[n][e] = id
			}
		}
		if sh.TMDB > 0 {
			if have := x.shows[sh.TMDB]; have != nil { // one series in two libraries
				for n, eps := range si.Eps {
					if have.Eps[n] == nil {
						have.Eps[n] = map[int]int64{}
					}
					for e, id := range eps {
						have.Eps[n][e] = id
					}
				}
			} else {
				x.shows[sh.TMDB] = si
			}
		} else {
			x.showKeys[scanner.ShowKey(sh.Name)] = si
		}
	}
	return x
}

// forgetLibrary makes the next look ask Aurora again.
func forgetLibrary() {
	libCache.Lock()
	if libCache.idx != nil {
		cp := *libCache.idx
		cp.at = time.Time{}
		libCache.idx = &cp
	}
	libCache.Unlock()
}

// movie returns the library item of a movie, or 0.
func (x *libIndex) movie(id int64, title string, year int) int64 {
	if m := x.movies[id]; m != 0 {
		return m
	}
	return x.movieKeys[scanner.ShowKey(title)+"|"+strconv.Itoa(year)]
}

func (x *libIndex) series(id int64, title string) *showInfo {
	if si := x.shows[id]; si != nil {
		return si
	}
	return x.showKeys[scanner.ShowKey(title)]
}

// show returns the library name of a series, or "".
func (x *libIndex) show(id int64, title string) string {
	if si := x.series(id, title); si != nil {
		return si.Name
	}
	return ""
}

// syncUsers copies Aurora's accounts: names and who is an administrator. People removed from
// Aurora are removed here too, with their requests.
func (s *Server) syncUsers(ctx context.Context) error {
	list, err := s.aurora().users(ctx)
	if err != nil {
		return err
	}
	keep := map[int64]bool{}
	for _, u := range list {
		keep[u.ID] = true
		s.upsertUser(u)
	}
	if len(list) > 0 {
		rows, err := s.DB.Query(`SELECT id FROM users`)
		if err == nil {
			var gone []int64
			for rows.Next() {
				var id int64
				rows.Scan(&id)
				if !keep[id] {
					gone = append(gone, id)
				}
			}
			rows.Close()
			for _, id := range gone {
				s.DB.Exec(`DELETE FROM users WHERE id=?`, id)
			}
		}
	}
	return nil
}

func (s *Server) upsertUser(u auroraUser) {
	var was string
	if s.DB.QueryRow(`SELECT name FROM users WHERE id=?`, u.ID).Scan(&was) == nil && !strings.EqualFold(was, u.Name) {
		s.DB.Exec(`DELETE FROM users WHERE id=?`, u.ID)
	}
	adm := 0
	if u.Admin {
		adm = 1
	}
	s.DB.Exec(`INSERT INTO users(id,name,admin) VALUES(?,?,?) ON CONFLICT(id) DO UPDATE SET name=excluded.name, admin=excluded.admin`, u.ID, u.Name, adm)
}
