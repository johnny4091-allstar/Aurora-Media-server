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
	// What Chrome 53 (LG TVs from 2018 and 2019) cannot read: optional chaining, ??, catch without
	// a name, async functions and await.
	for _, re := range []string{`\?\.[^0-9]`, `\?\?`, `catch\s*\{`, `\basync\s+(function\b|\(|[A-Za-z_$][\w$]*\s*=>)`, `\bawait\s`} {
		if loc := regexp.MustCompile(re).FindIndex(l); loc != nil {
			return fmt.Errorf("%s still has %q at byte %d", legacy, l[loc[0]:loc[1]], loc[0])
		}
	}
	// esbuild turns a regular expression an old engine cannot read into new RegExp(...), which
	// then fails when that line runs: the script must not use one.
	if n, m := bytes.Count(b, []byte("new RegExp(")), bytes.Count(l, []byte("new RegExp(")); m > n {
		return fmt.Errorf("%s uses a regular expression older TV browsers cannot read (such as the s flag or a lookbehind)", src)
	}
	return nil
}

// Newer built-in functions the interface may use only because compat.js fills them in for older
// TV browsers: what the script uses (left) needs what compat.js has (right). A function that
// compat.js cannot fill in is not allowed at all (CheckCompat lists them).
var needs = []struct{ use, has, what string }{
	{`\.padStart\(|\.padEnd\(`, `'padStart'`, "padStart (Chrome 57)"},
	{`\.flatMap\(`, `'flatMap'`, "flatMap (Chrome 69)"},
	{`\.flat\(`, `'flat'`, "flat (Chrome 69)"},
	{`Object\.(entries|values)\(`, `'entries'`, "Object.entries (Chrome 54)"},
	{`Object\.fromEntries\(`, `Object.fromEntries`, "Object.fromEntries (Chrome 73)"},
	{`\.finally\(`, `'finally'`, "Promise finally (Chrome 63)"},
	{`\.(scrollBy|scrollTo|scroll)\(\s*\{`, `'scrollBy'`, "scrolling with options (Chrome 61)"},
	{`\.(append|prepend|before|after|replaceWith)\(`, `'replaceWith'`, "append and replaceWith (Chrome 54)"},
	{`\.isConnected\b`, `'isConnected'`, "isConnected (Chrome 54)"},
	{`once:\s*true`, `onceOK`, "listeners that run once (Chrome 55)"},
}

var never = []struct{ use, what string }{
	{`\.replaceAll\(`, "replaceAll (Chrome 85)"},
	{`\.matchAll\(`, "matchAll (Chrome 73)"},
	{`\.at\(-?[\w.]+\)`, "at() (Chrome 92)"},
	{`structuredClone\(`, "structuredClone (Chrome 98)"},
	{`Object\.hasOwn\(`, "Object.hasOwn (Chrome 93)"},
	{`\.findLast(Index)?\(`, "findLast (Chrome 97)"},
	{`\.(toSorted|toReversed|toSpliced)\(`, "toSorted (Chrome 110)"},
	{`Promise\.(allSettled|any)\(`, "Promise.allSettled (Chrome 76)"},
	{`\.replaceChildren\(`, "replaceChildren (Chrome 86)"},
	{`\.toggleAttribute\(`, "toggleAttribute (Chrome 69)"},
	{`queueMicrotask\(`, "queueMicrotask (Chrome 71)"},
	{`globalThis`, "globalThis (Chrome 71)"},
}

// CheckCompat reports a built-in function a script uses that older TV browsers do not have and
// compat.js does not fill in: on such a TV the page would stop with an error.
func CheckCompat(compat string, scripts ...string) error {
	c, err := os.ReadFile(compat)
	if err != nil {
		return err
	}
	for _, f := range scripts {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		for _, n := range needs {
			if loc := regexp.MustCompile(n.use).FindIndex(b); loc != nil && !bytes.Contains(c, []byte(n.has)) {
				return fmt.Errorf("%s uses %s (%q) and compat.js does not fill it in for older TVs", f, n.what, b[loc[0]:loc[1]])
			}
		}
		for _, n := range never {
			if loc := regexp.MustCompile(n.use).FindIndex(b); loc != nil {
				return fmt.Errorf("%s uses %s (%q), which older TV browsers do not have", f, n.what, b[loc[0]:loc[1]])
			}
		}
	}
	return nil
}
