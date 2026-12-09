package httpapi

import (
	"bytes"
	"io"
	"io/fs"
	"net"
	"net/http"
	"path"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// fakeUI are UI files as the UI's build writes them: the page, two hashed
// assets and one file without a hash.
var fakeUI = fstest.MapFS{
	"index.html":                {Data: []byte("<!doctype html><title>arch_gm</title><p>the page</p>")},
	"assets/index-AbC12_-9.js":  {Data: []byte("console.log(1)")},
	"assets/index-xY3_zz0Q.css": {Data: []byte("body{}")},
	"favicon.ico":               {Data: []byte("icon")},
}

// filesOf serves fsys as internal/webui serves its files: "/" names the
// page, any other path the file it names, a path naming no file is not
// found.
func filesOf(fsys fs.FS) uiFiles {
	name := func(p string) string {
		if p == "/" {
			return "index.html"
		}
		return strings.TrimPrefix(path.Clean(p), "/")
	}
	has := func(p string) bool {
		info, err := fs.Stat(fsys, name(p))
		return err == nil && info.Mode().IsRegular()
	}
	return uiFiles{has: has, handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := fs.ReadFile(fsys, name(r.URL.Path))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		http.ServeContent(w, r, name(r.URL.Path), time.Time{}, bytes.NewReader(data))
	})}
}

// withFakeUI gives the server fakeUI's files.
func withFakeUI(s *Server) { s.ui = filesOf(fakeUI) }

