package sim

// @spec-link [[rule_felt_on_whole_customer_state]]
// @spec-link [[rule_validator_report_per_segment]]
// @spec-link [[rule_validator_customer_warnings]]

import (
	"crypto/sha256"
	"slices"

	"github.com/kluthen/arch_gm/internal/customers"
)

// validatorReads are what the validator reads of a run beyond its
// observables and the state does not hold: the renewals' draws and each
// marketing push event's customers won. They are never encoded, so a
// restored game starts them empty; the validator never restores a run.
type validatorReads struct {
	renewals []RenewalDraw
	pushWon  map[int64]int64 // by event index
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
func (g *Game) recordPushWon(o pushOrigin, won int64) {
	if o.kind != originEvent {
		return
	}
	if g.reads.pushWon == nil {
		g.reads.pushWon = map[int64]int64{}
	}
	g.reads.pushWon[o.index] += won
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
	g.encodeSegments(e)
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
	s := &g.segments[i]
	if !g.minuteRan || !s.active {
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
	if !g.flowRan {
		return 0, 0
	}
	for k := range g.segments[i].journeys {
		j := &g.segments[i].journeys[k]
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
