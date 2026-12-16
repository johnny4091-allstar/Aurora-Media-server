package server_test

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/license"
)

// fakeLicences stands in for the licence server: one good key, tied to the first server that uses it.
func fakeLicences(t *testing.T) (key string, revoke func()) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	old := license.PublicKey
	license.PublicKey = base64.StdEncoding.EncodeToString(pub)
	t.Cleanup(func() { license.PublicKey = old })
	key = "AURA-ABCDE-FGHJK-LMNPQ-RSTUV"
	owner, revoked := "", false
	ls := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Key, Server string
			Move        bool
		}
		json.NewDecoder(r.Body).Decode(&b)
		say := func(code int, v any) { w.WriteHeader(code); json.NewEncoder(w).Encode(v) }
		no := func(code int, c, m string) { say(code, map[string]any{"ok": false, "error": c, "message": m}) }
		switch r.URL.Path {
		case "/api/license/status":
			say(200, map[string]any{"ok": true, "onSale": true})
		case "/api/license/deactivate":
			if b.Server == owner {
				owner = ""
			}
			say(200, map[string]any{"ok": true})
		case "/api/license/activate":
			switch {
			case b.Key != key:
				no(404, "unknown_key", "We could not find that key.")
			case revoked:
				no(403, "revoked", "This Aurora Pass has been cancelled.")
			case owner != "" && owner != b.Server && !b.Move:
				no(409, "in_use", "This key is already in use on another Aurora server.")
			default:
				owner = b.Server
				c, _ := json.Marshal(license.Claims{V: 1, Plan: "yearly", Server: b.Server, Exp: time.Now().Unix() + 3600})
				body := base64.RawURLEncoding.EncodeToString(c)
				say(200, map[string]any{"ok": true, "token": body + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv, []byte(body))),
					"license": map[string]any{"plan": "yearly", "status": "active", "expires": time.Now().Add(time.Hour).UnixMilli(), "renews": true}})
			}
		}
	}))
	t.Cleanup(ls.Close)
	t.Setenv("AURORA_LICENSE_URL", ls.URL)
	return key, func() { revoked = true }
}

type passInfo struct {
	Required, Active, HasKey, Renews bool
	Key, Plan, Problem, Error, Code  string
}

