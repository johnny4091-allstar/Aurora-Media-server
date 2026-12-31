package server

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/config"
	"golang.org/x/crypto/bcrypt"
)

func (s *Server) serverName() string {
	if n := strings.TrimSpace(s.Cfg.Text(&s.Cfg.ServerName)); n != "" {
		return n
	}
	if h, _ := os.Hostname(); h != "" {
		return strings.ToUpper(h)
	}
	return "AURORA"
}

// ---- devices (signed-in sessions) ----

// seen notes when and from where a session was last used, at most once a minute.
func (s *Server) seen(token string, r *http.Request) {
	now := time.Now()
	if v, ok := s.seenAt.Load(token); ok && now.Sub(v.(time.Time)) < time.Minute {
		return
	}
	s.seenAt.Store(token, now)
	s.DB.Exec(`UPDATE sessions SET last_seen=?, ip=? WHERE token=?`, now.Unix(), remoteIP(r), token)
}

func (s *Server) listDevices(w http.ResponseWriter, r *http.Request) {
	mine := ""
	if c, err := r.Cookie("aurora_session"); err == nil {
		mine = c.Value
	}
	type device struct {
		ID       int64  `json:"id"`
		User     string `json:"user"`
		App      string `json:"app"`
		Device   string `json:"device"`
		IP       string `json:"ip"`
		Created  int64  `json:"created"`
		LastSeen int64  `json:"lastSeen"`
		Current  bool   `json:"current"`
	}
	out := []device{}
	rows, err := s.DB.Query(`SELECT s.rowid,u.name,s.app,s.device,s.ip,s.created_at,s.last_seen,s.token FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.expires>? ORDER BY s.last_seen DESC`, time.Now().Unix())
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	for rows.Next() {
		var d device
		var tok string
		rows.Scan(&d.ID, &d.User, &d.App, &d.Device, &d.IP, &d.Created, &d.LastSeen, &tok)
		d.Current = tok == mine
		out = append(out, d)
	}
	writeJSON(w, 200, out)
}

func (s *Server) delDevice(w http.ResponseWriter, r *http.Request) {
	s.DB.Exec(`DELETE FROM sessions WHERE rowid=?`, pathID(r))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- API keys ----

func keyHash(k string) string {
	h := sha256.Sum256([]byte(k))
	return hex.EncodeToString(h[:])
}

// keyUser resolves an API key (X-Aurora-Key header or "Authorization: Bearer aur_...") to its owner.
func (s *Server) keyUser(r *http.Request) (user, bool) {
	k := r.Header.Get("X-Aurora-Key")
	if k == "" {
		if a := r.Header.Get("Authorization"); strings.HasPrefix(a, "Bearer aur_") {
			k = strings.TrimPrefix(a, "Bearer ")
		}
	}
	if !strings.HasPrefix(k, "aur_") {
		return user{}, false
	}
	var u user
	var adm int
	var id int64
	if err := s.DB.QueryRow(`SELECT k.id,u.id,u.name,u.admin FROM api_keys k JOIN users u ON u.id=k.user_id WHERE k.hash=?`, keyHash(k)).Scan(&id, &u.ID, &u.Name, &adm); err != nil {
		return user{}, false
	}
	u.Admin = adm == 1
	s.DB.Exec(`UPDATE api_keys SET last_used=? WHERE id=?`, time.Now().Unix(), id)
	return u, true
}

func (s *Server) listKeys(w http.ResponseWriter, r *http.Request) {
	type key struct {
		ID       int64  `json:"id"`
		Name     string `json:"name"`
		Hint     string `json:"hint"`
		User     string `json:"user"`
		Created  int64  `json:"created"`
		LastUsed int64  `json:"lastUsed"`
	}
	out := []key{}
	rows, err := s.DB.Query(`SELECT k.id,k.name,k.hint,u.name,k.created_at,k.last_used FROM api_keys k JOIN users u ON u.id=k.user_id ORDER BY k.id`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var k key
			rows.Scan(&k.ID, &k.Name, &k.Hint, &k.User, &k.Created, &k.LastUsed)
			out = append(out, k)
		}
	}
	writeJSON(w, 200, out)
}

