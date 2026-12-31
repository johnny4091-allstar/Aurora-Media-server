// Package dlna implements a minimal UPnP/DLNA MediaServer (SSDP discovery, ContentDirectory,
// ConnectionManager) so smart TVs, game consoles and VLC can browse and play the library.
package dlna

import (
	"database/sql"
	"encoding/xml"
	"fmt"
	"github.com/johnny4091-allstar/aurora-media-server/internal/scanner"
	"github.com/johnny4091-allstar/aurora-media-server/internal/webguard"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type Server struct {
	DB        *sql.DB
	Enabled   func() bool
	Name      func() string
	UUID      string
	Version   string
	Port      func() int
	FFmpeg    func() string
	VideoArgs func() []string // video encoder arguments for the live-transcode stream
}

// dlnaSlots limits the live conversions DLNA runs at once.
var dlnaSlots = make(chan struct{}, 3)

const (
	cdsType = "urn:schemas-upnp-org:service:ContentDirectory:1"
	cmType  = "urn:schemas-upnp-org:service:ConnectionManager:1"
	flags   = "DLNA.ORG_OP=01;DLNA.ORG_CI=0;DLNA.ORG_FLAGS=01700000000000000000000000000000"
)

// guard only answers LAN clients and only while DLNA is switched on.
func (s *Server) guard(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(host)
		proxied := r.Header.Get("X-Forwarded-For") != "" || r.Header.Get("Forwarded") != "" || r.Header.Get("X-Real-Ip") != "" || r.Header.Get("Cf-Connecting-Ip") != ""
		if !s.Enabled() || ip == nil || proxied || !(ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast()) || !webguard.ThisPC(r) { // ThisPC: not a website's name pointed here
			http.NotFound(w, r)
			return
		}
		h(w, r)
	}
}

// Register mounts all /dlna/ routes. thumb serves a poster frame for /dlna/thumb/{id}.
func (s *Server) Register(mux *http.ServeMux, thumb http.HandlerFunc) {
	mux.HandleFunc("GET /dlna/desc.xml", s.guard(s.desc))
	mux.HandleFunc("GET /dlna/cds.xml", s.guard(xmlHandler(cdsSCPD)))
	mux.HandleFunc("GET /dlna/cm.xml", s.guard(xmlHandler(cmSCPD)))
	mux.HandleFunc("POST /dlna/cds/control", s.guard(s.cdsControl))
	mux.HandleFunc("POST /dlna/cm/control", s.guard(s.cmControl))
	for _, p := range []string{"cds", "cm"} {
		mux.HandleFunc("SUBSCRIBE /dlna/"+p+"/event", s.guard(s.subscribe))
		mux.HandleFunc("UNSUBSCRIBE /dlna/"+p+"/event", s.guard(func(w http.ResponseWriter, r *http.Request) {}))
	}
	mux.HandleFunc("GET /dlna/media/{id}/{name}", s.guard(s.media))
	mux.HandleFunc("HEAD /dlna/media/{id}/{name}", s.guard(s.media))
	mux.HandleFunc("GET /dlna/transcode/{id}/{name}", s.guard(s.transcode))
	mux.HandleFunc("GET /dlna/thumb/{id}", s.guard(thumb))
}

func xmlHandler(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
		io.WriteString(w, body)
	}
}

func (s *Server) desc(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
	fmt.Fprintf(w, `<?xml version="1.0"?>
<root xmlns="urn:schemas-upnp-org:device-1-0" xmlns:dlna="urn:schemas-dlna-org:device-1-0"><specVersion><major>1</major><minor>0</minor></specVersion>
<device><dlna:X_DLNADOC>DMS-1.50</dlna:X_DLNADOC><deviceType>urn:schemas-upnp-org:device:MediaServer:1</deviceType>
<friendlyName>%s</friendlyName><manufacturer>Aurora</manufacturer><modelName>Aurora Media Server</modelName><modelNumber>%s</modelNumber><UDN>uuid:%s</UDN>
<serviceList>
<service><serviceType>%s</serviceType><serviceId>urn:upnp-org:serviceId:ContentDirectory</serviceId><SCPDURL>/dlna/cds.xml</SCPDURL><controlURL>/dlna/cds/control</controlURL><eventSubURL>/dlna/cds/event</eventSubURL></service>
<service><serviceType>%s</serviceType><serviceId>urn:upnp-org:serviceId:ConnectionManager</serviceId><SCPDURL>/dlna/cm.xml</SCPDURL><controlURL>/dlna/cm/control</controlURL><eventSubURL>/dlna/cm/event</eventSubURL></service>
</serviceList></device></root>`, html.EscapeString(s.Name()), html.EscapeString(s.Version), s.UUID, cdsType, cmType)
}

