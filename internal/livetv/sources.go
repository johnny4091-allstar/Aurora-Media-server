// Package livetv reads channel lists and guides from the sources people bring themselves
// (M3U playlists, Xtream Codes accounts, HDHomeRun tuners) and turns a channel into an HLS stream.
package livetv

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

// UserAgent is sent to playlist hosts and stream servers.
const UserAgent = "AuroraMediaServer/1.0"

// MaxChannels keeps one huge playlist from swamping the database.
const MaxChannels = 50000

type Channel struct {
	Key    string // stable within its source, so favourites survive a refresh
	Name   string
	Number string
	Logo   string
	Group  string
	TvgID  string
	URL    string
}

type Source struct {
	Kind     string // m3u | xtream | hdhr
	URL      string
	Username string
	Password string
}

type Program struct {
	Channel     string // XMLTV channel id
	Start, Stop int64
	Title, Desc string
}

// client fetches playlists and guides. The callers' contexts end slow ones; a guide of a few
// hundred megabytes over a slow line needs a while.
var client = &http.Client{Timeout: 10 * time.Minute}

func get(ctx context.Context, u string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, errors.New("that address is not valid")
	}
	req.Header.Set("User-Agent", UserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not connect to %s", req.URL.Host)
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		if resp.StatusCode == 401 || resp.StatusCode == 403 {
			return nil, errors.New("the provider refused the request: check the username and password")
		}
		return nil, fmt.Errorf("%s answered with error %d", req.URL.Host, resp.StatusCode)
	}
	return resp.Body, nil
}

// open reads a web address, or a file on this PC when the text is not a web address.
func open(ctx context.Context, loc string) (io.ReadCloser, error) {
	if strings.HasPrefix(loc, "http://") || strings.HasPrefix(loc, "https://") {
		return get(ctx, loc)
	}
	f, err := os.Open(loc)
	if err != nil {
		return nil, errors.New("could not open that file on this PC")
	}
	return f, nil
}

// Fetch downloads a source's channel list. epg is the guide address the source itself names, if any.
func Fetch(ctx context.Context, s Source) (chans []Channel, epg string, err error) {
	switch s.Kind {
	case "m3u":
		rc, err := open(ctx, strings.TrimSpace(s.URL))
		if err != nil {
			return nil, "", err
		}
		defer rc.Close()
		chans, epg, err = ParseM3U(io.LimitReader(rc, 400<<20))
	case "xtream":
		chans, epg, err = fetchXtream(ctx, s)
	case "hdhr":
		chans, err = fetchHDHR(ctx, s.URL)
	default:
		return nil, "", errors.New("unknown source type")
	}
	if err == nil && len(chans) == 0 {
		err = errors.New("no channels were found")
	}
	return chans, epg, err
}

func keyOf(s string) string { h := sha1.Sum([]byte(s)); return hex.EncodeToString(h[:8]) }

var (
	attrRe = regexp.MustCompile(`([\w-]+)="([^"]*)"`)
	vodRe  = regexp.MustCompile(`(?i)\.(mp4|mkv|avi|mov|wmv|flv|m4v|mpg|mpeg|webm)(\?.*)?$`)
)

