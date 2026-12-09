package webui

import (
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"
)

func get(t *testing.T, p string) *http.Response {
	t.Helper()
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
	return rec.Result()
}

func body(t *testing.T, res *http.Response) string {
	t.Helper()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// "/" serves the page as HTML: without the webui tag the "UI not built"
// notice, with it the UI's own page.
//
// @test-link [[module_webui]]
func TestRootServesThePage(t *testing.T) {
	res := get(t, "/")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET / answered %d", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("GET / has content type %q", ct)
	}
	page := body(t, res)
	notice := strings.Contains(page, "UI not built: run <code>make build</code>")
	if notice == Built {
		t.Fatalf("Built is %v and the page %s the notice:\n%s", Built, map[bool]string{true: "is", false: "is not"}[notice], page)
	}
	if !Has("/") {
		t.Fatal(`Has("/") is false`)
	}
}

// A path naming no file is answered not found, and Has says so, whatever
// the path's shape.
//
// @test-link [[module_webui]]
func TestPathNamingNoFileIsNotFound(t *testing.T) {
	for _, p := range []string{"/assets/none.js", "/games/few-days-1", "/assets", "/assets/", "/../go.mod", "/notbuilt/index.html"} {
		if res := get(t, p); res.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s answered %d, want 404", p, res.StatusCode)
		}
		if Has(p) {
			t.Errorf("Has(%q) is true", p)
		}
	}
	if Has("index.html") {
		t.Error(`Has("index.html") is true for a path that is not absolute`)
	}
}

// Every file the package holds is served at its path with its content
// type: under the webui tag, each of the UI's built assets.
//
// @test-link [[module_webui]]
func TestEveryFileServedWithItsType(t *testing.T) {
	n := 0
	err := fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		n++
		p := "/" + name
		if !Has(p) {
			t.Errorf("Has(%q) is false", p)
		}
		res := get(t, p)
		if res.StatusCode != http.StatusOK {
			t.Errorf("GET %s answered %d", p, res.StatusCode)
			return nil
		}
		want, _, _ := strings.Cut(mime.TypeByExtension(path.Ext(name)), ";")
		if got, _, _ := strings.Cut(res.Header.Get("Content-Type"), ";"); want != "" && got != want {
			t.Errorf("GET %s has content type %q, want %q", p, got, want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if Built && n < 2 {
		t.Fatalf("the built UI holds %d files: the page and its assets expected", n)
	}
	if !Built && n != 1 {
		t.Fatalf("without the UI the package holds %d files, want the one page", n)
	}
}
