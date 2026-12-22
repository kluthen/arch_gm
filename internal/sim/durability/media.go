package durability

// The removable disks (MS v0.5.2 §8: media, removable disks and who carries
// them): the disks away from their plain state and their records' reads;
// the couriers' trips and the disks' rotation are in couriers.go.

import (
	"cmp"

	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/site"
)

// mediumList is the removable disks away from their plain state, in the
// part list's order.
type mediumList []medium

// media are the removable disks and who carries them (MS v0.5.2 §8): their
// records; the policies' and copies' records they read; and the scenario's
// sites, the boxes, the site hardware, the books the couriers are charged
// to and the tick.
type media struct {
	list     *mediumList
	policies *policyList
	copies   *copyList
	sc       *scenario.Scenario
	fleet    *boxes.Fleet
	hardware *site.Hardware
	books    *books.Books
	tick     *int64
}

// bind hands the media their records, the records they read and the lower
// things they read.
func (ms *media) bind(lo Lower, list *mediumList, ps *policyList, cs *copyList) {
	*ms = media{list: list, policies: ps, copies: cs, sc: lo.Scenario, fleet: lo.Fleet, hardware: lo.Hardware, books: lo.Books, tick: lo.Tick}
}

// plain tells whether the disk is in its box, blank, and not carried.
func (m medium) plain() bool { return m.at == -1 && m.policy == "" && m.to == noTrip }

// home tells whether the disk is in its box and no courier carries it.
// @spec-link [[rule_removable_media_and_courier]]
func (m medium) home() bool { return m.at == -1 && m.to == noTrip }

// byPart orders a disk by its index in the part list.
func byPart(m medium, part int) int { return cmp.Compare(m.part, part) }

// The read methods of the records, for the other owners (MS v0.5.2 §13.2).

// Arrives is the disk's arrives.
func (m medium) Arrives() int64 { return m.arrives }

// At is the disk's at.
func (m medium) At() int { return m.at }

// Part is the disk's part.
func (m medium) Part() int { return m.part }

// Point is the disk's point.
func (m medium) Point() int64 { return m.point }

// Policy is the disk's policy.
func (m medium) Policy() string { return m.policy }

// To is the disk's to.
func (m medium) To() int { return m.to }

// noTrip is a removable disk's trip when no courier carries it.
const noTrip = -2

// medium is a removable disk away from its plain state, in its box and
// blank: its index in the part list; the site it rests at, −1 in its box;
// the copy it holds, by its policy and point in time (policy "" for none);
// and the courier trip carrying it, its destination (a site, −1 back to
// its box, noTrip for none) and its arrival tick.
// @spec-link [[rule_removable_media_and_courier]]
type medium struct {
	part    int
	at      int
	policy  string
	point   int64
	to      int
	arrives int64
}
