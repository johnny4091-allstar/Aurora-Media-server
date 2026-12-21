// Package remote makes the server reachable from outside the home network by asking the
// router (UPnP Internet Gateway Device) to forward a port, the way Plex "Remote Access" does.
package remote

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Gateway is a router's port-mapping service.
type Gateway struct {
	ControlURL  string
	ServiceType string
	LocalIP     string // our address as the router sees it
}

var searchTargets = []string{
	"urn:schemas-upnp-org:device:InternetGatewayDevice:1",
	"urn:schemas-upnp-org:device:InternetGatewayDevice:2",
	"urn:schemas-upnp-org:service:WANIPConnection:1",
	"urn:schemas-upnp-org:service:WANIPConnection:2",
	"urn:schemas-upnp-org:service:WANPPPConnection:1",
}

var locationRe = regexp.MustCompile(`(?im)^location:\s*(\S+)`)

// ErrNoGateway means no router answered the UPnP search.
var ErrNoGateway = errors.New("no UPnP router found")

// Discover finds the router on the local network.
func Discover(ctx context.Context) (*Gateway, error) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{})
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	dst := &net.UDPAddr{IP: net.IPv4(239, 255, 255, 250), Port: 1900}
	for range 2 {
		for _, st := range searchTargets {
			msg := "M-SEARCH * HTTP/1.1\r\nHOST: 239.255.255.250:1900\r\nMAN: \"ssdp:discover\"\r\nMX: 2\r\nST: " + st + "\r\n\r\n"
			conn.WriteToUDP([]byte(msg), dst)
		}
	}
	conn.SetReadDeadline(time.Now().Add(4 * time.Second))
	seen := map[string]bool{}
	buf := make([]byte, 4096)
	for {
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			return nil, ErrNoGateway
		}
		m := locationRe.FindSubmatch(buf[:n])
		if m == nil || seen[string(m[1])] {
			continue
		}
		seen[string(m[1])] = true
		if g, err := FromDescription(ctx, string(m[1])); err == nil {
			return g, nil
		}
	}
}

// FromDescription reads a router's device description and picks its WAN connection service.
func FromDescription(ctx context.Context, location string) (*Gateway, error) {
	loc, err := url.Parse(location)
	if err != nil {
		return nil, err
	}
	// Only talk to routers on the local network.
	if ip := net.ParseIP(loc.Hostname()); ip == nil || !(ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast()) {
		return nil, fmt.Errorf("router address %q is not local", loc.Hostname())
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", location, nil)
	resp, err := httpc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	dec := xml.NewDecoder(bytes.NewReader(body))
	var base, typ, ctl, field string
	var found *Gateway
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			field = t.Name.Local
			if field == "service" {
				typ, ctl = "", ""
			}
		case xml.CharData:
			v := strings.TrimSpace(string(t))
			switch field {
			case "URLBase":
				base += v
			case "serviceType":
				typ += v
			case "controlURL":
				ctl += v
			}
		case xml.EndElement:
			field = ""
			if t.Name.Local == "service" && found == nil && (strings.Contains(typ, ":WANIPConnection:") || strings.Contains(typ, ":WANPPPConnection:")) {
				found = &Gateway{ControlURL: ctl, ServiceType: typ}
			}
		}
	}
	if found == nil {
		return nil, errors.New("router has no port-mapping service")
	}
	root := loc
	if b, err := url.Parse(base); err == nil && base != "" {
		root = b
	}
	c, err := root.Parse(found.ControlURL)
	if err != nil {
		return nil, err
	}
	found.ControlURL = c.String()
	// Our own address on the interface that reaches the router.
	if u, err := net.Dial("udp4", c.Host); err == nil {
		found.LocalIP = u.LocalAddr().(*net.UDPAddr).IP.String()
		u.Close()
	}
	return found, nil
}

var httpc = &http.Client{Timeout: 8 * time.Second}