// ParseM3U reads an extended M3U playlist. Entries that are plainly films or episodes
// (a file ending such as .mkv) are left out: this is the live TV list.
func ParseM3U(r io.Reader) ([]Channel, string, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	var out []Channel
	var cur *Channel
	epg, first, seen := "", true, map[string]bool{}
	for sc.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff"))
		if line == "" {
			continue
		}
		if first {
			first = false
			if strings.HasPrefix(line, "<") || strings.HasPrefix(line, "{") {
				return nil, "", errors.New("that address did not return a playlist")
			}
		}
		switch {
		case strings.HasPrefix(line, "#EXTM3U"):
			for _, m := range attrRe.FindAllStringSubmatch(line, -1) {
				if m[1] == "url-tvg" || m[1] == "x-tvg-url" {
					if u := strings.TrimSpace(strings.Split(m[2], ",")[0]); isHTTP(u) { // never a file on this PC
						epg = u
					}
				}
			}
		case strings.HasPrefix(line, "#EXTINF"):
			c := Channel{}
			rest := line
			for _, m := range attrRe.FindAllStringSubmatch(line, -1) {
				switch strings.ToLower(m[1]) {
				case "tvg-id":
					c.TvgID = m[2]
				case "tvg-name":
					c.Name = m[2]
				case "tvg-logo":
					c.Logo = m[2]
				case "group-title":
					c.Group = m[2]
				case "tvg-chno", "channel-number":
					c.Number = m[2]
				}
			}
			if i := strings.LastIndex(rest, `"`); i >= 0 {
				rest = rest[i+1:]
			}
			if i := strings.Index(rest, ","); i >= 0 {
				if n := strings.TrimSpace(rest[i+1:]); n != "" {
					c.Name = n // the visible title wins over tvg-name
				}
			}
			cur = &c
		case strings.HasPrefix(line, "#EXTGRP:"):
			if cur != nil && cur.Group == "" {
				cur.Group = strings.TrimSpace(line[8:])
			}
		case strings.HasPrefix(line, "#"):
		default:
			c := Channel{}
			if cur != nil {
				c, cur = *cur, nil
			}
			if vodRe.MatchString(line) || !Streamable(line) {
				continue
			}
			c.URL = line
			if c.Name == "" {
				c.Name = "Channel " + fmt.Sprint(len(out)+1)
			}
			c.Key = keyOf(line)
			if seen[c.Key] {
				continue
			}
			seen[c.Key] = true
			if out = append(out, c); len(out) >= MaxChannels {
				return out, epg, nil
			}
		}
	}
	return out, epg, sc.Err()
}

// ---- Xtream Codes ----

func xtreamBase(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", errors.New("the server address is not valid")
	}
	return u.Scheme + "://" + u.Host, nil
}

// text reads a JSON value that providers send as either a string or a number.
func text(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case float64:
		return fmt.Sprintf("%.0f", x)
	case json.Number:
		return x.String()
	}
	return ""
}

func getJSON(ctx context.Context, u string, v any) error {
	rc, err := get(ctx, u)
	if err != nil {
		return err
	}
	defer rc.Close()
	if json.NewDecoder(io.LimitReader(rc, 400<<20)).Decode(v) != nil {
		return errors.New("the server sent an answer Aurora could not read")
	}
	return nil
}

func fetchXtream(ctx context.Context, s Source) ([]Channel, string, error) {
	base, err := xtreamBase(s.URL)
	if err != nil {
		return nil, "", err
	}
	if s.Username == "" || s.Password == "" {
		return nil, "", errors.New("a username and password are required")
	}
	q := "username=" + url.QueryEscape(s.Username) + "&password=" + url.QueryEscape(s.Password)
	api := base + "/player_api.php?" + q
	var who struct {
		User map[string]any `json:"user_info"`
	}
	if err := getJSON(ctx, api, &who); err != nil {
		return nil, "", err
	}
	if a := text(who.User["auth"]); a != "1" {
		return nil, "", errors.New("the provider refused the request: check the username and password")
	}
	if st := text(who.User["status"]); st != "" && !strings.EqualFold(st, "Active") {
		return nil, "", fmt.Errorf("this account is not active (the provider says: %s)", st)
	}
	var cats []map[string]any
	getJSON(ctx, api+"&action=get_live_categories", &cats) // optional: channels still work without groups
	groups := map[string]string{}
	for _, c := range cats {
		groups[text(c["category_id"])] = text(c["category_name"])
	}
	var streams []map[string]any
	if err := getJSON(ctx, api+"&action=get_live_streams", &streams); err != nil {
		return nil, "", err
	}
	out := make([]Channel, 0, len(streams))
	for _, st := range streams {
		id := text(st["stream_id"])
		if id == "" {
			continue
		}
		out = append(out, Channel{Key: "x" + id, Name: text(st["name"]), Number: text(st["num"]), Logo: text(st["stream_icon"]),
			Group: groups[text(st["category_id"])], TvgID: text(st["epg_channel_id"]),
			URL: base + "/live/" + url.PathEscape(s.Username) + "/" + url.PathEscape(s.Password) + "/" + id + ".ts"})
		if len(out) >= MaxChannels {
			break
		}
	}
	return out, base + "/xmltv.php?" + q, nil
}

