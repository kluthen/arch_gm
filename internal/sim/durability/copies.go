package durability

// The copies' part of the durability section (MS v0.5.2 §8, §11.2): group
// 2, each copy in the order it was made, written and read by the copies
// alone.
//

import (
	"math"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	clk "github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/disks"
)

// copyList is the copies' records, in the order they were made.
type copyList []copyState

// encodeCopies writes the copies, in the order they were made.
// @spec-link [[specification_state_durability_section]]
// @spec-link [[specification_sim_durability_save_parts]]
func encodeCopies(e *encoder, cs []copyState) {
	e.Int(int64(len(cs)))
	for _, c := range cs {
		e.String(c.policy)
		e.String(c.what)
		e.String(c.target)
		e.Int(c.point)
		e.Float(c.gb)
		e.Int(c.chain)
		e.Int(c.lockEnd)
		e.Int(c.expires)
		e.Bool(c.usable)
		e.Byte(uint8(c.test))
	}
}

// decodeCopies reads what encodeCopies writes, each copy kept on a box of
// fleet's; nil once the save is refused.
// @spec-link [[specification_state_durability_section]]
// @spec-link [[specification_sim_durability_save_parts]]
func decodeCopies(d *decoder, fleet *boxes.Fleet) []copyState {
	var cs []copyState
	for range d.Count(8) {
		c := decodeCopy(d, fleet)
		if d.Err() != nil {
			return nil
		}
		cs = append(cs, c)
	}
	return cs
}

// decodeCopy reads one copy, refusing a target fleet does not hold and a
// size negative or not finite.
// @spec-link [[specification_state_durability_section]]
func decodeCopy(d *decoder, fleet *boxes.Fleet) copyState {
	var c copyState
	c.policy = d.String()
	c.what = d.String()
	c.target = d.String()
	c.point = d.Int()
	c.gb = d.Float()
	c.chain = d.Int()
	c.lockEnd = d.Int()
	c.expires = d.Int()
	c.usable = d.Bool()
	c.test = copyTest(d.Enum(uint8(copyTestStates), "copy test"))
	if d.Err() != nil {
		return c
	}
	if !detmath.IsFinite(c.gb) || c.gb < 0 {
		d.Fail("durability: a copy's size %v negative or not finite", c.gb)
	}
	box := c.target
	if _, b, ok := registry.SplitRef(c.target, registry.WhereRemovable); ok {
		box = b
	}
	if _, ok := fleet.Index(box); !ok {
		d.Fail("durability: a copy kept on %q, which the scenario does not hold", c.target)
	}
	return c
}

// copies are the game's copies (MS v0.5.2 §8: which copies exist, where,
// until when, usable or not): their records; the policies' records they
// read; the estimates and the media they ask, the removable disks taking a
// copy; and the stored totals' holders, asked when the copies change.
type copies struct {
	list     *copyList
	policies *policyList
	est      *estimates
	media    *media
	holders  *holders
	clock    *clock
	fleet    *boxes.Fleet
}

// bind hands the copies their records, the records they read, the types
// they ask and the lower things they read.
func (cs *copies) bind(lo Lower, list *copyList, ps *policyList, es *estimates, m *media, h *holders) {
	*cs = copies{list: list, policies: ps, est: es, media: m, holders: h, clock: lo.Clock, fleet: lo.Fleet}
}

// infos are the game's copies, in the order they were made.
func (cs *copies) infos() []CopyInfo {
	out := make([]CopyInfo, len(*cs.list))
	for k, c := range *cs.list {
		out[k] = CopyInfo{Policy: c.policy, What: c.what, Target: c.target, At: cs.clock.Instant(c.point), GB: c.gb,
			Proved: c.test == copyProved, Failed: c.test == copyFailed}
		if c.lockEnd >= 0 {
			out[k].LockedUntil = cs.clock.Instant(c.lockEnd)
		}
	}
	return out
}

// lockEnd is the tick a copy made at point on target stays locked to: its
// policy's object lock on an object storage target, else −1.
func (cs *copies) lockEnd(set registry.PolicySettings, target string, point int64) int64 {
	if i, ok := cs.fleet.Index(target); ok && set.ObjectLock > 0 && cs.fleet.Stores(i) {
		return point + clk.Seconds(set.ObjectLock)
	}
	return -1
}

// extends finds the chain an incremental run of policy p at t extends: the
// chain of its latest copy at its first target, while that chain's full
// copy is younger than full_every; with the GB of that chain's copies
// there.
func (cs copyList) extends(p *policyState, t int64) (chain int64, sum float64, ok bool) {
	target := p.Set().Where[0]
	last := -1
	for n, c := range cs {
		if c.policy == p.ID() && c.target == target && (last < 0 || c.point >= cs[last].point) {
			last = n
		}
	}
	if last < 0 {
		return 0, 0, false
	}
	chain = cs[last].chain
	full := int64(math.MaxInt64)
	for _, c := range cs {
		if c.chain == chain && c.target == target {
			full = min(full, c.point)
			sum += c.gb
		}
	}
	return chain, sum, t-full < clk.Seconds(p.Set().FullEvery)
}