var faultRe = regexp.MustCompile(`(?s)<errorCode>\s*(\d+)\s*</errorCode>(?:.*?<errorDescription>\s*([^<]*))?`)

func (g *Gateway) call(ctx context.Context, action, args string) (string, error) {
	body := `<?xml version="1.0"?>` + "\r\n" + `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/"><s:Body><u:` +
		action + ` xmlns:u="` + g.ServiceType + `">` + args + `</u:` + action + `></s:Body></s:Envelope>`
	req, _ := http.NewRequestWithContext(ctx, "POST", g.ControlURL, strings.NewReader(body))
	req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	req.Header.Set("SOAPAction", `"`+g.ServiceType+`#`+action+`"`)
	resp, err := httpc.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		if m := faultRe.FindSubmatch(b); m != nil {
			return "", &Fault{Code: string(m[1]), Desc: strings.TrimSpace(string(m[2]))}
		}
		return "", fmt.Errorf("router answered %s", resp.Status)
	}
	return string(b), nil
}

// Fault is an error reported by the router.
type Fault struct{ Code, Desc string }

func (f *Fault) Error() string { return "router refused (" + f.Code + " " + f.Desc + ")" }

var extIPRe = regexp.MustCompile(`<NewExternalIPAddress>\s*([^<\s]*)\s*</NewExternalIPAddress>`)

// ExternalIP asks the router for its internet-facing address.
func (g *Gateway) ExternalIP(ctx context.Context) (net.IP, error) {
	out, err := g.call(ctx, "GetExternalIPAddress", "")
	if err != nil {
		return nil, err
	}
	m := extIPRe.FindStringSubmatch(out)
	if m == nil || net.ParseIP(m[1]) == nil {
		return nil, errors.New("router did not report an internet address")
	}
	return net.ParseIP(m[1]), nil
}

// Map forwards external TCP port ext to our port in for lease seconds (0 = until removed).
func (g *Gateway) Map(ctx context.Context, ext, in, lease int) error {
	args := func(lease int) string {
		return fmt.Sprintf("<NewRemoteHost></NewRemoteHost><NewExternalPort>%d</NewExternalPort><NewProtocol>TCP</NewProtocol><NewInternalPort>%d</NewInternalPort><NewInternalClient>%s</NewInternalClient><NewEnabled>1</NewEnabled><NewPortMappingDescription>Aurora Media Server</NewPortMappingDescription><NewLeaseDuration>%d</NewLeaseDuration>", ext, in, g.LocalIP, lease)
	}
	_, err := g.call(ctx, "AddPortMapping", args(lease))
	var f *Fault
	if errors.As(err, &f) && f.Code == "725" && lease != 0 { // router only supports permanent mappings
		_, err = g.call(ctx, "AddPortMapping", args(0))
	}
	return err
}

// Unmap removes the forwarding of external TCP port ext.
func (g *Gateway) Unmap(ctx context.Context, ext int) error {
	_, err := g.call(ctx, "DeletePortMapping", fmt.Sprintf("<NewRemoteHost></NewRemoteHost><NewExternalPort>%d</NewExternalPort><NewProtocol>TCP</NewProtocol>", ext))
	return err
}

var cgnat = &net.IPNet{IP: net.IPv4(100, 64, 0, 0), Mask: net.CIDRMask(10, 32)}

// Public reports whether ip is reachable from the internet (not private, not carrier-grade NAT).
func Public(ip net.IP) bool {
	return ip != nil && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsUnspecified() && !ip.IsLinkLocalUnicast() && !cgnat.Contains(ip)
}

// Status is what the admin page shows.
type Status struct {
	Enabled bool   `json:"enabled"`
	State   string `json:"state"`   // off | working | ok | error
	Message string `json:"message"` // plain-language explanation
	URL     string `json:"url"`     // address to open away from home, when State is ok
	Checked string `json:"checked"` // time of the last attempt
}