// ---- HDHomeRun ----

func hdhrBase(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", errors.New("the tuner address is not valid")
	}
	return "http://" + u.Host, nil
}

func fetchHDHR(ctx context.Context, raw string) ([]Channel, error) {
	base, err := hdhrBase(raw)
	if err != nil {
		return nil, err
	}
	var lineup []map[string]any
	if err := getJSON(ctx, base+"/lineup.json", &lineup); err != nil {
		return nil, err
	}
	var out []Channel
	for _, l := range lineup {
		num, u := text(l["GuideNumber"]), text(l["URL"])
		if u == "" || text(l["DRM"]) == "1" { // protected channels cannot be played by anything but the maker's app
			continue
		}
		name := text(l["GuideName"])
		if name == "" {
			name = "Channel " + num
		}
		out = append(out, Channel{Key: "h" + num, Name: name, Number: num, Group: "Antenna", URL: u})
	}
	if len(out) == 0 && len(lineup) == 0 {
		return nil, errors.New("the tuner has no channels yet: run a channel scan in the HDHomeRun app first")
	}
	return out, nil
}

// discoverPacket is the "who is out there" broadcast every HDHomeRun answers.
func discoverPacket() []byte {
	payload := []byte{0x01, 0x04, 0xff, 0xff, 0xff, 0xff, 0x02, 0x04, 0xff, 0xff, 0xff, 0xff} // any device type, any id
	p := []byte{0x00, 0x02, 0x00, byte(len(payload))}
	p = append(p, payload...)
	return binary.LittleEndian.AppendUint32(p, crc32.ChecksumIEEE(p))
}

// parseDiscover pulls the web address out of a tuner's reply.
func parseDiscover(p []byte) string {
	if len(p) < 8 || p[0] != 0x00 || p[1] != 0x03 {
		return ""
	}
	n := int(binary.BigEndian.Uint16(p[2:4]))
	if 4+n > len(p) {
		return ""
	}
	body := p[4 : 4+n]
	for len(body) >= 2 {
		tag, l := body[0], int(body[1])
		body = body[2:]
		if l&0x80 != 0 { // two-byte length
			if len(body) < 1 {
				return ""
			}
			l = l&0x7f | int(body[0])<<7
			body = body[1:]
		}
		if l > len(body) {
			return ""
		}
		if tag == 0x2a {
			return string(body[:l])
		}
		body = body[l:]
	}
	return ""
}

// Tuner is one HDHomeRun found on the home network.
type Tuner struct {
	URL  string `json:"url"`
	Name string `json:"name"`
}

// Discover looks for HDHomeRun tuners on the home network for about two seconds.
func Discover(ctx context.Context) []Tuner {
	found := map[string]bool{}
	if conn, err := net.ListenUDP("udp4", &net.UDPAddr{}); err == nil {
		defer conn.Close()
		conn.WriteToUDP(discoverPacket(), &net.UDPAddr{IP: net.IPv4bcast, Port: 65001})
		conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		buf := make([]byte, 2048)
		for {
			n, from, err := conn.ReadFromUDP(buf)
			if err != nil {
				break
			}
			u := parseDiscover(buf[:n])
			if u == "" {
				u = "http://" + from.IP.String()
			}
			found[strings.TrimRight(u, "/")] = true
		}
	}
	c, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if !found["http://hdhomerun.local"] && len(found) == 0 {
		var d map[string]any
		if getJSON(c, "http://hdhomerun.local/discover.json", &d) == nil {
			found["http://hdhomerun.local"] = true
		}
	}
	out := []Tuner{}
	for u := range found {
		t := Tuner{URL: u, Name: "HDHomeRun"}
		var d map[string]any
		if getJSON(c, u+"/discover.json", &d) == nil {
			if n := strings.TrimSpace(text(d["FriendlyName"]) + " " + text(d["DeviceID"])); n != "" {
				t.Name = n
			}
		}
		out = append(out, t)
	}
	return out
}

