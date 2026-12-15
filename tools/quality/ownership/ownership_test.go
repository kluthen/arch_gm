package ownership

import (
	"os"
	"strings"
	"testing"
)

func TestParseTableRejectsWhatIsWrong(t *testing.T) {
	for name, src := range map[string]string{
		"unknown owner":   "type x pkg T\n",
		"unknown record":  "owner x\nfrob x\n",
		"twice declared":  "owner x\nowner x\n",
		"a type twice":    "owner x\nowner y\ntype x p T\ntype y p T\n",
		"a file twice":    "owner x\nowner y\nfiles x p/a.go\nfiles y p/a.go\n",
		"a type no names": "owner x\ntype x p\n",
	} {
		if _, err := ParseTable(strings.NewReader(src)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func fixture(t *testing.T, marks string) []Violation {
	t.Helper()
	src, err := os.ReadFile("testdata/leak/table.txt")
	if err != nil {
		t.Fatal(err)
	}
	tab, err := ParseTable(strings.NewReader(string(src) + marks))
	if err != nil {
		t.Fatal(err)
	}
	v, err := Check("testdata", tab, []string{"leak"})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// The planted fault: a foreign private field read inside an owner marked split.
func TestAForeignFieldInASplitOwnerFails(t *testing.T) {
	v := fixture(t, "split second\n")
	got := make([]string, len(v))
	for i, x := range v {
		got[i] = x.Function + " " + x.Field
	}
	want := []string{"beta.peek leak alpha.secret", "poke leak alpha.secret", "build leak alpha.secret"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("violations = %q, want %q", got, want)
	}
	if !v[1].Write || !v[2].Write || v[0].Write {
		t.Errorf("write marks wrong: %+v", v)
	}
}

func TestTheHeldOwnersTypesAreProtectedFromEveryoneElse(t *testing.T) {
	// first is split: beta's reads of alpha's field fail, alpha's own do not.
	v := fixture(t, "split first\n")
	if len(v) != 3 {
		t.Fatalf("violations = %v", v)
	}
	for _, x := range v {
		if strings.HasPrefix(x.Function, "alpha.") {
			t.Errorf("the owner's own method flagged: %v", x)
		}
	}
}

func TestNoOwnerSplitMeansNoViolation(t *testing.T) {
	if v := fixture(t, ""); len(v) != 0 {
		t.Fatalf("violations = %v", v)
	}
}

func TestADoneOwnerIsHeld(t *testing.T) {
	if v := fixture(t, "done second\n"); len(v) != 3 {
		t.Fatalf("violations = %v", v)
	}
}

func TestATableNamingWhatIsGoneFails(t *testing.T) {
	tab, err := ParseTable(strings.NewReader("owner x\ntype x leak gone\nfiles x leak/none.go\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Check("testdata", tab, []string{"leak"}); err == nil || !strings.Contains(err.Error(), "type leak gone") || !strings.Contains(err.Error(), "file leak/none.go") {
		t.Fatalf("err = %v", err)
	}
}

// The engine against its committed table: the check of MS §13.2.
func TestTheEngineKeepsItsOwnersApart(t *testing.T) {
	root := "../../.."
	tab, err := LoadTable("owners.txt")
	if err != nil {
		t.Fatal(err)
	}
	dirs, err := PackageDirs(root, "internal/sim")
	if err != nil {
		t.Fatal(err)
	}
	v, err := Check(root, tab, dirs)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range v {
		t.Error(x)
	}
}
