package server

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/livetv"
)

// LiveSchema holds the tables for live TV. Channels keep their id across refreshes
// (source + key is unique) so favourites keep pointing at the right channel.
const liveSchema = `
CREATE TABLE IF NOT EXISTS live_sources(
  id INTEGER PRIMARY KEY, kind TEXT NOT NULL, name TEXT NOT NULL, url TEXT NOT NULL,
  username TEXT NOT NULL DEFAULT '', password TEXT NOT NULL DEFAULT '', epg_url TEXT NOT NULL DEFAULT '', epg_auto TEXT NOT NULL DEFAULT '',
  last_at INTEGER NOT NULL DEFAULT 0, last_error TEXT NOT NULL DEFAULT '', guide_at INTEGER NOT NULL DEFAULT 0, guide_error TEXT NOT NULL DEFAULT '');
CREATE TABLE IF NOT EXISTS live_channels(
  id INTEGER PRIMARY KEY, source_id INTEGER NOT NULL REFERENCES live_sources(id) ON DELETE CASCADE,
  key TEXT NOT NULL, name TEXT NOT NULL, number TEXT NOT NULL DEFAULT '', logo TEXT NOT NULL DEFAULT '', grp TEXT NOT NULL DEFAULT '',
  tvg_id TEXT NOT NULL DEFAULT '', url TEXT NOT NULL, sort INTEGER NOT NULL DEFAULT 0, seen INTEGER NOT NULL DEFAULT 0,
  UNIQUE(source_id, key));
CREATE INDEX IF NOT EXISTS live_channels_grp ON live_channels(grp);
CREATE TABLE IF NOT EXISTS live_programs(
  source_id INTEGER NOT NULL REFERENCES live_sources(id) ON DELETE CASCADE, tvg_id TEXT NOT NULL,
  start INTEGER NOT NULL, stop INTEGER NOT NULL, title TEXT NOT NULL, descr TEXT NOT NULL DEFAULT '');
CREATE INDEX IF NOT EXISTS live_programs_ch ON live_programs(source_id, tvg_id, start);
CREATE TABLE IF NOT EXISTS live_favs(
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  channel_id INTEGER NOT NULL REFERENCES live_channels(id) ON DELETE CASCADE, PRIMARY KEY(user_id, channel_id));
`

// StopProcesses ends every conversion and live stream, so no converter outlives the server
// (a stopped or restarting server would otherwise leave them holding tuners and connections).
func (s *Server) StopProcesses() {
	s.TC.StopAll()
	s.live().StopAll()
}

func (s *Server) live() *livetv.Streams {
	s.liveOnce.Do(func() {
		s.DB.Exec(liveSchema)
		s.liveStreams = livetv.NewStreams(filepath.Join(s.Cfg.DataDir, "live"), s.ffmpeg, s.ffprobe, s.HWEncoder)
	})
	return s.liveStreams
}

// ---- sources (administrators) ----

type liveSource struct {
	ID         int64  `json:"id"`
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	URL        string `json:"url"`
	Username   string `json:"username"`
	Password   string `json:"password,omitempty"` // accepted when adding; never sent back
	EPG        string `json:"epgUrl"`
	Channels   int    `json:"channels"`
	Programs   int    `json:"programs"`
	LastAt     int64  `json:"lastAt"`
	LastError  string `json:"lastError"`
	GuideAt    int64  `json:"guideAt"`
	GuideError string `json:"guideError"`
	HasGuide   bool   `json:"hasGuide"`
	Busy       bool   `json:"busy"`
}

var secretInURL = regexp.MustCompile(`(?i)((?:password|pass|token|key)=)[^&]+`)

