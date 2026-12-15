package internal_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

const modulePrefix = "github.com/kluthen/arch_gm/internal/"

// allowed lists, per package of internal/, the internal packages its
// non-test files may import: the direction of
// specification_package_dependencies. The simulation knows the model
// packages; the model packages know only rng, detmath and money; the
// transports (httpapi, stream) never import sim; save imports neither
// session nor anything above it; webui imports nothing of the engine.
// registry importing customers is the one known offender of "registry
// imports no model package" (specs/versions/v0.5.1/master-spec.md §12).
//
// @spec-link specification_package_dependencies
var allowed = map[string][]string{
	"avail":      {"calendar", "money", "registry", "scenario", "sim"},
	"calendar":   {},
	"cli":        {"avail", "calendar", "client", "content", "hardware", "httpapi", "live", "registry", "save", "scenario", "session", "sim", "stream", "validate", "version", "view", "webui"},
	"client":     {"avail", "httpapi", "session", "view"},
	"content":    {"customers", "money", "registry"},
	"customers":  {"calendar", "detmath", "money"},
	"detmath":    {},
	"flow":       {"detmath"},
	"hardware":   {"calendar", "money", "registry"},
	"httpapi":    {"avail", "calendar", "jsonschema", "live", "registry", "save", "scenario", "session", "stream", "view", "webui"},
	"jsonschema": {},
	"ledger":     {"calendar", "money"},
	"live":       {"calendar", "hardware", "registry", "save", "scenario", "session", "sim", "view"},
	"money":      {},
	"registry":   {"calendar", "customers", "money", "rng"},
	"rng":        {},
	"save":       {"jsonschema", "version"},
	"scenario":   {"calendar", "customers", "hardware", "jsonschema", "money", "registry", "version"},
	"session":    {"avail", "calendar", "ledger", "registry", "save", "scenario", "sim", "version", "view"},
	"sim":        {"calendar", "customers", "detmath", "flow", "hardware", "ledger", "money", "registry", "rng", "scenario"},
	"stream":     {"calendar", "jsonschema", "live", "money", "registry", "save", "session", "view"},
	"validate":   {"calendar", "customers", "hardware", "jsonschema", "ledger", "money", "registry", "scenario", "sim", "version"},
	"version":    {},
	"view":       {"calendar", "hardware", "jsonschema", "ledger", "money", "registry", "scenario", "sim"},
	"webui":      {},
}

// violations returns, sorted, each import between the packages under
// root/internal that allowed does not list, and each package it lacks.
func violations(root string) ([]string, error) {
	var out []string
	dirs, err := filepath.Glob(filepath.Join(root, "internal", "*"))
	if err != nil {
		return nil, err
	}
	for _, dir := range dirs {
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			continue
		}
		pkg := filepath.Base(dir)
		files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
		files = slices.DeleteFunc(files, func(f string) bool { return strings.HasSuffix(f, "_test.go") })
		if len(files) == 0 {
			continue
		}
		imports, listed := allowed[pkg]
		if !listed {
			out = append(out, fmt.Sprintf("internal/%s is not in the allowed list", pkg))
			continue
		}
		for _, f := range files {
			af, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
			if err != nil {
				return nil, err
			}
			for _, imp := range af.Imports {
				path := strings.Trim(imp.Path.Value, `"`)
				dep, internal := strings.CutPrefix(path, modulePrefix)
				if !internal {
					continue
				}
				dep, _, _ = strings.Cut(dep, "/")
				if dep != pkg && !slices.Contains(imports, dep) {
					out = append(out, fmt.Sprintf("internal/%s imports internal/%s (%s)", pkg, dep, filepath.Base(f)))
				}
			}
		}
	}
	sort.Strings(out)
	return slices.Compact(out), nil
}

// @test-link specification_package_dependencies
func TestPackageDirection(t *testing.T) {
	got, err := violations("..")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range got {
		t.Error(v)
	}
}

// A transport importing sim is caught.
func TestPackageDirectionCatchesHttpapiImportingSim(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "internal", "httpapi")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := "package httpapi\n\nimport _ \"" + modulePrefix + "sim\"\n"
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := violations(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"internal/httpapi imports internal/sim (a.go)"}
	if !slices.Equal(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}
