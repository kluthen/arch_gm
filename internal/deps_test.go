package internal_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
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
// packages and the packages under it; the model packages know the
// leaves (calendar, detmath, money, and rng where the table lists it),
// not each other beyond the table; the transports (httpapi, stream) never
// import sim; save imports neither session nor anything above it; webui
// imports nothing of the engine.
// registry importing customers is the one known offender of "registry
// imports no model package" (specs/versions/v0.5.1/master-spec.md §12).
//
// @spec-link [[specification_package_dependencies]]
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
	"live":       {"calendar", "hardware", "registry", "save", "scenario", "session", "view"},
	"money":      {},
	"registry":   {"calendar", "customers", "money", "rng"},
	"rng":        {},
	"save":       {"jsonschema", "version"},
	"scenario":   {"calendar", "customers", "hardware", "jsonschema", "money", "registry", "version"},
	"session":    {"avail", "calendar", "ledger", "registry", "save", "scenario", "sim", "version", "view"},
	"sim":        {"calendar", "customers", "detmath", "flow", "hardware", "ledger", "money", "registry", "rng", "scenario", "sim/boxes", "sim/books", "sim/boxlife", "sim/clock", "sim/codec", "sim/disks", "sim/durability", "sim/figures", "sim/market", "sim/monitoring", "sim/notice", "sim/site", "sim/traffic", "sim/workloads"},
	"stream":     {"calendar", "jsonschema", "live", "money", "registry", "save", "session", "view"},
	"validate":   {"calendar", "customers", "hardware", "jsonschema", "ledger", "money", "registry", "scenario", "sim", "version"},
	"version":    {},
	"view":       {"calendar", "hardware", "jsonschema", "ledger", "money", "registry", "scenario", "sim"},
	"webui":      {},

	// The packages under internal/sim, by full path (MS v0.5.2 §5.3):
	// each lists the packages below it, the whole way down, and the
	// leaves codec, notice and clock; none lists sim, which sits above
	// all. An entry for a package not yet created is inert. The
	// packages they may import outside sim are the lowest of the
	// simulation's: what a chunk that creates one needs beyond them it
	// adds in its own change.
	"sim/codec":      {},
	"sim/notice":     {},
	"sim/clock":      {"calendar"},
	"sim/boxes":      {"calendar", "detmath", "flow", "money", "registry", "scenario", "sim/clock", "sim/codec", "sim/notice"},
	"sim/books":      {"calendar", "detmath", "ledger", "money", "registry", "scenario", "sim/boxes", "sim/clock", "sim/codec", "sim/notice"},
	"sim/site":       {"calendar", "detmath", "hardware", "money", "registry", "rng", "scenario", "sim/boxes", "sim/books", "sim/clock", "sim/codec", "sim/notice"},
	"sim/disks":      {"calendar", "detmath", "flow", "ledger", "money", "registry", "scenario", "sim/boxes", "sim/books", "sim/clock", "sim/codec", "sim/notice", "sim/site"},
	"sim/boxlife":    {"calendar", "detmath", "money", "registry", "sim/boxes", "sim/books", "sim/clock", "sim/codec", "sim/disks", "sim/notice", "sim/site"},
	"sim/traffic":    {"calendar", "detmath", "flow", "money", "registry", "scenario", "sim/boxes", "sim/books", "sim/boxlife", "sim/clock", "sim/codec", "sim/disks", "sim/notice", "sim/site"},
	"sim/workloads":  {"calendar", "customers", "detmath", "flow", "money", "registry", "scenario", "sim/boxes", "sim/books", "sim/boxlife", "sim/clock", "sim/codec", "sim/disks", "sim/notice", "sim/site", "sim/traffic"},
	"sim/market":     {"calendar", "customers", "detmath", "flow", "ledger", "money", "registry", "rng", "scenario", "sim/books", "sim/clock", "sim/codec", "sim/notice", "sim/traffic"},
	"sim/durability": {"calendar", "detmath", "flow", "ledger", "money", "registry", "scenario", "sim/boxes", "sim/books", "sim/boxlife", "sim/clock", "sim/codec", "sim/disks", "sim/notice", "sim/site", "sim/traffic"},
	"sim/figures":    {"detmath", "flow", "registry", "sim/boxes", "sim/boxlife", "sim/clock", "sim/codec", "sim/traffic"},
	"sim/monitoring": {"calendar", "money", "sim/clock", "sim/codec"},
}

// violations returns, sorted, each import between the packages under
// root/internal, nested ones included and named by their full path
// ("sim/boxes"), that allowed does not list, and each package it lacks.
// A package under internal/sim is refused to every package whose list
// does not name it, the transports, save and live among them.
func violations(root string) ([]string, error) {
	var out []string
	var dirs []string
	base := filepath.Join(root, "internal")
	err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() && path != base {
			dirs = append(dirs, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, dir := range dirs {
		rel, err := filepath.Rel(base, dir)
		if err != nil {
			return nil, err
		}
		pkg := filepath.ToSlash(rel)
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
				if dep != pkg && !slices.Contains(imports, dep) {
					out = append(out, fmt.Sprintf("internal/%s imports internal/%s (%s)", pkg, dep, filepath.Base(f)))
				}
			}
		}
	}
	sort.Strings(out)
	return slices.Compact(out), nil
}

// @test-link [[specification_package_dependencies]]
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

// plant writes one package under root/internal, its file importing the
// listed internal packages by their full path.
func plant(t *testing.T, root, pkg string, imports ...string) {
	t.Helper()
	dir := filepath.Join(root, "internal", filepath.FromSlash(pkg))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := "package " + filepath.Base(pkg) + "\n"
	for _, imp := range imports {
		src += "\nimport _ \"" + modulePrefix + imp + "\"\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The guards see a package under internal/sim by its full path.
func TestPackageDirectionSeesNestedPackages(t *testing.T) {
	cases := []struct {
		name string
		pkg  string
		imp  string
		want []string
	}{
		{"a nested package importing sim, upward", "sim/boxes", "sim", []string{"internal/sim/boxes imports internal/sim (a.go)"}},
		{"a nested package importing one above it", "sim/boxes", "sim/traffic", []string{"internal/sim/boxes imports internal/sim/traffic (a.go)"}},
		{"a transport importing a nested package", "httpapi", "sim/boxes", []string{"internal/httpapi imports internal/sim/boxes (a.go)"}},
		{"stream importing a nested package", "stream", "sim/site", []string{"internal/stream imports internal/sim/site (a.go)"}},
		{"save importing a nested package", "save", "sim/codec", []string{"internal/save imports internal/sim/codec (a.go)"}},
		{"live importing a nested package", "live", "sim/clock", []string{"internal/live imports internal/sim/clock (a.go)"}},
		{"a nested package importing one below it", "sim/site", "sim/boxes", nil},
		{"figures importing monitoring", "sim/figures", "sim/monitoring", []string{"internal/sim/figures imports internal/sim/monitoring (a.go)"}},
		{"traffic importing figures, upward", "sim/traffic", "sim/figures", []string{"internal/sim/traffic imports internal/sim/figures (a.go)"}},
		{"a nested package importing sim from the outside", "sim/market", "view", []string{"internal/sim/market imports internal/view (a.go)"}},
		{"sim importing a nested package", "sim", "sim/durability", nil},
		{"a nested package not in the list", "sim/other", "sim/boxes", []string{"internal/sim/other is not in the allowed list"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			plant(t, root, c.pkg, c.imp)
			got, err := violations(root)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, c.want) {
				t.Fatalf("violations = %v, want %v", got, c.want)
			}
		})
	}
}
