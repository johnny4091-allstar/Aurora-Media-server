package server

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/livetv"
)

// Recordings are saved as MPEG-TS, the format channels arrive in, so a recording that is cut short
// (power loss, the provider dropping out) is still playable up to that point. A finished recording
// becomes an item of a hidden library, which lets every player Aurora has play it, with resume.
const dvrSchema = `
CREATE TABLE IF NOT EXISTS live_rules(
  id INTEGER PRIMARY KEY, channel_id INTEGER NOT NULL REFERENCES live_channels(id) ON DELETE CASCADE,
  title TEXT NOT NULL COLLATE NOCASE, user TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL, UNIQUE(channel_id, title));
CREATE TABLE IF NOT EXISTS live_recordings(
  id INTEGER PRIMARY KEY, channel_id INTEGER NOT NULL DEFAULT 0, channel TEXT NOT NULL, title TEXT NOT NULL, descr TEXT NOT NULL DEFAULT '',
  start INTEGER NOT NULL, stop INTEGER NOT NULL, status TEXT NOT NULL DEFAULT 'scheduled', file TEXT NOT NULL DEFAULT '', size INTEGER NOT NULL DEFAULT 0,
  error TEXT NOT NULL DEFAULT '', user TEXT NOT NULL DEFAULT '', rule_id INTEGER NOT NULL DEFAULT 0, media_id INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS live_recordings_when ON live_recordings(status, start);
`

type dvrState struct {
	mu     sync.Mutex
	active map[int64]context.CancelFunc
	once   sync.Once
}

func (s *Server) dvrInit() {
	s.live()
	s.dvr.once.Do(func() {
		s.DB.Exec(dvrSchema)
		s.dvr.active = map[int64]context.CancelFunc{}
		// Recordings that were running when the server stopped: carry on if their time is not over.
		s.DB.Exec(`UPDATE live_recordings SET status='scheduled' WHERE status='recording'`)
		if s.dvrCtx == nil {
			s.dvrCtx = context.Background()
		}
		go s.dvrLoop(s.dvrCtx)
	})
}

func (s *Server) dvrFolder() string {
	if f := strings.TrimSpace(s.Cfg.DVRFolder); f != "" {
		return f
	}
	return filepath.Join(s.Cfg.DataDir, "recordings")
}

func (s *Server) dvrPads() (before, after time.Duration) {
	b, a := s.Cfg.DVRBefore, s.Cfg.DVRAfter
	if b < 0 || b > 30 {
		b = 0
	}
	if a < 0 || a > 120 {
		a = 0
	}
	return time.Duration(b) * time.Minute, time.Duration(a) * time.Minute
}

func (s *Server) canRecord(u user) bool { return u.Admin || s.Cfg.DVRAllUsers }

