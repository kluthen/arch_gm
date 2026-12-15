package sim

// @spec-link [[rule_felt_on_whole_customer_state]]
// @spec-link [[rule_validator_report_per_segment]]
// @spec-link [[rule_validator_customer_warnings]]

import (
	"crypto/sha256"
	"slices"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/flow"
)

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

// DrawnFailures are the parts' drawn failures so far, in the order they
// happened; a scripted part_failure is an event, not among them.
func (g *Game) DrawnFailures() []PartFailure { return slices.Clone(g.reads.failures) }

// recordFailure records part i's drawn failure, at the tick the game is at.
func (g *Game) recordFailure(i int) {
	g.reads.failures = append(g.reads.failures, PartFailure{Tick: g.tick, Part: g.hardware.hw.parts[i].id, Effect: g.failureEffect(i)})
}

// failureEffect is the effect of failed part i on its array, its box or
// its site, read from the parts' state just after it failed.
func (g *Game) failureEffect(i int) FailureEffect {
	hw := g.hardware.hw
	p := &hw.parts[i]
	switch p.kind {
	case kindDisk:
		if hw.arrays[hw.array[p.at]].lost {
			return FailureArrayLost
		}
		return FailureArrayDegraded
	case kindUPS:
		return FailureUPSDown
	}
	for k := range hw.parts {
		q := &hw.parts[k]
		if !q.failed && q.kind == p.kind && q.place == p.place && q.at == p.at {
			return FailureNone
		}
	}
	switch p.kind {
	case kindPSU:
		return FailureBoxDown
	case kindSwitch:
		return FailureSiteUnreachable
	case kindLine:
		return FailureSiteOffline
	}
	return FailureNone
}

// RenewalDraw is a contract account's renewal as it was decided: the value
// drawn from its stream against the probability of renewing.
type RenewalDraw struct {
	Segment, Account string
	Tick             int64
	Drawn            float64 // u
	Probability      float64 // p
	Renewed          bool    // u < p
}

// RenewalDraws are the renewals decided so far, in the order decided.
func (g *Game) RenewalDraws() []RenewalDraw { return slices.Clone(g.reads.renewals) }

// PushWon is the customers the marketing push event at index i, every
// occurrence, has won so far.
func (g *Game) PushWon(i int) int64 { return g.reads.pushWon[int64(i)] }

// recordPushWon counts customers won by a push from an event.
func (m *market) recordPushWon(o pushOrigin, won int64) {
	if o.kind != originEvent {
		return
	}
	if m.reads.pushWon == nil {
		m.reads.pushWon = map[int64]int64{}
	}
	m.reads.pushWon[o.index] += won
}

// customerSections are the optional sections holding the customers' state:
// which segments are active, their memories, the reputation, the signals'
// delay lines, the contract accounts with their term means, the pushes.
var customerSections = []*optionalSection{activeSection, memoriesSection, reputationSection, signalsSection,
	accountsSection, pushesSection}

// CustomerStateHash is the SHA-256 of the customers' whole state: every
// segment's figures (satisfaction stock, accumulators, customers, won, lost
// and not won), then the customer sections the game has, as the state
// encoding writes them (rule_felt_on_whole_customer_state). Two runs of a
// scenario whose customers' states are bit for bit the same have the same
// hash.
func (g *Game) CustomerStateHash() [sha256.Size]byte {
	e := &g.enc
	e.buf = e.buf[:0]
	g.market.encodeSegments(e)
	for _, sec := range g.optional {
		if slices.Contains(customerSections, sec) {
			sec.encode(g, e)
		}
	}
	return sha256.Sum256(e.buf)
}

// SegmentMinuteApdex is segment i's last minute's Apdex as it felt it,
// XE_s / E_s (MS v0.3 §6.4); false before a minute has ended, for a minute
// without traffic and for a segment not active.
func (g *Game) SegmentMinuteApdex(i int) (float64, bool) {
	s := &g.market.segments[i]
	if !g.monitoring.minuteRan || !s.active {
		return 0, false
	}
	in := customers.MinuteInputs{}
	for k := range s.journeys {
		j := &s.journeys[k]
		in.E += j.weight * j.last.e
		in.XE += j.weight * j.last.xe
	}
	if !in.HasTraffic() {
		return 0, false
	}
	return in.Apdex(), true
}

// SegmentTickResponse is segment i's last tick's requests and their
// response time summed over its journeys, each weighted by its arrivals:
// Σ arrivals · response time and Σ arrivals; zeros before a tick has run.
func (g *Game) SegmentTickResponse(i int) (weighted, arrivals float64) {
	if !g.monitoring.flowRan {
		return 0, 0
	}
	for k := range g.market.segments[i].journeys {
		j := &g.market.segments[i].journeys[k]
		if j.out < 0 {
			continue
		}
		out := &g.outs[j.out]
		if out.Arrivals > 0 {
			weighted += out.RTot * out.Arrivals
			arrivals += out.Arrivals
		}
	}
	return weighted, arrivals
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

// ClassLoads appends to dst the last tick's flow's call classes' loads, in
// the flow's order; none before a tick has run.
func (g *Game) ClassLoads(dst []ClassLoad) []ClassLoad {
	if !g.monitoring.flowRan {
		return dst
	}
	scen := make([]int, len(g.in.Boxes)) // each flow box's scenario index
	for b, k := range g.inBox {
		if k >= 0 {
			scen[k] = b
		}
	}
	add := func(tree, out int) {
		fj := &g.in.Journeys[out]
		for k := range fj.Path {
			cl, o := &fj.Path[k], &g.outs[out].Boxes[k]
			box := &g.in.Boxes[cl.Box]
			l := ClassLoad{Tree: tree, Box: scen[cl.Box], Calls: o.Arrivals, IO: o.Arrivals * flow.IODemand(box, cl)}
			if !box.ObjectStorage {
				m := cl.MemMB
				if m == 0 {
					m = box.MemPerInFlight
				}
				l.CPU, l.Mem = o.Arrivals*cl.CPU, o.Admitted*o.Hold*m
			}
			dst = append(dst, l)
		}
	}
	first := make([]int, len(g.market.segments)) // each segment's first journey's tree
	tree := 0
	for i := range g.market.segments {
		first[i] = tree
		for k := range g.market.segments[i].journeys {
			if out := g.market.segments[i].journeys[k].out; out >= 0 {
				add(tree, out)
			}
			tree++
		}
	}
	for i := range g.market.pushes {
		p := &g.market.pushes[i]
		for k := range p.journeys(g.market.segments) {
			add(first[p.segment]+k, p.out+k)
		}
	}
	for i := range g.workloads {
		add(tree+i, g.workloads[i].out)
	}
	return dst
}

// BoxLoads appends to dst each box's load in the last tick's flow, in the
// scenario's order of the boxes.
func (g *Game) BoxLoads(dst []BoxLoad) []BoxLoad {
	for b := range g.fleet.boxes {
		k, ref := g.inBox[b], g.boxAt[b]
		if !g.monitoring.flowRan || k < 0 || ref.out < 0 {
			dst = append(dst, BoxLoad{})
			continue
		}
		box, o := &g.in.Boxes[k], &g.outs[ref.out].Boxes[ref.step]
		l := BoxLoad{Reached: true, IOBusy: min(o.IOUtilisation, 1), IOBacklog: o.IOBacklog}
		if !box.ObjectStorage {
			l.VCPUs, l.RAM = float64(box.VCPUs), box.RAM
		}
		dst = append(dst, l)
	}
	return dst
}