func (s *Server) listLiveSources(w http.ResponseWriter, r *http.Request) {
	s.live()
	rows, err := s.DB.Query(`SELECT s.id,s.kind,s.name,s.url,s.username,s.epg_url,s.epg_auto,s.last_at,s.last_error,s.guide_at,s.guide_error,
		(SELECT COUNT(*) FROM live_channels c WHERE c.source_id=s.id),(SELECT COUNT(*) FROM live_programs p WHERE p.source_id=s.id) FROM live_sources s ORDER BY s.id`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := []liveSource{}
	for rows.Next() {
		var x liveSource
		var auto string
		rows.Scan(&x.ID, &x.Kind, &x.Name, &x.URL, &x.Username, &x.EPG, &auto, &x.LastAt, &x.LastError, &x.GuideAt, &x.GuideError, &x.Channels, &x.Programs)
		x.HasGuide = x.EPG != "" || auto != ""
		x.URL, x.EPG = secretInURL.ReplaceAllString(x.URL, "${1}•••"), secretInURL.ReplaceAllString(x.EPG, "${1}•••")
		_, x.Busy = s.liveBusy.Load(x.ID)
		out = append(out, x)
	}
	writeJSON(w, 200, out)
}

func (s *Server) addLiveSource(w http.ResponseWriter, r *http.Request) {
	s.live()
	var b liveSource
	if !readJSON(r, &b) {
		fail(w, 400, "bad request")
		return
	}
	b.Name, b.URL, b.EPG, b.Username = strings.TrimSpace(b.Name), strings.TrimSpace(b.URL), strings.TrimSpace(b.EPG), strings.TrimSpace(b.Username)
	if b.Kind != "m3u" && b.Kind != "xtream" && b.Kind != "hdhr" {
		fail(w, 400, "choose what kind of source this is")
		return
	}
	if b.URL == "" {
		fail(w, 400, "an address is required")
		return
	}
	if b.Name == "" {
		b.Name = map[string]string{"m3u": "Playlist", "xtream": "Xtream account", "hdhr": "HDHomeRun tuner"}[b.Kind]
	}
	// Try it before saving, so a wrong address or password is reported straight away.
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	chans, epg, err := livetv.Fetch(ctx, livetv.Source{Kind: b.Kind, URL: b.URL, Username: b.Username, Password: b.Password})
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	res, err := s.DB.Exec(`INSERT INTO live_sources(kind,name,url,username,password,epg_url,epg_auto) VALUES(?,?,?,?,?,?,?)`, b.Kind, b.Name, b.URL, b.Username, b.Password, b.EPG, epg)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	if err := s.storeChannels(id, chans); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.logEvent("library", "info", userFrom(r).Name, fmt.Sprintf("Live TV source “%s” added", b.Name), fmt.Sprintf("%d channels", len(chans)))
	go s.refreshGuide(context.Background(), id)
	writeJSON(w, 201, map[string]any{"id": id, "channels": len(chans)})
}

func (s *Server) delLiveSource(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	ids := map[int64]bool{}
	if rows, err := s.DB.Query(`SELECT id FROM live_channels WHERE source_id=?`, id); err == nil {
		for rows.Next() {
			var c int64
			rows.Scan(&c)
			ids[c] = true
		}
		rows.Close()
	}
	s.live().Stop(func(c int64) bool { return ids[c] })
	s.DB.Exec(`DELETE FROM live_sources WHERE id=?`, id)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) refreshLiveSource(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	go s.refreshSource(context.Background(), id)
	writeJSON(w, 202, map[string]bool{"started": true})
}

func (s *Server) discoverTuners(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, livetv.Discover(r.Context()))
}

func (s *Server) storeChannels(source int64, chans []livetv.Channel) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stamp := time.Now().UnixNano()
	st, err := tx.Prepare(`INSERT INTO live_channels(source_id,key,name,number,logo,grp,tvg_id,url,sort,seen) VALUES(?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(source_id,key) DO UPDATE SET name=excluded.name,number=excluded.number,logo=excluded.logo,grp=excluded.grp,
		tvg_id=CASE WHEN excluded.tvg_id!='' THEN excluded.tvg_id ELSE live_channels.tvg_id END,url=excluded.url,sort=excluded.sort,seen=excluded.seen`)
	if err != nil {
		return err
	}
	defer st.Close()
	for i, c := range chans {
		if _, err := st.Exec(source, c.Key, c.Name, c.Number, c.Logo, c.Group, c.TvgID, c.URL, i, stamp); err != nil {
			return err
		}
	}
	// A channel whose address changed (some providers put a fresh token in every address) is the
	// channel with the same name in this refresh: its series rules, favourites and bookings follow it.
	same := `(SELECT n.id FROM live_channels n JOIN live_channels o ON o.id=%s.channel_id
		WHERE n.source_id=o.source_id AND n.seen=? AND n.name=o.name ORDER BY n.sort LIMIT 1)`
	gone := `channel_id IN (SELECT id FROM live_channels WHERE source_id=? AND seen!=?)`
	for _, t := range []string{"live_rules", "live_favs"} {
		tx.Exec(`UPDATE OR IGNORE `+t+` SET channel_id=`+fmt.Sprintf(same, t)+` WHERE `+gone+` AND `+fmt.Sprintf(same, t)+` IS NOT NULL`, stamp, source, stamp, stamp)
	}
	tx.Exec(`UPDATE live_recordings SET channel_id=`+fmt.Sprintf(same, "live_recordings")+` WHERE status='scheduled' AND `+gone+` AND `+fmt.Sprintf(same, "live_recordings")+` IS NOT NULL`, stamp, source, stamp, stamp)
	tx.Exec(`DELETE FROM live_channels WHERE source_id=? AND seen!=?`, source, stamp) // channels the source dropped
	tx.Exec(`UPDATE live_sources SET last_at=?,last_error='' WHERE id=?`, time.Now().Unix(), source)
	return tx.Commit()
}

