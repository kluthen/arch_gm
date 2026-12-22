// Package webui holds the browser UI's built files (MS §6, §11.1): the
// page, index.html, and its content-hashed assets, as the UI's build writes
// them into dist/. Under the build tag webui they are embedded in the
// binary; without it the package holds one page instead, the notice "UI not
// built: run make build", so the engine compiles and tests without Node.
//
// The package serves files only. The route beside /v1/, the method, the
// Host and Origin checks, the security and caching headers and the
// fallback of a non-asset path to the page are the HTTP server's.
package webui

import (
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

// Handler returns the handler answering a request with the file its path
// names, "/" naming the page, with that file's content type; a path naming
// no file is answered not found.
// @spec-link [[module_webui]]
func Handler() http.Handler {
	return http.HandlerFunc(serveFile)
}

// Has reports whether the URL path p names one of the UI's files ("/"
// naming the page), so that the HTTP server can tell an asset from one of
// the UI's own routes.
// @spec-link [[module_webui]]
func Has(p string) bool {
	name, ok := fileName(p)
	if !ok {
		return false
	}
	info, err := fs.Stat(files, name)
	return err == nil && info.Mode().IsRegular()
}

// fileName maps the URL path p to a name in files: "/" to the page, any
// other path to itself without its leading slash. A path that is not
// absolute, or that does not stay inside the files once cleaned, names
// none.
func fileName(p string) (string, bool) {
	if !strings.HasPrefix(p, "/") {
		return "", false
	}
	clean := path.Clean(p)
	if clean == "/" {
		return "index.html", true
	}
	name := strings.TrimPrefix(clean, "/")
	if !fs.ValidPath(name) {
		return "", false
	}
	return name, true
}

// @spec-link [[module_webui]]
func serveFile(w http.ResponseWriter, r *http.Request) {
	name, ok := fileName(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}
	f, err := files.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	content, ok := f.(io.ReadSeeker)
	if !ok {
		http.Error(w, "the file cannot be read", http.StatusInternalServerError)
		return
	}
	// The files carry no modification time: an embedded file has none.
	http.ServeContent(w, r, name, time.Time{}, content)
}

// mustSub returns fsys's subtree dir; the directive embedding it
// guarantees the directory exists.
func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
