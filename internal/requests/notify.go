package requests

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/johnny4091-allstar/aurora-media-server/internal/webguard"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/smtp"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// news is news about a request or a problem. It goes to the bell in Aurora for the people
// it concerns, and to every notification channel that wants this kind of news.
type news struct {
	Kind     string // request | auto | approved | declined | available | failed | issue | comment | resolved
	Title    string // a short headline
	Text     string // one or two sentences
	Subject  string // the movie or series
	Image    string // its poster
	Link     string // where it opens in Aurora, like "#/requests"
	To       []int64
	Managers bool  // also everyone who manages requests
	Except   int64 // whoever caused it gets no notice of their own doing
	Data     map[string]any
}

// Events a notification channel can choose, with how the settings page names them.
var eventNames = []struct{ ID, Name string }{
	{"request", "Someone requests something"}, {"auto", "A request is approved automatically"}, {"approved", "A request is approved"},
	{"declined", "A request is declined"}, {"available", "Something requested is ready to watch"}, {"failed", "Radarr or Sonarr could not take a request"},
	{"issue", "A problem is reported"}, {"comment", "Someone replies about a problem"}, {"resolved", "A problem is fixed"},
}

// managers are the people who manage requests: administrators and anyone given the right.
func (s *Server) managers() []int64 {
	var out []int64
	rows, err := s.DB.Query(`SELECT id, admin, perms FROM users`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	def := s.defaultPerms()
	for rows.Next() {
		var id int64
		var adm, p int
		rows.Scan(&id, &adm, &p)
		if p < 0 {
			p = def
		}
		if adm == 1 || (!s.settings().Off && p&PermManage != 0) {
			out = append(out, id)
		}
	}
	return out
}

func (s *Server) notify(ev news) {
	to := map[int64]bool{}
	for _, id := range ev.To {
		to[id] = true
	}
	if ev.Managers {
		for _, id := range s.managers() {
			to[id] = true
		}
	}
	delete(to, ev.Except)
	delete(to, 0)
	now := time.Now().Unix()
	var ids []int64
	for id := range to {
		ids = append(ids, id)
		s.DB.Exec(`INSERT INTO notices(user_id,at,kind,text,link,image) VALUES(?,?,?,?,?,?)`, id, now, ev.Kind, ev.Text, ev.Link, ev.Image)
		s.DB.Exec(`DELETE FROM notices WHERE user_id=? AND id NOT IN (SELECT id FROM notices WHERE user_id=? ORDER BY id DESC LIMIT 200)`, id, id)
	}
	s.Cfg.Lock()
	agents := append([]Agent(nil), s.Cfg.Requests.Notify...)
	appURL := strings.TrimRight(strings.TrimSpace(s.Cfg.Requests.AppURL), "/")
	s.Cfg.Unlock()
	for _, a := range agents {
		if !a.On || !wants(a, ev.Kind) {
			continue
		}
		var emails []string
		if a.Kind == "email" {
			emails = s.emailsOf(ids)
			if len(emails) == 0 {
				continue
			}
		}
		go func(a Agent) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			err := sendAgent(ctx, a, ev, appURL, emails)
			setAgentState(a.ID, err)
			if err != nil {
				log.Printf("notification %q (%s): %v", a.Name, a.Kind, err)
			}
		}(a)
	}
}

func wants(a Agent, kind string) bool {
	for _, e := range a.Events {
		if e == kind {
			return true
		}
	}
	return false
}

func (s *Server) emailsOf(ids []int64) []string {
	var out []string
	for _, id := range ids {
		var e string
		if s.DB.QueryRow(`SELECT email FROM users WHERE id=?`, id).Scan(&e) == nil && e != "" {
			out = append(out, e)
		}
	}
	return out
}

// agentState remembers how each channel's last message went, for the settings page.
var agentState = struct {
	sync.Mutex
	m map[string]string
}{m: map[string]string{}}

func setAgentState(id string, err error) {
	agentState.Lock()
	defer agentState.Unlock()
	if err != nil {
		agentState.m[id] = err.Error()
	} else {
		agentState.m[id] = ""
	}
}