// refreshSource reloads one source's channels and then its guide.
func (s *Server) refreshSource(ctx context.Context, id int64) error {
	s.live()
	if _, busy := s.liveBusy.LoadOrStore(id, true); busy {
		return nil
	}
	var src livetv.Source
	if err := s.DB.QueryRow(`SELECT kind,url,username,password FROM live_sources WHERE id=?`, id).Scan(&src.Kind, &src.URL, &src.Username, &src.Password); err != nil {
		s.liveBusy.Delete(id)
		return err
	}
	c, cancel := context.WithTimeout(ctx, 5*time.Minute)
	chans, epg, err := livetv.Fetch(c, src)
	cancel()
	if err == nil {
		err = s.storeChannels(id, chans)
	}
	if err != nil {
		s.DB.Exec(`UPDATE live_sources SET last_error=? WHERE id=?`, err.Error(), id) // the old channels stay usable
	} else if epg != "" {
		s.DB.Exec(`UPDATE live_sources SET epg_auto=? WHERE id=?`, epg, id)
	}
	s.liveBusy.Delete(id)
	s.refreshGuide(ctx, id)
	return err
}

// refreshGuide downloads the programme guide for a source: the next two days.
func (s *Server) refreshGuide(ctx context.Context, id int64) {
	if _, busy := s.liveBusy.LoadOrStore(id, true); busy {
		return
	}
	defer s.liveBusy.Delete(id)
	var epg, auto string
	if s.DB.QueryRow(`SELECT epg_url,epg_auto FROM live_sources WHERE id=?`, id).Scan(&epg, &auto) != nil {
		return
	}
	if epg == "" {
		epg = auto
	}
	if epg == "" {
		return
	}
	c, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	now := time.Now()
	g, err := livetv.FetchGuide(c, epg, now.Add(-2*time.Hour), now.Add(48*time.Hour))
	if err != nil {
		s.DB.Exec(`UPDATE live_sources SET guide_error=? WHERE id=?`, err.Error(), id)
		return
	}
	var had int
	s.DB.QueryRow(`SELECT COUNT(*) FROM live_programs WHERE source_id=? AND stop>?`, id, now.Unix()).Scan(&had)
	if g.Partial && had > 0 { // a download cut short does not replace a whole guide with part of one
		log.Printf("live tv: the guide for source %d was cut short; keeping the one from before", id)
		s.DB.Exec(`UPDATE live_sources SET guide_error=? WHERE id=?`, "The last download of the guide was cut short; the one from before is kept.", id)
		return
	}
	// Only keep programmes for channels this source really has; guides often cover thousands more.
	want := map[string]bool{}
	rows, err := s.DB.Query(`SELECT id,tvg_id,name FROM live_channels WHERE source_id=?`, id)
	if err != nil {
		return
	}
	type fix struct {
		id  int64
		tvg string
	}
	var fixes []fix
	for rows.Next() {
		var cid int64
		var tvg, name string
		rows.Scan(&cid, &tvg, &name)
		if tvg == "" { // no id in the playlist: match the guide by the channel's name
			if tvg = g.Names[strings.ToLower(strings.TrimSpace(name))]; tvg != "" {
				fixes = append(fixes, fix{cid, tvg})
			}
		}
		if tvg != "" {
			want[tvg] = true
		}
	}
	rows.Close()
	tx, err := s.DB.Begin()
	if err != nil {
		return
	}
	defer tx.Rollback()
	for _, f := range fixes {
		tx.Exec(`UPDATE live_channels SET tvg_id=? WHERE id=?`, f.tvg, f.id)
	}
	tx.Exec(`DELETE FROM live_programs WHERE source_id=?`, id)
	st, err := tx.Prepare(`INSERT INTO live_programs(source_id,tvg_id,start,stop,title,descr) VALUES(?,?,?,?,?,?)`)
	if err != nil {
		return
	}
	defer st.Close()
	n := 0
	for _, p := range g.Programs {
		if want[p.Channel] {
			st.Exec(id, p.Channel, p.Start, p.Stop, p.Title, p.Desc)
			n++
		}
	}
	tx.Exec(`UPDATE live_sources SET guide_at=?,guide_error='' WHERE id=?`, now.Unix(), id)
	if tx.Commit() == nil {
		log.Printf("live tv: guide for source %d loaded, %d programmes", id, n)
	}
}

