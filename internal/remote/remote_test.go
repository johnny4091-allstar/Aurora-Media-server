package remote

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeRouter is a minimal UPnP Internet Gateway Device.
type fakeRouter struct {
	mu        sync.Mutex
	extIP     string
	permanent bool // only accepts lease 0, like some real routers
	mappings  map[string]string
	calls     []string
	ts        *httptest.Server
}

func newRouter(t *testing.T, extIP string) *fakeRouter {
	r := &fakeRouter{extIP: extIP, mappings: map[string]string{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/desc.xml", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `<?xml version="1.0"?><root xmlns="urn:schemas-upnp-org:device-1-0"><device><deviceType>urn:schemas-upnp-org:device:InternetGatewayDevice:1</deviceType>
<serviceList><service><serviceType>urn:schemas-upnp-org:service:Layer3Forwarding:1</serviceType><controlURL>/ctl/L3F</controlURL></service></serviceList>
<deviceList><device><deviceList><device><serviceList><service><serviceType>urn:schemas-upnp-org:service:WANIPConnection:1</serviceType><controlURL>/ctl/IPConn</controlURL></service></serviceList></device></deviceList></device></deviceList></device></root>`)
	})
	mux.HandleFunc("/ctl/IPConn", func(w http.ResponseWriter, q *http.Request) {
		b, _ := io.ReadAll(q.Body)
		body := string(b)
		val := func(tag string) string {
			_, a, _ := strings.Cut(body, "<"+tag+">")
			v, _, _ := strings.Cut(a, "</"+tag+">")
			return v
		}
		action := strings.Trim(q.Header.Get("SOAPAction"), `"`)
		_, action, _ = strings.Cut(action, "#")
		r.mu.Lock()
		defer r.mu.Unlock()
		r.calls = append(r.calls, action)
		switch action {
		case "GetExternalIPAddress":
			fmt.Fprintf(w, `<s:Envelope><s:Body><u:GetExternalIPAddressResponse><NewExternalIPAddress>%s</NewExternalIPAddress></u:GetExternalIPAddressResponse></s:Body></s:Envelope>`, r.extIP)
		case "AddPortMapping":
			if r.permanent && val("NewLeaseDuration") != "0" {
				w.WriteHeader(500)
				fmt.Fprint(w, `<s:Envelope><s:Body><s:Fault><detail><UPnPError><errorCode>725</errorCode><errorDescription>OnlyPermanentLeasesSupported</errorDescription></UPnPError></detail></s:Fault></s:Body></s:Envelope>`)
				return
			}
			r.mappings[val("NewExternalPort")] = val("NewInternalClient") + ":" + val("NewInternalPort")
			fmt.Fprint(w, `<s:Envelope><s:Body><u:AddPortMappingResponse/></s:Body></s:Envelope>`)
		case "DeletePortMapping":
			delete(r.mappings, val("NewExternalPort"))
			fmt.Fprint(w, `<s:Envelope><s:Body><u:DeletePortMappingResponse/></s:Body></s:Envelope>`)
		default:
			w.WriteHeader(500)
		}
	})
	r.ts = httptest.NewServer(mux)
	t.Cleanup(r.ts.Close)
	return r
}

func (r *fakeRouter) manager(enabled *bool, port int) *Manager {
	return &Manager{Enabled: func() bool { return *enabled }, Port: func() int { return port },
		Discover: func(ctx context.Context) (*Gateway, error) { return FromDescription(ctx, r.ts.URL+"/desc.xml") }}
}

func TestOpensAndClosesPort(t *testing.T) {
	r := newRouter(t, "203.0.113.7")
	on := true
	m := r.manager(&on, 8920)
	m.Sync(context.Background())
	st := m.Status()
	if st.State != "ok" || st.URL != "https://203.0.113.7:8920/" {
		t.Fatalf("status = %+v", st)
	}
	if got := r.mappings["8920"]; got != "127.0.0.1:8920" {
		t.Fatalf("mapping = %q, want 127.0.0.1:8920 (all: %v)", got, r.mappings)
	}
	on = false
	m.Sync(context.Background())
	if len(r.mappings) != 0 || m.Status().State != "off" {
		t.Fatalf("port not closed after disabling: %v %+v", r.mappings, m.Status())
	}
}

func TestPermanentLeaseFallback(t *testing.T) {
	r := newRouter(t, "203.0.113.7")
	r.permanent = true
	on := true
	m := r.manager(&on, 8920)
	m.Sync(context.Background())
	if m.Status().State != "ok" || r.mappings["8920"] == "" {
		t.Fatalf("status = %+v mappings = %v", m.Status(), r.mappings)
	}
}

func TestSharedAddressIsReported(t *testing.T) {
	for _, ip := range []string{"100.72.1.5", "192.168.0.2", "10.0.0.3"} {
		r := newRouter(t, ip)
		on := true
		m := r.manager(&on, 8920)
		m.Sync(context.Background())
		st := m.Status()
		if st.State != "error" || st.URL != "" || !strings.Contains(st.Message, ip) {
			t.Fatalf("%s: status = %+v", ip, st)
		}
		if len(r.mappings) != 0 {
			t.Fatalf("%s: opened a useless port: %v", ip, r.mappings)
		}
	}
}

func TestNoRouterAndNoHTTPS(t *testing.T) {
	on := true
	m := &Manager{Enabled: func() bool { return on }, Port: func() int { return 8920 }, Discover: func(context.Context) (*Gateway, error) { return nil, ErrNoGateway }}
	m.Sync(context.Background())
	if st := m.Status(); st.State != "error" || !strings.Contains(st.Message, "UPnP") {
		t.Fatalf("status = %+v", st)
	}
	m = &Manager{Enabled: func() bool { return on }, Port: func() int { return 0 }}
	m.Sync(context.Background())
	if st := m.Status(); st.State != "error" || !strings.Contains(st.Message, "HTTPS") {
		t.Fatalf("status = %+v", st)
	}
}

func TestRejectsNonLocalRouter(t *testing.T) {
	if _, err := FromDescription(context.Background(), "http://8.8.8.8/desc.xml"); err == nil {
		t.Fatal("accepted a router address outside the local network")
	}
}
