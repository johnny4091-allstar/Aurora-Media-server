// Package look holds the web files Aurora Media Server and Aurora Requests share: the
// styles, the generated artwork and the request screens.
package look

import (
	"embed"
	"net/http"
)

//go:embed style.css art.js requests.js requests.legacy.js compat.js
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
	return false
}