// refreshAllLive is the scheduled task.
func (s *Server) refreshAllLive(ctx context.Context) (string, error) {
	if !s.PassOK() {
		return "Skipped: live TV is part of Aurora Pass", nil
	}
	s.live()
	rows, err := s.DB.Query(`SELECT id FROM live_sources`)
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
	if len(ids) == 0 {
		return "No live TV sources", nil
	}
	bad := 0
	for _, id := range ids {
		if s.refreshSource(ctx, id) != nil {
			bad++
		}
	}
	var n int
	s.DB.QueryRow(`SELECT COUNT(*) FROM live_channels`).Scan(&n)
	if bad > 0 {
		return "", fmt.Errorf("%d of %d sources could not be refreshed; their old channels were kept", bad, len(ids))
	}
	return fmt.Sprintf("%d channels from %d sources", n, len(ids)), nil
}

// ---- channels (everyone) ----

type liveProg struct {
	Title string `json:"title"`
	Desc  string `json:"desc,omitempty"`
	Start int64  `json:"start"`
	Stop  int64  `json:"stop"`
}

type liveChannel struct {
	ID       int64     `json:"id"`
	Name     string    `json:"name"`
	Number   string    `json:"number"`
	Logo     bool      `json:"logo"`
	Group    string    `json:"group"`
	Fav      bool      `json:"fav"`
	Now      *liveProg `json:"now,omitempty"`
	Next     *liveProg `json:"next,omitempty"`
	Watching int       `json:"watching,omitempty"`
	source   int64
	tvg      string
}

func (s *Server) nowNext(c *liveChannel, now int64) {
	if c.tvg == "" {
		return
	}
	rows, err := s.DB.Query(`SELECT title,start,stop FROM live_programs WHERE source_id=? AND tvg_id=? AND stop>? ORDER BY start LIMIT 2`, c.source, c.tvg, now)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		p := &liveProg{}
		rows.Scan(&p.Title, &p.Start, &p.Stop)
		if p.Start <= now && c.Now == nil {
			c.Now = p
		} else if c.Next == nil {
			c.Next = p
		}
	}
}

