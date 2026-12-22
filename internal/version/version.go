// Package version holds the build version (overridden via -ldflags) and semver comparison.
package version

import (
	"strconv"
	"strings"
)

// Current is set at build time: -ldflags "-X .../internal/version.Current=1.2.3"
var Current = "0.1.0"

// Dev reports a build from source rather than a release (releases set Current when they are
// built). Such a build never installs an update by itself: it would replace the program being
// worked on or tested with a release, and restart in the middle of the work.
func Dev() bool { return Current == "0.1.0" }

// Compare returns -1, 0, 1 comparing semver-ish strings (leading "v" and pre-release tails ignored).
func Compare(a, b string) int {
	pa, pb := parse(a), parse(b)
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func parse(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	var out [3]int
	for i, p := range strings.SplitN(v, ".", 3) {
		out[i], _ = strconv.Atoi(p)
	}
	return out
}
