package server

import (
	"net/http"
	"time"
)

// My List: each user's saved movies and shows. Movies are saved by media id, shows by name
// (a show is all the episodes sharing that name).

func (s *Server) getMyList(w http.ResponseWriter, r *http.Request) {
	uid := userFrom(r).ID
	type entry struct {
		Kind string `json:"kind"` // "media" or "show"
		Ref  string `json:"ref"`
	}
	out := []entry{}
	// Only entries that still exist in a library.
	rows, err := s.DB.Query(`SELECT l.kind,l.ref FROM mylist l WHERE l.user_id=? AND (
		(l.kind='media' AND EXISTS(SELECT 1 FROM media m WHERE m.id=CAST(l.ref AS INTEGER))) OR
		(l.kind='show' AND EXISTS(SELECT 1 FROM media m WHERE m.kind='show' AND m.show=l.ref)))
		ORDER BY l.added_at DESC`, uid)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	for rows.Next() {
		var e entry
		rows.Scan(&e.Kind, &e.Ref)
		out = append(out, e)
	}
	writeJSON(w, 200, out)
}

// setMyList adds (PUT) or removes (DELETE) one entry.
func (s *Server) setMyList(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Kind string `json:"kind"`
		Ref  string `json:"ref"`
	}
	if !readJSON(r, &b) || (b.Kind != "media" && b.Kind != "show") || b.Ref == "" || len(b.Ref) > 500 {
		fail(w, 400, "bad request")
		return
	}
	uid := userFrom(r).ID
	if r.Method == http.MethodDelete {
		s.DB.Exec(`DELETE FROM mylist WHERE user_id=? AND kind=? AND ref=?`, uid, b.Kind, b.Ref)
	} else {
		s.DB.Exec(`INSERT OR IGNORE INTO mylist(user_id,kind,ref,added_at) VALUES(?,?,?,?)`, uid, b.Kind, b.Ref, time.Now().Unix())
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
