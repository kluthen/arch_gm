package httpapi

// @spec-link [[req_browser_ui]]

import (
	"net/http"
	"path"
	"regexp"
	"strings"

	"github.com/kluthen/arch_gm/internal/webui"
)

// uiFiles are the UI's files the server serves: whether a path names one
// ("/" naming the page), and the handler answering with it. They are
// internal/webui's; a test gives the server others.
type uiFiles struct {
	has     func(p string) bool
	handler http.Handler
}

func builtUI() uiFiles { return uiFiles{has: webui.Has, handler: webui.Handler()} }

// uiHeaders are the headers of every UI response (MS §6): a
// Content-Security-Policy with no unsafe-* source, and both framing bans,
// frame-ancestors and X-Frame-Options for older browsers.
// @spec-link [[rule_ui_forbids_framing]]
var uiHeaders = [][2]string{
	{"Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; " +
		"font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; object-src 'none'; " +
		"frame-ancestors 'none'"},
	{"X-Content-Type-Options", "nosniff"},
	{"Referrer-Policy", "no-referrer"},
	{"X-Frame-Options", "DENY"},
	{"Cross-Origin-Opener-Policy", "same-origin"},
	{"Cross-Origin-Resource-Policy", "same-origin"},
}

// The caching rules: the page, and any file without a content hash in its
// name, is revalidated on every load; an asset with one never changes.
const (
	cacheRevalidate = "no-cache"
	cacheImmutable  = "max-age=31536000, immutable"
)

// hashedAsset matches the name of an asset the UI's build gave a content
// hash: assets/<name>-<hash>.<ext>, the hash Vite's eight characters.
var hashedAsset = regexp.MustCompile(`^/assets/[^/]+-[A-Za-z0-9_-]{8}\.[A-Za-z0-9]+$`)

// apiPath reports whether URL path p is the API's, under /v1/ once
// cleaned (/v1 included): the API's routes answer it, and the UI never.
func apiPath(p string) bool {
	return strings.HasPrefix(p, "/v1/") || strings.HasPrefix(path.Clean(p)+"/", "/v1/")
}

// servesUI reports whether the UI answers r: any path outside /v1/, on a
// server that is not a playtest server. A playtest server serves no UI: a
// path outside /v1/ is answered as a path no route matches, 404, so the UI
// is hidden there rather than refused.
// @spec-link [[rule_no_ui_on_playtest_server]]
// @spec-link [[api_http_server]]
func (s *Server) servesUI(r *http.Request) bool {
	return s.cfg.Playtest == "" && !apiPath(r.URL.Path)
}

// serveUI answers a request for the UI, at any address for a GET or HEAD,
// its Host and Origin checked for any other method: GET (and its HEAD)
// only, refused 405 invalid_request otherwise;
// a path naming one of the UI's files gets that file, any other path the
// page, so the UI's own routes survive a reload. Every response carries
// the UI's headers; the page and any unhashed file are revalidated, a
// hashed asset cached for good.
// @spec-link [[rule_ui_forbids_framing]]
// @spec-link [[api_http_server]]
func (s *Server) serveUI(w http.ResponseWriter, r *http.Request) {
	for _, h := range uiHeaders {
		w.Header().Set(h[0], h[1])
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, s.cfg.Logf, &routeError{status: http.StatusMethodNotAllowed,
			err: refuseErr(codeInvalidRequest, "", r.URL.Path+" does not take "+r.Method)})
		return
	}
	p := r.URL.Path
	if p != "/" && !s.ui.has(p) {
		r = r.Clone(r.Context())
		r.URL.Path, r.URL.RawPath = "/", ""
		p = "/"
	}
	cache := cacheRevalidate
	if hashedAsset.MatchString(p) {
		cache = cacheImmutable
	}
	w.Header().Set("Cache-Control", cache)
	s.ui.handler.ServeHTTP(w, r)
}