// ---- XMLTV guide ----

func xmltvTime(s string) int64 {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"20060102150405 -0700", "20060102150405-0700", "20060102150405 -07:00", "20060102150405-07:00", "20060102150405 MST",
		"20060102150405", "200601021504 -0700", "200601021504-0700", "200601021504"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Unix()
		}
	}
	return 0
}

// Guide is what a guide file holds for the hours Aurora cares about.
type Guide struct {
	Programs []Program
	Names    map[string]string // lower-case channel display name -> XMLTV channel id
	Partial  bool              // the file was cut short: only part of the guide was read
}

// tagGaps fails a guide with a run of text this long without a tag: no real guide has one, and
// the XML reader would hold all of it in memory.
type tagGaps struct {
	r   io.Reader
	run int
}

func (t *tagGaps) Read(p []byte) (int, error) {
	n, err := t.r.Read(p)
	if i := bytes.LastIndexByte(p[:n], '<'); i >= 0 {
		t.run = n - i - 1
	} else {
		t.run += n
	}
	if t.run > 4<<20 {
		return n, errors.New("the guide has a piece of text far too long")
	}
	return n, err
}

// FetchGuide downloads an XMLTV guide (plain or gzipped) and keeps programmes that overlap [from, to).
func FetchGuide(ctx context.Context, loc string, from, to time.Time) (*Guide, error) {
	rc, err := open(ctx, strings.TrimSpace(loc))
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return ParseGuide(rc, from, to)
}

func ParseGuide(r io.Reader, from, to time.Time) (*Guide, error) {
	br := bufio.NewReaderSize(r, 64<<10)
	if magic, _ := br.Peek(2); bytes.Equal(magic, []byte{0x1f, 0x8b}) {
		zr, err := gzip.NewReader(br)
		if err != nil {
			return nil, errors.New("the guide file is damaged")
		}
		defer zr.Close()
		br = bufio.NewReaderSize(zr, 64<<10)
	}
	g := &Guide{Names: map[string]string{}}
	dec := xml.NewDecoder(&tagGaps{r: io.LimitReader(br, 1<<30)})
	dec.Strict = false
	dec.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }
	lo, hi := from.Unix(), to.Unix()
	sawRoot := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			if sawRoot {
				g.Partial = true // keep what was read from a file that is cut short
				break
			}
			return nil, errors.New("that address did not return a TV guide")
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch se.Name.Local {
		case "tv":
			sawRoot = true
		case "channel":
			var c struct {
				ID    string   `xml:"id,attr"`
				Names []string `xml:"display-name"`
			}
			if dec.DecodeElement(&c, &se) == nil && c.ID != "" {
				for _, n := range c.Names {
					if n = strings.ToLower(strings.TrimSpace(n)); n != "" && len(n) < 200 && len(g.Names) < 200000 {
						if _, dup := g.Names[n]; !dup {
							g.Names[n] = c.ID
						}
					}
				}
			}
		case "programme":
			var p struct {
				Start   string `xml:"start,attr"`
				Stop    string `xml:"stop,attr"`
				Channel string `xml:"channel,attr"`
				Title   string `xml:"title"`
				Desc    string `xml:"desc"`
			}
			if dec.DecodeElement(&p, &se) != nil {
				continue
			}
			if t := []rune(p.Title); len(t) > 300 {
				p.Title = string(t[:300])
			}
			st, en := xmltvTime(p.Start), xmltvTime(p.Stop)
			if st == 0 || en <= lo || st >= hi || p.Channel == "" {
				continue
			}
			if d := []rune(p.Desc); len(d) > 600 {
				p.Desc = string(d[:600]) + "…"
			}
			g.Programs = append(g.Programs, Program{p.Channel, st, en, strings.TrimSpace(p.Title), strings.TrimSpace(p.Desc)})
			if len(g.Programs) >= 1500000 {
				return g, nil
			}
		}
	}
	if !sawRoot {
		return nil, errors.New("that address did not return a TV guide")
	}
	return g, nil
}