// fetch sends a request without a body and returns the response, its body
// read; hdr adds or replaces headers.
func (h *harness) fetch(method, p string, hdr ...string) (*http.Response, string) {
	h.t.Helper()
	req, err := http.NewRequest(method, "http://"+h.public+p, nil)
	if err != nil {
		h.t.Fatal(err)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		if hdr[i] == "Host" {
			req.Host = hdr[i+1]
		} else {
			req.Header.Set(hdr[i], hdr[i+1])
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		h.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		h.t.Fatal(err)
	}
	return resp, string(body)
}

// checkUIHeaders checks that a response carries the UI's headers exactly,
// and the caching rule cache.
func checkUIHeaders(t *testing.T, what string, resp *http.Response, cache string) {
	t.Helper()
	want := map[string]string{
		"Content-Security-Policy": "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; " +
			"font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; object-src 'none'; " +
			"frame-ancestors 'none'",
		"X-Content-Type-Options":       "nosniff",
		"Referrer-Policy":              "no-referrer",
		"X-Frame-Options":              "DENY",
		"Cross-Origin-Opener-Policy":   "same-origin",
		"Cross-Origin-Resource-Policy": "same-origin",
		"Cache-Control":                cache,
	}
	for k, v := range want {
		if got := resp.Header.Values(k); len(got) != 1 || got[0] != v {
			t.Errorf("%s: %s is %q, want %q", what, k, got, v)
		}
	}
}

// "/", an asset and an unknown UI path answer with the headers of MS §6:
// the page, and any file without a content hash, no-cache; a hashed asset
// immutable. A path that is no file and is not under /v1/ answers the
// page, so the UI's own routes survive a reload.
//
// @test-link [[req_browser_ui]]
// @test-link [[rule_ui_forbids_framing]]
// @test-link [[api_http_server]]
func TestUIServedWithItsHeaders(t *testing.T) {
	h := newHarness(t, Config{}, withFakeUI)
	page := string(fakeUI["index.html"].Data)
	for _, c := range []struct {
		path, body, typ, cache string
	}{
		{"/", page, "text/html", "no-cache"},
		{"/assets/index-AbC12_-9.js", "console.log(1)", "text/javascript", "max-age=31536000, immutable"},
		{"/assets/index-xY3_zz0Q.css", "body{}", "text/css", "max-age=31536000, immutable"},
		{"/favicon.ico", "icon", "", "no-cache"},
		{"/games/few-days-1", page, "text/html", "no-cache"},
		{"/games/few-days-1/result", page, "text/html", "no-cache"},
		{"/assets/gone-AbC12_-9.js", page, "text/html", "no-cache"},
		{"/index.html", page, "text/html", "no-cache"},
		{"/v1games", page, "text/html", "no-cache"},
	} {
		resp, body := h.fetch("GET", c.path)
		if resp.StatusCode != http.StatusOK || body != c.body {
			t.Errorf("GET %s: %d %q, want 200 %q", c.path, resp.StatusCode, body, c.body)
			continue
		}
		if ct := resp.Header.Get("Content-Type"); c.typ != "" && !strings.HasPrefix(ct, c.typ) {
			t.Errorf("GET %s: content type %q, want %s", c.path, ct, c.typ)
		}
		checkUIHeaders(t, "GET "+c.path, resp, c.cache)
	}
	resp, body := h.fetch("HEAD", "/games/few-days-1")
	if resp.StatusCode != http.StatusOK || body != "" {
		t.Errorf("HEAD /games/few-days-1: %d %q", resp.StatusCode, body)
	}
	checkUIHeaders(t, "HEAD /games/few-days-1", resp, "no-cache")
}

// "/" and any UI path answer internal/webui's page, with the UI's headers:
// without the webui tag (a plain go test) the "UI not built" notice, with
// it the UI's own page.
//
// @test-link [[req_browser_ui]]
func TestUINotBuiltPage(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	for _, p := range []string{"/", "/games/few-days-1"} {
		resp, body := h.fetch("GET", p)
		if resp.StatusCode != http.StatusOK || !strings.Contains(body, "UI not built") && !strings.Contains(body, "<script") {
			t.Fatalf("GET %s: %d %q", p, resp.StatusCode, body)
		}
		checkUIHeaders(t, "GET "+p, resp, "no-cache")
	}
}

// The UI's files are served at any address (MS §6): a GET and a HEAD for
// the page, an asset or a UI path, with a foreign Host and Origin, are
// answered 200 with the UI's headers. Another method outside /v1/ is
// checked first: refused forbidden_origin at a foreign address, 405 at an
// accepted one.
//
// @test-link [[rule_host_and_origin_checked]]
// @test-link [[req_browser_ui]]
// @test-link [[api_http_server]]
func TestUIFilesServedAtAnyAddress(t *testing.T) {
	h := newHarness(t, Config{}, withFakeUI)
	_, port, _ := net.SplitHostPort(h.public)
	for _, c := range []struct{ path, cache string }{
		{"/", "no-cache"}, {"/assets/index-AbC12_-9.js", "max-age=31536000, immutable"}, {"/games/few-days-1", "no-cache"},
	} {
		for _, m := range []string{"GET", "HEAD"} {
			for _, hdr := range [][]string{
				{"Host", "attacker.example:" + port, "Origin", "http://attacker.example:" + port},
				{"Host", "localhost:1"},
				{"Origin", "null"},
				{"Origin", "http://localhost:1"},
			} {
				resp, _ := h.fetch(m, c.path, hdr...)
				if resp.StatusCode != http.StatusOK {
					t.Errorf("%s %s %v: %d, want 200", m, c.path, hdr, resp.StatusCode)
					continue
				}
				checkUIHeaders(t, m+" "+c.path, resp, c.cache)
			}
		}
	}
	for _, p := range []string{"/", "/games/few-days-1"} {
		h.refused(http.StatusForbidden, "forbidden_origin", "", "POST", p, map[string]any{}, "Host", "attacker.example:"+port)
		h.refused(http.StatusForbidden, "forbidden_origin", "", "PUT", p, map[string]any{}, "Origin", "http://attacker.example")
		h.refused(http.StatusMethodNotAllowed, "invalid_request", "", "POST", p, map[string]any{}, "Host", "localhost:"+port)
	}
}

// The UI takes GET only: any other method on a UI path is refused 405
// invalid_request, with the methods it takes.
//
// @test-link [[req_browser_ui]]
// @test-link [[api_http_server]]
func TestUIOnlyByGet(t *testing.T) {
	h := newHarness(t, Config{}, withFakeUI)
	for _, c := range []struct{ method, path string }{
		{"POST", "/"}, {"PUT", "/"}, {"DELETE", "/"}, {"PATCH", "/games/few-days-1"},
		{"POST", "/assets/index-AbC12_-9.js"}, {"OPTIONS", "/"},
	} {
		h.refused(http.StatusMethodNotAllowed, "invalid_request", "", c.method, c.path, map[string]any{})
		resp, _ := h.fetch(c.method, c.path)
		if allow := resp.Header.Get("Allow"); allow != "GET, HEAD" {
			t.Errorf("%s %s: Allow %q", c.method, c.path, allow)
		}
		checkUIHeaders(t, c.method+" "+c.path, resp, "no-store")
	}
}

// Paths under /v1/ stay the API's: one no route matches is still refused
// 404 invalid_request, a method a route does not take 405; neither answers
// the page.
//
// @test-link [[api_http_server]]
func TestAPIPathsAreNotTheUIs(t *testing.T) {
	h := newHarness(t, Config{}, withFakeUI)
	for _, p := range []string{"/v1/nothing", "/v1/", "/v1", "/v1/games/x/nothing"} {
		h.refused(http.StatusNotFound, "invalid_request", "", "GET", p, nil)
	}
	h.refused(http.StatusMethodNotAllowed, "invalid_request", "", "PATCH", "/v1/games", nil)
	h.ok(http.StatusOK, "GET", "/v1/games", nil)
}

// A playtest server serves no UI: "/", every asset and every UI path
// answer 404, as a path no route matches, whatever the method; its API is
// unchanged.
//
// @test-link [[rule_no_ui_on_playtest_server]]
// @test-link [[rule_playtest_mode_server]]
func TestNoUIOnPlaytestServer(t *testing.T) {
	h := newHarness(t, Config{Playtest: "few-days", MaxGames: 1}, withFakeUI)
	_, port, _ := net.SplitHostPort(h.public)
	for _, p := range []string{"/", "/assets/index-AbC12_-9.js", "/favicon.ico", "/games/few-days-1", "/index.html"} {
		h.refused(http.StatusNotFound, "invalid_request", "", "GET", p, nil)
		h.refused(http.StatusNotFound, "invalid_request", "", "POST", p, map[string]any{})
		h.refused(http.StatusForbidden, "forbidden_origin", "", "GET", p, nil, "Host", "attacker.example:"+port)
		if resp, _ := h.fetch("HEAD", p, "Host", "attacker.example:"+port); resp.StatusCode != http.StatusForbidden {
			t.Errorf("HEAD %s with a foreign Host on a playtest server: %d, want 403", p, resp.StatusCode)
		}
		h.refused(http.StatusForbidden, "forbidden_origin", "", "GET", p, nil, "Origin", "http://attacker.example")
		resp, _ := h.fetch("GET", p)
		if csp := resp.Header.Get("Content-Security-Policy"); csp != "" {
			t.Errorf("GET %s on a playtest server carries the UI's headers", p)
		}
	}
	h.refused(http.StatusNotFound, "invalid_request", "", "GET", "/v1/nothing", nil)
	h.ok(http.StatusOK, "GET", "/v1/games", nil)
	h.ok(http.StatusCreated, "POST", "/v1/games", map[string]any{})
}
