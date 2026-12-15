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
	for i := range g.market.segments {
		for _, j := range g.market.segments[i].journeys {
			n += len(j.path)
		}
	}
	for i := range g.workloads {
		n += len(g.workloads[i].path)
	}
	return n
}

// AddCallRates adds the last tick's calls per second offered to and
// admitted by each call's box to offered and admitted, both CallCount
// long, in CallCount's order. A running push's copy of a journey adds to
// its journey's calls; a segment not active adds nothing.
func (g *Game) AddCallRates(offered, admitted []float64) {
	add := func(at, out int) {
		for k := range g.outs[out].Boxes {
			b := &g.outs[out].Boxes[k]
			offered[at+k] += b.Arrivals
			admitted[at+k] += b.Admitted
		}
	}
	at := 0
	segAt := make([]int, len(g.market.segments))
	for i := range g.market.segments {
		segAt[i] = at
		for _, j := range g.market.segments[i].journeys {
			if j.out >= 0 {
				add(at, j.out)
			}
			at += len(j.path)
		}
	}
	for i := range g.market.pushes {
		p := &g.market.pushes[i]
		if p.out < 0 {
			continue
		}
		jat := segAt[p.segment]
		for k, j := range g.market.segments[p.segment].journeys {
			add(jat, p.out+k)
			jat += len(j.path)
		}
	}
	for i := range g.workloads {
		w := &g.workloads[i]
		if w.out >= 0 {
			add(at, w.out)
		}
		at += len(w.path)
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
	for n, c := range g.disk.clouds {
		if c != i {
			continue
		}
		now := g.Now().UTC()
		month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		from := max(month.Unix(), g.clock.start)
		if now.Unix()/secondsPerDay <= from/secondsPerDay {
			return 0, false // no 00:00 counted this month since the start
		}
		days := float64(month.AddDate(0, 1, 0).Sub(month) / (24 * time.Hour))
		price := g.fleet.sizeOf(g.fleet.boxes[i].billed).PriceGBMonth
		return money.Amount(math.Floor(g.disk.gbDays[n] / days * float64(price))), true
	}
	return 0, false
}
