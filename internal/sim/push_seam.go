package sim

// The pushes' read and force methods (spec D611): what the tests ask of the
// running pushes and of the objectives' counts, and the states they set by
// hand, never the fields. The Force methods are plain writes that only test
// files call, held by TestNoGameCodeCallsAForce.
//
// @spec-link [[specification_sim_market_api]]

import "github.com/kluthen/arch_gm/internal/registry"

// OriginEvent is the origin kind of a push an event started.
const OriginEvent = originEvent

// Count is the number of pushes running.
func (ps *pushes) Count() int { return len(ps.list) }

// Notices reports whether the scenario's pushes give notices.
func (ps *pushes) Notices() bool { return ps.notices }

// LostCount is the number of counted pushes.
func (ps *pushes) LostCount() int { return len(ps.lost) }

// LostNotWon is counted push k's prospects not won.
func (ps *pushes) LostNotWon(k int) float64 { return ps.lost[k].notWon }

// ObjectivePushes are the counted pushes' prospects not won, by event id.
func (ps *pushes) ObjectivePushes() []registry.ObjectivePush { return ps.objectivePushes() }

// PushSeam is a running push's handle for the tests.
type PushSeam struct{ p *push }

// Seam is push k's handle.
func (ps *pushes) Seam(k int) PushSeam { return PushSeam{&ps.list[k]} }

// OriginKind is what started the push.
func (v PushSeam) OriginKind() PushOriginKind { return v.p.origin.kind }

// Origin is the push's origin: its kind, the event's or offer's index and the
// occurrence's or effect's.
func (v PushSeam) Origin() (kind PushOriginKind, index, sub int64) {
	return v.p.origin.kind, v.p.origin.index, v.p.origin.sub
}

// Start is the tick the push started at.
func (v PushSeam) Start() int64 { return v.p.start }

// E is the visitors' minute integral E_p.
func (v PushSeam) E() float64 { return v.p.e }

// Tree is the handle of the push's copy of its segment's journey k.
func (v PushSeam) Tree(k int) handle { return v.p.trees[k] }

// Beta is the copy k's blocked visitors' requests of the tick.
func (v PushSeam) Beta(k int) float64 { return v.p.beta[k] }

// ForceOriginIndex sets the index of the push's origin.
func (v PushSeam) ForceOriginIndex(i int64) { v.p.origin.index = i }
