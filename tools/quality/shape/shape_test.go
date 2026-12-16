package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, name, src string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

func measure(t *testing.T, dir string) *Report {
	t.Helper()
	r, err := Measure([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// body returns n statements, one line each.
func body(n int) string { return strings.Repeat("\t_ = 0\n", n) }

func TestFunctionLinesExcessDropsWhenSplit(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.go", "package a\n\nfunc long() {\n"+body(249)+"}\n") // 251 lines
	r := measure(t, dir)
	if got := r.FunctionLines.TotalExcess; got != 51 {
		t.Fatalf("excess = %d, want 51", got)
	}
	if o := r.FunctionLines.Offenders; len(o) != 1 || o[0].Name != "long" || o[0].Value != 251 {
		t.Fatalf("offenders = %+v", o)
	}
	write(t, dir, "a.go", "package a\n\nfunc long() {\n"+body(120)+"\tsecond()\n}\n\nfunc second() {\n"+body(129)+"}\n")
	r = measure(t, dir)
	if got := r.FunctionLines.TotalExcess; got != 0 {
		t.Fatalf("excess after the split = %d, want 0", got)
	}
}

func TestNestingCountsControlStatementsAndLetsElseIfStay(t *testing.T) {
	dir := t.TempDir()
	deep := "package a\n\nfunc deep(x int) {\n" +
		"\tfor range 3 {\n\t\tif x > 0 {\n\t\t\tswitch x {\n\t\t\tcase 1:\n\t\t\t\tselect {\n\t\t\t\tdefault:\n\t\t\t\t\tif x > 1 {\n\t\t\t\t\t\tfor {\n\t\t\t\t\t\t}\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n}\n" +
		"\nfunc chain(x int) {\n\tif x == 1 {\n\t} else if x == 2 {\n\t} else if x == 3 {\n\t} else {\n\t}\n}\n" +
		"\nfunc lit() {\n\t_ = func() {\n\t\tif true {\n\t\t}\n\t}\n}\n"
	write(t, dir, "a.go", deep)
	r := measure(t, dir)
	if o := r.Nesting.Offenders; len(o) != 1 || o[0].Name != "deep" || o[0].Value != 6 || r.Nesting.TotalExcess != 1 {
		t.Fatalf("nesting = %+v", r.Nesting)
	}
}

func typesFixture(t *testing.T, methods, fields int) string {
	t.Helper()
	dir := t.TempDir()
	var sb strings.Builder
	sb.WriteString("package a\n\ntype T struct {\n")
	for i := range fields {
		fmt.Fprintf(&sb, "\tf%d int\n", i)
	}
	sb.WriteString("}\n")
	write(t, dir, "t.go", sb.String())
	sb.Reset()
	sb.WriteString("package a\n")
	for i := range methods {
		fmt.Fprintf(&sb, "func (t *T) m%d() {}\n", i)
	}
	sb.WriteString(strings.Repeat("\n", 600))
	write(t, dir, "m.go", sb.String())
	return dir
}

func TestFileLinesAndTheTypesOverALimit(t *testing.T) {
	dir := typesFixture(t, 42, 23)
	r := measure(t, dir)
	if got := r.FileLines.TotalExcess; got != 43 {
		t.Errorf("file lines excess = %d, want 43", got)
	}
	if len(r.Types) != 2 {
		t.Fatalf("types = %+v", r.Types)
	}
	for _, f := range r.Types {
		want := map[string]int{kindMethods: 42, kindFields: 23}[f.Kind]
		if f.Name != "T" || f.Value != want || f.Status != statusUnlisted {
			t.Errorf("finding = %+v", f)
		}
	}
}

func exceptions(t *testing.T, src string) []TypeFinding {
	t.Helper()
	e, err := ReadExceptions(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// The planted fault: a 41st method on a type that has 40.
func TestA41stMethodFailsAndAListedTypeHoldsToItsCeiling(t *testing.T) {
	dir := typesFixture(t, 41, 3)
	found := measure(t, dir).Types
	_, failures, _ := ApplyExceptions(found, nil)
	if len(failures) != 1 || !strings.Contains(failures[0], "41 methods") {
		t.Fatalf("failures = %v", failures)
	}
	list := exceptions(t, "# c\n"+filepath.ToSlash(dir)+" T methods 41 reason\n")
	if _, failures, _ := ApplyExceptions(found, list); len(failures) != 0 {
		t.Fatalf("listed at its count fails: %v", failures)
	}
	found = measure(t, typesFixture(t, 42, 3)).Types
	list[0].Dir = found[0].Dir
	if _, failures, _ := ApplyExceptions(found, list); len(failures) != 1 || !strings.Contains(failures[0], "over its ceiling 41") {
		t.Fatalf("over the ceiling: %v", failures)
	}
}

func TestACeilingAboveItsCountCanFallAndALineForATypeUnderItsLimitIsStale(t *testing.T) {
	found := []TypeFinding{{Dir: "p", Name: "T", Kind: kindMethods, Value: 44, Limit: 40}}
	list := exceptions(t, "p T methods 50 why\np U fields 30 gone\n")
	all, failures, notices := ApplyExceptions(found, list)
	if len(notices) != 1 || !strings.Contains(notices[0], "ceiling 50 can fall to 44") {
		t.Errorf("notices = %v", notices)
	}
	if len(failures) != 1 || !strings.Contains(failures[0], "p U") {
		t.Errorf("failures = %v", failures)
	}
	if len(all) != 2 {
		t.Errorf("all = %+v", all)
	}
}

func TestExceptionsRejectABadLine(t *testing.T) {
	for _, src := range []string{"p T methods 50\n", "p T lines 50 why\n", "p T methods x why\n", "p T methods 50 a\np T methods 49 b\n"} {
		if _, err := ReadExceptions(strings.NewReader(src)); err == nil {
			t.Errorf("%q accepted", src)
		}
	}
}

// The committed list against the code: the per-type check of MS 13.1.
func TestTheRepositoryKeepsItsTypesWithinTheirCeilings(t *testing.T) {
	t.Chdir("../../..")
	r, err := Measure([]string{"cmd", "internal", "tools"})
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := checkTypes(r, "tools/quality/type-exceptions.txt"); err != nil || !ok {
		t.Fatalf("the committed list fails: ok=%v err=%v", ok, err)
	}
}

func TestCheckTypesFailsOnAnUnlistedTypeAndAMissingFile(t *testing.T) {
	r := measure(t, typesFixture(t, 41, 3))
	empty := filepath.Join(t.TempDir(), "none.txt")
	write(t, filepath.Dir(empty), "none.txt", "# nothing listed\n")
	if ok, err := checkTypes(r, empty); err != nil || ok {
		t.Fatalf("an unlisted type passed: ok=%v err=%v", ok, err)
	}
	if _, err := checkTypes(r, empty+".gone"); err == nil {
		t.Fatal("a missing list passed")
	}
	write(t, filepath.Dir(empty), "bad.txt", "p T nope 1 x\n")
	if _, err := checkTypes(r, filepath.Join(filepath.Dir(empty), "bad.txt")); err == nil {
		t.Fatal("a bad list passed")
	}
}

func TestTestsGeneratedAndTestdataAreOut(t *testing.T) {
	dir := t.TempDir()
	big := "package a\n\nfunc long() {\n" + body(300) + "}\n"
	write(t, dir, "a_test.go", big)
	write(t, dir, "gen.go", "// Code generated by x. DO NOT EDIT.\n\n"+big)
	if err := os.Mkdir(filepath.Join(dir, "testdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "testdata"), "b.go", big)
	r := measure(t, dir)
	if r.FunctionLines.TotalExcess+r.FileLines.TotalExcess != 0 {
		t.Fatalf("offenders counted: %+v %+v", r.FunctionLines, r.FileLines)
	}
}
