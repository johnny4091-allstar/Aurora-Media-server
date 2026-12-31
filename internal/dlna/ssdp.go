package dlna

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"log"
	"math/rand"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/ipv4"
)

var ssdpGroup = &net.UDPAddr{IP: net.ParseIP("239.255.255.250"), Port: 1900}

func (s *Server) types() []string {
	return []string{"upnp:rootdevice", "uuid:" + s.UUID, "urn:schemas-upnp-org:device:MediaServer:1", cdsType, cmType}
}

func (s *Server) usn(t string) string {
	if t == "uuid:"+s.UUID {
		return t
	}
	return "uuid:" + s.UUID + "::" + t
}

func (s *Server) serverHdr() string { return "Windows/10.0 UPnP/1.0 Aurora/" + s.Version }

// SearchResponses builds the unicast replies to an M-SEARCH for target st.
func (s *Server) SearchResponses(st, ip string) [][]byte {
	var out [][]byte
	for _, t := range s.types() {
		if !strings.EqualFold(st, "ssdp:all") && !strings.EqualFold(st, t) {
			continue
		}
		out = append(out, []byte(fmt.Sprintf("HTTP/1.1 200 OK\r\nCACHE-CONTROL: max-age=1800\r\nDATE: %s\r\nEXT:\r\nLOCATION: http://%s:%d/dlna/desc.xml\r\nSERVER: %s\r\nST: %s\r\nUSN: %s\r\n\r\n",
			time.Now().UTC().Format(http.TimeFormat), ip, s.Port(), s.serverHdr(), t, s.usn(t))))
	}
	return out
}

// NotifyMessages builds NOTIFY announcements (nts = ssdp:alive | ssdp:byebye).
func (s *Server) NotifyMessages(nts, ip string) [][]byte {
	var out [][]byte
	for _, t := range s.types() {
		loc := ""
		if nts == "ssdp:alive" {
			loc = fmt.Sprintf("LOCATION: http://%s:%d/dlna/desc.xml\r\nCACHE-CONTROL: max-age=1800\r\nSERVER: %s\r\n", ip, s.Port(), s.serverHdr())
		}
		out = append(out, []byte(fmt.Sprintf("NOTIFY * HTTP/1.1\r\nHOST: 239.255.255.250:1900\r\n%sNT: %s\r\nNTS: %s\r\nUSN: %s\r\n\r\n", loc, t, nts, s.usn(t))))
	}
	return out
}

// ParseSearch extracts the ST and MX headers from an M-SEARCH datagram.
func ParseSearch(b []byte) (st string, mx int, ok bool) {
	if len(b) < 8 || !bytes.EqualFold(b[:8], []byte("M-SEARCH")) {
		return
	}
	req, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(b)))
	if err != nil {
		return
	}
	mx, _ = strconv.Atoi(req.Header.Get("MX"))
	return req.Header.Get("ST"), mx, true
}

// localIPFor finds which of our addresses is on the route to peer.
func localIPFor(peer net.IP) string {
	c, err := net.Dial("udp4", net.JoinHostPort(peer.String(), "1900"))
	if err != nil {
		return ""
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).IP.String()
}

func lanInterfaces() []net.Interface {
	var out []net.Interface
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp != 0 && i.Flags&net.FlagMulticast != 0 && i.Flags&net.FlagLoopback == 0 {
			out = append(out, i)
		}
	}
	return out
}

func ifaceIPv4(i net.Interface) string {
	addrs, _ := i.Addrs()
	for _, a := range addrs {
		if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil {
			return ipn.IP.String()
		}
	}
	return ""
}

// RunSSDP answers discovery requests and announces the server until ctx ends.
func (s *Server) RunSSDP(ctx context.Context) {
	conn, err := net.ListenMulticastUDP("udp4", nil, ssdpGroup)
	if err != nil {
		log.Printf("DLNA discovery unavailable: %v", err)
		return
	}
	defer conn.Close()
	pc := ipv4.NewPacketConn(conn)
	for _, i := range lanInterfaces() {
		pc.JoinGroup(&i, ssdpGroup)
	}
	go func() { <-ctx.Done(); s.announce(pc, "ssdp:byebye"); conn.Close() }()
	go func() {
		t := time.NewTicker(10 * time.Minute)
		defer t.Stop()
		time.Sleep(3 * time.Second)
		for {
			if s.Enabled() {
				s.announce(pc, "ssdp:alive")
			}
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
	buf := make([]byte, 2048)
	answering := make(chan struct{}, 32) // answers being sent at once; more searches wait their turn or are dropped
	for {
		n, src, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		// Only devices on the home network are answered: never the internet (where a forged
		// search would turn this PC into an amplifier for attacks on someone else).
		if !s.Enabled() || !(src.IP.IsPrivate() || src.IP.IsLoopback() || src.IP.IsLinkLocalUnicast()) {
			continue
		}
		st, mx, ok := ParseSearch(buf[:n])
		if !ok || st == "" {
			continue
		}
		ip := localIPFor(src.IP)
		if ip == "" {
			continue
		}
		select {
		case answering <- struct{}{}:
		default:
			continue
		}
		go func(st string, mx int, src *net.UDPAddr, ip string) {
			defer func() { <-answering }()
			if mx > 3 {
				mx = 3
			}
			if mx > 0 {
				time.Sleep(time.Duration(rand.Intn(mx*1000)) * time.Millisecond)
			}
			for _, m := range s.SearchResponses(st, ip) {
				conn.WriteToUDP(m, src)
			}
		}(st, mx, src, ip)
	}
}

func (s *Server) announce(pc *ipv4.PacketConn, nts string) {
	for _, i := range lanInterfaces() {
		ip := ifaceIPv4(i)
		if ip == "" {
			continue
		}
		pc.SetMulticastInterface(&i)
		for _, m := range s.NotifyMessages(nts, ip) {
			pc.WriteTo(m, nil, ssdpGroup)
		}
	}
}
