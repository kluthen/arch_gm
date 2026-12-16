package sim

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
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

// The site hardware's forces, the same way (specification_sim_site_api,
// spec D611).

// forcePartPending sets part i's drawn failure's tick.
func (g *Game) forcePartPending(i int, at int64) { g.hardware.hw.parts[i].pending = at }

// forcePartFailed sets whether part i has failed.
func (g *Game) forcePartFailed(i int, failed bool) { g.hardware.hw.parts[i].failed = failed }

// forcePartAt sets the site or the box part i is at.
func (g *Game) forcePartAt(i, at int) { g.hardware.hw.parts[i].at = at }

// forcePartFee sets part i's monthly fee.
func (g *Game) forcePartFee(i int, fee money.Amount) { g.hardware.hw.parts[i].fee = fee }

// forceAddRemovable appends a removable disk id in box at, of the scenario's
// first removable model, to the part list.
func (g *Game) forceAddRemovable(id string, at int) {
	h := &g.hardware
	model := slices.IndexFunc(h.hw.models, func(m scenario.PartModel) bool { return m.Removable != nil })
	h.hw.parts = append(h.hw.parts, hwPart{id: id, kind: kindRemovable, place: registry.PlaceBox, at: at, model: model})
}

// forceNoRemovableRate makes the removable model of each part read and write
// at no rate.
func (g *Game) forceNoRemovableRate() {
	hw := g.hardware.hw
	for i := range hw.parts {
		if m := hw.models[hw.parts[i].model]; m.Removable != nil {
			m.Removable.MBs = 0
		}
	}
}

// forceInSync sets whether member k of box i's array is in sync.
func (g *Game) forceInSync(i, k int, v bool) {
	g.hardware.hw.arrays[g.hardware.hw.array[i]].inSync[k] = v
}

// forceSitePower sets site k's power state.
func (g *Game) forceSitePower(k int, p powerState) { g.hardware.hw.sites[k].power = p }

// forceSiteCutEnd and forceSiteOutageEnd set site k's cut's and outage's end.
func (g *Game) forceSiteCutEnd(k int, at int64)    { g.hardware.hw.sites[k].cutEnd = at }
func (g *Game) forceSiteOutageEnd(k int, at int64) { g.hardware.hw.sites[k].outageEnd = at }

// forceOpenTicket appends an open ticket on part p, expected at the tick.
func (g *Game) forceOpenTicket(p int, expected int64) {
	hw := g.hardware.hw
	hw.tickets = append(hw.tickets, hwTicket{part: p, expected: expected, status: ticketOpen, knownAt: -1, closed: -1})
}

// forceTicketExpected and forceTicketSupplier set ticket n's expected tick
// and its supplier.
func (g *Game) forceTicketExpected(n int, at int64) { g.hardware.hw.tickets[n].expected = at }
func (g *Game) forceTicketSupplier(n, supplier int) { g.hardware.hw.tickets[n].supplier = supplier }

// forceOrder appends an order of one spare arriving at the tick.
func (g *Game) forceOrder(at int64) {
	g.hardware.hw.orders = append(g.hardware.hw.orders, order{count: 1, at: at})
}

// forceTrip puts the player on a trip arriving at the tick.
func (g *Game) forceTrip(arrive int64) { g.hardware.hw.trip = &trip{arrive: arrive} }

// forcePlayerAt puts the player at site k, outside for elsewhere.
func (g *Game) forcePlayerAt(k int) { g.hardware.hw.playerAt = k }

// forceRebuildWork puts site box i's array under a rebuild ending at the tick.
func (g *Game) forceRebuildWork(i int, end int64) {
	*g.hardware.work(i) = hwWork{kind: workRebuild, end: end}
}

// forceWorkKind sets the kind of the work on site box i's array.
func (g *Game) forceWorkKind(i int, k workKind) { g.hardware.work(i).kind = k }

// forceHit sets site box i's rebuild's unrecoverable-read-error draw.
func (g *Game) forceHit(i int, hit bool) { g.hardware.work(i).hit = hit }

// forceSpares sets site k's spares of model m.
func (g *Game) forceSpares(k, m int, n int64) { g.hardware.hw.spares[k][m] = n }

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
