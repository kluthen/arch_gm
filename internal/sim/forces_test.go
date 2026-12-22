package sim

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/sim/site"

	"github.com/kluthen/arch_gm/internal/money"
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

// The disks' and the recovery records' forces, the same way.

// forceIOBacklog sets box i's disk I/O backlog.
func (g *Game) forceIOBacklog(i int, v float64) { g.disk.ForceIOBacklog(i, v) }

// forceStored sets what box i holds beside its own data, in GB.
func (g *Game) forceStored(i int, gb float64) { g.disk.ForceStored(i, gb) }

// forceWritesKB sets the KB written to data k in the minute under way.
func (g *Game) forceWritesKB(k int, kb float64) { g.disk.ForceWritesKB(k, kb) }

// forceRegionUntil sets the tick the cloud region's outage ends.
func (g *Game) forceRegionUntil(at int64) { g.boxlife.ForceRegionUntil(at) }

// forceEncrypted marks box i encrypted.
func (g *Game) forceEncrypted(i int) { g.boxlife.ForceEncrypted(i) }

// forceReinstall puts a reinstall on box i, from the state before, ending at
// the tick.
func (g *Game) forceReinstall(i int, before registry.BoxState, end int64) {
	g.boxlife.ForceReinstall(i, before, end)
}

// The site hardware's forces, the same way (specification_sim_site_api,
// spec D611).

// The site package's names the tests read, kept here under their lowercase
// names.
type (
	powerState = site.PowerState
	workKind   = site.WorkKind
)

var (
	ureProbability = site.UREProbability
	rebuildSeconds = site.RebuildSeconds
	ticketID       = site.TicketID
)

const (
	powerStates           = site.PowerStates
	causeUnreadableSector = site.CauseUnreadableSector
	causeMemberFailed     = site.CauseMemberFailed
	causeArrayLost        = site.CauseArrayLost
	causePart             = site.CausePart
	causePower            = site.CausePower
	causeCrash            = site.CauseCrash
	causeUnreachable      = site.CauseUnreachable
	causeEncrypted        = site.CauseEncrypted
	actionBoot            = site.ActionBoot
	actionRebuild         = site.ActionRebuild
	actionReinstall       = site.ActionReinstall
	powerOn               = site.PowerOn
	powerBattery          = site.PowerBattery
	powerOff              = site.PowerOff
	workRebuild           = site.WorkRebuild
	workReinstall         = site.WorkReinstall
	kindEnclosure         = site.KindEnclosure

	causeReplacementFailed = site.CauseReplacementFailed
)

func (g *Game) forces() site.Forces { return site.ForcesOf(&g.hardware) }

// forcePartPending sets part i's drawn failure's tick.
func (g *Game) forcePartPending(i int, at int64) { g.forces().Parts.ForcePartPending(i, at) }

// forcePartFailed sets whether part i has failed.
func (g *Game) forcePartFailed(i int, failed bool) { g.forces().Parts.ForcePartFailed(i, failed) }

// forcePartAt sets the site or the box part i is at.
func (g *Game) forcePartAt(i, at int) { g.forces().Parts.ForcePartAt(i, at) }

// forcePartFee sets part i's monthly fee.
func (g *Game) forcePartFee(i int, fee money.Amount) { g.forces().Parts.ForcePartFee(i, fee) }

// forceAddRemovable appends a removable disk id in box at, of the scenario's
// first removable model, to the part list.
func (g *Game) forceAddRemovable(id string, at int) { g.forces().Parts.ForceAddRemovable(id, at) }

// forceNoRemovableRate makes the removable model of each part read and write
// at no rate.
func (g *Game) forceNoRemovableRate() { g.forces().Shop.ForceNoRemovableRate() }

// forceInSync sets whether member k of box i's array is in sync.
func (g *Game) forceInSync(i, k int, v bool) { g.forces().Arrays.ForceInSync(i, k, v) }

// forceSitePower sets site k's power state.
func (g *Game) forceSitePower(k int, p powerState) { g.forces().Power.ForceSitePower(k, p) }

// forceSiteCutEnd and forceSiteOutageEnd set site k's cut's and outage's end.
func (g *Game) forceSiteCutEnd(k int, at int64)    { g.forces().Power.ForceSiteCutEnd(k, at) }
func (g *Game) forceSiteOutageEnd(k int, at int64) { g.forces().Power.ForceSiteOutageEnd(k, at) }

// forceOpenTicket appends an open ticket on part p, expected at the tick.
func (g *Game) forceOpenTicket(p int, expected int64) {
	g.forces().Tickets.ForceOpenTicket(p, expected)
}

// forceTicketExpected and forceTicketSupplier set ticket n's expected tick
// and its supplier.
func (g *Game) forceTicketExpected(n int, at int64) { g.forces().Tickets.ForceTicketExpected(n, at) }
func (g *Game) forceTicketSupplier(n, supplier int) {
	g.forces().Tickets.ForceTicketSupplier(n, supplier)
}

// forceOrder appends an order of one spare arriving at the tick.
func (g *Game) forceOrder(at int64) { g.forces().Orders.ForceOrder(at) }

// forceTrip puts the player on a trip arriving at the tick.
func (g *Game) forceTrip(arrive int64) { g.forces().Player.ForceTrip(arrive) }

// forcePlayerAt puts the player at site k, outside for elsewhere.
func (g *Game) forcePlayerAt(k int) { g.forces().Player.ForcePlayerAt(k) }

// forceRebuildWork puts site box i's array under a rebuild ending at the tick.
func (g *Game) forceRebuildWork(i int, end int64) { g.forces().Work.ForceRebuildWork(i, end) }

// forceWorkKind sets the kind of the work on site box i's array.
func (g *Game) forceWorkKind(i int, k workKind) { g.forces().Work.ForceWorkKind(i, k) }

// forceHit sets site box i's rebuild's unrecoverable-read-error draw.
func (g *Game) forceHit(i int, hit bool) { g.forces().Work.ForceHit(i, hit) }

// forceSpares sets site k's spares of model m.
func (g *Game) forceSpares(k, m int, n int64) { g.forces().Orders.ForceSpares(k, m, n) }

// No game code calls a Force method: SetState stays the one state assignment
// the game makes, boxlife its only caller. Every non-test Go file of the
// repository is parsed, and a call of a method named Force…, or of the
// market's seam entry, fails the test.
//
// @test-link [[specification_sim_boxes_state_route]]
// @test-link [[specification_sim_durability_seam]]
// @test-link [[specification_sim_market_api]]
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
			// The market's one entry to its handles (seamOf, SeamOf once
			// it is a package) is for test files only, too.
			if name := calleeName(call.Fun); name == "seamOf" || name == "SeamOf" {
				t.Errorf("%s calls %s: the market's seam is for test files only", fset.Position(call.Pos()), name)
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

// calleeName is the name a call names: the identifier, or a selector's.
func calleeName(fun ast.Expr) string {
	switch f := fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	}
	return ""
}
