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
	ID       int64    `json:"id"`
	Name     string   `json:"name"`
	Kind     string   `json:"kind"`
	Path     string   `json:"path"`
	Paths    []string `json:"paths"`
	Items    int      `json:"items"`
	Scanning bool     `json:"scanning"`
}

func (s *Server) listLibraries(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(`SELECT id,name,kind,path,(SELECT COUNT(*) FROM media WHERE library_id=libraries.id) FROM libraries WHERE hidden=0 ORDER BY name`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := []library{}
	for rows.Next() {
		var l library
		rows.Scan(&l.ID, &l.Name, &l.Kind, &l.Path, &l.Items)
		out = append(out, l)
	}
	rows.Close()
	// The scan lock is never held while waiting for the database: with every connection taken
	// by callers waiting for the lock, that would stop the server.
	s.scanMu.Lock()
	for i := range out {
		out[i].Scanning = s.scanning[out[i].ID]
	}
	s.scanMu.Unlock()
	for i := range out {
		out[i].Paths = s.libraryPaths(out[i].ID, out[i].Path)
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
	l.Path = filepath.Clean(l.Path)
	l.Paths = []string{l.Path}
	s.DB.Exec(`INSERT OR IGNORE INTO library_paths(library_id,path) VALUES(?,?)`, l.ID, l.Path)
	go s.runScan(l.ID)
	writeJSON(w, 201, l)
}

func (s *Server) libraryPaths(id int64, first string) []string {
	out := []string{}
	if rows, err := s.DB.Query(`SELECT path FROM library_paths WHERE library_id=? ORDER BY rowid`, id); err == nil {
		defer rows.Close()
		for rows.Next() {
			var p string
			rows.Scan(&p)
			out = append(out, p)
		}
	}
	if len(out) == 0 && first != "" {
		out = []string{first}
	}
	return out
}

// addLibraryPath adds one more folder to a library, the way several drives can make one "Movies".
func (s *Server) addLibraryPath(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	var b struct {
		Path string `json:"path"`
	}
	if !readJSON(r, &b) || strings.TrimSpace(b.Path) == "" {
		fail(w, 400, "choose a folder")
		return
	}
	var first string
	if s.DB.QueryRow(`SELECT path FROM libraries WHERE id=?`, id).Scan(&first) != nil {
		fail(w, 404, "library not found")
		return
	}
	p := filepath.Clean(strings.TrimSpace(b.Path))
	if st, err := os.Stat(p); err != nil || !st.IsDir() {
		fail(w, 400, "folder does not exist")
		return
	}
	for _, have := range s.libraryPaths(id, first) {
		if samePath(have, p) {
			fail(w, 400, "this library already has that folder")
			return
		}
		if under(p, have) || under(have, p) {
			fail(w, 400, "that folder overlaps one this library already has: "+have)
			return
		}
	}
	if _, err := s.DB.Exec(`INSERT INTO library_paths(library_id,path) VALUES(?,?)`, id, p); err != nil {
		fail(w, 500, err.Error())
		return
	}
	go s.runScan(id)
	writeJSON(w, 201, map[string]any{"paths": s.libraryPaths(id, first)})
}

// delLibraryPath takes a folder out of a library. Its films leave Aurora; the files stay on disk.
func (s *Server) delLibraryPath(w http.ResponseWriter, r *http.Request) {
	id, p := pathID(r), r.URL.Query().Get("path")
	var first string
	if s.DB.QueryRow(`SELECT path FROM libraries WHERE id=?`, id).Scan(&first) != nil {
		fail(w, 404, "library not found")
		return
	}
	paths := s.libraryPaths(id, first)
	if len(paths) <= 1 {
		fail(w, 400, "a library needs at least one folder; remove the library instead")
		return
	}
	// The count is checked again in the same statement: two removals at once must not leave
	// the library with no folder.
	res, _ := s.DB.Exec(`DELETE FROM library_paths WHERE library_id=? AND path=? AND (SELECT COUNT(*) FROM library_paths WHERE library_id=?)>1`, id, p, id)
	if res == nil {
		fail(w, 500, "could not remove the folder")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 404, "this library does not have that folder")
		return
	}
	paths = s.libraryPaths(id, "")
	s.DB.Exec(`UPDATE libraries SET path=? WHERE id=?`, paths[0], id)
	// Remove that folder's items now; a scan would keep them if the folder happens to be offline.
	rows, err := s.DB.Query(`SELECT id,path FROM media WHERE library_id=?`, id)
	if err == nil {
		var gone []int64
		for rows.Next() {
			var mid int64
			var mp string
			rows.Scan(&mid, &mp)
			if under(mp, p) {
				gone = append(gone, mid)
			}
		}
		rows.Close()
		for _, mid := range gone {
			s.DB.Exec(`DELETE FROM media WHERE id=?`, mid)
		}
	}
	writeJSON(w, 200, map[string]any{"paths": paths})
}

func samePath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// under reports whether p is the folder or lies inside it.
func under(p, folder string) bool {
	if runtime.GOOS == "windows" {
		p, folder = strings.ToLower(p), strings.ToLower(folder)
	}
	rel, err := filepath.Rel(folder, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (s *Server) delLibrary(w http.ResponseWriter, r *http.Request) {
	s.DB.Exec(`DELETE FROM libraries WHERE id=? AND hidden=0`, pathID(r))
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
