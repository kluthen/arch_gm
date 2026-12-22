package durability

// What the coordinator asks of the front (MS v0.5.2 §8, §13.4): its phases
// in the tick, the actions and events it routes to durability, the facts it
// hands on, and the judgment's and the flow's reads, each a delegation to the
// type that answers it.
//
// @spec-link [[specification_sim_durability_front]]

import "github.com/kluthen/arch_gm/internal/registry"

// AskTransfers puts each transfer's ask in the flow's plan.
func (f *Front) AskTransfers() { f.transfers.ask() }

// ExpireCopies drops the copies whose time has passed, at t.
func (f *Front) ExpireCopies(t int64) { f.copies.expire(t) }

// CloseShippingSegments closes the continuous policies' log segments due at t.
func (f *Front) CloseShippingSegments(t int64) error { return f.shipping.closeSegments(t) }

// TakeRelayout tells whether the transfers' trees ask the flow for a new
// layout, and forgets it.
func (f *Front) TakeRelayout() bool { return f.book.takeRelayout() }

// StartRestore starts the player's restore of that action kind into box i,
// or fails the action.
func (f *Front) StartRestore(kind string, i int, p registry.Block) { f.restores.start(kind, i, p) }

// SettleRecovery settles box i's recovery after its restoring state changed.
func (f *Front) SettleRecovery(i int) { f.recovery.settle(i) }

// DeleteData is an operator's deletion of data k (MS v0.5 §17).
func (f *Front) DeleteData(k int, share float64, noticed bool) {
	f.losses.lose(k, share, noticed, causeDataDeleted)
}

// BreakBackup makes the backups of the event's target unusable from now.
func (f *Front) BreakBackup(event int) bool { return f.losses.breakBackup(event) }

// ArrayLost is the array of box i lost, with the data on it.
func (f *Front) ArrayLost(i int) { f.losses.arrayLost(i) }

// BuildLosses takes the events' broken backups' states once the events are
// built.
func (f *Front) BuildLosses() { f.losses.build() }

// ClearShocks forgets the losses settled once the customers have had them.
func (f *Front) ClearShocks() { f.losses.clearShocks() }

// Reads are the front's reads: the view.
// @spec-link [[specification_durability_api]]
func (f *Front) Reads() View { return f.view }
