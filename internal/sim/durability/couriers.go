package durability

// Removable disks and their couriers (MS v0.5 §14.3, §20): a policy
// writing removable.<box> rotates the box's disks, one copy each; with
// carry_to, each written disk is carried to that site by a courier, at the
// site's travel time and cost, and rests there, offline.
//
// @spec-link [[specification_part_kind_removable_disk]]

import (
	"slices"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/registry"
)

// DiskInfo is a removable disk as the backup tool reports it: its part,
// its box, the site it rests at ("" in its box), the copy it holds (its
// policy, "" for none, and point in time), and the site a courier carries
// it to ("" for none, its box's site when it comes back) with its arrival.
type DiskInfo struct {
	Part, Box, At    string
	Policy           string
	Point            int64
	CarriedTo        string
	Arrives          int64
	Carried, Offline bool
}

// infos are the game's removable disks, in the part list's order.
func (ms *media) infos() []DiskInfo {
	var out []DiskInfo
	if !ms.hardware.HasHardware() {
		return nil
	}
	for i := range ms.hardware.Parts().Count() {
		if ms.hardware.Parts().Kind(i) != kindRemovable {
			continue
		}
		m := ms.at(i)
		id, at := ms.hardware.Parts().ID(i), ms.hardware.Parts().At(i)
		d := DiskInfo{Part: id, Box: ms.fleet.ID(at), Policy: m.policy, Point: m.point, Arrives: m.arrives,
			Carried: m.to != noTrip, Offline: !m.home()}
		if m.at >= 0 {
			d.At = ms.sc.Hardware.Sites[m.at].ID
		}
		switch {
		case m.to >= 0:
			d.CarriedTo = ms.sc.Hardware.Sites[m.to].ID
		case m.to == -1:
			d.CarriedTo = ms.sc.Hardware.Sites[ms.hardware.Power().Place(at)].ID
		}
		out = append(out, d)
	}
	return out
}

// at is part's state: its entry, or the plain state.
func (ms *media) at(part int) medium {
	if k, ok := slices.BinarySearchFunc(*ms.list, part, byPart); ok {
		return (*ms.list)[k]
	}
	return medium{part: part, at: -1, to: noTrip}
}

// set keeps part m.part's state, dropping it when plain.
func (ms *media) set(m medium) {
	k, ok := slices.BinarySearchFunc(*ms.list, m.part, byPart)
	switch {
	case ok && m.plain():
		*ms.list = slices.Delete(*ms.list, k, k+1)
	case ok:
		(*ms.list)[k] = m
	case !m.plain():
		*ms.list = slices.Insert(*ms.list, k, m)
	}
}

// removable are the removable disks in box i, by index in the part list.
func (ms *media) removable(i int) []int { return ms.hardware.Inventory().RemovableIn(i) }

// choose is the disk in box i a copy of gb is written to: of the disks in
// their box, with the room for it, a blank one first, else the one holding
// the oldest copy, the part list's order breaking ties. With no disk in the
// box, the target is unreachable; with none large enough, full.
// @spec-link [[rule_removable_media_and_courier]]
func (ms *media) choose(i int, gb float64) (int, string) {
	best, home := -1, false
	var bestPoint int64
	for _, p := range ms.removable(i) {
		m := ms.at(p)
		if !m.home() {
			continue
		}
		home = true
		if ms.hardware.Inventory().RemovableGB(p) < gb {
			continue
		}
		if m.policy == "" {
			return p, ""
		}
		if best < 0 || m.point < bestPoint {
			best, bestPoint = p, m.point
		}
	}
	switch {
	case best >= 0:
		return best, ""
	case home:
		return -1, ReasonTargetFull
	}
	return -1, ReasonUnreachable
}

// write has removable disk part hold the copy of policy at point, the copy
// it held before gone (the copies'); the courier of a policy that carries
// leaves when the run ends (carryRun).
func (ms *media) write(part int, policy string, point int64) {
	m := ms.at(part)
	m.policy, m.point = policy, point
	ms.set(m)
}

// carryRun sends, at t, the courier of each disk the run of policy made at
// point wrote, when the policy carries to a site (MS v0.5 §14.3): at the
// run's end, so that no later target reads a disk on its way.
// @spec-link [[rule_removable_media_and_courier]]
func (ms *media) carryRun(policy string, point, t int64) {
	k := ms.policies.index(policy)
	if k < 0 {
		return
	}
	site := ms.siteAt((*ms.policies)[k].Set().CarryTo)
	if site < 0 {
		return
	}
	for _, m := range slices.Clone(*ms.list) { // sendCourier changes the list
		if m.policy == policy && m.point == point && m.home() {
			ms.sendCourier(m.part, site, t)
		}
	}
}

// siteAt is the index of the site with that id, −1 for none.
func (ms *media) siteAt(id string) int {
	if k, ok := ms.hardware.Power().SiteIndex(id); ok {
		return k
	}
	return -1
}

// sendCourier sends a courier at t carrying removable disk part to site to,
// or back to its box's site for −1: it arrives after that site's travel
// time, and its trip costs that site's travel cost, booked at once.
func (ms *media) sendCourier(part, to int, t int64) {
	m := ms.at(part)
	dest := to
	if to < 0 {
		dest = ms.hardware.Power().Place(ms.hardware.Parts().At(part))
	}
	st := ms.sc.Hardware.Sites[dest]
	m.to, m.arrives = to, t+clk.Seconds(st.Travel.Time)
	ms.set(m)
	_, failures := ms.books.Ledger().Courier(t, st.ID, st.Label, ms.hardware.Parts().ID(part), st.Travel.Cost)
	ms.books.AddCash(failures)
}

