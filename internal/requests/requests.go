package requests

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/arr"
	"github.com/johnny4091-allstar/aurora-media-server/internal/meta"
	"github.com/johnny4091-allstar/aurora-media-server/internal/version"
)

// What a person may do with requests and problems. Administrators may do everything.
const (
	PermRequestMovie = 1 << iota // ask for movies
	PermRequestTV                // ask for series
	PermAutoMovie                // movie requests are approved at once
	PermAutoTV                   // series requests are approved at once
	PermIssues                   // report problems with what is on the server
	PermViewAll                  // see everyone's requests and problems, not just their own
	PermManage                   // approve, decline, change and remove requests; handle problems
	PermAdvanced                 // choose the Radarr or Sonarr server, quality and folder
	PermAll          = 1<<8 - 1
	permDefault      = PermRequestMovie | PermRequestTV | PermIssues
)

// settings is a copy of the request settings, safe while an admin saves new ones.
func (s *Server) settings() Settings {
	s.Cfg.Lock()
	defer s.Cfg.Unlock()
	return s.Cfg.Requests
}

// addMu lets one request at a time through the checks, so two quick clicks cannot make two
// requests for the same title or go past a limit.
var addMu sync.Mutex

func (s *Server) defaultPerms() int {
	if p := s.settings().DefaultPerms; p != nil {
		return *p & PermAll
	}
	return permDefault
}

// perms is what this person may do. With requests switched off, only administrators may.
func (s *Server) perms(u user) int {
	if u.Admin {
		return PermAll
	}
	if s.settings().Off {
		return 0
	}
	p := -1
	if s.DB.QueryRow(`SELECT perms FROM users WHERE id=?`, u.ID).Scan(&p) != nil || p < 0 {
		return s.defaultPerms()
	}
	return p & PermAll
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	var email string
	s.DB.QueryRow(`SELECT email FROM users WHERE id=?`, u.ID).Scan(&email)
	_, _, public := s.Cfg.aurora()
	writeJSON(w, 200, map[string]any{"id": u.ID, "name": u.Name, "admin": u.Admin, "perms": s.perms(u), "email": email, "requestsOff": s.settings().Off,
		"auroraUrl": public, "version": version.Current})
}

func (s *Server) setMyEmail(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Email string `json:"email"`
	}
	if !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
	e := strings.TrimSpace(b.Email)
	if e != "" && (len(e) > 200 || !strings.Contains(e, "@") || strings.ContainsAny(e, " \r\n<>,;")) {
		fail(w, 400, "that does not look like an email address")
		return
	}
	s.DB.Exec(`UPDATE users SET email=? WHERE id=?`, e, userFrom(r).ID)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- the requests themselves ----

type dl struct {
	Pct   int    `json:"pct"`
	Left  int64  `json:"left"` // seconds; 0 = unknown
	State string `json:"state"`
}

type reqOut struct {
	ID       int64  `json:"id"`
	Kind     string `json:"kind"`
	TMDBID   int64  `json:"tmdbId"`
	Title    string `json:"title"`
	Year     int    `json:"year"`
	Poster   string `json:"poster"`
	Backdrop string `json:"backdrop"`
	Seasons  []int  `json:"seasons"`
	Status   string `json:"status"`
	Note     string `json:"note"`
	UserID   int64  `json:"userId"`
	User     string `json:"user"`
	By       string `json:"by"`
	Service  string `json:"service"`
	Profile  int    `json:"profile"`
	Root     string `json:"root"`
	Created  int64  `json:"created"`
	Updated  int64  `json:"updated"`
	Ready    int64  `json:"ready"`
	MediaID  int64  `json:"mediaId,omitempty"`
	Show     string `json:"show,omitempty"`
	Download *dl    `json:"download,omitempty"`
	tvdbID   int64
}

func parseSeasons(js string) []int {
	var n []int
	json.Unmarshal([]byte(js), &n)
	if n == nil {
		n = []int{}
	}
	return n
}

type reqQuery struct {
	id       int64
	kind     string
	tmdbID   int64
	userID   int64 // 0 = everyone's
	statuses []string
	sort     string
	limit    int
	offset   int
	viewer   user
}

