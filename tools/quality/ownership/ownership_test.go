package ownership

import (
	"maps"
	"os"
	"strings"
	"testing"
)

func TestParseTableRejectsWhatIsWrong(t *testing.T) {
	for name, src := range map[string]string{
		"unknown owner":         "type x pkg T\n",
		"unknown record":        "owner x\nfrob x\n",
		"twice declared":        "owner x\nowner x\n",
		"a type twice":          "owner x\nowner y\ntype x p T\ntype y p T\n",
		"a file twice":          "owner x\nowner y\nfiles x p/a.go\nfiles y p/a.go\n",
		"a type no names":       "owner x\ntype x p\n",
		"a coordinator no type": "coordinator p\n",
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
// @test-link [[specification_quality_shared_lists]]
func TestAForeignFieldInASplitOwnerFails(t *testing.T) {
	v := fixture(t, "split second\n")
	got := make([]string, len(v))
	for i, x := range v {
		got[i] = x.Function + " " + x.Field
	}
	want := []string{"beta.peek leak alpha.secret", "poke leak alpha.secret", "build leak alpha.secret",
		"game.step leak game", "package level leak game"}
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
	if v := fixture(t, "done second\n"); len(v) != 5 {
		t.Fatalf("violations = %v", v)
	}
}

// The split guard's planted fault (spec D622): in a held owner's file, a
// method on the coordinator's type and a struct holding a pointer to it each
// fail; in a file whose owner is not held, nothing does.
func TestTheSplitGuardRefusesTheCoordinatorInAHeldOwnersFiles(t *testing.T) {
	reaching := func(v []Violation) []string {
		var out []string
		for _, x := range v {
			if x.Holder == coordinatorHolder {
				out = append(out, x.Function+" "+x.Field+" "+x.Owner)
			}
		}
		return out
	}
	want := "game.step leak game second|package level leak game second"
	if got := strings.Join(reaching(fixture(t, "split second\n")), "|"); got != want {
		t.Fatalf("split second: reaching = %q, want %q", got, want)
	}
	if got := reaching(fixture(t, "split first\n")); len(got) != 0 {
		t.Fatalf("split first: reaching = %q, want none", got)
	}
	for _, x := range fixture(t, "split second\n") {
		if x.Holder == coordinatorHolder && !strings.Contains(x.String(), "reaches leak game of coordinator") {
			t.Errorf("guard violation said as %q", x)
		}
	}
}

func TestATableNamingWhatIsGoneFails(t *testing.T) {
	tab, err := ParseTable(strings.NewReader("owner x\ntype x leak gone\nfiles x leak/none.go\ncoordinator leak lost\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Check("testdata", tab, []string{"leak"}); err == nil || !strings.Contains(err.Error(), "type leak gone") ||
		!strings.Contains(err.Error(), "file leak/none.go") || !strings.Contains(err.Error(), "coordinator: type leak lost") {
		t.Fatalf("err = %v", err)
	}
}

// The view check's planted faults (spec D613, D638): a write of a field, a
// write through a pointer, a pointer and the state's slice or map handed out,
// each also through a called method, and nothing a view may do.
func TestAViewMethodMayNotWriteNorHandOutTheState(t *testing.T) {
	tab, err := ParseTable(strings.NewReader("view view Reads\n"))
	if err != nil {
		t.Fatal(err)
	}
	v, err := Check("testdata", tab, []string{"view"})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, x := range v {
		got[x.Function] = x.Field
		if !strings.Contains(x.String(), "view method "+x.Function) {
			t.Errorf("view violation said as %q", x)
		}
	}
	want := map[string]string{
		"View.WritesField": viewWrites, "View.AssignsPointer": viewWrites, "View.WritesMap": viewWrites,
		"View.WritesThroughCall": viewWrites, "View.WritesPackage": viewWrites, "View.WritesCaller": viewWrites,
		"View.SortsState": viewWrites, "View.ReturnsPointer": viewPointer, "View.ReturnsSlice": viewHandsOutSome,
		"View.ReturnsMap": viewHandsOutSome, "View.ReturnsThroughCall": viewHandsOutSome,
		"View.ReturnsElement": viewHandsOutSome, "View.ReturnsClipped": viewHandsOutSome, "View.ReturnsItems": viewHandsOutSome,
		"Reads.Writes": viewWrites,
	}
	if !maps.Equal(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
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