func (s *Server) addKey(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Name string `json:"name"`
	}
	if !readJSON(r, &b) || strings.TrimSpace(b.Name) == "" || len(b.Name) > 60 {
		fail(w, 400, "give the key a name, so you know later what uses it")
		return
	}
	k := "aur_" + randToken()
	if _, err := s.DB.Exec(`INSERT INTO api_keys(name,hash,hint,user_id,created_at) VALUES(?,?,?,?,?)`, strings.TrimSpace(b.Name), keyHash(k), k[:8]+"…"+k[len(k)-4:], userFrom(r).ID, time.Now().Unix()); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.logEvent("server", "info", userFrom(r).Name, userFrom(r).Name+" created the API key “"+strings.TrimSpace(b.Name)+"”", "")
	writeJSON(w, 201, map[string]string{"key": k}) // shown once; only its hash is stored
}

func (s *Server) delKey(w http.ResponseWriter, r *http.Request) {
	s.DB.Exec(`DELETE FROM api_keys WHERE id=?`, pathID(r))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- users: reset a password ----

func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Password string `json:"password"`
	}
	if !readJSON(r, &b) || len(b.Password) < 6 || len(b.Password) > 72 {
		fail(w, 400, "the password must be 6 to 72 characters")
		return
	}
	h, err := bcrypt.GenerateFromPassword([]byte(b.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	res, err := s.DB.Exec(`UPDATE users SET hash=? WHERE id=?`, string(h), pathID(r))
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 404, "no such user")
		return
	}
	if pathID(r) != userFrom(r).ID {
		s.DB.Exec(`DELETE FROM sessions WHERE user_id=?`, pathID(r)) // their devices must sign in again
	} else if c, err := r.Cookie("aurora_session"); err == nil { // their own: every other device signs in again
		s.DB.Exec(`DELETE FROM sessions WHERE user_id=? AND token<>?`, pathID(r), c.Value)
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- personal preferences ----

func (s *Server) getPrefs(w http.ResponseWriter, r *http.Request) {
	var data string
	s.DB.QueryRow(`SELECT data FROM prefs WHERE user_id=?`, userFrom(r).ID).Scan(&data)
	if data == "" {
		data = "{}"
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(data))
}

func (s *Server) putPrefs(w http.ResponseWriter, r *http.Request) {
	b, err := io.ReadAll(io.LimitReader(r.Body, 16<<10))
	var obj map[string]any
	if err != nil || json.Unmarshal(b, &obj) != nil {
		fail(w, 400, "bad request")
		return
	}
	clean, _ := json.Marshal(obj)
	s.DB.Exec(`INSERT INTO prefs(user_id,data) VALUES(?,?) ON CONFLICT(user_id) DO UPDATE SET data=excluded.data`, userFrom(r).ID, string(clean))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- scheduled tasks ----

type taskDef struct {
	ID, Name, Desc string
	Every          time.Duration // 0 = only when started by hand
	Run            func(ctx context.Context) (string, error)
}

type taskState struct {
	mu      sync.Mutex
	running map[string]bool
}

func (s *Server) taskDefs() []taskDef {
	return []taskDef{
		{"scan", "Scan all libraries", "Looks through every library folder for new, changed and deleted files.", 0, func(ctx context.Context) (string, error) {
			s.scanAll()
			return "All libraries scanned", nil
		}},
		{"posters", "Refresh posters and descriptions", "Looks up artwork again for titles that have none.", 0, func(ctx context.Context) (string, error) {
			rows, err := s.DB.Query(`SELECT id FROM libraries WHERE kind!='music' AND hidden=0`)
			if err != nil {
				return "", err
			}
			var ids []int64
			for rows.Next() {
				var id int64
				rows.Scan(&id)
				ids = append(ids, id)
			}
			rows.Close()
			n := 0
			for _, id := range ids {
				n += s.Scan.Match(ctx, id, false)
			}
			return fmt.Sprintf("%d titles matched", n), nil
		}},
		{"livetv", "Refresh live TV", "Reloads the channel lists and the TV guide from your live TV sources.", 12 * time.Hour, s.refreshAllLive},
		{"backup", "Back up the database", "Saves users, watch history, libraries and settings. The newest 7 automatic backups are kept.", 24 * time.Hour, func(ctx context.Context) (string, error) {
			name, err := s.createBackup("auto")
			if err != nil {
				return "", err
			}
			s.pruneBackups(7)
			return "Saved " + name, nil
		}},
		{"cleanup", "Clean up conversion files", "Deletes leftover files from finished conversions and old subtitle caches.", 24 * time.Hour, func(ctx context.Context) (string, error) {
			n := s.TC.Clean()
			old := time.Now().Add(-30 * 24 * time.Hour)
			if entries, err := os.ReadDir(filepath.Join(s.Cfg.DataDir, "subs")); err == nil {
				for _, e := range entries {
					if fi, err := e.Info(); err == nil && fi.ModTime().Before(old) && os.Remove(filepath.Join(s.Cfg.DataDir, "subs", e.Name())) == nil {
						n++
					}
				}
			}
			return fmt.Sprintf("%d items removed", n), nil
		}},
		{"optimize", "Optimize the database", "Reclaims unused space and keeps searches fast.", 7 * 24 * time.Hour, func(ctx context.Context) (string, error) {
			if _, err := s.DB.ExecContext(ctx, `PRAGMA optimize`); err != nil {
				return "", err
			}
			if _, err := s.DB.ExecContext(ctx, `VACUUM`); err != nil {
				return "", err
			}
			return "Done", nil
		}},
		{"updatecheck", "Check for updates", "Looks for a newer version of Aurora. With automatic updates on, Aurora also checks and installs by itself every 6 hours.", 0, func(ctx context.Context) (string, error) {
			rel, err := s.Upd.Check(ctx)
			if err != nil {
				return "", err
			}
			if rel.Available {
				return "Version " + rel.Tag + " is available", nil
			}
			return "Aurora is up to date", nil
		}},
	}
}

// runTask runs one task unless it is already running, and records how it went.
func (s *Server) runTask(ctx context.Context, t taskDef) {
	s.tasks.mu.Lock()
	if s.tasks.running == nil {
		s.tasks.running = map[string]bool{}
	}
	if s.tasks.running[t.ID] {
		s.tasks.mu.Unlock()
		return
	}
	s.tasks.running[t.ID] = true
	s.tasks.mu.Unlock()
	start := time.Now()
	res, err := t.Run(ctx)
	ok := 1
	if err != nil {
		ok, res = 0, err.Error()
		s.logEvent("server", "alert", "", "The task “"+t.Name+"” failed", err.Error())
	}
	s.DB.Exec(`INSERT INTO task_runs(id,last_at,last_ms,ok,result) VALUES(?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET last_at=excluded.last_at,last_ms=excluded.last_ms,ok=excluded.ok,result=excluded.result`,
		t.ID, start.Unix(), time.Since(start).Milliseconds(), ok, res)
	s.tasks.mu.Lock()
	delete(s.tasks.running, t.ID)
	s.tasks.mu.Unlock()
}

// schedule is when a task runs: what the administrator chose, or else its default.
func (s *Server) schedule(t taskDef) config.TaskSchedule {
	s.Cfg.Lock()
	sch, ok := s.Cfg.Tasks[t.ID]
	scan := s.Cfg.ScanMinutes
	s.Cfg.Unlock()
	switch {
	case ok:
		return sch
	case t.ID == "scan" && scan > 0:
		return config.TaskSchedule{Mode: "interval", Minutes: scan}
	case t.ID != "scan" && t.Every > 0:
		return config.TaskSchedule{Mode: "interval", Minutes: int(t.Every / time.Minute)}
	}
	return config.TaskSchedule{Mode: "off"}
}

// checkSchedule tidies a schedule and says what is wrong with it, in plain words.
func checkSchedule(sch *config.TaskSchedule) string {
	switch sch.Mode {
	case "off":
		sch.Minutes, sch.At, sch.Days = 0, "", nil
	case "interval":
		if sch.Minutes < 5 || sch.Minutes > 7*24*60 {
			return "choose between every 5 minutes and every 7 days"
		}
		sch.At, sch.Days = "", nil
	case "daily", "weekly":
		if _, err := time.Parse("15:04", sch.At); err != nil {
			return "the time must look like 03:30"
		}
		sch.Minutes = 0
		if sch.Mode == "daily" {
			sch.Days = nil
			break
		}
		seen := map[int]bool{}
		days := []int{}
		for _, d := range sch.Days {
			if d < 0 || d > 6 {
				return "days go from 0 (Sunday) to 6 (Saturday)"
			}
			if !seen[d] {
				seen[d] = true
				days = append(days, d)
			}
		}
		if len(days) == 0 {
			return "choose at least one day"
		}
		sort.Ints(days)
		sch.Days = days
	default:
		return "unknown kind of schedule"
	}
	return ""
}

// nextRun is when a task should next start: zero for "never by itself". last is its previous
// start (zero if it never ran) and started is when the server came up.
func nextRun(sch config.TaskSchedule, last, started time.Time) time.Time {
	switch sch.Mode {
	case "interval":
		if sch.Minutes <= 0 {
			return time.Time{}
		}
		if last.IsZero() {
			return started.Add(5 * time.Minute) // never ran: wait until the server has settled
		}
		return last.Add(time.Duration(sch.Minutes) * time.Minute)
	case "daily", "weekly":
		at, err := time.Parse("15:04", sch.At)
		if err != nil {
			return time.Time{}
		}
		base := last // a run missed while the PC was off happens as soon as it is back
		if base.IsZero() {
			base = started
		}
		if since := time.Unix(sch.Since, 0); sch.Since > 0 && since.After(base) {
			base = since // a time that had already passed when the schedule was chosen is not made up for
		}
		for d := 0; d <= 8; d++ {
			day := base.AddDate(0, 0, d)
			c := time.Date(day.Year(), day.Month(), day.Day(), at.Hour(), at.Minute(), 0, 0, base.Location())
			if !c.After(base) {
				continue
			}
			if sch.Mode == "weekly" {
				ok := false
				for _, w := range sch.Days {
					ok = ok || int(c.Weekday()) == w
				}
				if !ok {
					continue
				}
			}
			return c
		}
	}
	return time.Time{}
}

func (s *Server) taskNext(t taskDef) time.Time {
	var last int64
	s.DB.QueryRow(`SELECT last_at FROM task_runs WHERE id=?`, t.ID).Scan(&last)
	var l time.Time
	if last > 0 {
		l = time.Unix(last, 0)
	}
	st := s.started
	if st.IsZero() {
		st = time.Now()
	}
	return nextRun(s.schedule(t), l, st)
}

// runTasks starts timed tasks when they are due.
func (s *Server) runTasks(ctx context.Context) {
	tick := time.NewTicker(20 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		for _, t := range s.taskDefs() {
			if next := s.taskNext(t); !next.IsZero() && !time.Now().Before(next) {
				go s.runTask(ctx, t) // a long scan must not hold up the other tasks
			}
		}
	}
}

func (s *Server) putTaskSchedule(w http.ResponseWriter, r *http.Request) {
	var sch config.TaskSchedule
	if !readJSON(r, &sch) {
		fail(w, 400, "bad request")
		return
	}
	for _, t := range s.taskDefs() {
		if t.ID != r.PathValue("id") {
			continue
		}
		if msg := checkSchedule(&sch); msg != "" {
			fail(w, 400, msg)
			return
		}
		s.Cfg.Lock()
		if s.Cfg.Tasks == nil {
			s.Cfg.Tasks = map[string]config.TaskSchedule{}
		}
		sch.Since = time.Now().Unix()
		s.Cfg.Tasks[t.ID] = sch
		s.Cfg.Unlock()
		if err := s.Cfg.Save(); err != nil {
			fail(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
		return
	}
	fail(w, 404, "no such task")
}

func (s *Server) listTasks(w http.ResponseWriter, r *http.Request) {
	type task struct {
		ID       string              `json:"id"`
		Name     string              `json:"name"`
		Desc     string              `json:"desc"`
		Schedule config.TaskSchedule `json:"schedule"`
		NextAt   int64               `json:"nextAt"` // 0 = only when started by hand
		Running  bool                `json:"running"`
		LastAt   int64               `json:"lastAt"`
		LastMs   int64               `json:"lastMs"`
		OK       bool                `json:"ok"`
		Result   string              `json:"result"`
	}
	out := []task{}
	s.tasks.mu.Lock()
	running := map[string]bool{}
	for k := range s.tasks.running {
		running[k] = true
	}
	s.tasks.mu.Unlock()
	for _, t := range s.taskDefs() {
		x := task{ID: t.ID, Name: t.Name, Desc: t.Desc, Schedule: s.schedule(t), Running: running[t.ID]}
		if x.Schedule.Days == nil {
			x.Schedule.Days = []int{}
		}
		if n := s.taskNext(t); !n.IsZero() {
			x.NextAt = n.Unix()
		}
		var ok int
		s.DB.QueryRow(`SELECT last_at,last_ms,ok,result FROM task_runs WHERE id=?`, t.ID).Scan(&x.LastAt, &x.LastMs, &ok, &x.Result)
		x.OK = ok == 1
		out = append(out, x)
	}
	writeJSON(w, 200, out)
}

func (s *Server) runTaskNow(w http.ResponseWriter, r *http.Request) {
	for _, t := range s.taskDefs() {
		if t.ID == r.PathValue("id") {
			go s.runTask(context.Background(), t)
			writeJSON(w, 202, map[string]bool{"started": true})
			return
		}
	}
	fail(w, 404, "no such task")
}

// ---- backup and restore ----

var backupName = regexp.MustCompile(`^aurora-backup-[A-Za-z0-9-]{1,60}\.zip$`)

func (s *Server) backupDir() string { return filepath.Join(s.Cfg.DataDir, "backups") }

// createBackup writes a consistent copy of the database plus the settings file into one zip.
func (s *Server) createBackup(tag string) (string, error) {
	dir := s.backupDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := fmt.Sprintf("aurora-backup-%s-%s.zip", time.Now().Format("20060102-150405"), tag)
	tmp := filepath.Join(dir, name+".db.tmp")
	os.Remove(tmp)
	defer os.Remove(tmp)
	if _, err := s.DB.Exec(`VACUUM INTO '` + strings.ReplaceAll(filepath.ToSlash(tmp), "'", "''") + `'`); err != nil {
		return "", err
	}
	out, err := os.Create(filepath.Join(dir, name+".part"))
	if err != nil {
		return "", err
	}
	zw := zip.NewWriter(out)
	add := func(entry, path string) error {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		w, err := zw.Create(entry)
		if err != nil {
			return err
		}
		_, err = io.Copy(w, f)
		return err
	}
	err = add("aurora.db", tmp)
	if err == nil {
		add("config.json", filepath.Join(s.Cfg.DataDir, "config.json")) // optional
		err = zw.Close()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(filepath.Join(dir, name+".part"))
		return "", err
	}
	return name, os.Rename(filepath.Join(dir, name+".part"), filepath.Join(dir, name))
}

type backupFile struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	At   int64  `json:"at"`
	Auto bool   `json:"auto"`
}

func (s *Server) backups() []backupFile {
	out := []backupFile{}
	entries, _ := os.ReadDir(s.backupDir())
	for _, e := range entries {
		if !backupName.MatchString(e.Name()) {
			continue
		}
		if fi, err := e.Info(); err == nil {
			out = append(out, backupFile{e.Name(), fi.Size(), fi.ModTime().Unix(), strings.HasSuffix(e.Name(), "-auto.zip")})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At > out[j].At })
	return out
}

func (s *Server) pruneBackups(keep int) {
	n := 0
	for _, b := range s.backups() {
		if !b.Auto {
			continue
		}
		if n++; n > keep {
			os.Remove(filepath.Join(s.backupDir(), b.Name))
		}
	}
}

func (s *Server) listBackups(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"folder": s.backupDir(), "backups": s.backups()})
}

func (s *Server) makeBackup(w http.ResponseWriter, r *http.Request) {
	name, err := s.createBackup("manual")
	if err != nil {
		fail(w, 500, "backup failed: "+err.Error())
		return
	}
	s.logEvent("server", "info", userFrom(r).Name, userFrom(r).Name+" made a backup", name)
	writeJSON(w, 201, map[string]string{"name": name})
}

func (s *Server) backupPath(r *http.Request) (string, bool) {
	name := r.PathValue("name")
	if !backupName.MatchString(name) {
		return "", false
	}
	p := filepath.Join(s.backupDir(), name)
	_, err := os.Stat(p)
	return p, err == nil
}

func (s *Server) getBackup(w http.ResponseWriter, r *http.Request) {
	p, ok := s.backupPath(r)
	if !ok {
		fail(w, 404, "no such backup")
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="`+filepath.Base(p)+`"`)
	http.ServeFile(w, r, p)
}

func (s *Server) delBackup(w http.ResponseWriter, r *http.Request) {
	if p, ok := s.backupPath(r); ok {
		os.Remove(p)
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// checkBackup makes sure a zip really holds an Aurora database before it is trusted.
func checkBackup(path string) error {
	z, err := zip.OpenReader(path)
	if err != nil {
		return errors.New("this is not a backup file")
	}
	defer z.Close()
	seen := map[string]bool{}
	for _, f := range z.File {
		if seen[f.Name] && (f.Name == "aurora.db" || f.Name == "config.json") {
			return errors.New("this backup holds " + f.Name + " twice, which Aurora never does")
		}
		seen[f.Name] = true
	}
	for _, f := range z.File {
		if f.Name != "aurora.db" {
			continue
		}
		in, err := f.Open()
		if err != nil {
			return err
		}
		defer in.Close()
		head := make([]byte, 16)
		if _, err := io.ReadFull(in, head); err != nil || !bytes.Equal(head, []byte("SQLite format 3\x00")) {
			return errors.New("the database inside this backup is damaged")
		}
		return nil
	}
	return errors.New("this zip is not an Aurora backup")
}

// uploadBackup stores a backup made on another install (the request body is the zip).
func (s *Server) uploadBackup(w http.ResponseWriter, r *http.Request) {
	dir := s.backupDir()
	os.MkdirAll(dir, 0o755)
	name := fmt.Sprintf("aurora-backup-%s-uploaded.zip", time.Now().Format("20060102-150405"))
	part := filepath.Join(dir, name+".part")
	f, err := os.Create(part)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	_, err = io.Copy(f, http.MaxBytesReader(w, r.Body, 4<<30))
	f.Close()
	if err == nil {
		err = checkBackup(part)
	}
	if err != nil {
		os.Remove(part)
		fail(w, 400, err.Error())
		return
	}
	if err := os.Rename(part, filepath.Join(dir, name)); err != nil {
		os.Remove(part)
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, map[string]string{"name": name})
}

// restoreBackup unpacks a backup next to the live database; it is swapped in at the next start.
func (s *Server) restoreBackup(w http.ResponseWriter, r *http.Request) {
	p, ok := s.backupPath(r)
	if !ok {
		fail(w, 404, "no such backup")
		return
	}
	if err := checkBackup(p); err != nil {
		fail(w, 400, err.Error())
		return
	}
	z, err := zip.OpenReader(p)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer z.Close()
	os.Remove(filepath.Join(s.Cfg.DataDir, "config.json.restore"))
	// The database goes last: the settings are only picked up together with it.
	files := make([]*zip.File, 0, 2)
	for _, f := range z.File {
		if f.Name == "config.json" && f.UncompressedSize64 < 4<<20 {
			files = append([]*zip.File{f}, files...)
		} else if f.Name == "aurora.db" {
			files = append(files, f)
		}
	}
	for _, f := range files {
		in, err := f.Open()
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		target := "aurora.db.restore"
		if f.Name == "config.json" {
			target = "config.json.restore"
		}
		tmp := filepath.Join(s.Cfg.DataDir, target+".part")
		out, err := os.Create(tmp)
		if err == nil {
			_, err = io.Copy(out, in)
			if cerr := out.Close(); err == nil {
				err = cerr
			}
		}
		in.Close()
		if err == nil {
			err = os.Rename(tmp, filepath.Join(s.Cfg.DataDir, target))
		}
		if err != nil {
			os.Remove(tmp)
			os.Remove(filepath.Join(s.Cfg.DataDir, "config.json.restore"))
			fail(w, 500, err.Error())
			return
		}
	}
	log.Printf("restore requested from %s by %s", filepath.Base(p), userFrom(r).Name)
	writeJSON(w, 200, map[string]any{"restarting": s.Restart != nil})
	if s.Restart != nil {
		go func() { time.Sleep(500 * time.Millisecond); s.Restart() }()
	}
}

// ---- database and logs ----

func (s *Server) databaseInfo(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(s.Cfg.DataDir, "aurora.db")
	var size int64
	for _, suffix := range []string{"", "-wal"} {
		if fi, err := os.Stat(path + suffix); err == nil {
			size += fi.Size()
		}
	}
	counts := map[string]int{}
	for label, table := range map[string]string{"Movies, episodes and songs": "media", "Users": "users", "Watch history entries": "progress", "Activity entries": "activity", "Signed-in devices": "sessions"} {
		var n int
		s.DB.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n)
		counts[label] = n
	}
	var ver string
	s.DB.QueryRow(`SELECT sqlite_version()`).Scan(&ver)
	writeJSON(w, 200, map[string]any{"path": path, "size": size, "counts": counts, "engine": "SQLite " + ver, "dataFolder": s.Cfg.DataDir})
}

func (s *Server) getLogs(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(s.Cfg.DataDir, "aurora.log")
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Disposition", `attachment; filename="aurora.log"`)
		http.ServeFile(w, r, path)
		return
	}
	n, _ := strconv.Atoi(r.URL.Query().Get("lines"))
	if n <= 0 || n > 2000 {
		n = 400
	}
	lines := []string{}
	var size int64
	if f, err := os.Open(path); err == nil {
		defer f.Close()
		if fi, err := f.Stat(); err == nil {
			size = fi.Size()
			const tail = 512 << 10
			if size > tail {
				f.Seek(size-tail, io.SeekStart)
			}
			b, _ := io.ReadAll(f)
			lines = strings.Split(strings.TrimRight(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n"), "\n")
			if size > tail && len(lines) > 1 {
				lines = lines[1:] // the first one is cut in half
			}
			if len(lines) > n {
				lines = lines[len(lines)-n:]
			}
		}
	}
	writeJSON(w, 200, map[string]any{"path": path, "size": size, "lines": lines})
}

// ---- metadata manager ----

func (s *Server) listMetadata(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	type row struct {
		ID       int64  `json:"id"`
		Kind     string `json:"kind"`
		Title    string `json:"title"`
		Year     int    `json:"year"`
		Overview string `json:"overview"`
		Poster   string `json:"poster"`
		Matched  bool   `json:"matched"`
		Manual   bool   `json:"manual"`
		Path     string `json:"path"`
		Episodes int    `json:"episodes"`
	}
	out := []row{}
	like := "%" + strings.TrimSpace(q.Get("q")) + "%"
	var query string
	if q.Get("kind") == "show" {
		query = `SELECT MIN(id),'show',show,COALESCE(MAX(year),0),'',MAX(COALESCE(poster,'')),MAX(manual),'',COUNT(*) FROM media WHERE kind='show' AND show LIKE ? GROUP BY show ORDER BY show LIMIT 500`
	} else {
		query = `SELECT id,'movie',title,COALESCE(year,0),COALESCE(overview,''),COALESCE(poster,''),manual,path,0 FROM media WHERE kind='movie' AND title LIKE ? ORDER BY title LIMIT 500`
	}
	rows, err := s.DB.Query(query, like)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	for rows.Next() {
		var x row
		var manual int
		rows.Scan(&x.ID, &x.Kind, &x.Title, &x.Year, &x.Overview, &x.Poster, &manual, &x.Path, &x.Episodes)
		x.Matched, x.Manual = x.Poster != "", manual == 1
		if q.Get("unmatched") == "1" && x.Matched {
			continue
		}
		out = append(out, x)
	}
	writeJSON(w, 200, out)
}

// editMeta lets an administrator correct a film's title, year and description by hand.
func (s *Server) editMeta(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Title    string `json:"title"`
		Year     int    `json:"year"`
		Overview string `json:"overview"`
	}
	if !readJSON(r, &b) || strings.TrimSpace(b.Title) == "" || b.Year < 0 || b.Year > 3000 {
		fail(w, 400, "a title is required")
		return
	}
	res, err := s.DB.Exec(`UPDATE media SET title=?,year=?,overview=?,manual=1 WHERE id=? AND kind='movie'`, strings.TrimSpace(b.Title), b.Year, strings.TrimSpace(b.Overview), pathID(r))
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 404, "only films can be edited here")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
