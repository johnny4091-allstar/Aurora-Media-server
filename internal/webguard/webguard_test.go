package webguard

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestCrossSite(t *testing.T) {
	req := func(method, host string, h map[string]string) *http.Request {
		r := httptest.NewRequest(method, "http://"+host+"/api/x", nil)
		for k, v := range h {
			r.Header.Set(k, v)
		}
		return r
	}
	for _, c := range []struct {
		r    *http.Request
		want bool
	}{
		{req("GET", "192.168.1.5:2026", map[string]string{"Sec-Fetch-Site": "cross-site"}), false}, // reading is fine
		{req("POST", "192.168.1.5:2026", nil), false},                                              // the app, TVs, Aurora Requests
		{req("POST", "192.168.1.5:2026", map[string]string{"Sec-Fetch-Site": "same-origin"}), false},
		{req("POST", "192.168.1.5:2026", map[string]string{"Sec-Fetch-Site": "cross-site"}), true},
		{req("POST", "192.168.1.5:2026", map[string]string{"Sec-Fetch-Site": "same-site"}), true}, // another program on this PC
		{req("POST", "192.168.1.5:2026", map[string]string{"Origin": "http://192.168.1.5:2026"}), false},
		{req("POST", "192.168.1.5:2026", map[string]string{"Origin": "http://192.168.1.5:2028"}), true},
		{req("PUT", "192.168.1.5:2026", map[string]string{"Origin": "https://evil.example"}), true},
		{req("DELETE", "192.168.1.5:2026", map[string]string{"Origin": "null"}), true},
		{req("POST", "localhost:2026", map[string]string{"Origin": "https://media.example.com", "X-Forwarded-Host": "media.example.com"}), false}, // behind a proxy
	} {
		if got := CrossSite(c.r); got != c.want {
			t.Errorf("%s %s %v: got %v", c.r.Method, c.r.Host, c.r.Header, got)
		}
	}
	rec := httptest.NewRecorder()
	Protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })).ServeHTTP(rec, req("POST", "a:1", map[string]string{"Origin": "http://b:1"}))
	if rec.Code != 403 || rec.Header().Get("X-Frame-Options") != "SAMEORIGIN" {
		t.Fatalf("Protect: %d %v", rec.Code, rec.Header())
	}
}

func TestThisPC(t *testing.T) {
	name, _ := os.Hostname()
	for host, want := range map[string]bool{
		"192.168.1.5:2026": true, "[fe80::1]:2026": true, "localhost:2026": true, "127.0.0.1": true,
		name + ":2026": name != "", name + ".local": name != "",
		"evil.example:2026": false, name + ".evil.example": false, "rebind.attacker.net": false,
	} {
		r := httptest.NewRequest("POST", "http://x/", nil)
		r.Host = host
		if got := ThisPC(r); got != want {
			t.Errorf("%s: got %v", host, got)
		}
	}
}