// Manager keeps the port forwarded while remote access is enabled.
type Manager struct {
	Enabled  func() bool
	Port     func() int                                  // local HTTPS port to expose; 0 = HTTPS disabled
	Discover func(ctx context.Context) (*Gateway, error) // nil = Discover

	mu     sync.Mutex
	st     Status
	gw     *Gateway
	mapped int
	kick   chan struct{}
}

// Status returns the current state.
func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.st
	s.Enabled = m.Enabled()
	if s.State == "" {
		s.State = "off"
	}
	return s
}

// Kick re-evaluates now (after a settings change or a "try again" click).
func (m *Manager) Kick() {
	m.mu.Lock()
	if m.kick == nil {
		m.kick = make(chan struct{}, 1)
	}
	k := m.kick
	if m.Enabled() {
		m.st = Status{State: "working", Message: "Asking your router to open the port…"}
	}
	m.mu.Unlock()
	select {
	case k <- struct{}{}:
	default:
	}
}

func (m *Manager) set(state, msg, u string) {
	m.mu.Lock()
	m.st = Status{State: state, Message: msg, URL: u, Checked: time.Now().Format(time.RFC3339)}
	m.mu.Unlock()
}

// Run blocks until ctx is done, renewing the mapping periodically and removing it on exit.
func (m *Manager) Run(ctx context.Context) {
	m.mu.Lock()
	if m.kick == nil {
		m.kick = make(chan struct{}, 1)
	}
	k := m.kick
	m.mu.Unlock()
	t := time.NewTicker(20 * time.Minute)
	defer t.Stop()
	for {
		m.Sync(ctx)
		select {
		case <-ctx.Done():
			m.remove()
			return
		case <-t.C:
		case <-k:
		}
	}
}

func (m *Manager) remove() {
	if m.gw != nil && m.mapped != 0 {
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		m.gw.Unmap(c, m.mapped)
		cancel()
	}
	m.gw, m.mapped = nil, 0
}

const lease = 3600 // seconds; renewed every 20 minutes so a crashed server does not leave the port open for long

// Sync applies the current setting once: opens (or renews) the port, or closes it.
func (m *Manager) Sync(ctx context.Context) {
	if !m.Enabled() {
		m.remove()
		m.set("off", "", "")
		return
	}
	port := m.Port()
	if port == 0 {
		m.set("error", "The HTTPS port is turned off. Set an HTTPS port in Settings → Ports & security, restart Aurora, then try again.", "")
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	disc := m.Discover
	if disc == nil {
		disc = Discover
	}
	gw, err := disc(ctx)
	if err != nil { // keep what was opened, so turning this off later can still close it
		m.set("error", "Your router did not answer. It either has UPnP turned off or does not support it. Turn on “UPnP” in your router's settings, or forward TCP port "+fmt.Sprint(port)+" to this PC by hand.", "")
		return
	}
	ip, err := gw.ExternalIP(ctx)
	if err != nil {
		m.set("error", "Your router was found but would not report its internet address: "+err.Error(), "")
		return
	}
	if !Public(ip) {
		m.remove()
		m.set("error", "Your internet provider does not give your home its own public address (the router reports "+ip.String()+"). Incoming connections cannot reach this PC, so remote access by port forwarding cannot work on this connection.", "")
		return
	}
	if m.mapped != 0 && m.mapped != port {
		m.remove()
	}
	if err := gw.Map(ctx, port, port, lease); err != nil {
		m.set("error", "Your router refused to open port "+fmt.Sprint(port)+": "+err.Error(), "")
		return
	}
	if m.mapped == 0 {
		log.Printf("remote access: router forwards port %d to %s", port, gw.LocalIP)
	}
	m.gw, m.mapped = gw, port
	m.set("ok", "Your router is forwarding port "+fmt.Sprint(port)+" to this PC.", "https://"+net.JoinHostPort(ip.String(), fmt.Sprint(port))+"/")
}