// ownerFilter: people who may not see everyone's requests see their own.
func ownerFilter(u user, p int) int64 {
	if p&(PermViewAll|PermManage) != 0 {
		return 0
	}
	return u.ID
}

func (s *Server) listRequests(q reqQuery) []reqOut {
	sq := `SELECT r.id,r.kind,r.tmdb_id,r.tvdb_id,r.title,r.year,r.poster,r.backdrop,r.seasons,r.status,r.note,r.user_id,COALESCE(u.name,''),COALESCE(b.name,''),
		r.service,r.profile,r.root,r.created_at,r.updated_at,r.available_at FROM requests r LEFT JOIN users u ON u.id=r.user_id LEFT JOIN users b ON b.id=r.by_id WHERE 1=1`
	var args []any
	if q.id != 0 {
		sq += ` AND r.id=?`
		args = append(args, q.id)
	}
	if q.kind != "" {
		sq += ` AND r.kind=? AND r.tmdb_id=?`
		args = append(args, q.kind, q.tmdbID)
	}
	if q.userID != 0 {
		sq += ` AND r.user_id=?`
		args = append(args, q.userID)
	}
	if len(q.statuses) > 0 {
		sq += ` AND r.status IN (?` + strings.Repeat(",?", len(q.statuses)-1) + `)`
		for _, st := range q.statuses {
			args = append(args, st)
		}
	}
	if q.sort == "changed" {
		sq += ` ORDER BY r.updated_at DESC, r.id DESC`
	} else {
		sq += ` ORDER BY r.created_at DESC, r.id DESC`
	}
	if q.limit > 0 {
		sq += ` LIMIT ? OFFSET ?`
		args = append(args, q.limit, q.offset)
	}
	out := []reqOut{}
	rows, err := s.DB.Query(sq, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var o reqOut
		var js string
		rows.Scan(&o.ID, &o.Kind, &o.TMDBID, &o.tvdbID, &o.Title, &o.Year, &o.Poster, &o.Backdrop, &js, &o.Status, &o.Note, &o.UserID, &o.User, &o.By,
			&o.Service, &o.Profile, &o.Root, &o.Created, &o.Updated, &o.Ready)
		o.Seasons = parseSeasons(js)
		out = append(out, o)
	}
	rows.Close()
	lib := s.library()
	var dls map[string]*dl
	private := q.viewer.ID != 0 && s.perms(q.viewer)&PermManage == 0 // where others' requests go is for managers
	for i := range out {
		o := &out[i]
		if o.Kind == "movie" {
			o.MediaID = lib.movie(o.TMDBID, o.Title, o.Year)
		} else {
			o.Show = lib.show(o.TMDBID, o.Title)
		}
		if o.Status == "approved" || o.Status == "processing" || o.Status == "partial" {
			if dls == nil {
				dls = s.downloads()
			}
			if o.Kind == "movie" {
				o.Download = dls["movie:"+strconv.FormatInt(o.TMDBID, 10)]
			} else if o.tvdbID != 0 {
				o.Download = dls["tvdb:"+strconv.FormatInt(o.tvdbID, 10)]
			}
		}
		if private && o.UserID != q.viewer.ID {
			o.Service, o.Profile, o.Root = "", 0, ""
		}
	}
	return out
}

func (s *Server) oneRequest(id int64) *reqOut {
	if id <= 0 {
		return nil
	}
	l := s.listRequests(reqQuery{id: id})
	if len(l) == 0 {
		return nil
	}
	return &l[0]
}

var reqFilters = map[string][]string{
	"pending": {"pending"}, "approved": {"approved", "processing"}, "downloading": {"approved", "processing", "partial"},
	"partial": {"partial"}, "available": {"available"}, "declined": {"declined"}, "failed": {"failed"},
}

