package server

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/meta"
)

// Problems: someone reports bad video, sound or subtitles in something on the server, and
// the people who run it reply and mark it fixed.

var issueTypes = map[string]string{"video": "Video", "audio": "Sound", "subtitles": "Subtitles", "other": "Something else"}

type issueOut struct {
	ID       int64     `json:"id"`
	Kind     string    `json:"kind"` // movie | tv
	TMDBID   int64     `json:"tmdbId"`
	MediaID  int64     `json:"mediaId"`
	Show     string    `json:"show"`
	Title    string    `json:"title"`
	Poster   string    `json:"poster"`
	Backdrop string    `json:"backdrop"`
	Season   int       `json:"season"`
	Episode  int       `json:"episode"`
	Type     string    `json:"type"`
	Status   string    `json:"status"`
	UserID   int64     `json:"userId"`
	User     string    `json:"user"`
	Created  int64     `json:"created"`
	Updated  int64     `json:"updated"`
	Count    int       `json:"comments"`
	First    string    `json:"text"`
	Thread   []comment `json:"thread,omitempty"`
}

type comment struct {
	ID     int64  `json:"id"`
	UserID int64  `json:"userId"`
	User   string `json:"user"`
	Text   string `json:"text"`
	At     int64  `json:"at"`
}

func (s *Server) issues(where string, args ...any) []issueOut {
	out := []issueOut{}
	rows, err := s.DB.Query(`SELECT i.id,i.kind,i.tmdb_id,i.media_id,i.show,i.title,i.poster,i.backdrop,i.season,i.episode,i.type,i.status,i.user_id,COALESCE(u.name,''),i.created_at,i.updated_at,
		(SELECT COUNT(*) FROM issue_comments c WHERE c.issue_id=i.id),COALESCE((SELECT text FROM issue_comments c WHERE c.issue_id=i.id ORDER BY c.id LIMIT 1),'')
		FROM issues i LEFT JOIN users u ON u.id=i.user_id WHERE `+where, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var o issueOut
		rows.Scan(&o.ID, &o.Kind, &o.TMDBID, &o.MediaID, &o.Show, &o.Title, &o.Poster, &o.Backdrop, &o.Season, &o.Episode, &o.Type, &o.Status, &o.UserID, &o.User,
			&o.Created, &o.Updated, &o.Count, &o.First)
		out = append(out, o)
	}
	return out
}