func (s *Server) subscribe(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("SID", "uuid:"+s.UUID+"-sub")
	w.Header().Set("TIMEOUT", "Second-1800")
}

// ---- SOAP ----

func soapArgs(r io.Reader) (action string, args map[string]string) {
	args = map[string]string{}
	d := xml.NewDecoder(io.LimitReader(r, 1<<20))
	depth := 0
	var key string
	for {
		tok, err := d.Token()
		if err != nil {
			return
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth == 3 { // Envelope > Body > Action
				action = t.Name.Local
			} else if depth == 4 {
				key = t.Name.Local
				args[key] = ""
			}
		case xml.CharData:
			if depth == 4 {
				args[key] += string(t)
			}
		case xml.EndElement:
			depth--
		}
	}
}

func soapReply(w http.ResponseWriter, service, action string, kv [][2]string) {
	w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
	w.Header().Set("EXT", "")
	var b strings.Builder
	fmt.Fprintf(&b, `<?xml version="1.0" encoding="utf-8"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/"><s:Body><u:%sResponse xmlns:u="%s">`, action, service)
	for _, p := range kv {
		fmt.Fprintf(&b, "<%s>%s</%s>", p[0], html.EscapeString(p[1]), p[0])
	}
	fmt.Fprintf(&b, `</u:%sResponse></s:Body></s:Envelope>`, action)
	io.WriteString(w, b.String())
}

func soapFault(w http.ResponseWriter, code int, desc string) {
	w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
	w.WriteHeader(500)
	fmt.Fprintf(w, `<?xml version="1.0"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><s:Fault><faultcode>s:Client</faultcode><faultstring>UPnPError</faultstring><detail><UPnPError xmlns="urn:schemas-upnp-org:control-1-0"><errorCode>%d</errorCode><errorDescription>%s</errorDescription></UPnPError></detail></s:Fault></s:Body></s:Envelope>`, code, html.EscapeString(desc))
}

func (s *Server) cmControl(w http.ResponseWriter, r *http.Request) {
	action, _ := soapArgs(r.Body)
	switch action {
	case "GetProtocolInfo":
		soapReply(w, cmType, action, [][2]string{{"Source", "http-get:*:video/mp4:*,http-get:*:video/x-matroska:*,http-get:*:video/mpeg:*,http-get:*:audio/mpeg:*,http-get:*:audio/flac:*"}, {"Sink", ""}})
	case "GetCurrentConnectionIDs":
		soapReply(w, cmType, action, [][2]string{{"ConnectionIDs", "0"}})
	case "GetCurrentConnectionInfo":
		soapReply(w, cmType, action, [][2]string{{"RcsID", "-1"}, {"AVTransportID", "-1"}, {"ProtocolInfo", ""}, {"PeerConnectionManager", ""}, {"PeerConnectionID", "-1"}, {"Direction", "Output"}, {"Status", "OK"}})
	default:
		soapFault(w, 401, "Invalid Action")
	}
}

