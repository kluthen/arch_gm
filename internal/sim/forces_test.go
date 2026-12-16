package sim

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
)

// The tests that force a box's or the books' state do it through these
// helpers alone: the one place a test writes what the boxes and the books
// keep private. They call the packages' Force methods, a test seam
// (specification_sim_boxes_state_route, spec D611).

// forceBoxState puts box i in state st, its generation unchanged.
func (g *Game) forceBoxState(i int, st registry.BoxState) { g.fleet.ForceState(i, st) }

// forceBoxPending sets box i's pending completion's tick.
func (g *Game) forceBoxPending(i int, at int64) { g.fleet.ForcePending(i, at) }

// forceBoxBacklog sets box i's backlog.
func (g *Game) forceBoxBacklog(i int, v float64) { g.fleet.ForceBacklog(i, v) }

// forceBoxBilled sets the size id box i is billed at.
func (g *Game) forceBoxBilled(i int, size string) { g.fleet.ForceBilled(i, size) }

// forceBoxReading sets reading k of box i.
func (g *Game) forceBoxReading(i, k int, r registry.Reading) { g.fleet.ForceReading(i, k, r) }

// forceNextBilling sets the tick of the next billing.
func (g *Game) forceNextBilling(at int64) { g.books.ForceNextBilling(at) }

// No game code calls a Force method: SetState stays the one state assignment
// the game makes, boxlife its only caller. Every non-test Go file of the
// repository is parsed, and a call of a method named Force… fails the test.
//
// @test-link [[specification_sim_boxes_state_route]]
func TestNoGameCodeCallsAForce(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	files := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == "node_modules" || n == ".git" || (n != "." && strings.HasPrefix(n, ".") && path != root) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		files++
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && strings.HasPrefix(sel.Sel.Name, "Force") {
				t.Errorf("%s calls %s: a Force method is a test seam, for test files only", fset.Position(call.Pos()), sel.Sel.Name)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files < 100 {
		t.Fatalf("parsed %d files: the walk missed the repository", files)
	}
}
