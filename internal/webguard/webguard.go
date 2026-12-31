// Package webguard keeps other websites from using Aurora through the browser of someone who uses
// it: a page elsewhere (or another program's page on the same PC, at another port) must not be able
// to change anything with that person's session, and must not reach the parts that need no
// sign-in (first-time setup, DLNA) by pointing a web address of its own at this PC.
package webguard

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// CrossSite reports a request that would change something and that a browser says comes from
// another site. Programs that are not browsers (the Android app's own calls, Aurora Requests,
// TVs) send neither header and are not affected.
func CrossSite(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	// Browsers from 2020 on say where a request comes from, whatever proxy is in between.
	if s := r.Header.Get("Sec-Fetch-Site"); s != "" {
		return s != "same-origin" && s != "none"
	}
	o := r.Header.Get("Origin")
	if o == "" {
		return false
	}
	u, err := url.Parse(o)
	if err != nil || u.Host == "" {
		return true // "null": a sandboxed frame, a file, a redirect from elsewhere
	}
	return !strings.EqualFold(u.Host, r.Host) && !strings.EqualFold(u.Host, r.Header.Get("X-Forwarded-Host"))
}

// Protect refuses cross-site requests that would change something, and tells browsers not to
// show Aurora inside another site's page (which could trick someone into clicking).
func Protect(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if CrossSite(r) {
			http.Error(w, `{"error":"This request came from another website, so Aurora refused it."}`, http.StatusForbidden)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// ThisPC reports whether the address the browser asked for names this PC: an IP address,
// localhost, or the PC's own name. A website that points a name of its own at a PC on the home
// network (DNS rebinding) asks for that name instead.
func ThisPC(r *http.Request) bool {
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.ToLower(strings.TrimSuffix(strings.Trim(host, "[]"), "."))
	if host == "" || net.ParseIP(host) != nil || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	name, err := os.Hostname()
	if err != nil || name == "" {
		return false
	}
	name = strings.ToLower(name)
	for _, n := range []string{name, name + ".local", name + ".lan", name + ".home", name + ".localdomain", name + ".home.arpa"} {
		if host == n {
			return true
		}
	}
	return false
}

// SameHostRedirects is a CheckRedirect for HTTP clients that send a key or password in a
// header: Go would carry those headers along to another server a redirect points at, so a
// redirect is only followed on the same server.
func SameHostRedirects(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return http.ErrUseLastResponse
	}
	if !strings.EqualFold(req.URL.Host, via[0].URL.Host) || req.URL.Scheme != via[0].URL.Scheme && via[0].URL.Scheme == "https" {
		return http.ErrUseLastResponse
	}
	return nil
}

// Proxied reports a request that came through a proxy on the way: its sender is not the address
// it arrived from.
func Proxied(r *http.Request) bool {
	for _, h := range []string{"X-Forwarded-For", "Forwarded", "X-Real-Ip", "Cf-Connecting-Ip", "True-Client-Ip"} {
		if r.Header.Get(h) != "" {
			return true
		}
	}
	return false
}
