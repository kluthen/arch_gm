package detmath

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The two package sets of MS §5.1, by directory under internal/. A chunk
// that adds a simulation or presentation package lists it here in the same
// change (and a simulation package in the Makefile's NO_RACE_PKGS too).
// registry and scenario, which read the scenario into the values the game
// runs on, joined the simulation set in v0.5.1 (MS v0.5.1 §4, item 6).
var (
	// Compute game state, or the scenario's values it starts from. Every
	// package under internal/sim joins it by itself (simulationSet).
	simulationPackages = []string{"sim", "detmath", "rng", "money", "flow", "customers", "ledger", "content", "hardware", "registry", "scenario", "calendar"}
	// Compute what a client is shown, or the validator's report, from it.
	presentationPackages = []string{"validate", "view", "avail", "session", "stream"}
)

// simulationSet returns the simulation packages under root/internal, by
// path from it: the listed ones, and every package under internal/sim,
// found in the tree so that a new one is covered without a hand list.
// A listed package not in the tree stays in the set (its test skips).
func simulationSet(root string) ([]string, error) {
	out := slices.Clone(simulationPackages)
	base := filepath.Join(root, "sim")
	err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if path == base {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel = filepath.ToSlash(rel); !slices.Contains(out, rel) {
			out = append(out, rel)
		}
		return nil
	})
	return out, err
}

// The determinism rules a reading of the source can check (MS §6.5, rules
// 2 and 4). Map iteration is left to review and to the run-twice test.
//
// @test-link [[specification_determinism_rules_test]]
// @test-link [[req_deterministic_simulation]]
func TestDeterminismRules(t *testing.T) {
	simulation, err := simulationSet("..")
	if err != nil {
		t.Fatal(err)
	}
	sets := []struct {
		name       string
		pkgs       []string
		simulation bool
	}{
		{"simulation", simulation, true},
		{"presentation", presentationPackages, false},
	}
	for _, set := range sets {
		for _, pkg := range set.pkgs {
			t.Run(set.name+"/"+pkg, func(t *testing.T) {
				dir := filepath.Join("..", pkg)
				if _, err := os.Stat(dir); os.IsNotExist(err) {
					t.Skipf("internal/%s is not in the tree yet", pkg)
				}
				findings, err := checkRules(dir, set.simulation)
				if err != nil {
					t.Fatal(err)
				}
				for _, f := range findings {
					t.Errorf("internal/%s: %s", pkg, f)
				}
			})
		}
	}
}

// @test-link [[specification_determinism_rules_test]]
func TestDeterminismRulesFlagFixtures(t *testing.T) {
	cases := []struct {
		fixture    string
		simulation bool
		want       []string // one substring per finding, in order
	}{
		{"import_math_rand", false, []string{"imports math/rand"}},
		{"import_math_rand_v2", false, []string{"imports math/rand/v2"}},
		{"import_unsafe", false, []string{"imports unsafe"}},
		{"math_exp", false, []string{"math.Exp", "math.Exp"}},
		{"math_exp_renamed_import", false, []string{"math.Exp"}},
		{"dot_import", true, []string{"dot-imports math", "dot-imports time"}},
		{"go_statement", true, []string{"go statement"}},
		{"time_now", true, []string{"time.Now"}},
		{"time_since_until", true, []string{"time.Since", "time.Until"}},
		// Goroutines and the wall clock are the simulation set's rules only.
		{"go_and_clock", false, nil},
		{"clean", true, nil},
	}
	for _, c := range cases {
		t.Run(c.fixture, func(t *testing.T) {
			findings, err := checkRules(filepath.Join("testdata", "rules", c.fixture), c.simulation)
			if err != nil {
				t.Fatal(err)
			}
			if len(findings) != len(c.want) {
				t.Fatalf("findings %q, want %d matching %q", findings, len(c.want), c.want)
			}
			for i, w := range c.want {
				if !strings.Contains(findings[i], w) {
					t.Errorf("finding %q, want it to mention %q", findings[i], w)
				}
			}
		})
	}
}

// checkRules parses every Go file of dir apart from tests, whatever its
// build constraints, and returns what breaks the rules, as "file:line: what".
func checkRules(dir string, simulation bool) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	var findings []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		findings = append(findings, checkFile(fset, file, simulation)...)
	}
	return findings, nil
}

func checkFile(fset *token.FileSet, file *ast.File, simulation bool) []string {
	var findings []string
	report := func(n ast.Node, format string, args ...any) {
		p := fset.Position(n.Pos())
		findings = append(findings, fmt.Sprintf("%s:%d: %s", filepath.Base(p.Filename), p.Line, fmt.Sprintf(format, args...)))
	}

	// The local name of each import of math and time; a dot import would
	// hide their functions from the check below, so it is refused.
	local := map[string][]string{}
	for _, imp := range file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		switch path {
		case "math/rand", "math/rand/v2", "unsafe":
			report(imp, "imports %s", path)
		case "math", "time":
			name := filepath.Base(path)
			if imp.Name != nil {
				name = imp.Name.Name
			}
			if name == "." {
				report(imp, "dot-imports %s, which hides its functions from this check", path)
				continue
			}
			local[path] = append(local[path], name)
		}
	}
	refers := func(sel *ast.SelectorExpr, path string, funcs ...string) bool {
		id, ok := sel.X.(*ast.Ident)
		return ok && slices.Contains(local[path], id.Name) && slices.Contains(funcs, sel.Sel.Name)
	}

	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if refers(n, "math", "Exp") {
				report(n, "uses math.Exp: call detmath.Exp")
			}
			if simulation && refers(n, "time", "Now", "Since", "Until") {
				report(n, "reads the wall clock (time.%s)", n.Sel.Name)
			}
		case *ast.GoStmt:
			if simulation {
				report(n, "go statement: a simulation package starts no goroutine")
			}
		}
		return true
	})
	return findings
}

// Every package under internal/sim is a simulation package without being
// listed: a wall-clock call in a nested one is found, and a package that
// is clean is not.
//
// @test-link [[specification_determinism_rules_test]]
func TestDeterminismRulesCoverNestedSimPackages(t *testing.T) {
	root := t.TempDir()
	write := func(pkg, src string) {
		dir := filepath.Join(root, filepath.FromSlash(pkg))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("sim", "package sim\n")
	write("sim/boxes", "package boxes\n")
	write("sim/deep/clocked", "package clocked\n\nimport \"time\"\n\nvar Now = time.Now()\n")
	write("sim/testdata/ignored", "package ignored\n\nimport \"time\"\n\nvar Now = time.Now()\n")
	write("view", "package view\n")

	set, err := simulationSet(root)
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, pkg := range set {
		if _, err := os.Stat(filepath.Join(root, pkg)); err != nil {
			continue
		}
		findings, err := checkRules(filepath.Join(root, pkg), true)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range findings {
			found = append(found, pkg+": "+f)
		}
	}
	if len(found) != 1 || !strings.HasPrefix(found[0], "sim/deep/clocked: a.go:5: reads the wall clock (time.Now)") {
		t.Fatalf("findings %q, want the one wall-clock call of sim/deep/clocked", found)
	}
	if slices.Contains(set, "view") || slices.Contains(set, "sim/testdata/ignored") {
		t.Fatalf("set %v holds a package that is not a simulation package", set)
	}
}