// make keeps the copy transfer x made at its target at t, its expiry and
// lock from its policy's settings: on removable disks, on the disk the
// rotation takes (the media's choice), the copy that disk held before gone;
// its courier leaves when the run ends, so that a later target still reads
// the copy from the disk in its box. It gives why no disk takes it, or "".
func (cs *copies) make(x transfer, t int64) string {
	set := (*cs.policies)[cs.policies.index(x.Policy())].Set()
	c := copyState{policy: x.Policy(), what: x.What(), target: x.To(), point: x.Point(), gb: x.GB(),
		chain: x.Chain(), lockEnd: cs.lockEnd(set, x.To(), x.Point()), expires: x.Point() + clk.Seconds(set.Retention), usable: x.Usable()}
	if _, _, removable := registry.SplitRef(x.To(), registry.WhereRemovable); removable {
		part, reason := cs.media.choose(cs.est.targetBox(x.To()), x.GB())
		if reason != "" {
			return reason
		}
		if m := cs.media.at(part); m.Policy() != "" {
			*cs.list = slices.DeleteFunc(*cs.list, func(o copyState) bool {
				return o.policy == m.Policy() && o.point == m.Point() && o.target == c.target
			})
		}
		*cs.list = append(*cs.list, c)
		cs.media.write(part, c.policy, c.point)
		cs.holders.ask()
		return ""
	}
	*cs.list = append(*cs.list, c)
	cs.holders.ask()
	return ""
}

// expire deletes, at t, the chains whose every copy has expired and is no
// longer locked, each disk whose copy went cleared (the media's).
func (cs *copies) expire(t int64) {
	if !slices.ContainsFunc(*cs.list, func(c copyState) bool { return c.expires <= t }) {
		return
	}
	keep := map[int64]bool{} // lookup only, never iterated
	for _, c := range *cs.list {
		if c.expires > t || c.lockEnd > t {
			keep[c.chain] = true
		}
	}
	n := len(*cs.list)
	*cs.list = slices.DeleteFunc(*cs.list, func(c copyState) bool { return !keep[c.chain] })
	if len(*cs.list) != n {
		cs.media.tidy()
		cs.holders.ask()
	}
}

// addStarting keeps policy p's starting copies under its settings set: each
// full, a chain of its own numbered down from chain, its size the file's or
// that of what it protects at the start. It gives the last chain number
// taken.
func (cs *copies) addStarting(p scenario.Policy, set registry.PolicySettings, chain int64) int64 {
	for _, c := range p.Copies {
		chain--
		gb := c.GB
		if gb == 0 {
			gb = cs.est.protectedGB(set.What)
		}
		point := cs.clock.TicksTo(c.At)
		*cs.list = append(*cs.list, copyState{policy: p.ID, what: set.What, target: c.Target, point: point,
			gb: gb, chain: chain, lockEnd: cs.lockEnd(set, c.Target, point), expires: point + clk.Seconds(set.Retention),
			usable: true})
	}
	return chain
}

// retain sets the retention of policy id's copies: each expires that long
// after its point in time.
func (cs copyList) retain(id string, retention time.Duration) {
	for n := range cs {
		if c := &cs[n]; c.policy == id {
			c.expires = c.point + clk.Seconds(retention)
		}
	}
}

// setTest sets copy n's test outcome.
func (cs copyList) setTest(n int, t copyTest) { cs[n].test = t }

// Hold adds, as a holder of the stored totals, each copy's GB on its target
// box; a removable disk's copy is on no box disk.
func (cs *copies) Hold(s disks.Stored) {
	for _, c := range *cs.list {
		if i, ok := cs.fleet.Index(c.target); ok {
			s.Add(i, c.gb)
		}
	}
}

// The read methods of the records, for the other owners (MS v0.5.2 §13.2).

// Chain is the copy's chain.
func (c *copyState) Chain() int64 { return c.chain }

// GB is the copy's gb.
func (c *copyState) GB() float64 { return c.gb }

// LockEnd is the copy's lockEnd.
func (c *copyState) LockEnd() int64 { return c.lockEnd }

// Point is the copy's point.
func (c *copyState) Point() int64 { return c.point }

// Policy is the copy's policy.
func (c *copyState) Policy() string { return c.policy }

// Target is the copy's target.
func (c *copyState) Target() string { return c.target }

// Test is the copy's test.
func (c *copyState) Test() copyTest { return c.test }

// Usable is the copy's usable.
func (c *copyState) Usable() bool { return c.usable }

// What is the copy's what.
func (c *copyState) What() string { return c.what }

// The test outcomes of a copy.
const (
	copyUntested copyTest = iota
	copyProved
	copyFailed
	copyTestStates
)

// copyState is one copy: the policy that made it and what it protects,
// kept after a delete; its target; its point in time, a tick (negative
// before the start); its size; its chain, the sequence number of the
// transfer that made its full copy (negative for a starting copy, each a
// chain of its own); its lock's end, −1 for none; the tick its retention
// ends; whether it is usable (hidden from the player); and its test
// outcome.
type copyState struct {
	policy  string
	what    string
	target  string
	point   int64
	gb      float64
	chain   int64
	lockEnd int64
	expires int64
	usable  bool
	test    copyTest
}

// CopyInfo is a copy as the player may know it: its policy, what it
// protects, its target, its point in time, its size, its lock's end (zero
// for none) and its test outcome; never whether it is usable.
type CopyInfo struct {
	Policy, What, Target string
	At                   time.Time
	GB                   float64
	LockedUntil          time.Time
	Proved, Failed       bool
}