// arrivals lands, at t, the couriers due, in the part list's order: a disk
// carried to a site rests there, offline; one brought back is in its box.
// When a disk lands at a site and its box then has none left in it nor on
// its way back, the courier brings back the disk of that box resting there
// with the oldest copy, so that the rotation goes on.
func (ms *media) arrivals(t int64) {
	for k := 0; k < len(*ms.list); k++ {
		m := (*ms.list)[k]
		if m.to == noTrip || m.arrives > t {
			continue
		}
		m.at, m.to, m.arrives = m.to, noTrip, 0
		ms.set(m)
		if m.at >= 0 {
			ms.rotateBack(m, t)
		}
		k = -1 // the list may have changed: scan again
	}
}

// rotateBack brings back to its box, at t, the disk with the oldest copy
// (a blank one first) resting at the site disk m just reached, other than
// m, when m's box has no disk in it nor coming back.
// @spec-link [[rule_removable_media_and_courier]]
func (ms *media) rotateBack(m medium, t int64) {
	box := ms.hardware.Parts().At(m.part)
	back := -1
	var backMedium medium
	for _, p := range ms.removable(box) {
		o := ms.at(p)
		if o.home() || o.to == -1 {
			return
		}
		if p == m.part || o.at != m.at || o.to != noTrip {
			continue
		}
		if back < 0 || (o.policy == "" && backMedium.policy != "") ||
			(o.policy != "" && backMedium.policy != "" && o.point < backMedium.point) {
			back, backMedium = p, o
		}
	}
	if back >= 0 {
		ms.sendCourier(back, -1, t)
	}
}

// tidy clears the copy of each disk whose copy has gone (expired).
func (ms *media) tidy() {
	for k := len(*ms.list) - 1; k >= 0; k-- {
		m := (*ms.list)[k]
		if m.policy == "" || ms.diskCopy(m) >= 0 {
			continue
		}
		m.policy, m.point = "", 0
		ms.set(m)
	}
}

// diskCopy is the index of the copy disk m holds, −1 for none.
func (ms *media) diskCopy(m medium) int {
	target := registry.WhereRemovable + ms.fleet.ID(ms.hardware.Parts().At(m.part))
	return slices.IndexFunc(*ms.copies, func(c copyState) bool {
		return c.Policy() == m.policy && c.Point() == m.point && c.Target() == target
	})
}

// @spec-link [[specification_state_durability_section]]
func (ms *media) encode(e *encoder) {
	site := func(k int) string {
		if k < 0 {
			return ""
		}
		return ms.sc.Hardware.Sites[k].ID
	}
	e.Int(int64(len(*ms.list)))
	for _, m := range *ms.list {
		e.String(ms.hardware.Parts().ID(m.part))
		e.String(site(m.at))
		e.String(m.policy)
		e.Int(m.point)
	}
	var trips []medium
	for _, m := range *ms.list {
		if m.to != noTrip {
			trips = append(trips, m)
		}
	}
	e.Int(int64(len(trips)))
	for _, m := range trips {
		e.String(ms.hardware.Parts().ID(m.part))
		e.String(site(m.to))
		e.Int(m.arrives)
	}
}

// decode reads what encode writes, refusing a part that is no removable
// disk or given twice, a site the scenario does not hold, a copy the section
// does not hold, and a trip landed before now.
// @spec-link [[specification_state_durability_section]]
func (ms *media) decode(d *decoder) {
	n := d.Count(8)
	for range n {
		m := medium{part: ms.decodeDisk(d), at: ms.decodeSite(d), to: noTrip}
		m.policy, m.point = d.String(), d.Int()
		if d.Err() != nil {
			return
		}
		if k := len(*ms.list); k > 0 && (*ms.list)[k-1].part >= m.part {
			d.Fail("durability: disk %s out of order or twice", ms.hardware.Parts().ID(m.part))
			return
		}
		if m.policy != "" && ms.diskCopy(m) < 0 {
			d.Fail("durability: disk %s holds a copy the section does not hold", ms.hardware.Parts().ID(m.part))
			return
		}
		*ms.list = append(*ms.list, m)
	}
	ms.decodeTrips(d)
}

// decodeDisk reads a removable disk's part id, refusing one that is not.
func (ms *media) decodeDisk(d *decoder) int {
	id := d.String()
	if d.Err() != nil {
		return -1
	}
	i, ok := -1, false
	if ms.hardware.HasHardware() {
		i, ok = ms.hardware.Parts().Index(id)
	}
	if !ok || ms.hardware.Parts().Kind(i) != kindRemovable {
		d.Fail("durability: %q is no removable disk", id)
		return -1
	}
	return i
}

// decodeSite reads a site's id, −1 for "" (a disk's box), refusing a site
// the scenario does not hold.
func (ms *media) decodeSite(d *decoder) int {
	id := d.String()
	if d.Err() != nil || id == "" {
		return -1
	}
	k := ms.siteAt(id)
	if k < 0 {
		d.Fail("durability: a disk at %q, which the scenario does not hold", id)
	}
	return k
}

// decodeTrips reads the courier trips, refusing one given twice or landed.
func (ms *media) decodeTrips(d *decoder) {
	n := d.Count(8)
	for range n {
		p, to, arrives := ms.decodeDisk(d), ms.decodeSite(d), d.Int()
		if d.Err() != nil {
			return
		}
		m := ms.at(p)
		if m.to != noTrip || arrives < *ms.tick {
			d.Fail("durability: disk %s's trip twice or landed", ms.hardware.Parts().ID(p))
			return
		}
		m.to, m.arrives = to, arrives
		ms.set(m)
	}
}