// queryChannels reads one page of channels using the filters in the request.
func (s *Server) queryChannels(r *http.Request, defLimit int) ([]liveChannel, int, error) {
	s.live()
	q, u := r.URL.Query(), userFrom(r)
	where, args := []string{"1=1"}, []any{u.ID}
	if g, ok := q["group"]; ok {
		where, args = append(where, "c.grp=?"), append(args, g[0])
	}
	if t := strings.TrimSpace(q.Get("q")); t != "" {
		where, args = append(where, "c.name LIKE ?"), append(args, "%"+t+"%")
	}
	if q.Get("fav") == "1" {
		where = append(where, "f.user_id IS NOT NULL")
	}
	if id, _ := strconv.ParseInt(q.Get("id"), 10, 64); id > 0 {
		where, args = append(where, "c.id=?"), append(args, id)
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = defLimit
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	if offset < 0 {
		offset = 0
	}
	cond := strings.Join(where, " AND ")
	from := ` FROM live_channels c LEFT JOIN live_favs f ON f.channel_id=c.id AND f.user_id=? WHERE ` + cond
	var total int
	s.DB.QueryRow(`SELECT COUNT(*)`+from, args...).Scan(&total)
	rows, err := s.DB.Query(`SELECT c.id,c.name,c.number,c.logo!='',c.grp,f.user_id IS NOT NULL,c.source_id,c.tvg_id`+from+` ORDER BY c.source_id,c.sort LIMIT ? OFFSET ?`, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []liveChannel{}
	for rows.Next() {
		var c liveChannel
		rows.Scan(&c.ID, &c.Name, &c.Number, &c.Logo, &c.Group, &c.Fav, &c.source, &c.tvg)
		out = append(out, c)
	}
	return out, total, nil
}

func (s *Server) listLiveChannels(w http.ResponseWriter, r *http.Request) {
	out, total, err := s.queryChannels(r, 60)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	now, watching := time.Now().Unix(), s.live().Watching()
	for i := range out {
		s.nowNext(&out[i], now)
		out[i].Watching = watching[out[i].ID]
	}
	writeJSON(w, 200, map[string]any{"total": total, "channels": out})
}

func (s *Server) listLiveGroups(w http.ResponseWriter, r *http.Request) {
	s.live()
	type grp struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	out := []grp{}
	rows, err := s.DB.Query(`SELECT grp,COUNT(*) FROM live_channels GROUP BY grp ORDER BY MIN(source_id),MIN(sort)`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var g grp
			rows.Scan(&g.Name, &g.Count)
			out = append(out, g)
		}
	}
	var total, favs int
	s.DB.QueryRow(`SELECT COUNT(*) FROM live_channels`).Scan(&total)
	s.DB.QueryRow(`SELECT COUNT(*) FROM live_favs WHERE user_id=?`, userFrom(r).ID).Scan(&favs)
	writeJSON(w, 200, map[string]any{"total": total, "favourites": favs, "groups": out})
}

func (s *Server) liveGuide(w http.ResponseWriter, r *http.Request) {
	s.live()
	var source int64
	var tvg string
	if s.DB.QueryRow(`SELECT source_id,tvg_id FROM live_channels WHERE id=?`, pathID(r)).Scan(&source, &tvg) != nil {
		fail(w, 404, "channel not found")
		return
	}
	out := []liveProg{}
	if tvg != "" {
		rows, err := s.DB.Query(`SELECT title,descr,start,stop FROM live_programs WHERE source_id=? AND tvg_id=? AND stop>? ORDER BY start LIMIT 40`, source, tvg, time.Now().Unix())
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var p liveProg
				rows.Scan(&p.Title, &p.Desc, &p.Start, &p.Stop)
				out = append(out, p)
			}
		}
	}
	writeJSON(w, 200, out)
}

func (s *Server) setLiveFav(w http.ResponseWriter, r *http.Request) {
	s.live()
	if r.Method == "DELETE" {
		s.DB.Exec(`DELETE FROM live_favs WHERE user_id=? AND channel_id=?`, userFrom(r).ID, pathID(r))
	} else if _, err := s.DB.Exec(`INSERT OR IGNORE INTO live_favs(user_id,channel_id) VALUES(?,?)`, userFrom(r).ID, pathID(r)); err != nil {
		fail(w, 404, "channel not found")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// logoClient fetches channel logos, whose addresses come from the provider's playlist: never
// from a link-local address (where clouds and routers keep their own settings), also after a
// redirect. Logos from tuner software on this PC or the home network still load.
var logoClient = &http.Client{Timeout: 15 * time.Second, Transport: &http.Transport{
	Proxy: http.ProxyFromEnvironment,
	DialContext: (&net.Dialer{Timeout: 10 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		host, _, _ := net.SplitHostPort(address)
		if ip := net.ParseIP(host); ip == nil || ip.IsLinkLocalUnicast() || ip.IsUnspecified() || ip.IsMulticast() {
			return errors.New("not a logo address")
		}
		return nil
	}}).DialContext,
}}

// liveLogo fetches a channel's logo through the server, so a secure page can show logos
// that the provider only serves over plain http.
func (s *Server) liveLogo(w http.ResponseWriter, r *http.Request) {
	s.live()
	var logo string
	s.DB.QueryRow(`SELECT logo FROM live_channels WHERE id=?`, pathID(r)).Scan(&logo)
	if !strings.HasPrefix(logo, "http://") && !strings.HasPrefix(logo, "https://") {
		http.NotFound(w, r)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), "GET", logo, nil)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	req.Header.Set("User-Agent", livetv.UserAgent)
	resp, err := logoClient.Do(req)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer resp.Body.Close()
	ct := resp.Header.Get("Content-Type")
	if resp.StatusCode != 200 || !strings.HasPrefix(ct, "image/") || strings.Contains(ct, "svg") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "private, max-age=604800")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	io.Copy(w, io.LimitReader(resp.Body, 2<<20))
}

