// Package license checks Aurora Pass keys with the licence server and verifies the signed
// passes it hands back, so the paid extras keep working while the internet is down.
package license

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// PublicKey is the licence server's Ed25519 key. Passes signed by anything else are refused.
var PublicKey = "1XYxMPfSO3gAo5zJrR09CPxbZALUywyXoK+UB/Ufkxc="

// DefaultServer is where keys are checked and updates are offered: the Aurora website. Older
// versions use https://aurora-media-server.netlify.app, which serves the same site and must keep
// working. AURORA_LICENSE_URL overrides it (for testing).
const DefaultServer = "https://aurora-media-server.org"

func ServerURL() string {
	if u := strings.TrimRight(os.Getenv("AURORA_LICENSE_URL"), "/"); u != "" {
		return u
	}
	return DefaultServer
}

// Claims is what a pass says.
type Claims struct {
	V        int      `json:"v"`
	ID       string   `json:"id"`
	Plan     string   `json:"plan"`
	Server   string   `json:"server"`
	Features []string `json:"features"`
	Iat      int64    `json:"iat"`
	Exp      int64    `json:"exp"`
}

var ErrInvalid = errors.New("this pass is not valid")
var ErrExpired = errors.New("this pass has run out")

// Verify checks a pass: signed by the licence server, made for this server, and still in date.
func Verify(token, server string, now time.Time) (*Claims, error) {
	pub, err := base64.StdEncoding.DecodeString(PublicKey)
	body, sig, ok := strings.Cut(token, ".")
	if err != nil || len(pub) != ed25519.PublicKeySize || !ok {
		return nil, ErrInvalid
	}
	s, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil || !ed25519.Verify(pub, []byte(body), s) {
		return nil, ErrInvalid
	}
	raw, err := base64.RawURLEncoding.DecodeString(body)
	var c Claims
	if err != nil || json.Unmarshal(raw, &c) != nil || c.Server == "" || c.Server != server {
		return nil, ErrInvalid
	}
	if now.Unix() >= c.Exp {
		return &c, ErrExpired
	}
	return &c, nil
}

// Refused is the licence server saying no, with a reason written for the person to read.
type Refused struct {
	Code    string `json:"error"`
	Message string `json:"message"`
}

func (e *Refused) Error() string { return e.Message }

// Info describes a licence.
type Info struct {
	Plan    string `json:"plan"`
	Status  string `json:"status"`
	Expires int64  `json:"expires"` // milliseconds; 0 = never
	Renews  bool   `json:"renews"`
}

type Result struct {
	Token   string `json:"token"`
	License Info   `json:"license"`
}

var client = &http.Client{Timeout: 20 * time.Second}

func call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, _ := json.Marshal(in)
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, ServerURL()+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= 500 {
		return errors.New("the licence server is having trouble")
	}
	if res.StatusCode != 200 {
		var r Refused
		if json.Unmarshal(raw, &r) != nil || r.Code == "" {
			return errors.New("the licence server gave an answer Aurora did not understand")
		}
		return &r
	}
	return json.Unmarshal(raw, out)
}

// Activate ties a key to this server and returns a fresh pass. Calling it again renews the pass.
// move takes the key over from another server.
func Activate(ctx context.Context, key, server, name, version string, move bool) (*Result, error) {
	var r Result
	err := call(ctx, "POST", "/api/license/activate", map[string]any{"key": key, "server": server, "name": name, "version": version, "move": move}, &r)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// Deactivate frees a key so it can be used on another server.
func Deactivate(ctx context.Context, key, server string) error {
	var r struct{}
	return call(ctx, "POST", "/api/license/deactivate", map[string]any{"key": key, "server": server}, &r)
}

// OnSale reports whether Aurora Pass can be bought yet. Until it can, nothing is locked.
func OnSale(ctx context.Context) (bool, error) {
	var r struct {
		OnSale bool `json:"onSale"`
	}
	err := call(ctx, "GET", "/api/license/status", nil, &r)
	return r.OnSale, err
}
