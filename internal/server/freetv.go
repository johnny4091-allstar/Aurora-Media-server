package server

import (
	"net/http"
	"regexp"
)

// More free TV: a row in the Android and Fire TV app that opens free apps (Tubi, Pluto TV…) made
// by their own companies. The app knows the apps; the server keeps only what the administrator
// chose: whether the row shows, and which apps it leaves out.

type freeTV struct {
	On   bool     `json:"on"`
	Hide []string `json:"hide"`
}

var freeTVID = regexp.MustCompile(`^[a-z0-9-]{1,30}$`)

func (s *Server) getFreeTV(w http.ResponseWriter, r *http.Request) {
	c := s.Cfg
	c.Lock()
	out := freeTV{On: !c.FreeTVOff, Hide: append([]string{}, c.FreeTVHide...)}
	c.Unlock()
	writeJSON(w, 200, out)
}

func (s *Server) putFreeTV(w http.ResponseWriter, r *http.Request) {
	var b freeTV
	if !readJSON(r, &b) || len(b.Hide) > 30 {
		fail(w, 400, "bad request")
		return
	}
	hide := []string{}
	for _, id := range b.Hide {
		if !freeTVID.MatchString(id) {
			fail(w, 400, "bad request")
			return
		}
		hide = append(hide, id)
	}
	c := s.Cfg
	c.Lock()
	c.FreeTVOff, c.FreeTVHide = !b.On, hide
	c.Unlock()
	if err := c.Save(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.getFreeTV(w, r)
}