// dvrLibrary is the hidden library finished recordings belong to.
func (s *Server) dvrLibrary() (int64, error) {
	var id int64
	if err := s.DB.QueryRow(`SELECT id FROM libraries WHERE hidden=1 LIMIT 1`).Scan(&id); err == nil {
		return id, nil
	}
	res, err := s.DB.Exec(`INSERT INTO libraries(name,kind,path,hidden) VALUES('Recordings','movie',?,1)`, s.dvrFolder())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ---- the recorder ----

// dvrLoop starts recordings when their time comes and schedules episodes for series rules.
func (s *Server) dvrLoop(ctx context.Context) {
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for n := 0; ; n++ {
		if s.PassOK() { // recording is part of Aurora Pass
			if n%6 == 0 {
				s.applyRules()
			}
			s.startDue(ctx)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// applyRules schedules every upcoming programme that a "record every episode" rule matches.
func (s *Server) applyRules() {
	now := time.Now().Unix()
	rows, err := s.DB.Query(`SELECT r.id,r.channel_id,c.name,r.user,p.title,p.descr,p.start,p.stop FROM live_rules r
		JOIN live_channels c ON c.id=r.channel_id JOIN live_programs p ON p.source_id=c.source_id AND p.tvg_id=c.tvg_id AND p.title=r.title
		WHERE c.tvg_id!='' AND p.stop>? AND p.start<?
		AND NOT EXISTS(SELECT 1 FROM live_recordings x WHERE x.channel_id=r.channel_id AND x.start=p.start)`, now+60, now+36*3600)
	if err != nil {
		return
	}
	type hit struct {
		rule, ch           int64
		chName, user, t, d string
		start, stop        int64
	}
	var hits []hit
	for rows.Next() {
		var h hit
		rows.Scan(&h.rule, &h.ch, &h.chName, &h.user, &h.t, &h.d, &h.start, &h.stop)
		hits = append(hits, h)
	}
	rows.Close()
	for _, h := range hits {
		s.DB.Exec(`INSERT INTO live_recordings(channel_id,channel,title,descr,start,stop,user,rule_id,created_at) VALUES(?,?,?,?,?,?,?,?,?)`,
			h.ch, h.chName, h.t, h.d, h.start, h.stop, h.user, h.rule, now)
	}
	// An episode the guide moved (20:00 became 20:05): the old time slot now holds something
	// else in the guide, so its booking goes. Without guide data for that time, it stays.
	s.DB.Exec(`DELETE FROM live_recordings WHERE status='scheduled' AND rule_id>0 AND start>?
		AND NOT EXISTS(SELECT 1 FROM live_channels c JOIN live_programs p ON p.source_id=c.source_id AND p.tvg_id=c.tvg_id
			WHERE c.id=live_recordings.channel_id AND p.start=live_recordings.start AND p.title=live_recordings.title COLLATE NOCASE)
		AND EXISTS(SELECT 1 FROM live_channels c JOIN live_programs p ON p.source_id=c.source_id AND p.tvg_id=c.tvg_id
			WHERE c.id=live_recordings.channel_id AND p.start<=live_recordings.start AND p.stop>live_recordings.start)`, now+60)
	// Cancelled episodes are remembered for a while so the rule does not book them again.
	s.DB.Exec(`DELETE FROM live_recordings WHERE status='cancelled' AND stop<?`, now-3*86400)
}

func (s *Server) startDue(ctx context.Context) {
	before, after := s.dvrPads()
	now := time.Now()
	// Anything whose time passed while the server was off, or before it could start. What was
	// recorded before that is kept and can be played like any finished recording.
	if rows, err := s.DB.Query(`SELECT id,file,size FROM live_recordings WHERE status='scheduled' AND stop<=? AND size>0 AND file!=''`, now.Add(-after).Unix()); err == nil {
		type part struct {
			id   int64
			file string
			size int64
		}
		var parts []part
		for rows.Next() {
			var p part
			rows.Scan(&p.id, &p.file, &p.size)
			parts = append(parts, p)
		}
		rows.Close()
		for _, p := range parts {
			if _, err := os.Stat(p.file); err == nil {
				s.finishRecording(p.id, p.file, p.size)
			}
		}
	}
	s.DB.Exec(`UPDATE live_recordings SET status=CASE WHEN size>0 THEN 'done' ELSE 'failed' END,
		error=CASE WHEN size>0 THEN error ELSE 'Aurora was not running at the time of this programme' END WHERE status='scheduled' AND stop<=?`, now.Add(-after).Unix())
	rows, err := s.DB.Query(`SELECT id,channel_id,title,stop FROM live_recordings WHERE status='scheduled' AND start<=? ORDER BY start`, now.Add(before).Unix())
	if err != nil {
		return
	}
	type due struct {
		id, ch, stop int64
		title        string
	}
	var list []due
	for rows.Next() {
		var d due
		rows.Scan(&d.id, &d.ch, &d.title, &d.stop)
		list = append(list, d)
	}
	rows.Close()
	for _, d := range list {
		s.dvr.mu.Lock()
		_, running := s.dvr.active[d.id]
		if !running {
			c, cancel := context.WithCancel(ctx)
			s.dvr.active[d.id] = cancel
			go s.record(c, d.id, d.ch, time.Unix(d.stop, 0).Add(after))
		}
		s.dvr.mu.Unlock()
	}
}

var unsafeName = regexp.MustCompile(`[^\p{L}\p{N} ._()&',-]+`)

func recordingFile(folder, title, channel string, start time.Time) string {
	clean := func(v string) string {
		return strings.Trim(strings.Join(strings.Fields(unsafeName.ReplaceAllString(v, " ")), " "), " .")
	}
	t := strings.TrimSpace(clip(clean(title), 80)) // by letters: cutting bytes could split one
	if t == "" {
		t = "Recording"
	}
	return filepath.Join(folder, fmt.Sprintf("%s - %s - %s.ts", t, start.Format("2006-01-02 15.04"), clean(channel)))
}

// record copies a channel into a file until the end time. If the channel drops out it reconnects
// and carries on in the same file.
func (s *Server) record(ctx context.Context, id, channel int64, until time.Time) {
	defer func() {
		s.dvr.mu.Lock()
		delete(s.dvr.active, id)
		s.dvr.mu.Unlock()
	}()
	var url, chName, title, file string
	var start int64
	fail := func(msg string) {
		s.DB.Exec(`UPDATE live_recordings SET status='failed',error=? WHERE id=?`, msg, id)
		s.logEvent("server", "alert", "", fmt.Sprintf("Recording of %s failed", title), msg)
	}
	if err := s.DB.QueryRow(`SELECT channel,title,start,file FROM live_recordings WHERE id=?`, id).Scan(&chName, &title, &start, &file); err != nil {
		return
	}
	if err := s.DB.QueryRow(`SELECT url FROM live_channels WHERE id=?`, channel).Scan(&url); err != nil {
		fail("The channel is no longer in your channel list.")
		return
	}
	bin := s.ffmpeg()
	if bin == "" {
		fail("The sound and video converter is not installed yet.")
		return
	}
	folder := s.dvrFolder()
	if err := os.MkdirAll(folder, 0o755); err != nil {
		fail("The recordings folder could not be created: " + folder)
		return
	}
	if file == "" {
		file = recordingFile(folder, title, chName, time.Unix(start, 0))
		for n := 2; ; n++ { // never write over an earlier recording
			if _, err := os.Stat(file); err != nil {
				break
			}
			file = strings.TrimSuffix(recordingFile(folder, title, chName, time.Unix(start, 0)), ".ts") + fmt.Sprintf(" (%d).ts", n)
		}
	}
	out, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		fail("The recording file could not be created in " + folder)
		return
	}
	defer out.Close()
	s.DB.Exec(`UPDATE live_recordings SET status='recording',file=?,error='' WHERE id=?`, file, id)
	log.Printf("dvr: recording %q from %q until %s", title, chName, until.Format("15:04:05"))

	var size int64
	if fi, err := out.Stat(); err == nil {
		size = fi.Size()
	}
	lastErr, tries := "", 0
	if !livetv.Streamable(url) {
		fail("This channel's address is not a network stream.")
		return
	}
	ctx, stopAt := context.WithDeadline(ctx, until)
	defer stopAt()
	for ctx.Err() == nil && time.Now().Before(until) {
		args := []string{"-hide_banner", "-loglevel", "error"}
		if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
			args = append(args, "-user_agent", livetv.UserAgent, "-rw_timeout", "20000000", "-reconnect", "1", "-reconnect_streamed", "1", "-reconnect_delay_max", "4")
		}
		args = append(args, "-fflags", "+genpts+discardcorrupt", "-i", url, "-map", "0:v:0?", "-map", "0:a?", "-c", "copy", "-f", "mpegts", "pipe:1")
		cmd := exec.CommandContext(ctx, bin, args...)
		var errBuf strings.Builder
		cmd.Stderr = &limitWriter{w: &errBuf, left: 2000}
		pipe, err := cmd.StdoutPipe()
		if err == nil {
			err = cmd.Start()
		}
		if err != nil {
			lastErr = err.Error()
			break
		}
		began := time.Now()
		buf := make([]byte, 256<<10)
		saved := time.Now()
		for {
			n, rerr := pipe.Read(buf)
			if n > 0 {
				if _, werr := out.Write(buf[:n]); werr != nil {
					lastErr = "The disk with the recordings folder is full or cannot be written to."
					cmd.Process.Kill()
					break
				}
				size += int64(n)
				if time.Since(saved) > 5*time.Second {
					saved = time.Now()
					s.DB.Exec(`UPDATE live_recordings SET size=? WHERE id=?`, size, id)
				}
			}
			if rerr != nil {
				break
			}
		}
		cmd.Wait()
		if strings.HasPrefix(lastErr, "The disk") {
			break
		}
		if msg := strings.TrimSpace(errBuf.String()); msg != "" {
			lines := strings.Split(msg, "\n")
			lastErr = plainLiveError(lines[len(lines)-1])
		}
		if ctx.Err() != nil || !time.Now().Before(until.Add(-2*time.Second)) {
			break
		}
		// The channel dropped out early: wait a little and reconnect, but give up on a channel that never answers.
		if time.Since(began) < 15*time.Second {
			if tries++; tries >= 8 && size == 0 {
				break
			}
		} else {
			tries = 0
		}
		select {
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
		}
	}
	out.Close()
	if s.dvrCtx != nil && s.dvrCtx.Err() != nil && time.Now().Before(until) {
		s.DB.Exec(`UPDATE live_recordings SET size=? WHERE id=?`, size, id)
		return // Aurora is stopping: the recording resumes into the same file when it starts again
	}
	if size == 0 {
		os.Remove(file) // an empty file left by a channel that never sent anything
		if lastErr == "" {
			lastErr = "The channel did not send anything."
		}
		s.DB.Exec(`UPDATE live_recordings SET file='' WHERE id=?`, id)
		fail(lastErr)
		return
	}
	s.finishRecording(id, file, size)
}

type limitWriter struct {
	w    io.Writer
	left int
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if l.left > 0 {
		n := len(p)
		if n > l.left {
			n = l.left
		}
		l.w.Write(p[:n])
		l.left -= n
	}
	return len(p), nil
}

// finishRecording turns the file into something every player can open.
func (s *Server) finishRecording(id int64, file string, size int64) {
	var title, chName, descr string
	var start int64
	s.DB.QueryRow(`SELECT title,channel,descr,start FROM live_recordings WHERE id=?`, id).Scan(&title, &chName, &descr, &start)
	var dur float64
	if in := s.probeInfo(file); in != nil {
		dur = in.Duration
	}
	var mediaID int64
	if lib, err := s.dvrLibrary(); err == nil {
		fi, _ := os.Stat(file)
		var mtime int64
		if fi != nil {
			mtime = fi.ModTime().Unix()
		}
		_, err := s.DB.Exec(`INSERT INTO media(library_id,path,kind,title,year,duration,size,mtime,overview,added_at,manual,match_at) VALUES(?,?,'recording',?,?,?,?,?,?,?,1,?)
			ON CONFLICT(path) DO UPDATE SET duration=excluded.duration,size=excluded.size,mtime=excluded.mtime`,
			lib, file, title, time.Unix(start, 0).Year(), dur, size, mtime, strings.TrimSpace(chName+" · "+time.Unix(start, 0).Format("Mon 2 Jan 2006, 15:04")+"\n\n"+descr), time.Now().Unix(), time.Now().Unix())
		if err == nil {
			s.DB.QueryRow(`SELECT id FROM media WHERE path=?`, file).Scan(&mediaID)
		}
	}
	s.DB.Exec(`UPDATE live_recordings SET status='done',size=?,media_id=?,error='' WHERE id=?`, size, mediaID, id)
	s.logEvent("library", "info", "", fmt.Sprintf("Recorded %s from %s", title, chName), fmt.Sprintf("%.0f minutes", dur/60))
	log.Printf("dvr: finished %q (%d MB)", title, size>>20)
}

// ---- API ----

type recording struct {
	ID        int64   `json:"id"`
	ChannelID int64   `json:"channelId"`
	Channel   string  `json:"channel"`
	Title     string  `json:"title"`
	Desc      string  `json:"desc"`
	Start     int64   `json:"start"`
	Stop      int64   `json:"stop"`
	Status    string  `json:"status"`
	Size      int64   `json:"size"`
	Error     string  `json:"error"`
	User      string  `json:"user"`
	Series    bool    `json:"series"`
	MediaID   int64   `json:"mediaId"`
	Position  float64 `json:"position"`
	Watched   bool    `json:"watched"`
	Duration  float64 `json:"duration"`
}

func (s *Server) listRecordings(w http.ResponseWriter, r *http.Request) {
	s.dvrInit()
	u := userFrom(r)
	rows, err := s.DB.Query(`SELECT x.id,x.channel_id,x.channel,x.title,x.descr,x.start,x.stop,x.status,x.size,x.error,x.user,x.rule_id!=0,x.media_id,
		COALESCE(p.position,0),COALESCE(p.watched,0),COALESCE(m.duration,0)
		FROM live_recordings x LEFT JOIN media m ON m.id=x.media_id LEFT JOIN progress p ON p.media_id=x.media_id AND p.user_id=? WHERE x.status!='cancelled' ORDER BY x.start DESC LIMIT 500`, u.ID)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	recs := []recording{}
	for rows.Next() {
		var x recording
		rows.Scan(&x.ID, &x.ChannelID, &x.Channel, &x.Title, &x.Desc, &x.Start, &x.Stop, &x.Status, &x.Size, &x.Error, &x.User, &x.Series, &x.MediaID, &x.Position, &x.Watched, &x.Duration)
		recs = append(recs, x)
	}
	type rule struct {
		ID        int64  `json:"id"`
		ChannelID int64  `json:"channelId"`
		Channel   string `json:"channel"`
		Title     string `json:"title"`
	}
	rules := []rule{}
	if rr, err := s.DB.Query(`SELECT r.id,r.channel_id,c.name,r.title FROM live_rules r JOIN live_channels c ON c.id=r.channel_id ORDER BY r.title`); err == nil {
		defer rr.Close()
		for rr.Next() {
			var x rule
			rr.Scan(&x.ID, &x.ChannelID, &x.Channel, &x.Title)
			rules = append(rules, x)
		}
	}
	writeJSON(w, 200, map[string]any{"recordings": recs, "rules": rules, "canRecord": s.canRecord(u)})
}

func (s *Server) addRecording(w http.ResponseWriter, r *http.Request) {
	s.dvrInit()
	u := userFrom(r)
	if !s.canRecord(u) {
		fail(w, 403, "only an administrator can record on this server")
		return
	}
	var b struct {
		ChannelID int64  `json:"channelId"`
		Start     int64  `json:"start"`
		Stop      int64  `json:"stop"`
		Title     string `json:"title"`
		Desc      string `json:"desc"`
		Minutes   int    `json:"minutes"` // "record now for this long" when there is no guide
		Series    bool   `json:"series"`
	}
	if !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
	var chName string
	if s.DB.QueryRow(`SELECT name FROM live_channels WHERE id=?`, b.ChannelID).Scan(&chName) != nil {
		fail(w, 404, "channel not found")
		return
	}
	now := time.Now().Unix()
	if b.Minutes > 0 {
		b.Start, b.Stop = now, now+int64(b.Minutes)*60
	}
	b.Title = strings.TrimSpace(b.Title)
	if b.Title == "" {
		b.Title = chName
	}
	if b.Stop <= now+20 || b.Stop <= b.Start || b.Stop-b.Start > 12*3600 {
		fail(w, 400, "that programme is already over, or is longer than 12 hours")
		return
	}
	var ruleID int64
	if b.Series {
		s.DB.Exec(`INSERT OR IGNORE INTO live_rules(channel_id,title,user,created_at) VALUES(?,?,?,?)`, b.ChannelID, b.Title, u.Name, now)
		s.DB.QueryRow(`SELECT id FROM live_rules WHERE channel_id=? AND title=?`, b.ChannelID, b.Title).Scan(&ruleID)
	}
	var id int64
	var status string
	// Booking by hand undoes an earlier "don't record this episode".
	s.DB.Exec(`DELETE FROM live_recordings WHERE channel_id=? AND start=? AND status='cancelled'`, b.ChannelID, b.Start)
	if s.DB.QueryRow(`SELECT id,status FROM live_recordings WHERE channel_id=? AND start=? AND status IN('scheduled','recording')`, b.ChannelID, b.Start).Scan(&id, &status) == nil {
		if ruleID != 0 {
			s.DB.Exec(`UPDATE live_recordings SET rule_id=? WHERE id=?`, ruleID, id)
		}
	} else {
		// Each recording is an ffmpeg and a provider connection (or tuner) for hours: as many at
		// the same time as channels can be watched at once, and a sane number booked per person.
		var overlap, mine int
		s.DB.QueryRow(`SELECT COUNT(*) FROM live_recordings WHERE status IN('scheduled','recording') AND start<? AND stop>?`, b.Stop, b.Start).Scan(&overlap)
		s.DB.QueryRow(`SELECT COUNT(*) FROM live_recordings WHERE status='scheduled' AND user=?`, u.Name).Scan(&mine)
		if overlap >= livetv.MaxStreams {
			fail(w, 409, fmt.Sprintf("%d recordings are already booked for that time, the most this server records at once.", overlap))
			return
		}
		if mine >= 500 {
			fail(w, 409, "You have 500 recordings booked already. Cancel some first.")
			return
		}
		b.Title, b.Desc = clip(b.Title, 200), clip(strings.TrimSpace(b.Desc), 4000)
		res, err := s.DB.Exec(`INSERT INTO live_recordings(channel_id,channel,title,descr,start,stop,user,rule_id,created_at) VALUES(?,?,?,?,?,?,?,?,?)`,
			b.ChannelID, chName, b.Title, strings.TrimSpace(b.Desc), b.Start, b.Stop, u.Name, ruleID, now)
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		id, _ = res.LastInsertId()
	}
	if b.Series {
		s.applyRules()
	}
	s.startDue(s.dvrCtx) // do not wait for the next tick when it should start right now
	writeJSON(w, 201, map[string]any{"id": id, "ruleId": ruleID})
}

// delRecording cancels a scheduled recording, stops a running one (keeping what it has),
// or deletes a finished one together with its file.
func (s *Server) delRecording(w http.ResponseWriter, r *http.Request) {
	s.dvrInit()
	if !s.canRecord(userFrom(r)) {
		fail(w, 403, "only an administrator can manage recordings on this server")
		return
	}
	id := pathID(r)
	var status, file string
	var mediaID int64
	if err := s.DB.QueryRow(`SELECT status,file,media_id FROM live_recordings WHERE id=?`, id).Scan(&status, &file, &mediaID); err != nil {
		fail(w, 404, "recording not found")
		return
	}
	s.dvr.mu.Lock()
	cancel := s.dvr.active[id]
	s.dvr.mu.Unlock()
	if cancel != nil { // running: stop it; the part recorded so far is kept as a finished recording
		s.DB.Exec(`UPDATE live_recordings SET stop=? WHERE id=?`, time.Now().Unix(), id)
		cancel()
		writeJSON(w, 200, map[string]string{"result": "stopped"})
		return
	}
	// Only ever delete a file that sits in the recordings folder and that Aurora itself made.
	if file != "" && strings.HasSuffix(file, ".ts") && under(file, s.dvrFolder()) && filepath.Dir(file) == filepath.Clean(s.dvrFolder()) {
		if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
			fail(w, 500, "the recording's file could not be deleted; it may be open in another program")
			return
		}
	}
	if mediaID != 0 {
		s.DB.Exec(`DELETE FROM media WHERE id=? AND kind='recording'`, mediaID)
	}
	var rule int64
	s.DB.QueryRow(`SELECT rule_id FROM live_recordings WHERE id=?`, id).Scan(&rule)
	if rule > 0 { // keep a note, or the series rule books the same episode again within a minute
		s.DB.Exec(`UPDATE live_recordings SET status='cancelled',file='',media_id=0,size=0 WHERE id=?`, id)
	} else {
		s.DB.Exec(`DELETE FROM live_recordings WHERE id=?`, id)
	}
	writeJSON(w, 200, map[string]string{"result": "deleted"})
}

func (s *Server) delRule(w http.ResponseWriter, r *http.Request) {
	s.dvrInit()
	if !s.canRecord(userFrom(r)) {
		fail(w, 403, "only an administrator can manage recordings on this server")
		return
	}
	id := pathID(r)
	s.DB.Exec(`DELETE FROM live_recordings WHERE rule_id=? AND status='scheduled'`, id) // episodes not yet started
	s.DB.Exec(`UPDATE live_recordings SET rule_id=0 WHERE rule_id=?`, id)
	s.DB.Exec(`DELETE FROM live_rules WHERE id=?`, id)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) getDVR(w http.ResponseWriter, r *http.Request) {
	s.dvrInit()
	var n int
	var bytes sql.NullInt64
	s.DB.QueryRow(`SELECT COUNT(*),SUM(size) FROM live_recordings WHERE status='done'`).Scan(&n, &bytes)
	writeJSON(w, 200, map[string]any{"folder": s.dvrFolder(), "custom": strings.TrimSpace(s.Cfg.DVRFolder) != "", "allUsers": s.Cfg.DVRAllUsers,
		"before": s.Cfg.DVRBefore, "after": s.Cfg.DVRAfter, "count": n, "size": bytes.Int64})
}

func (s *Server) putDVR(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Folder   string `json:"folder"`
		AllUsers bool   `json:"allUsers"`
		Before   int    `json:"before"`
		After    int    `json:"after"`
	}
	if !readJSON(r, &b) || b.Before < 0 || b.Before > 30 || b.After < 0 || b.After > 120 {
		fail(w, 400, "start early can be 0 to 30 minutes and end late 0 to 120")
		return
	}
	b.Folder = strings.TrimSpace(b.Folder)
	if b.Folder != "" {
		b.Folder = filepath.Clean(b.Folder)
		if st, err := os.Stat(b.Folder); err != nil || !st.IsDir() {
			fail(w, 400, "that folder does not exist")
			return
		}
	}
	c := s.Cfg
	c.Lock()
	c.DVRFolder, c.DVRAllUsers, c.DVRBefore, c.DVRAfter = b.Folder, b.AllUsers, b.Before, b.After
	c.Unlock()
	if err := c.Save(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- grid guide ----

type guideProg struct {
	Title string `json:"title"`
	Desc  string `json:"desc,omitempty"`
	Start int64  `json:"start"`
	Stop  int64  `json:"stop"`
	Rec   string `json:"rec,omitempty"` // scheduled | recording | done
	RecID int64  `json:"recId,omitempty"`
}

type guideRow struct {
	liveChannel
	Programs []guideProg `json:"programs"`
}

// liveGrid returns a page of channels with everything on them in a time window.
func (s *Server) liveGrid(w http.ResponseWriter, r *http.Request) {
	s.dvrInit()
	q := r.URL.Query()
	from, _ := strconv.ParseInt(q.Get("from"), 10, 64)
	hours, _ := strconv.Atoi(q.Get("hours"))
	if hours <= 0 || hours > 12 {
		hours = 3
	}
	if from <= 0 {
		from = time.Now().Unix() / 1800 * 1800
	}
	to := from + int64(hours)*3600
	chans, total, err := s.queryChannels(r, 40)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	now := time.Now().Unix()
	out := make([]guideRow, 0, len(chans))
	for _, c := range chans {
		row := guideRow{liveChannel: c, Programs: []guideProg{}}
		s.nowNext(&row.liveChannel, now)
		recs := map[int64]guideProg{}
		if rr, err := s.DB.Query(`SELECT id,start,status FROM live_recordings WHERE channel_id=? AND stop>? AND start<? AND status IN('scheduled','recording','done')`, c.ID, from, to); err == nil {
			for rr.Next() {
				var g guideProg
				rr.Scan(&g.RecID, &g.Start, &g.Rec)
				recs[g.Start] = g
			}
			rr.Close()
		}
		if c.tvg != "" {
			if pr, err := s.DB.Query(`SELECT title,descr,start,stop FROM live_programs WHERE source_id=? AND tvg_id=? AND stop>? AND start<? ORDER BY start LIMIT 80`, c.source, c.tvg, from, to); err == nil {
				for pr.Next() {
					var g guideProg
					pr.Scan(&g.Title, &g.Desc, &g.Start, &g.Stop)
					if x, ok := recs[g.Start]; ok {
						g.Rec, g.RecID = x.Rec, x.RecID
					}
					row.Programs = append(row.Programs, g)
				}
				pr.Close()
			}
		}
		out = append(out, row)
	}
	var lo, hi sql.NullInt64
	s.DB.QueryRow(`SELECT MIN(start),MAX(stop) FROM live_programs`).Scan(&lo, &hi)
	writeJSON(w, 200, map[string]any{"from": from, "to": to, "total": total, "channels": out, "guideFrom": lo.Int64, "guideTo": hi.Int64, "canRecord": s.canRecord(userFrom(r))})
}

// clip cuts text to at most n characters (not bytes), so a name is never cut inside a letter.
func clip(t string, n int) string {
	r := []rune(t)
	if len(r) <= n {
		return t
	}
	return string(r[:n])
}
