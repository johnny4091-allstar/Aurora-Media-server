package server

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

type library struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Path     string `json:"path"`
	Items    int    `json:"items"`
	Scanning bool   `json:"scanning"`
}

func (s *Server) listLibraries(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(`SELECT id,name,kind,path,(SELECT COUNT(*) FROM media WHERE library_id=libraries.id) FROM libraries ORDER BY name`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := []library{}
	s.scanMu.Lock()
	defer s.scanMu.Unlock()
	for rows.Next() {
		var l library
		rows.Scan(&l.ID, &l.Name, &l.Kind, &l.Path, &l.Items)
		l.Scanning = s.scanning[l.ID]
		out = append(out, l)
	}
	writeJSON(w, 200, out)
}

func (s *Server) addLibrary(w http.ResponseWriter, r *http.Request) {
	var l library
	if !readJSON(r, &l) || strings.TrimSpace(l.Name) == "" {
		fail(w, 400, "name, kind and path required")
		return
	}
	if l.Kind != "movie" && l.Kind != "show" && l.Kind != "music" {
		fail(w, 400, "kind must be movie, show or music")
		return
	}
	if st, err := os.Stat(l.Path); err != nil || !st.IsDir() {
		fail(w, 400, "folder does not exist")
		return
	}
	res, err := s.DB.Exec(`INSERT INTO libraries(name,kind,path) VALUES(?,?,?)`, l.Name, l.Kind, filepath.Clean(l.Path))
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	l.ID, _ = res.LastInsertId()
	go s.runScan(l.ID)
	writeJSON(w, 201, l)
}

func (s *Server) delLibrary(w http.ResponseWriter, r *http.Request) {
	s.DB.Exec(`DELETE FROM libraries WHERE id=?`, pathID(r))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) scanLibrary(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	if r.URL.Query().Get("rematch") != "" { // look every item up again, except hand-picked matches
		go func() {
			s.runScan(id)
			n := s.Scan.Match(context.Background(), id, true)
			log.Printf("re-matched library %d: %d items matched", id, n)
		}()
	} else {
		go s.runScan(id)
	}
	writeJSON(w, 202, map[string]bool{"started": true})
}

// browseFS lists sub-folders so the UI can offer a folder picker (admin only).
func (s *Server) browseFS(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("path")
	type entry struct {
		Name string `json:"name"`
		Path string `json:"path"`
	}
	out := []entry{}
	if p == "" && runtime.GOOS == "windows" {
		for c := 'A'; c <= 'Z'; c++ {
			d := string(c) + `:\`
			if _, err := os.Stat(d); err == nil {
				out = append(out, entry{d, d})
			}
		}
		writeJSON(w, 200, map[string]any{"path": "", "parent": "", "dirs": out})
		return
	}
	if p == "" {
		p = "/"
		if h, err := os.UserHomeDir(); err == nil {
			p = h
		}
	}
	p = filepath.Clean(p)
	ents, err := os.ReadDir(p)
	if err != nil {
		fail(w, 400, "cannot read folder")
		return
	}
	for _, e := range ents {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			out = append(out, entry{e.Name(), filepath.Join(p, e.Name())})
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	parent := filepath.Dir(p)
	if parent == p {
		parent = ""
	}
	writeJSON(w, 200, map[string]any{"path": p, "parent": parent, "dirs": out})
}