var agentHTTP = &http.Client{Timeout: 20 * time.Second, CheckRedirect: webguard.SameHostRedirects}

func post(ctx context.Context, u string, body any, hdr map[string]string) error {
	var rd io.Reader
	ct := "application/json"
	switch b := body.(type) {
	case url.Values:
		rd, ct = strings.NewReader(b.Encode()), "application/x-www-form-urlencoded"
	case string:
		rd, ct = strings.NewReader(b), "text/plain; charset=utf-8"
	default:
		js, err := json.Marshal(b)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(js)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", u, rd)
	if err != nil {
		return errors.New("the address is not valid")
	}
	req.Header.Set("Content-Type", ct)
	req.Header.Set("User-Agent", "Aurora-Media-Server")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := agentHTTP.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach %s", req.URL.Host)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return fmt.Errorf("%s answered %s %s", req.URL.Host, resp.Status, strings.TrimSpace(string(b)))
	}
	return nil
}

var eventColor = map[string]int{"request": 0xffb84d, "auto": 0x8b7bff, "approved": 0x8b7bff, "declined": 0xff6b6b, "available": 0x5eead4,
	"failed": 0xff6b6b, "issue": 0xffb84d, "comment": 0x7aa8ff, "resolved": 0x5eead4}

func sendAgent(ctx context.Context, a Agent, ev news, appURL string, emails []string) error {
	link := ""
	if appURL != "" && ev.Link != "" {
		link = appURL + "/" + ev.Link
	}
	switch a.Kind {
	case "webhook":
		body := map[string]any{"event": ev.Kind, "title": ev.Title, "message": ev.Text, "subject": ev.Subject, "image": ev.Image, "url": link}
		for k, v := range ev.Data {
			body[k] = v
		}
		hdr := map[string]string{}
		if a.Token != "" {
			hdr["Authorization"] = a.Token
		}
		return post(ctx, a.URL, body, hdr)
	case "discord":
		embed := map[string]any{"title": ev.Title, "description": ev.Text, "color": eventColor[ev.Kind], "footer": map[string]string{"text": "Aurora Media Server"}}
		if ev.Image != "" {
			embed["thumbnail"] = map[string]string{"url": ev.Image}
		}
		if link != "" {
			embed["url"] = link
		}
		return post(ctx, a.URL, map[string]any{"username": "Aurora", "embeds": []any{embed}}, nil)
	case "slack":
		se := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
		text := "*" + se.Replace(ev.Title) + "*\n" + se.Replace(ev.Text)
		if link != "" {
			text += "\n<" + link + "|Open in Aurora>"
		}
		return post(ctx, a.URL, map[string]any{"text": text}, nil)
	case "telegram":
		esc := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
		text := "<b>" + esc.Replace(ev.Title) + "</b>\n" + esc.Replace(ev.Text)
		if link != "" {
			text += "\n<a href=\"" + esc.Replace(link) + "\">Open in Aurora</a>"
		}
		return post(ctx, "https://api.telegram.org/bot"+a.Token+"/sendMessage", map[string]any{"chat_id": a.To, "text": text, "parse_mode": "HTML", "disable_web_page_preview": true}, nil)
	case "pushover":
		v := url.Values{"token": {a.Token}, "user": {a.To}, "title": {ev.Title}, "message": {ev.Text}}
		if link != "" {
			v.Set("url", link)
			v.Set("url_title", "Open in Aurora")
		}
		return post(ctx, "https://api.pushover.net/1/messages.json", v, nil)
	case "gotify":
		return post(ctx, strings.TrimRight(a.URL, "/")+"/message?token="+url.QueryEscape(a.Token), map[string]any{"title": ev.Title, "message": ev.Text, "priority": 5}, nil)
	case "ntfy":
		server := strings.TrimRight(a.URL, "/")
		if server == "" {
			server = "https://ntfy.sh"
		}
		hdr := map[string]string{"Title": mime.QEncoding.Encode("utf-8", ev.Title), "Tags": "clapper"}
		if link != "" {
			hdr["Click"] = link
		}
		if a.Token != "" {
			hdr["Authorization"] = "Bearer " + a.Token
		}
		return post(ctx, server+"/"+url.PathEscape(a.To), ev.Text, hdr)
	case "email": // one message each, so nobody sees the others' addresses
		var first error
		for _, to := range emails {
			if err := sendMail(ctx, a, to, ev, link); err != nil && first == nil {
				first = err
			}
		}
		return first
	}
	return fmt.Errorf("unknown kind of notification %q", a.Kind)
}

