package ownership

import (
	"strings"
	"testing"
)

func coverageFixture(t *testing.T, table string) (*Table, []string) {
	t.Helper()
	tab, err := LoadTable("testdata/coverage/" + table)
	if err != nil {
		t.Fatal(err)
	}
	dirs, err := PackageDirs("testdata", "coverage")
	if err != nil {
		t.Fatal(err)
	}
	return tab, dirs
}

func TestAPackageTheTableDoesNotListFails(t *testing.T) {
	tab, dirs := coverageFixture(t, "table.txt")
	err := Coverage("testdata", tab, dirs)
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"coverage/missing", "owner missing", "type  missing coverage/missing",
		"files missing coverage/missing/missing.go", "done  missing", "exempt coverage/missing"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error lacks %q:\n%v", want, err)
		}
	}
	for _, not := range []string{"coverage/owned", "coverage/plain"} {
		if strings.Contains(err.Error(), not) {
			t.Errorf("error names the covered %s:\n%v", not, err)
		}
	}
}

func TestAnExemptionThatNoLongerHoldsFails(t *testing.T) {
	for name, c := range map[string]struct{ record, want string }{
		"no such package": {"exempt coverage/gone\n", "exempt coverage/gone: no such package"},
		"owned too":       {"exempt coverage/owned\n", "exempt coverage/owned: an owner lists it"},
	} {
		tab, err := ParseTable(strings.NewReader("owner o\ntype o coverage/owned state\n" + c.record))
		if err != nil {
			t.Fatal(err)
		}
		err = Coverage("testdata", tab, []string{"coverage/owned"})
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestAStaleFileInAFilesRecordFails(t *testing.T) {
	tab, dirs := coverageFixture(t, "stale.txt")
	_, err := Check("testdata", tab, dirs)
	if err == nil || !strings.Contains(err.Error(), "owned: file coverage/owned/gone.go") {
		t.Fatalf("err = %v", err)
	}
}

func TestAFileTwoOwnersClaimFails(t *testing.T) {
	_, err := LoadTable("testdata/coverage/twice.txt")
	if err == nil || !strings.Contains(err.Error(), "file coverage/owned/owned.go is owned by owned and other") {
		t.Fatalf("err = %v", err)
	}
}

// Every package of the engine is in its committed table, so none skips the
// rules unseen.
func TestTheTableCoversTheEngine(t *testing.T) {
	root := "../../.."
	tab, err := LoadTable("owners.txt")
	if err != nil {
		t.Fatal(err)
	}
	dirs, err := PackageDirs(root, "internal/sim")
	if err != nil {
		t.Fatal(err)
	}
	if err := Coverage(root, tab, dirs); err != nil {
		t.Error(err)
	}
}