func (s *Server) cdsControl(w http.ResponseWriter, r *http.Request) {
	action, a := soapArgs(r.Body)
	switch action {
	case "GetSystemUpdateID":
		soapReply(w, cdsType, action, [][2]string{{"Id", "1"}})
	case "GetSearchCapabilities":
		soapReply(w, cdsType, action, [][2]string{{"SearchCaps", ""}})
	case "GetSortCapabilities":
		soapReply(w, cdsType, action, [][2]string{{"SortCaps", ""}})
	case "Browse":
		start, _ := strconv.Atoi(a["StartingIndex"])
		count, _ := strconv.Atoi(a["RequestedCount"])
		base := "http://" + r.Host
		didl, n, total, err := s.Browse(a["ObjectID"], a["BrowseFlag"] == "BrowseMetadata", start, count, base)
		if err != nil {
			soapFault(w, 701, "No such object")
			return
		}
		soapReply(w, cdsType, action, [][2]string{{"Result", didl}, {"NumberReturned", strconv.Itoa(n)}, {"TotalMatches", strconv.Itoa(total)}, {"UpdateID", "1"}})
	default:
		soapFault(w, 401, "Invalid Action")
	}
}

// ---- content tree ----

type row struct {
	ID                                     int64
	Title, Path, Kind, Show, Artist, Album string
	Season, Episode, Year                  int
	Duration                               float64
	Size                                   int64
}

type container struct {
	ID, Parent, Title string
	Children          int
}

const itemCols = `id,title,path,kind,COALESCE(show,''),COALESCE(artist,''),COALESCE(album,''),COALESCE(season,0),COALESCE(episode,0),COALESCE(year,0),duration,size`

func (s *Server) items(where string, args ...any) []row {
	rows, err := s.DB.Query(`SELECT `+itemCols+` FROM media WHERE `+where, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []row
	for rows.Next() {
		var m row
		rows.Scan(&m.ID, &m.Title, &m.Path, &m.Kind, &m.Show, &m.Artist, &m.Album, &m.Season, &m.Episode, &m.Year, &m.Duration, &m.Size)
		out = append(out, m)
	}
	return out
}

func (s *Server) count(q string, args ...any) int {
	var n int
	s.DB.QueryRow(q, args...).Scan(&n)
	return n
}

func (s *Server) strs(q string, args ...any) []string {
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v string
		rows.Scan(&v)
		out = append(out, v)
	}
	return out
}

func esc(s string) string   { return url.QueryEscape(s) }
func unesc(s string) string { v, _ := url.QueryUnescape(s); return v }

// folder returns the container for id and its sub-containers / items.
func (s *Server) folder(id string) (self container, subs []container, items []row, ok bool) {
	switch {
	case id == "0":
		self = container{"0", "-1", "Aurora", 0}
		if n := s.count(`SELECT COUNT(*) FROM media WHERE kind='movie'`); n > 0 {
			subs = append(subs, container{"movies", "0", "Movies", n})
		}
		if n := s.count(`SELECT COUNT(DISTINCT show) FROM media WHERE kind='show'`); n > 0 {
			subs = append(subs, container{"shows", "0", "TV Shows", n})
		}
		if n := s.count(`SELECT COUNT(DISTINCT artist) FROM media WHERE kind='music'`); n > 0 {
			subs = append(subs, container{"music", "0", "Music", n})
		}
		self.Children = len(subs)
	case id == "movies":
		items = s.items(`kind='movie' ORDER BY title COLLATE NOCASE`)
		self = container{id, "0", "Movies", len(items)}
	case id == "shows":
		for _, n := range s.strs(`SELECT DISTINCT show FROM media WHERE kind='show' AND show<>'' ORDER BY show COLLATE NOCASE`) {
			subs = append(subs, container{"show:" + esc(n), "shows", n, s.count(`SELECT COUNT(*) FROM media WHERE show=?`, n)})
		}
		self = container{id, "0", "TV Shows", len(subs)}
	case strings.HasPrefix(id, "show:"):
		name := unesc(id[5:])
		items = s.items(`kind='show' AND show=? ORDER BY season,episode`, name)
		self = container{id, "shows", name, len(items)}
	case id == "music":
		for _, n := range s.strs(`SELECT DISTINCT COALESCE(artist,'') FROM media WHERE kind='music' ORDER BY 1 COLLATE NOCASE`) {
			subs = append(subs, container{"artist:" + esc(n), "music", orUnknown(n, "Unknown artist"), s.count(`SELECT COUNT(DISTINCT COALESCE(album,'')) FROM media WHERE kind='music' AND COALESCE(artist,'')=?`, n)})
		}
		self = container{id, "0", "Music", len(subs)}
	case strings.HasPrefix(id, "artist:"):
		name := unesc(id[7:])
		for _, n := range s.strs(`SELECT DISTINCT COALESCE(album,'') FROM media WHERE kind='music' AND COALESCE(artist,'')=? ORDER BY 1 COLLATE NOCASE`, name) {
			subs = append(subs, container{"album:" + esc(name) + "/" + esc(n), id, orUnknown(n, "Unknown album"), s.count(`SELECT COUNT(*) FROM media WHERE kind='music' AND COALESCE(artist,'')=? AND COALESCE(album,'')=?`, name, n)})
		}
		self = container{id, "music", orUnknown(name, "Unknown artist"), len(subs)}
	case strings.HasPrefix(id, "album:"):
		parts := strings.SplitN(id[6:], "/", 2)
		if len(parts) != 2 {
			return
		}
		artist, album := unesc(parts[0]), unesc(parts[1])
		items = s.items(`kind='music' AND COALESCE(artist,'')=? AND COALESCE(album,'')=? ORDER BY path`, artist, album)
		self = container{id, "artist:" + esc(artist), orUnknown(album, "Unknown album"), len(items)}
	default:
		return
	}
	return self, subs, items, true
}

