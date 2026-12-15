// @spec-link [[module_simulation]]
package sim

import (
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The subsystems of the game (specs/versions/v0.5.1/master-spec.md §7.1):
// each one's fields in its own struct, embedded in Game. Pointer receivers
// only; none holds a pointer to the game.

// fleet is the boxes: their lookup by id, sizes, sensors and minute sums.
type fleet struct {
	boxes   []box
	boxByID map[string]int // lookup only, never iterated
	sizes   map[string]*scenario.Size
	sensors []sensor
	// boxMinute is each box's sums over the minute's ticks it was up, by
	// scenario index: state.
	boxMinute []flow.BoxMinute
}

// siteHardware is the game's hardware and its sensors' observables.
type siteHardware struct {
	// hw is the game's hardware (hardware.go), nil without a hardware
	// block; hwNext is its earliest pending instant, −1 for none: the one
	// comparison a quiet tick makes. Derived, never encoded.
	hw     *hardwareState
	hwNext int64
	// hwObservables are the hardware sensors' observables, sensors in
	// registry order (known.go).
	hwObservables []hwObservable
}

// durability is the disks' state and the backups' state.
type durability struct {
	// disk is the boxes' disks: their I/O queues' backlogs, the data they
	// hold and cloud object storage's month (disk.go).
	disk diskState
	// dur is the backups: policies, copies and the transfer sequence
	// number (durability.go).
	dur durabilityState
}

// market is the customers' side: segments, reputation, mentions, pushes,
// offers and renewals.
type market struct {
	segments []segment
	// reputation is the company's reputation (MS v0.3 §7.4), kept in every
	// game; only bass segments read it.
	reputation *customers.Reputation
	// social is the company's mentions and its last spike, nil without a
	// delayed_signals segment.
	social *customers.Social
	// pushes are the running marketing pushes, in start order
	// (specification_marketing_push_state); pushNotices says the scenario
	// can start one, so customers_won gives its source.
	pushes      []push
	pushNotices bool
	// pushLost are the prospects not won of the pushes the objectives name
	// (specification_push_prospects_lost_count), in event order.
	pushLost []pushLost
	// offers are the offers that have opened, in opening order
	// (specification_offer_state); offerOpened says one opened in the tick
	// being processed, which is not state.
	offers      []offer
	offerOpened bool
	// renewals are the renewals decided in the tick being processed, which
	// the renewal objectives are judged on.
	renewals []decidedRenewal
	// nextContract is the tick the contract step is next due at, −1 for
	// none: derived from the accounts (planContract), never encoded.
	nextContract int64
}

// books is the ledger, the billing and daily batch instants, the expense
// lines, the cash checks and the receivables.
type books struct {
	ledger      *ledger.Ledger
	nextBilling int64
	expenses    []ledger.ExpenseLine // the first_of_month lines, in file order
	payroll     []ledger.ExpenseLine // the last_working_day lines, in file order
	// addedExpenses are the lines offers added, in acceptance order: the
	// view lists them after the scenario's. Derived from the offers, never
	// encoded.
	addedExpenses []scenario.Expense
	// dayCash says the scenario has day-level cash, so the game has a daily
	// batch, due at nextBatch (specification_daily_batch_queue_entry).
	dayCash   bool
	nextBatch int64
	// cash is what the cash checks found in the tick being processed.
	cash tickCash
	// invoices are the contract invoices issued and not yet paid, the
	// receivables (specification_contract_invoices_state).
	invoices ledger.Open
}

// flowPlan is the flow's input and outputs, the boxes' orders and indexes,
// the back edges, the gates, the workloads and the third parties.
type flowPlan struct {
	// lostMarked tells that some class of the flow's input carries a lost
	// share, which marking resets once nothing is lost.
	lostMarked bool
	// The flow's input, laid out from the active segments' journeys
	// (layoutFlow), and its outputs, one per journey of in. meterOrder is
	// the boxes' order for their minute sums: the server before the
	// database; order is the boxes' order the flow indexes them in, callers
	// before callees (layout_index.go); inBox is each box's index in
	// in.Boxes, −1 when no journey reaches it; boxAt is where its own
	// fields are in outs; backs are the input's back-edge classes.
	in         flow.Input
	outs       []flow.Output
	meterOrder []int
	order      []int
	inBox      []int
	boxAt      []boxRef
	backs      []backRef
	// gates says a journey of the scenario requires another (gates.go).
	gates bool
	// workloads are the scenario's workloads, in file order, and
	// thirdParties its third parties (workloads.go).
	workloads    []workload
	thirdParties []thirdParty
	// segByID is each segment's index by id, for the workload drivers;
	// nil without a workload.
	segByID map[string]int
}

// monitoring is the observables and their lookup, the alert rules and
// their outbox.
type monitoring struct {
	// The observables (specification_observable_names), and what the
	// last tick and the last minute left for the omniscient ones: outputs,
	// not state.
	observables []observable
	obsByName   map[string]int // lookup only, never iterated
	flowRan     bool           // a tick has run since the game was built
	minuteRan   bool           // a minute has ended since the game was built

	rules       []alertRule // in the order they were set
	alertOutbox []AlertChange
}