func TestAuroraPass(t *testing.T) {
	key, _ := fakeLicences(t)
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	var st struct{ Pass, PassRequired bool }

	// Before the pass is on sale nothing is locked.
	t.Setenv("AURORA_PASS_REQUIRED", "0")
	if c := e.do("GET", "/api/live/groups", nil, nil); c != 200 {
		t.Fatalf("live TV before the pass is on sale: %d", c)
	}
	if e.do("GET", "/api/status", nil, &st); !st.Pass || st.PassRequired {
		t.Fatalf("status before sale: %+v", st)
	}

	// On sale, without a key: the extras are locked, everything else still works.
	t.Setenv("AURORA_PASS_REQUIRED", "1")
	for _, p := range []string{"/api/live/groups", "/api/live/channels", "/api/live/guide", "/api/live/recordings", "/api/live/sources", "/api/live/dvr"} {
		if c := e.do("GET", p, nil, nil); c != 402 {
			t.Errorf("%s without a pass = %d, want 402", p, c)
		}
	}
	if c := e.do("POST", "/api/remote", map[string]bool{"enabled": true}, nil); c != 402 {
		t.Errorf("turning on remote access without a pass = %d", c)
	}
	if c := e.do("POST", "/api/remote", map[string]bool{"enabled": false}, nil); c != 200 {
		t.Errorf("turning remote access off must always work: %d", c)
	}
	if c := e.do("GET", "/api/libraries", nil, nil); c != 200 {
		t.Errorf("libraries must stay free: %d", c)
	}
	if e.do("GET", "/api/status", nil, &st); st.Pass || !st.PassRequired {
		t.Errorf("status when locked: %+v", st)
	}

	// Wrong key, then the right one.
	var p passInfo
	if c := e.do("POST", "/api/pass", map[string]string{"key": ""}, &p); c != 400 {
		t.Errorf("empty key = %d", c)
	}
	if c := e.do("POST", "/api/pass", map[string]string{"key": "AURA-WRONG-WRONG-WRONG-WRONG"}, &p); c != 409 || p.Code != "unknown_key" || p.Error == "" {
		t.Errorf("wrong key = %d %+v", c, p)
	}
	if e.do("GET", "/api/pass", nil, &p); p.Active || p.HasKey {
		t.Errorf("a wrong key must not be kept: %+v", p)
	}
	p = passInfo{}
	if c := e.do("POST", "/api/pass", map[string]string{"key": "  " + "aura-abcde-fghjk-lmnpq-rstuv "}, &p); c != 200 || !p.Active || p.Plan != "yearly" || !p.Renews {
		t.Fatalf("right key = %d %+v", c, p)
	}
	if p.Key != "AURA-•••••-•••••-•••••-RSTUV" {
		t.Errorf("the key should be shown masked, got %q", p.Key)
	}
	if c := e.do("GET", "/api/live/groups", nil, nil); c != 200 {
		t.Errorf("live TV with a pass = %d", c)
	}
	if c := e.do("POST", "/api/remote", map[string]bool{"enabled": true}, nil); c != 200 {
		t.Errorf("remote access with a pass = %d", c)
	}

	// A second server cannot use the same key unless it takes it over.
	e2 := setup(t)
	e2.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	p = passInfo{}
	if c := e2.do("POST", "/api/pass", map[string]string{"key": key}, &p); c != 409 || p.Code != "in_use" {
		t.Errorf("same key on a second server = %d %+v", c, p)
	}
	if c := e2.do("POST", "/api/pass", map[string]any{"key": key, "move": true}, &p); c != 200 || !p.Active {
		t.Errorf("moving the key = %d %+v", c, p)
	}
	// The first server finds out at its next check and locks again.
	p = passInfo{}
	if c := e.do("POST", "/api/pass", nil, &p); c != 409 || p.Code != "in_use" {
		t.Errorf("check again on the old server = %d %+v", c, p)
	}
	if e.do("GET", "/api/pass", nil, &p); p.Active || p.Problem == "" || !p.HasKey {
		t.Errorf("old server should be locked with a reason: %+v", p)
	}
	if c := e.do("GET", "/api/live/groups", nil, nil); c != 402 {
		t.Errorf("old server live TV = %d", c)
	}

	// Removing the key frees it for another server.
	if c := e2.do("DELETE", "/api/pass", nil, &p); c != 200 || p.Active || p.HasKey {
		t.Errorf("remove key = %d %+v", c, p)
	}
	p = passInfo{}
	if c := e.do("POST", "/api/pass", nil, &p); c != 200 || !p.Active || p.Problem != "" {
		t.Errorf("old server takes the freed key back = %d %+v", c, p)
	}

	// A viewer cannot touch the key.
	e.do("POST", "/api/users", map[string]any{"name": "kid", "password": "kidpass1"}, nil)
	e.do("POST", "/api/logout", nil, nil)
	e.do("POST", "/api/login", map[string]string{"name": "kid", "password": "kidpass1"}, nil)
	if c := e.do("GET", "/api/pass", nil, nil); c != 403 {
		t.Errorf("viewer reading the pass = %d", c)
	}
	if c := e.do("DELETE", "/api/pass", nil, nil); c != 403 {
		t.Errorf("viewer removing the pass = %d", c)
	}
}

func TestPassCancelled(t *testing.T) {
	key, revoke := fakeLicences(t)
	t.Setenv("AURORA_PASS_REQUIRED", "1")
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	var p passInfo
	if c := e.do("POST", "/api/pass", map[string]string{"key": key}, &p); c != 200 || !p.Active {
		t.Fatalf("activate = %d %+v", c, p)
	}
	revoke()
	if c := e.do("POST", "/api/pass", nil, &p); c != 409 || p.Code != "revoked" {
		t.Errorf("check after a refund = %d %+v", c, p)
	}
	if c := e.do("GET", "/api/live/groups", nil, nil); c != 402 {
		t.Errorf("live TV after the pass was cancelled = %d", c)
	}
}

// With the licence server unreachable, a pass already held keeps working.
func TestPassSurvivesOutage(t *testing.T) {
	key, _ := fakeLicences(t)
	t.Setenv("AURORA_PASS_REQUIRED", "1")
	e := setup(t)
	e.do("POST", "/api/setup", map[string]string{"name": "admin", "password": "secret123"}, nil)
	e.do("POST", "/api/pass", map[string]string{"key": key}, nil)
	t.Setenv("AURORA_LICENSE_URL", "http://127.0.0.1:1")
	var p passInfo
	if c := e.do("POST", "/api/pass", nil, &p); c != 502 {
		t.Errorf("check during an outage = %d", c)
	}
	if e.do("GET", "/api/pass", nil, &p); !p.Active {
		t.Errorf("the pass should survive an outage: %+v", p)
	}
	if c := e.do("GET", "/api/live/groups", nil, nil); c != 200 {
		t.Errorf("live TV during an outage = %d", c)
	}
}