func orUnknown(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

// Browse produces a DIDL-Lite document for ObjectID.
func (s *Server) Browse(id string, metadata bool, start, count int, base string) (didl string, n, total int, err error) {
	var b strings.Builder
	b.WriteString(`<DIDL-Lite xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/" xmlns:dlna="urn:schemas-dlna-org:metadata-1-0/">`)
	if strings.HasPrefix(id, "item:") {
		mid, _ := strconv.ParseInt(id[5:], 10, 64)
		it := s.items(`id=?`, mid)
		if len(it) == 0 {
			return "", 0, 0, fmt.Errorf("no such object")
		}
		writeItem(&b, it[0], it[0].parent(), base)
		b.WriteString(`</DIDL-Lite>`)
		return b.String(), 1, 1, nil
	}
	self, subs, items, ok := s.folder(id)
	if !ok {
		return "", 0, 0, fmt.Errorf("no such object")
	}
	if metadata {
		writeContainer(&b, self)
		b.WriteString(`</DIDL-Lite>`)
		return b.String(), 1, 1, nil
	}
	total = len(subs) + len(items)
	if start < 0 {
		start = 0
	}
	end := total
	if count > 0 && count < end-start {
		end = start + count
	}
	for i := start; i < end; i++ {
		if i < len(subs) {
			writeContainer(&b, subs[i])
		} else {
			writeItem(&b, items[i-len(subs)], self.ID, base)
		}
		n++
	}
	b.WriteString(`</DIDL-Lite>`)
	return b.String(), n, total, nil
}

func (m row) parent() string {
	switch m.Kind {
	case "movie":
		return "movies"
	case "show":
		return "show:" + esc(m.Show)
	}
	return "album:" + esc(m.Artist) + "/" + esc(m.Album)
}

func writeContainer(b *strings.Builder, c container) {
	fmt.Fprintf(b, `<container id="%s" parentID="%s" restricted="1" searchable="0" childCount="%d"><dc:title>%s</dc:title><upnp:class>object.container.storageFolder</upnp:class></container>`,
		html.EscapeString(c.ID), html.EscapeString(c.Parent), c.Children, html.EscapeString(c.Title))
}

var mimes = map[string]string{".mkv": "video/x-matroska", ".mp4": "video/mp4", ".m4v": "video/mp4", ".avi": "video/x-msvideo", ".mov": "video/quicktime", ".wmv": "video/x-ms-wmv",
	".ts": "video/mpeg", ".mpg": "video/mpeg", ".mpeg": "video/mpeg", ".webm": "video/webm", ".mp3": "audio/mpeg", ".flac": "audio/flac", ".m4a": "audio/mp4", ".aac": "audio/aac",
	".ogg": "audio/ogg", ".opus": "audio/opus", ".wav": "audio/wav", ".wma": "audio/x-ms-wma"}

func mimeOf(path string) string {
	if m := mimes[strings.ToLower(filepath.Ext(path))]; m != "" {
		return m
	}
	return "application/octet-stream"
}

func hms(sec float64) string {
	t := int(sec)
	return fmt.Sprintf("%d:%02d:%02d.000", t/3600, t%3600/60, t%60)
}

func writeItem(b *strings.Builder, m row, parent, base string) {
	title := m.Title
	class := "object.item.videoItem.movie"
	extra := ""
	switch m.Kind {
	case "show":
		class = "object.item.videoItem"
		title = fmt.Sprintf("S%02dE%02d · %s", m.Season, m.Episode, m.Title)
	case "music":
		class = "object.item.audioItem.musicTrack"
		extra = fmt.Sprintf(`<upnp:artist>%s</upnp:artist><dc:creator>%s</dc:creator><upnp:album>%s</upnp:album>`, html.EscapeString(m.Artist), html.EscapeString(m.Artist), html.EscapeString(m.Album))
	}
	name := url.PathEscape(filepath.Base(m.Path))
	fmt.Fprintf(b, `<item id="item:%d" parentID="%s" restricted="1"><dc:title>%s</dc:title><upnp:class>%s</upnp:class>%s`, m.ID, html.EscapeString(parent), html.EscapeString(title), class, extra)
	if m.Kind != "music" {
		fmt.Fprintf(b, `<upnp:albumArtURI>%s/dlna/thumb/%d</upnp:albumArtURI>`, base, m.ID)
	}
	dur := ""
	if m.Duration > 0 {
		dur = fmt.Sprintf(` duration="%s"`, hms(m.Duration))
	}
	fmt.Fprintf(b, `<res protocolInfo="http-get:*:%s:%s" size="%d"%s>%s/dlna/media/%d/%s</res>`, mimeOf(m.Path), flags, m.Size, dur, base, m.ID, name)
	if m.Kind != "music" { // second resource: live H.264/AAC MPEG-TS for TVs that cannot play the original
		fmt.Fprintf(b, `<res protocolInfo="http-get:*:video/mpeg:DLNA.ORG_OP=00;DLNA.ORG_CI=1;DLNA.ORG_FLAGS=01700000000000000000000000000000"%s>%s/dlna/transcode/%d/stream.ts</res>`, dur, base, m.ID)
	}
	b.WriteString(`</item>`)
}

// ---- media delivery ----

func (s *Server) path(r *http.Request) (string, bool) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var p string
	return p, s.DB.QueryRow(`SELECT path FROM media WHERE id=?`, id).Scan(&p) == nil && scanner.RealMedia(p)
}