// ---- watching ----

var liveFile = regexp.MustCompile(`^(index\.m3u8|seg\d+\.ts)$`)

func viewerOf(r *http.Request) string {
	return fmt.Sprintf("%d|%s|%s", userFrom(r).ID, remoteIP(r), r.UserAgent())
}

func (s *Server) liveHLS(w http.ResponseWriter, r *http.Request) {
	id, file := pathID(r), r.PathValue("file")
	if !liveFile.MatchString(file) {
		http.NotFound(w, r)
		return
	}
	st := s.live()
	if file != "index.m3u8" {
		st.Touch(id, viewerOf(r))
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, filepath.Join(st.Dir, fmt.Sprint(id), file))
		return
	}
	var name, url string
	if err := s.DB.QueryRow(`SELECT name,url FROM live_channels WHERE id=?`, id).Scan(&name, &url); err != nil {
		if err == sql.ErrNoRows {
			fail(w, 404, "channel not found")
		} else {
			fail(w, 500, err.Error())
		}
		return
	}
	fresh := st.Mode(id) == ""
	dir, err := st.Open(id, url, viewerOf(r))
	if err == nil {
		err = st.Wait(id, 40*time.Second)
	}
	if errors.Is(err, livetv.ErrBusy) {
		fail(w, 503, "Too many channels are being watched at once on this server. Stop one, then try again.")
		return
	}
	if err != nil {
		msg := secretInURL.ReplaceAllString(err.Error(), "${1}•••")
		log.Printf("live tv: %q failed: %s", name, msg)
		msg = plainLiveError(msg)
		fail(w, 502, msg)
		return
	}
	if fresh {
		s.logEvent("play", "info", userFrom(r).Name, fmt.Sprintf("%s is watching %s", userFrom(r).Name, name), "Live TV · "+map[string]string{"copy": "Direct", "convert": "Converting video", "audio": "Radio"}[st.Mode(id)])
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	http.ServeFile(w, r, filepath.Join(dir, "index.m3u8"))
}

func (s *Server) liveStop(w http.ResponseWriter, r *http.Request) {
	s.live().Leave(pathID(r), viewerOf(r))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// plainLiveError turns the converter's technical complaint into something a viewer can act on.
// The technical text goes to the log only, so an account address is never shown on screen.
func plainLiveError(msg string) string {
	switch {
	case strings.Contains(msg, "not installed"), strings.Contains(msg, "too long"), strings.Contains(msg, "not sending"):
		return msg
	case strings.Contains(msg, "401"), strings.Contains(msg, "403"), strings.Contains(msg, "Forbidden"), strings.Contains(msg, "Unauthorized"):
		return "The provider refused this channel. The account may have expired, or it may already be in use on another device."
	case strings.Contains(msg, "404"), strings.Contains(msg, "Not Found"):
		return "The provider says this channel no longer exists. Refreshing the source in Settings may fix the list."
	case strings.Contains(msg, "503"), strings.Contains(msg, "All tuners"):
		return "Every tuner is busy. Stop watching on another device, then try again."
	case strings.Contains(msg, "refused"), strings.Contains(msg, "timed out"), strings.Contains(msg, "resolve"), strings.Contains(msg, "Server returned 5"):
		return "The provider is not answering right now. Try again in a moment."
	}
	return "The channel did not send a picture or sound Aurora could play."
}