func (s *Server) getRequests(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	p := s.perms(u)
	v := r.URL.Query()
	owner := ownerFilter(u, p)
	if v.Get("mine") == "1" {
		owner = u.ID
	}
	filter := v.Get("filter")
	page, _ := strconv.Atoi(v.Get("page"))
	page = max(0, min(page, 100000))
	const per = 20
	q := reqQuery{userID: owner, statuses: reqFilters[filter], sort: v.Get("sort"), viewer: u}
	var items []reqOut
	total := 0
	if filter == "downloading" { // only those Radarr or Sonarr is downloading right now
		for _, o := range s.listRequests(q) {
			if o.Download != nil {
				items = append(items, o)
			}
		}
		total = len(items)
		lo, hi := min(page*per, total), min(page*per+per, total)
		items = items[lo:hi]
	} else {
		q.limit, q.offset = per, page*per
		items = s.listRequests(q)
		cq, args := `SELECT COUNT(*) FROM requests WHERE 1=1`, []any{}
		if owner != 0 {
			cq += ` AND user_id=?`
			args = append(args, owner)
		}
		if st := reqFilters[filter]; len(st) > 0 {
			cq += ` AND status IN (?` + strings.Repeat(",?", len(st)-1) + `)`
			for _, x := range st {
				args = append(args, x)
			}
		}
		s.DB.QueryRow(cq, args...).Scan(&total)
	}
	counts := map[string]int{}
	cq, args := `SELECT status, COUNT(*) FROM requests`, []any{}
	if owner != 0 {
		cq += ` WHERE user_id=?`
		args = append(args, owner)
	}
	if rows, err := s.DB.Query(cq+` GROUP BY status`, args...); err == nil {
		for rows.Next() {
			var st string
			var n int
			rows.Scan(&st, &n)
			counts[st] = n
			counts["all"] += n
		}
		rows.Close()
	}
	if items == nil {
		items = []reqOut{}
	}
	writeJSON(w, 200, map[string]any{"items": items, "total": total, "counts": counts, "more": (page+1)*per < total})
}

// requestCount feeds the badges: requests waiting for approval, open problems and unread news.
func (s *Server) requestCount(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	p := s.perms(u)
	out := map[string]int{}
	if p&PermManage != 0 {
		var n int
		s.DB.QueryRow(`SELECT COUNT(*) FROM requests WHERE status='pending'`).Scan(&n)
		out["pending"] = n
		s.DB.QueryRow(`SELECT COUNT(*) FROM issues WHERE status='open'`).Scan(&n)
		out["issues"] = n
	}
	var n int
	s.DB.QueryRow(`SELECT COUNT(*) FROM notices WHERE user_id=? AND seen=0`, u.ID).Scan(&n)
	out["notices"] = n
	writeJSON(w, 200, out)
}

// ---- limits ----

type quota struct {
	Limit int `json:"limit"` // 0 = no limit
	Days  int `json:"days"`
	Used  int `json:"used"`
	Left  int `json:"left"` // -1 = no limit
}

func (s *Server) quotas(u user) (movie, tv quota) {
	mq, md, tq, td := -1, -1, -1, -1
	s.DB.QueryRow(`SELECT movie_quota,movie_days,tv_quota,tv_days FROM users WHERE id=?`, u.ID).Scan(&mq, &md, &tq, &td)
	rq := s.settings()
	pick := func(own, def int) int {
		if own >= 0 {
			return own
		}
		return def
	}
	movie = quota{Limit: pick(mq, rq.MovieQuota), Days: pick(md, rq.MovieDays)}
	tv = quota{Limit: pick(tq, rq.TVQuota), Days: pick(td, rq.TVDays)}
	if u.Admin {
		movie.Limit, tv.Limit = 0, 0
	}
	for _, q := range []*quota{&movie, &tv} {
		if q.Days <= 0 {
			q.Days = 7
		}
	}
	now := time.Now().Unix()
	s.DB.QueryRow(`SELECT COUNT(*) FROM requests WHERE user_id=? AND kind='movie' AND created_at>=? AND status<>'declined'`, u.ID, now-int64(movie.Days)*86400).Scan(&movie.Used)
	s.DB.QueryRow(`SELECT COALESCE(SUM(json_array_length(seasons)),0) FROM requests WHERE user_id=? AND kind='tv' AND created_at>=? AND status<>'declined'`, u.ID, now-int64(tv.Days)*86400).Scan(&tv.Used)
	for _, q := range []*quota{&movie, &tv} {
		q.Left = -1
		if q.Limit > 0 {
			q.Left = max(0, q.Limit-q.Used)
		}
	}
	return
}

