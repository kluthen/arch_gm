package sim

// @spec-link [[rule_validator_report_per_segment]]
// @spec-link [[rule_validator_customer_warnings]]

import "github.com/kluthen/arch_gm/internal/sim/market"

// validatorReads are what the validator reads of a run beyond its
// observables and the state does not hold: the renewals' draws, each
// marketing push event's customers won and the parts' drawn failures. They
// are never encoded, so a restored game starts them empty; the validator
// never restores a run.
type validatorReads struct {
	renewals []RenewalDraw
	pushWon  map[int64]int64 // by event index
	failures []PartFailure
}

// PartFailure is a part's drawn failure as it happened: its instant, the
// part and its effect then, one of the Failure effects.
type PartFailure struct {
	Tick   int64
	Part   string
	Effect FailureEffect
}

// FailureEffect is the effect of a part's failure; its text is the
// validation report's.
type FailureEffect string

// The effects of a part's failure, as the validation report writes them
// (MS v0.4 §8.1).
const (
	FailureArrayDegraded   FailureEffect = "array_degraded"   // a disk, its array within its tolerance
	FailureArrayLost       FailureEffect = "array_lost"       // a disk, its array beyond its tolerance: the box down
	FailureBoxDown         FailureEffect = "box_down"         // a box's last working power supply
	FailureSiteUnreachable FailureEffect = "site_unreachable" // a site's last working switch
	FailureSiteOffline     FailureEffect = "site_offline"     // a site's last working line
	FailureUPSDown         FailureEffect = "ups_down"         // a site's UPS: the next power cut not covered
	FailureNone            FailureEffect = "none"             // a power supply, a switch or a line with another working
)

// recordFailure records part i's drawn failure, at the tick the game is at.
func (g *Game) recordFailure(i int) {
	g.reads.failures = append(g.reads.failures, PartFailure{Tick: g.tick, Part: g.PartID(i), Effect: g.failureEffect(i)})
}

// customerSections are the optional sections holding the customers' state:
// which segments are active, their memories, the reputation, the signals'
// delay lines, the contract accounts with their term means, the pushes.
// @spec-link [[rule_felt_on_whole_customer_state]]
var customerSections = []customerSection{
	{activeSection, market.SaveParts.EncodeActive},
	{memoriesSection, market.SaveParts.EncodeMemories},
	{reputationSection, market.SaveParts.EncodeReputation},
	{signalsSection, market.SaveParts.EncodeSignals},
	{accountsSection, market.SaveParts.EncodeAccounts},
	{pushesSection, market.SaveParts.EncodePushes},
}

// customerSection is a section holding the customers' state, with its
// encoding over the market's save parts, which the save's list calls too.
type customerSection struct {
	section *optionalSection
	write   func(market.SaveParts, *encoder)
}

// ClassLoad is one call class's load at its box in the last tick's flow,
// what the validator reads each source's share of a box's resources from
// (MS v0.5 §11.6).
type ClassLoad struct {
	// Tree is its call tree's index in scenario.CallTrees: a marketing
	// push's copy of a journey counts as that journey.
	Tree int
	// Box is its box's index among the scenario's boxes.
	Box int
	// Calls are λ_c, the calls per second offered to the box.
	Calls float64
	// CPU is the processor seconds per second those calls ask, λ_c · D_c;
	// 0 at a box without a processor.
	CPU float64
	// IO is the disk seconds per second they ask, λ_c · D^io_c; 0 at a box
	// without disk input/output.
	IO float64
	// Mem is the memory its calls in flight hold, λadm_c · hold_c · m_c, in
	// MB; 0 at a box without a memory model.
	Mem float64
}

// BoxLoad is one box's capacity and I/O queue in the last tick's flow.
type BoxLoad struct {
	// Reached reports a class of the tick's flow at the box; the other
	// fields are 0 without one.
	Reached bool
	// VCPUs is the processor's capacity, in seconds per second, and RAM its
	// memory, in MB; 0 at a box without either.
	VCPUs, RAM float64
	// IOBusy is its I/O queue's busy share, min(ρ^io, 1), and IOBacklog its
	// backlog, in calls; 0 without an I/O queue.
	IOBusy, IOBacklog float64
}