func sendMail(ctx context.Context, a Agent, to string, ev news, link string) error {
	if a.Host == "" || a.From == "" {
		return errors.New("set the mail server and the sender address first")
	}
	port := a.Port
	if port == 0 {
		port = 587
		if a.Security == "tls" {
			port = 465
		}
	}
	addr := net.JoinHostPort(a.Host, strconv.Itoa(port))
	var b strings.Builder
	b.WriteString("From: Aurora <" + a.From + ">\r\n")
	b.WriteString("To: " + to + "\r\n")
	b.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", ev.Title+": "+ev.Subject) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n")
	b.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n\r\n")
	b.WriteString(ev.Text + "\r\n")
	if link != "" {
		b.WriteString("\r\nOpen in Aurora: " + link + "\r\n")
	}
	b.WriteString("\r\n-- \r\nAurora Media Server\r\n")
	d := net.Dialer{Timeout: 15 * time.Second}
	var conn net.Conn
	var err error
	if a.Security == "tls" {
		conn, err = tls.DialWithDialer(&d, "tcp", addr, &tls.Config{ServerName: a.Host})
	} else {
		conn, err = d.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("could not reach the mail server %s", addr)
	}
	if dl, ok := ctx.Deadline(); ok {
		conn.SetDeadline(dl)
	}
	c, err := smtp.NewClient(conn, a.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if a.Security != "tls" && a.Security != "none" {
		if ok, _ := c.Extension("STARTTLS"); ok {
			if err := c.StartTLS(&tls.Config{ServerName: a.Host}); err != nil {
				return err
			}
		} else if a.Security == "starttls" {
			return errors.New("the mail server does not offer STARTTLS")
		}
	}
	if a.User != "" {
		if err := c.Auth(smtp.PlainAuth("", a.User, a.Pass, a.Host)); err != nil {
			return errors.New("the mail server did not accept the user name or password")
		}
	}
	if err := c.Mail(a.From); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return fmt.Errorf("the mail server refused %s", to)
	}
	wc, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := wc.Write([]byte(b.String())); err != nil {
		return err
	}
	if err := wc.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// ---- the bell ----

func (s *Server) getNotices(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	type notice struct {
		ID    int64  `json:"id"`
		At    int64  `json:"at"`
		Kind  string `json:"kind"`
		Text  string `json:"text"`
		Link  string `json:"link"`
		Image string `json:"image"`
		Seen  bool   `json:"seen"`
	}
	out := []notice{}
	rows, err := s.DB.Query(`SELECT id,at,kind,text,link,image,seen FROM notices WHERE user_id=? ORDER BY id DESC LIMIT 40`, u.ID)
	if err == nil {
		for rows.Next() {
			var n notice
			var seen int
			rows.Scan(&n.ID, &n.At, &n.Kind, &n.Text, &n.Link, &n.Image, &seen)
			n.Seen = seen == 1
			out = append(out, n)
		}
		rows.Close()
	}
	writeJSON(w, 200, out)
}

func (s *Server) seenNotices(w http.ResponseWriter, r *http.Request) {
	s.DB.Exec(`UPDATE notices SET seen=1 WHERE user_id=? AND seen=0`, userFrom(r).ID)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) clearNotices(w http.ResponseWriter, r *http.Request) {
	s.DB.Exec(`DELETE FROM notices WHERE user_id=?`, userFrom(r).ID)
	writeJSON(w, 200, map[string]bool{"ok": true})
}
