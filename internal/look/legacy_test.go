package look

import "testing"

func TestLegacyRequests(t *testing.T) {
	if err := CheckLegacy("requests.js", "requests.legacy.js"); err != nil {
		t.Fatal(err)
	}
}

func TestCompatRequests(t *testing.T) {
	if err := CheckCompat("compat.js", "requests.js", "art.js"); err != nil {
		t.Fatal(err)
	}
}
