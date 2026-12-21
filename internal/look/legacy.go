package look

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
)

// CheckLegacy reports whether the copy of a script made for older TV browsers (by
// scripts/legacy-js.sh) was made from the script as it is now, and holds nothing such a
// browser cannot read. The tests use it, so a change to the script fails until the copy is
// made again.
func CheckLegacy(src, legacy string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")))
	l, err := os.ReadFile(legacy)
	if err != nil {
		return fmt.Errorf("%s is missing: run scripts/legacy-js.sh", legacy)
	}
	m := regexp.MustCompile(`sha256 ([0-9a-f]{64})`).FindSubmatch(l)
	if m == nil || string(m[1]) != hex.EncodeToString(sum[:]) {
		return fmt.Errorf("%s was made from an older %s: run scripts/legacy-js.sh", legacy, src)
	}
	for _, re := range []string{`\?\.[^0-9]`, `\?\?`, `catch\s*\{`} {
		if loc := regexp.MustCompile(re).FindIndex(l); loc != nil {
			return fmt.Errorf("%s still has %q at byte %d", legacy, l[loc[0]:loc[1]], loc[0])
		}
	}
	return nil
}
