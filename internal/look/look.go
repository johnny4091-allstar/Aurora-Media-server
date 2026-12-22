// Package look holds the web files Aurora Media Server and Aurora Requests share: the
// styles, the generated artwork and the request screens.
package look

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed style.css art.js requests.js requests.legacy.js compat.js fonts/*.woff2 fonts/OFL.txt
var FS embed.FS

var files = http.FileServer(http.FS(FS))

// Serve answers for one of the shared files and reports whether it did.
func Serve(w http.ResponseWriter, r *http.Request) bool {
	switch r.URL.Path {
	case "/style.css", "/art.js", "/requests.js", "/requests.legacy.js", "/compat.js":
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
		return true
	}
	// The interface's font (Inter, under the SIL Open Font License: fonts/OFL.txt).
	if strings.HasPrefix(r.URL.Path, "/fonts/") && !strings.Contains(r.URL.Path, "..") {
		if _, err := fs.Stat(FS, strings.TrimPrefix(r.URL.Path, "/")); err == nil {
			w.Header().Set("Cache-Control", "public, max-age=604800")
			files.ServeHTTP(w, r)
			return true
		}
	}
	return false
}