func (s *Server) getIssues(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	p := s.perms(u)
	where, args := "1=1", []any{}
	if owner := ownerFilter(u, p); owner != 0 {
		where += " AND i.user_id=?"
		args = append(args, owner)
	}
	counts := map[string]int{}
	if rows, err := s.DB.Query(`SELECT i.status, COUNT(*) FROM issues i WHERE `+where+` GROUP BY i.status`, args...); err == nil {
		for rows.Next() {
			var st string
			var n int
			rows.Scan(&st, &n)
			counts[st] = n
			counts["all"] += n
		}
		rows.Close()
	}
	switch st := r.URL.Query().Get("status"); st {
	case "open", "resolved":
		where += " AND i.status=?"
		args = append(args, st)
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	list := s.issues(where+" ORDER BY i.updated_at DESC, i.id DESC LIMIT 21 OFFSET ?", append(args, page*20)...)
	more := len(list) > 20
	if more {
		list = list[:20]
	}
	writeJSON(w, 200, map[string]any{"items": list, "counts": counts, "more": more})
}

// issueFor loads an issue the person may see.
func (s *Server) issueFor(w http.ResponseWriter, r *http.Request) (*issueOut, user, int) {
	u := userFrom(r)
	p := s.perms(u)
	l := s.issues("i.id=?", pathID(r))
	if len(l) == 0 || (ownerFilter(u, p) != 0 && l[0].UserID != u.ID) {
		fail(w, 404, "not found")
		return nil, u, p
	}
	return &l[0], u, p
}

func (s *Server) getIssue(w http.ResponseWriter, r *http.Request) {
	is, _, _ := s.issueFor(w, r)
	if is == nil {
		return
	}
	is.Thread = []comment{}
	rows, err := s.DB.Query(`SELECT c.id,c.user_id,COALESCE(u.name,'Someone'),c.text,c.created_at FROM issue_comments c LEFT JOIN users u ON u.id=c.user_id WHERE c.issue_id=? ORDER BY c.id`, is.ID)
	if err == nil {
		for rows.Next() {
			var c comment
			rows.Scan(&c.ID, &c.UserID, &c.User, &c.Text, &c.At)
			is.Thread = append(is.Thread, c)
		}
		rows.Close()
	}
	writeJSON(w, 200, is)
}

// cleanText trims text and cuts it to at most n characters.
func cleanText(t string, n int) string {
	t = strings.TrimSpace(t)
	if r := []rune(t); len(r) > n {
		t = string(r[:n])
	}
	return t
}

func (s *Server) addIssue(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if s.perms(u)&PermIssues == 0 {
		fail(w, 403, "you are not allowed to report problems")
		return
	}
	var b struct {
		MediaID int64  `json:"mediaId"`
		Kind    string `json:"kind"`
		TMDBID  int64  `json:"tmdbId"`
		Season  int    `json:"season"`
		Episode int    `json:"episode"`
		Type    string `json:"type"`
		Text    string `json:"text"`
		Scope   string `json:"scope"` // "series": about the whole series, not the one episode
	}
	if !readJSON(r, &b) || issueTypes[b.Type] == "" {
		fail(w, 400, "choose what is wrong")
		return
	}
	text := cleanText(b.Text, 4000)
	if text == "" {
		fail(w, 400, "describe the problem in a few words")
		return
	}
	var kind, show, title, poster, backdrop string
	var tmdb, mediaID int64
	if b.MediaID != 0 { // from a page of the library
		var mk, t string
		var sh *string
		var season, ep *int
		if s.DB.QueryRow(`SELECT kind,title,show,season,episode,poster,backdrop,tmdb_id FROM media WHERE id=?`, b.MediaID).Scan(&mk, &t, &sh, &season, &ep, &poster, &backdrop, &tmdb) != nil {
			fail(w, 404, "not found")
			return
		}
		mediaID = b.MediaID
		switch mk {
		case "movie":
			kind, title = "movie", t
		case "show":
			kind = "tv"
			if sh != nil {
				show, title = *sh, *sh
			}
			b.Season, b.Episode = 0, 0
			if b.Scope != "series" && season != nil && ep != nil {
				b.Season, b.Episode = *season, *ep
			}
		default:
			fail(w, 400, "problems can be reported for movies and series")
			return
		}
	} else { // from a title page in Discover
		kind, tmdb = b.Kind, b.TMDBID
		switch kind {
		case "movie":
			d, err := s.movieInfo(r.Context(), tmdb)
			if err != nil {
				s.tmFail(w, err)
				return
			}
			title, poster, backdrop = d.Title, meta.Img("w342", d.Poster), meta.Img("w1280", d.Backdrop)
			mediaID = s.library().movie(d.ID, d.Title, yearOf(d.ReleaseDate))
		case "tv":
			d, err := s.tvInfo(r.Context(), tmdb)
			if err != nil {
				s.tmFail(w, err)
				return
			}
			title, poster, backdrop = d.Name, meta.Img("w342", d.Poster), meta.Img("w1280", d.Backdrop)
			show = s.library().show(d.ID, d.Name)
		default:
			fail(w, 400, "bad request")
			return
		}
	}
	now := time.Now().Unix()
	res, err := s.DB.Exec(`INSERT INTO issues(kind,tmdb_id,media_id,show,title,poster,backdrop,season,episode,type,status,user_id,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,'open',?,?,?)`,
		kind, tmdb, mediaID, show, title, poster, backdrop, max(0, b.Season), max(0, b.Episode), b.Type, u.ID, now, now)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	s.DB.Exec(`INSERT INTO issue_comments(issue_id,user_id,text,created_at) VALUES(?,?,?,?)`, id, u.ID, text, now)
	where := title
	if b.Season > 0 && b.Episode > 0 {
		where += " (season " + strconv.Itoa(b.Season) + ", episode " + strconv.Itoa(b.Episode) + ")"
	} else if b.Season > 0 {
		where += " (season " + strconv.Itoa(b.Season) + ")"
	}
	s.logEvent("issue", "alert", u.Name, u.Name+" reported a problem with "+where, issueTypes[b.Type]+": "+text)
	s.notify(news{Kind: "issue", Title: "Problem reported", Text: u.Name + " reported a problem with " + where + ": " + strings.ToLower(issueTypes[b.Type]) + ". “" + cleanText(text, 200) + "”",
		Subject: title, Image: poster, Link: "#/issues/" + strconv.FormatInt(id, 10), Managers: true, Except: u.ID, Data: map[string]any{"issue": id, "type": b.Type, "user": u.Name}})
	l := s.issues("i.id=?", id)
	writeJSON(w, 201, l[0])
}

func (s *Server) addComment(w http.ResponseWriter, r *http.Request) {
	is, u, _ := s.issueFor(w, r)
	if is == nil {
		return
	}
	var b struct {
		Text string `json:"text"`
	}
	text := ""
	if readJSON(r, &b) {
		text = cleanText(b.Text, 4000)
	}
	if text == "" {
		fail(w, 400, "write something first")
		return
	}
	now := time.Now().Unix()
	s.DB.Exec(`INSERT INTO issue_comments(issue_id,user_id,text,created_at) VALUES(?,?,?,?)`, is.ID, u.ID, text, now)
	s.DB.Exec(`UPDATE issues SET updated_at=? WHERE id=?`, now, is.ID)
	// Everyone in the conversation hears about it, and the people who handle problems.
	to := []int64{is.UserID}
	if rows, err := s.DB.Query(`SELECT DISTINCT user_id FROM issue_comments WHERE issue_id=?`, is.ID); err == nil {
		for rows.Next() {
			var id int64
			rows.Scan(&id)
			to = append(to, id)
		}
		rows.Close()
	}
	s.notify(news{Kind: "comment", Title: "New reply", Text: u.Name + " replied about " + is.Title + ": “" + cleanText(text, 200) + "”", Subject: is.Title, Image: is.Poster,
		Link: "#/issues/" + strconv.FormatInt(is.ID, 10), To: to, Managers: true, Except: u.ID, Data: map[string]any{"issue": is.ID, "user": u.Name}})
	writeJSON(w, 201, map[string]bool{"ok": true})
}

func (s *Server) setIssue(w http.ResponseWriter, r *http.Request) {
	is, u, p := s.issueFor(w, r)
	if is == nil {
		return
	}
	if p&PermManage == 0 && is.UserID != u.ID {
		fail(w, 403, "only people who manage requests can change this")
		return
	}
	var b struct {
		Status string `json:"status"`
	}
	if !readJSON(r, &b) || (b.Status != "open" && b.Status != "resolved") {
		fail(w, 400, "bad request")
		return
	}
	if b.Status != is.Status {
		s.DB.Exec(`UPDATE issues SET status=?,updated_at=? WHERE id=?`, b.Status, time.Now().Unix(), is.ID)
		word := map[string]string{"resolved": "marked fixed", "open": "reopened"}[b.Status]
		s.DB.Exec(`INSERT INTO issue_comments(issue_id,user_id,text,created_at) VALUES(?,?,?,?)`, is.ID, u.ID, "("+word+")", time.Now().Unix())
		if b.Status == "resolved" {
			s.notify(news{Kind: "resolved", Title: "Problem fixed", Text: u.Name + " marked the problem with " + is.Title + " as fixed.", Subject: is.Title, Image: is.Poster,
				Link: "#/issues/" + strconv.FormatInt(is.ID, 10), To: []int64{is.UserID}, Except: u.ID, Data: map[string]any{"issue": is.ID, "user": u.Name}})
		}
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) delIssue(w http.ResponseWriter, r *http.Request) {
	is, u, p := s.issueFor(w, r)
	if is == nil {
		return
	}
	if p&PermManage == 0 && is.UserID != u.ID {
		fail(w, 403, "only people who manage requests can remove this")
		return
	}
	s.DB.Exec(`DELETE FROM issues WHERE id=?`, is.ID)
	writeJSON(w, 200, map[string]bool{"ok": true})
}