func (s *Server) requestQuota(w http.ResponseWriter, r *http.Request) {
	m, t := s.quotas(userFrom(r))
	rows := s.settings().HiddenRows
	if rows == nil {
		rows = []string{}
	}
	writeJSON(w, 200, map[string]any{"movie": m, "tv": t, "wholeSeries": s.settings().WholeSeries, "hiddenRows": rows})
}

// ---- asking ----

func (s *Server) addRequest(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	p := s.perms(u)
	var b struct {
		Kind    string `json:"kind"`
		TMDBID  int64  `json:"tmdbId"`
		Seasons []int  `json:"seasons"`
		Service string `json:"service"`
		Profile int    `json:"profile"`
		Root    string `json:"root"`
	}
	if !readJSON(r, &b) || (b.Kind != "movie" && b.Kind != "tv") || b.TMDBID <= 0 {
		fail(w, 400, "bad request")
		return
	}
	need, auto := PermRequestMovie, PermAutoMovie
	if b.Kind == "tv" {
		need, auto = PermRequestTV, PermAutoTV
	}
	if p&need == 0 {
		if s.settings().Off {
			fail(w, 403, "Requests are switched off on this server")
		} else {
			fail(w, 403, "You are not allowed to request "+map[string]string{"movie": "movies", "tv": "series"}[b.Kind])
		}
		return
	}
	addMu.Lock()
	defer addMu.Unlock()
	var n int
	if s.DB.QueryRow(`SELECT COUNT(*) FROM blocklist WHERE kind=? AND tmdb_id=?`, b.Kind, b.TMDBID).Scan(&n); n > 0 && p&PermManage == 0 {
		fail(w, 403, "This title cannot be requested on this server")
		return
	}
	ctx := r.Context()
	var title, poster, backdrop string
	var year int
	var tvdb int64
	seasons := []int{}
	if b.Kind == "movie" {
		d, err := s.movieInfo(ctx, b.TMDBID)
		if err != nil {
			s.tmFail(w, err)
			return
		}
		title, year, poster, backdrop = d.Title, yearOf(d.ReleaseDate), meta.Img("w342", d.Poster), meta.Img("w1280", d.Backdrop)
		if s.library().movie(d.ID, d.Title, year) != 0 {
			fail(w, 409, title+" is already on the server")
			return
		}
		if s.DB.QueryRow(`SELECT COUNT(*) FROM requests WHERE kind='movie' AND tmdb_id=? AND status IN('pending','approved','processing','failed')`, b.TMDBID).Scan(&n); n > 0 {
			fail(w, 409, title+" has already been requested")
			return
		}
	} else {
		d, err := s.tvInfo(ctx, b.TMDBID)
		if err != nil {
			s.tmFail(w, err)
			return
		}
		title, year, poster, backdrop, tvdb = d.Name, yearOf(d.FirstAir), meta.Img("w342", d.Poster), meta.Img("w1280", d.Backdrop), d.External.TVDB
		info, _, _ := s.seasons(d)
		want := map[int]bool{}
		for _, x := range b.Seasons {
			want[x] = true
		}
		whole := s.settings().WholeSeries || len(b.Seasons) == 0
		anyAired := false
		for _, si := range info {
			anyAired = anyAired || si.Aired > 0
		}
		for _, si := range info {
			// a whole series means the seasons that are out; one not out yet is asked for by name
			if si.open() && ((whole && (si.Aired > 0 || !anyAired)) || want[si.Number]) {
				seasons = append(seasons, si.Number)
			}
		}
		if len(seasons) == 0 {
			fail(w, 409, "Those seasons are already on the server or requested")
			return
		}
	}
	mq, tq := s.quotas(u)
	if b.Kind == "movie" && mq.Limit > 0 && mq.Used+1 > mq.Limit {
		fail(w, 429, fmt.Sprintf("You have used all %d movie requests for the last %d days", mq.Limit, mq.Days))
		return
	}
	if b.Kind == "tv" && tq.Limit > 0 && tq.Used+len(seasons) > tq.Limit {
		left := max(0, tq.Limit-tq.Used)
		fail(w, 429, fmt.Sprintf("You can request %d more season%s in the next few days (the limit is %d every %d days)", left, plural(left), tq.Limit, tq.Days))
		return
	}
	if p&PermAdvanced == 0 {
		b.Service, b.Profile, b.Root = "", 0, ""
	}
	status := "pending"
	if p&auto != 0 {
		status = "approved"
	}
	js, _ := json.Marshal(seasons)
	now := time.Now().Unix()
	by := int64(0)
	if status == "approved" {
		by = u.ID
	}
	res, err := s.DB.Exec(`INSERT INTO requests(kind,tmdb_id,tvdb_id,title,year,poster,backdrop,seasons,status,user_id,by_id,service,profile,root,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, b.Kind, b.TMDBID, tvdb, title, year, poster, backdrop, string(js), status, u.ID, by, b.Service, b.Profile, strings.TrimSpace(b.Root), now, now)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	what := describe(b.Kind, title, year, seasons)
	s.logEvent("request", "info", u.Name, u.Name+" requested "+what, "")
	if status == "approved" {
		s.notify(news{Kind: "auto", Title: "Request approved", Text: u.Name + " requested " + what + ". It was approved automatically.", Subject: title, Image: poster,
			Link: "#/requests", Managers: true, Except: u.ID, Data: map[string]any{"request": id, "tmdbId": b.TMDBID, "media": b.Kind, "user": u.Name}})
		go s.sendRequest(id)
	} else {
		s.notify(news{Kind: "request", Title: "New request", Text: u.Name + " requested " + what + ".", Subject: title, Image: poster,
			Link: "#/requests/pending", Managers: true, Except: u.ID, Data: map[string]any{"request": id, "tmdbId": b.TMDBID, "media": b.Kind, "user": u.Name}})
	}
	writeJSON(w, 201, s.oneRequest(id))
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// describe names what was requested: "The Matrix (1999)" or "Severance, seasons 1 and 2".
func describe(kind, title string, year int, seasons []int) string {
	name := title
	if year > 0 {
		name += " (" + strconv.Itoa(year) + ")"
	}
	if kind != "tv" || len(seasons) == 0 {
		return name
	}
	parts := make([]string, len(seasons))
	for i, n := range seasons {
		parts[i] = strconv.Itoa(n)
	}
	if len(parts) == 1 {
		return name + ", season " + parts[0]
	}
	return name + ", seasons " + strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}

// ---- handling ----

func (s *Server) editRequest(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	p := s.perms(u)
	o := s.oneRequest(pathID(r))
	if o == nil {
		fail(w, 404, "not found")
		return
	}
	if p&PermManage == 0 {
		fail(w, 403, "only people who manage requests can change a request")
		return
	}
	var b struct {
		Seasons []int   `json:"seasons"`
		Service *string `json:"service"`
		Profile *int    `json:"profile"`
		Root    *string `json:"root"`
	}
	if !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
	if o.Kind == "tv" && b.Seasons != nil {
		if len(b.Seasons) == 0 {
			fail(w, 400, "choose at least one season")
			return
		}
		sort.Ints(b.Seasons)
		js, _ := json.Marshal(b.Seasons)
		s.DB.Exec(`UPDATE requests SET seasons=? WHERE id=?`, string(js), o.ID)
	}
	{
		if b.Service != nil {
			s.DB.Exec(`UPDATE requests SET service=? WHERE id=?`, *b.Service, o.ID)
		}
		if b.Profile != nil {
			s.DB.Exec(`UPDATE requests SET profile=? WHERE id=?`, *b.Profile, o.ID)
		}
		if b.Root != nil {
			s.DB.Exec(`UPDATE requests SET root=? WHERE id=?`, strings.TrimSpace(*b.Root), o.ID)
		}
	}
	s.DB.Exec(`UPDATE requests SET updated_at=? WHERE id=?`, time.Now().Unix(), o.ID)
	writeJSON(w, 200, s.oneRequest(o.ID))
}

func (s *Server) delRequest(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	o := s.oneRequest(pathID(r))
	if o == nil {
		fail(w, 404, "not found")
		return
	}
	mine := o.UserID == u.ID && (o.Status == "pending" || o.Status == "declined" || o.Status == "failed")
	if s.perms(u)&PermManage == 0 && !mine {
		fail(w, 403, "only people who manage requests can remove this one")
		return
	}
	s.DB.Exec(`DELETE FROM requests WHERE id=?`, o.ID)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) requestAction(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if s.perms(u)&PermManage == 0 {
		fail(w, 403, "only people who manage requests can do this")
		return
	}
	o := s.oneRequest(pathID(r))
	if o == nil {
		fail(w, 404, "not found")
		return
	}
	var b struct {
		Reason string `json:"reason"`
	}
	readJSON(r, &b)
	now := time.Now().Unix()
	what := describe(o.Kind, o.Title, o.Year, o.Seasons)
	data := map[string]any{"request": o.ID, "tmdbId": o.TMDBID, "media": o.Kind, "user": o.User}
	switch r.PathValue("action") {
	case "approve":
		if o.Status != "pending" && o.Status != "declined" {
			fail(w, 409, "this request is not waiting for approval")
			return
		}
		s.DB.Exec(`UPDATE requests SET status='approved',note='',by_id=?,updated_at=? WHERE id=?`, u.ID, now, o.ID)
		s.logEvent("request", "info", u.Name, u.Name+" approved "+what, "Requested by "+o.User)
		s.notify(news{Kind: "approved", Title: "Request approved", Text: "Your request for " + what + " was approved.", Subject: o.Title, Image: o.Poster,
			Link: "#/requests", To: []int64{o.UserID}, Except: u.ID, Data: data})
		go s.sendRequest(o.ID)
	case "decline":
		reason := cleanText(b.Reason, 500)
		s.DB.Exec(`UPDATE requests SET status='declined',note=?,by_id=?,updated_at=? WHERE id=?`, reason, u.ID, now, o.ID)
		s.logEvent("request", "info", u.Name, u.Name+" declined "+what, reason)
		text := "Your request for " + what + " was declined."
		if reason != "" {
			text += " " + u.Name + ": “" + reason + "”"
		}
		s.notify(news{Kind: "declined", Title: "Request declined", Text: text, Subject: o.Title, Image: o.Poster, Link: "#/requests", To: []int64{o.UserID}, Except: u.ID, Data: data})
	case "retry":
		if o.Status != "failed" && o.Status != "approved" && o.Status != "processing" {
			fail(w, 409, "only approved requests can be sent again")
			return
		}
		s.DB.Exec(`UPDATE requests SET status='approved',note='',updated_at=? WHERE id=?`, now, o.ID)
		go s.sendRequest(o.ID)
	case "available":
		s.DB.Exec(`UPDATE requests SET status='available',available_at=?,by_id=?,updated_at=? WHERE id=?`, now, u.ID, now, o.ID)
		s.notify(news{Kind: "available", Title: "Ready to watch", Text: what + " is ready to watch.", Subject: o.Title, Image: o.Poster,
			Link: "#/" + o.Kind + "/" + strconv.FormatInt(o.TMDBID, 10), To: []int64{o.UserID}, Except: u.ID, Data: data})
	default:
		fail(w, 404, "unknown action")
		return
	}
	writeJSON(w, 200, s.oneRequest(o.ID))
}

// ---- Radarr and Sonarr ----

// serviceFor picks the server a request goes to: the one chosen for it, else the default
// for its kind, else the first of its kind. nil means none is set up.
func (s *Server) serviceFor(kind, id string) *Service {
	want := "radarr"
	if kind == "tv" {
		want = "sonarr"
	}
	s.Cfg.Lock()
	defer s.Cfg.Unlock()
	var first, def *Service
	for i := range s.Cfg.Requests.Services {
		sv := s.Cfg.Requests.Services[i]
		if sv.Kind != want {
			continue
		}
		if id != "" && sv.ID == id {
			return &sv
		}
		if first == nil {
			first = &sv
		}
		if sv.Default && def == nil {
			def = &sv
		}
	}
	if def != nil {
		return def
	}
	return first
}

// sendRequest hands an approved request to Radarr or Sonarr. Without one it stays approved
// until its files show up in a library.
func (s *Server) sendRequest(id int64) {
	o := s.oneRequest(id)
	if o == nil || o.Status != "approved" {
		return
	}
	sv := s.serviceFor(o.Kind, o.Service)
	if sv == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	c := arr.New(sv.URL, sv.APIKey)
	pick := func(own, def int) int {
		if own > 0 {
			return own
		}
		return def
	}
	pickS := func(own, def string) string {
		if own != "" {
			return own
		}
		return def
	}
	// A folder chosen with the request must be one of the service's own root folders: Radarr
	// and Sonarr would otherwise make whatever folder they are given.
	if o.Root != "" {
		ok := false
		if fs, err := c.Folders(ctx); err == nil {
			for _, f := range fs {
				if f.Path == o.Root {
					ok = true
				}
			}
		}
		if !ok {
			o.Root = ""
		}
	}
	var err error
	if o.Kind == "movie" {
		err = c.AddMovie(ctx, arr.MovieOpts{TMDBID: o.TMDBID, Profile: pick(o.Profile, sv.Profile), Root: pickS(o.Root, sv.Root), MinAvail: sv.MinAvail, Tags: sv.Tags, Search: sv.Search})
	} else {
		d, e := s.tvInfo(ctx, o.TMDBID)
		tvdb := o.tvdbID
		anime := false
		if e == nil {
			anime = d.isAnime()
			if tvdb == 0 {
				tvdb = d.External.TVDB
				s.DB.Exec(`UPDATE requests SET tvdb_id=? WHERE id=?`, tvdb, o.ID)
			}
		}
		prof, root := sv.Profile, sv.Root
		if anime && sv.AnimeProfile > 0 {
			prof = sv.AnimeProfile
		}
		if anime && sv.AnimeRoot != "" {
			root = sv.AnimeRoot
		}
		switch {
		case tvdb == 0 && e != nil:
			err = fmt.Errorf("TMDb could not be reached: %v", e)
		case tvdb == 0:
			err = fmt.Errorf("Sonarr needs a TVDB number, and TMDb has none for this series")
		default:
			err = c.AddSeries(ctx, arr.SeriesOpts{TVDBID: tvdb, Seasons: o.Seasons, Profile: pick(o.Profile, prof), Root: pickS(o.Root, root), SeasonFolders: sv.SeasonFolders, Anime: anime, Tags: sv.Tags, Search: sv.Search})
		}
	}
	what := describe(o.Kind, o.Title, o.Year, o.Seasons)
	app := map[string]string{"radarr": "Radarr", "sonarr": "Sonarr"}[sv.Kind]
	now := time.Now().Unix()
	if err != nil {
		note := app + " (" + sv.Name + "): " + err.Error()
		log.Printf("request %d: %s", o.ID, note)
		s.DB.Exec(`UPDATE requests SET status='failed',note=?,updated_at=? WHERE id=? AND status='approved'`, note, now, o.ID)
		s.logEvent("request", "alert", "", "Sending "+what+" to "+app+" failed", err.Error())
		s.notify(news{Kind: "failed", Title: "Request failed", Text: what + " could not be sent to " + app + ": " + err.Error(), Subject: o.Title, Image: o.Poster,
			Link: "#/requests/failed", Managers: true, Data: map[string]any{"request": o.ID, "tmdbId": o.TMDBID, "media": o.Kind, "user": o.User}})
		return
	}
	s.DB.Exec(`UPDATE requests SET status='processing',note='',service=?,updated_at=? WHERE id=? AND status='approved'`, sv.ID, now, o.ID)
	s.logEvent("request", "info", "", what+" was sent to "+app, sv.Name)
}

var dlCache struct {
	sync.Mutex
	at   time.Time
	m    map[string]*dl
	busy bool
}

// downloads asks every Radarr and Sonarr what is downloading, at most every 30 seconds.
// Keys are "movie:<TMDb number>" and "tvdb:<TVDB number>".
func (s *Server) downloads() map[string]*dl {
	dlCache.Lock()
	if dlCache.busy || (dlCache.m != nil && time.Since(dlCache.at) < 30*time.Second) {
		m := dlCache.m // fresh enough, or someone is already asking Radarr and Sonarr
		dlCache.Unlock()
		if m == nil {
			m = map[string]*dl{}
		}
		return m
	}
	dlCache.busy = true
	dlCache.Unlock()
	m := s.fetchDownloads()
	dlCache.Lock()
	dlCache.m, dlCache.at, dlCache.busy = m, time.Now(), false
	dlCache.Unlock()
	return m
}

func (s *Server) fetchDownloads() map[string]*dl {
	s.Cfg.Lock()
	svcs := append([]Service(nil), s.Cfg.Requests.Services...)
	s.Cfg.Unlock()
	type sum struct {
		size, left int64
		eta        time.Duration
		state      string
	}
	acc := map[string]*sum{}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	for _, sv := range svcs {
		c := arr.New(sv.URL, sv.APIKey)
		c.HTTP.Timeout = 5 * time.Second
		q, err := c.Queue(ctx, sv.Kind)
		if err != nil {
			continue
		}
		for _, d := range q {
			k := "movie:" + strconv.FormatInt(d.TMDBID, 10)
			if sv.Kind == "sonarr" {
				k = "tvdb:" + strconv.FormatInt(d.TVDBID, 10)
			}
			a := acc[k]
			if a == nil {
				a = &sum{}
				acc[k] = a
			}
			a.size += d.Size
			a.left += d.Left
			a.eta = max(a.eta, d.ETA)
			if a.state == "" || d.State == "downloading" {
				a.state = d.State
			}
		}
	}
	m := map[string]*dl{}
	for k, a := range acc {
		pct := 0
		if a.size > 0 {
			pct = int(100 * (a.size - a.left) / a.size)
		}
		m[k] = &dl{Pct: pct, Left: int64(a.eta.Seconds()), State: a.state}
	}
	return m
}

// ---- noticing when requests arrive ----

var reqSync sync.Mutex

// syncRequests marks requests as available once their files are in a library, and tells the
// people who asked. It runs after every scan and on a schedule.
func (s *Server) syncRequests(ctx context.Context) (string, error) {
	if !reqSync.TryLock() {
		return "Already running", nil
	}
	defer reqSync.Unlock()
	open := s.listRequests(reqQuery{statuses: []string{"pending", "approved", "processing", "partial", "failed"}})
	lib := s.library()
	done := 0
	for _, o := range open {
		if ctx.Err() != nil {
			break
		}
		state := ""
		if o.Kind == "movie" {
			if lib.movie(o.TMDBID, o.Title, o.Year) != 0 {
				state = "available"
			}
		} else if lib.show(o.TMDBID, o.Title) != "" {
			d, err := s.tvInfo(ctx, o.TMDBID)
			if err != nil {
				continue
			}
			info, _, _ := s.seasons(d)
			byNum := map[int]seasonInfo{}
			for _, si := range info {
				byNum[si.Number] = si
			}
			out, full, some := 0, 0, false
			for _, n := range o.Seasons {
				si := byNum[n]
				if si.Aired == 0 { // not out yet: it cannot be there, and does not hold the rest back
					continue
				}
				out++
				if si.Have >= si.Aired {
					full++
				}
				if si.Have > 0 {
					some = true
				}
			}
			switch {
			case out > 0 && full == out:
				state = "available"
			case some:
				state = "partial"
			}
		}
		if state == "partial" && (o.Status == "pending" || o.Status == "failed") {
			continue // still needs approving, or sending again
		}
		if state == "" || state == o.Status {
			continue
		}
		now := time.Now().Unix()
		what := describe(o.Kind, o.Title, o.Year, o.Seasons)
		link := "#/" + o.Kind + "/" + strconv.FormatInt(o.TMDBID, 10)
		data := map[string]any{"request": o.ID, "tmdbId": o.TMDBID, "media": o.Kind, "user": o.User}
		if state == "available" {
			done++
			s.DB.Exec(`UPDATE requests SET status='available',available_at=?,updated_at=? WHERE id=?`, now, now, o.ID)
			s.logEvent("request", "info", o.User, what+" is now available", "Requested by "+o.User)
			s.notify(news{Kind: "available", Title: "Ready to watch", Text: what + " is ready to watch.", Subject: o.Title, Image: o.Poster, Link: link, To: []int64{o.UserID}, Data: data})
		} else if o.Status != "partial" {
			s.DB.Exec(`UPDATE requests SET status='partial',updated_at=? WHERE id=?`, now, o.ID)
			s.notify(news{Kind: "available", Title: "Partly ready", Text: "Some of " + what + " is ready to watch.", Subject: o.Title, Image: o.Poster, Link: link, To: []int64{o.UserID}, Data: data})
		}
	}
	return fmt.Sprintf("%d open requests checked, %d now available", len(open), done), nil
}
