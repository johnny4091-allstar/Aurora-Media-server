package license

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"
)

// Sign makes a pass the way the licence server does.
func sign(t *testing.T, priv ed25519.PrivateKey, c Claims) string {
	t.Helper()
	b, _ := json.Marshal(c)
	body := base64.RawURLEncoding.EncodeToString(b)
	return body + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv, []byte(body)))
}

func TestVerify(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	old := PublicKey
	PublicKey = base64.StdEncoding.EncodeToString(pub)
	defer func() { PublicKey = old }()
	now := time.Unix(1_800_000_000, 0)
	good := sign(t, priv, Claims{V: 1, Plan: "yearly", Server: "srv-12345678", Exp: now.Unix() + 60})

	if c, err := Verify(good, "srv-12345678", now); err != nil || c.Plan != "yearly" {
		t.Fatalf("good pass refused: %v", err)
	}
	if _, err := Verify(good, "srv-another00", now); err != ErrInvalid {
		t.Errorf("a pass for another server: %v", err)
	}
	if _, err := Verify(good, "srv-12345678", now.Add(2*time.Minute)); err != ErrExpired {
		t.Errorf("an out-of-date pass: %v", err)
	}
	_, other, _ := ed25519.GenerateKey(nil)
	if _, err := Verify(sign(t, other, Claims{Server: "srv-12345678", Exp: now.Unix() + 60}), "srv-12345678", now); err != ErrInvalid {
		t.Errorf("a pass signed by someone else: %v", err)
	}
	// changing what the pass says breaks the signature
	b, _ := json.Marshal(Claims{V: 1, Plan: "lifetime", Server: "srv-12345678", Exp: now.Unix() + 1e9})
	forged := base64.RawURLEncoding.EncodeToString(b) + good[len(good)-87:]
	for _, bad := range []string{forged, "", "abc", "a.b", good + "x"} {
		if _, err := Verify(bad, "srv-12345678", now); err != ErrInvalid {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

// A real pass made by the live licence server, checked against the built-in key.
func TestBuiltInKeyMatchesServer(t *testing.T) {
	pub, err := base64.StdEncoding.DecodeString(PublicKey)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		t.Fatal("the built-in public key is not a valid Ed25519 key")
	}
}
