package look

import "testing"

func TestLegacyRequests(t *testing.T) {
	if err := CheckLegacy("requests.js", "requests.legacy.js"); err != nil {
		t.Fatal(err)
	}
}
