package sim

// The reads the view makes of v0.5's boxes (MS v0.5 §21): each call's
// traffic this tick, for the omniscient lanes block; a box's disk
// capacity; cloud object storage's charge so far this month.
//
// @spec-link [[specification_omniscient_lanes_block]]
// @spec-link [[specification_v05_view_documents]]

import (
	"math"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
)

// CallCount is the number of calls the scenario's call trees make, one per
// step of each tree in scenario.CallTrees' order: each segment's journeys,
// in scenario then file order, then the workloads in file order.
func (g *Game) CallCount() int {
	n := 0
	segs := g.market.Segments()
	for i := range segs.Len() {
		sv := segs.Seg(i)
		for k := range sv.JourneyCount() {
			n += sv.Journey(k).PathLen()
		}
	}
	for i := range g.workloads.Len() {
		n += len(g.workloads.Workload(i).Path())
	}
	return n
}

// AddCallRates adds the last tick's calls per second offered to and
// admitted by each call's box to offered and admitted, both CallCount
// long, in CallCount's order. A running push's copy of a journey adds to
// its journey's calls; a segment not active adds nothing.
func (g *Game) AddCallRates(offered, admitted []float64) {
	add := func(at int, h handle) {
		o := g.traffic.Result(h)
		if o == nil {
			return
		}
		for k := range o.Boxes {
			b := &o.Boxes[k]
			offered[at+k] += b.Arrivals
			admitted[at+k] += b.Admitted
		}
	}
	at := 0
	segs := g.market.Segments()
	segAt := make([]int, segs.Len())
	for i := range segs.Len() {
		segAt[i] = at
		sv := segs.Seg(i)
		for k := range sv.JourneyCount() {
			j := sv.Journey(k)
			add(at, j.Tree())
			at += j.PathLen()
		}
	}
	pushes := g.market.Pushes()
	for n := range pushes.Count() {
		p := pushes.Push(n)
		jat := segAt[p.Segment()]
		for k := range p.JourneyCount() {
			add(jat, p.Tree(k))
			jat += p.Journey(k).PathLen()
		}
	}
	for i := range g.workloads.Len() {
		w := g.workloads.Workload(i)
		add(at, w.Tree())
		at += len(w.Path())
	}
}

// DiskCapacityGB is box i's disk capacity in GB, and whether it is
// bounded: a site box's array's usable capacity, a cloud database's
// size's disk; cloud object storage's is unbounded.
func (g *Game) DiskCapacityGB(i int) (float64, bool) { return g.capacityGB(i) }

// StorageSoFar is cloud object storage box i's charge so far this month,
// the month-to-date estimate of its bill on the 1st (MS v0.5 §21.1): its
// stored GB-days counted this month over the month's days, times its
// size's price per GB-month, rounded down to the micro-unit as the bill
// is. False for any other box, and while no day of the month has been
// counted yet.
func (g *Game) StorageSoFar(i int) (money.Amount, bool) {
	if gbDays, ok := g.disk.GBDaysOf(i); ok {
		now := g.Now().UTC()
		month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		from := max(month.Unix(), g.clock.Start())
		if now.Unix()/secondsPerDay <= from/secondsPerDay {
			return 0, false // no 00:00 counted this month since the start
		}
		days := float64(month.AddDate(0, 1, 0).Sub(month) / (24 * time.Hour))
		price := g.fleet.SizeOf(g.fleet.BilledSize(i)).PriceGBMonth
		return money.Amount(math.Floor(gbDays / days * float64(price))), true
	}
	return 0, false
}