func (s *Server) media(w http.ResponseWriter, r *http.Request) {
	p, ok := s.path(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", mimeOf(p))
	w.Header().Set("transferMode.dlna.org", "Streaming")
	w.Header().Set("Accept-Ranges", "bytes")
	if r.Header.Get("getcontentFeatures.dlna.org") == "1" {
		w.Header().Set("contentFeatures.dlna.org", flags)
	}
	http.ServeFile(w, r, p)
}

func (s *Server) transcode(w http.ResponseWriter, r *http.Request) {
	p, ok := s.path(r)
	bin := s.FFmpeg()
	if !ok || bin == "" {
		http.NotFound(w, r)
		return
	}
	select { // DLNA has no sign-in: a TV (or anything on the network) may convert a few at a time
	case dlnaSlots <- struct{}{}:
		defer func() { <-dlnaSlots }()
	default:
		http.Error(w, "busy", http.StatusServiceUnavailable)
		return
	}
	args := []string{"-hide_banner", "-loglevel", "error", "-i", p, "-map", "0:v:0?", "-map", "0:a:0?"}
	args = append(args, s.VideoArgs()...)
	args = append(args, "-c:a", "aac", "-ac", "2", "-b:a", "192k", "-f", "mpegts", "pipe:1")
	cmd := exec.CommandContext(r.Context(), bin, args...)
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		http.Error(w, "transcode failed", 500)
		return
	}
	w.Header().Set("Content-Type", "video/mpeg")
	w.Header().Set("transferMode.dlna.org", "Streaming")
	io.Copy(w, out)
	cmd.Wait()
}
