package sim

// Removable disks and their couriers (MS v0.5 §14.3, §20): a policy
// writing removable.<box> rotates the box's disks, one copy each; with
// carry_to, each written disk is carried to that site by a courier, at the
// site's travel time and cost, and rests there, offline.
//
// @spec-link [[rule_removable_media_and_courier]]
// @spec-link [[specification_part_kind_removable_disk]]
// @spec-link [[specification_state_durability_section]]

import (
	"cmp"
	"slices"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/registry"
)

// noTrip is a removable disk's trip when no courier carries it.
const noTrip = -2

// medium is a removable disk away from its plain state, in its box and
// blank: its index in the part list; the site it rests at, −1 in its box;
// the copy it holds, by its policy and point in time (policy "" for none);
// and the courier trip carrying it, its destination (a site, −1 back to
// its box, noTrip for none) and its arrival tick.
type medium struct {
	part    int
	at      int
	policy  string
	point   int64
	to      int
	arrives int64
}

// plain tells whether the disk is in its box, blank, and not carried.
func (m medium) plain() bool { return m.at == -1 && m.policy == "" && m.to == noTrip }

// home tells whether the disk is in its box and no courier carries it.
func (m medium) home() bool { return m.at == -1 && m.to == noTrip }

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

// Disks are the game's removable disks, in the part list's order.
func (g *Game) Disks() []DiskInfo {
	var out []DiskInfo
	if !g.hardware.Reads().HasHardware() {
		return nil
	}
	for i := range g.hardware.Reads().PartCount() {
		if g.hardware.Reads().PartKind(i) != kindRemovable {
			continue
		}
		m := g.medium(i)
		id, at := g.hardware.Reads().PartID(i), g.hardware.Reads().PartAt(i)
		d := DiskInfo{Part: id, Box: g.fleet.ID(at), Policy: m.policy, Point: m.point, Arrives: m.arrives,
			Carried: m.to != noTrip, Offline: !m.home()}
		if m.at >= 0 {
			d.At = g.sc.Hardware.Sites[m.at].ID
		}
		switch {
		case m.to >= 0:
			d.CarriedTo = g.sc.Hardware.Sites[m.to].ID
		case m.to == -1:
			d.CarriedTo = g.sc.Hardware.Sites[g.hardware.Place(at)].ID
		}
		out = append(out, d)
	}
	return out
}

// medium is part i's state: its entry, or the plain state.
func (g *Game) medium(part int) medium {
	if k, ok := slices.BinarySearchFunc(g.dur.media, part, byPart); ok {
		return g.dur.media[k]
	}
	return medium{part: part, at: -1, to: noTrip}
}

func byPart(m medium, part int) int { return cmp.Compare(m.part, part) }

// setMedium keeps part m.part's state, dropping it when plain.
func (g *Game) setMedium(m medium) {
	k, ok := slices.BinarySearchFunc(g.dur.media, m.part, byPart)
	switch {
	case ok && m.plain():
		g.dur.media = slices.Delete(g.dur.media, k, k+1)
	case ok:
		g.dur.media[k] = m
	case !m.plain():
		g.dur.media = slices.Insert(g.dur.media, k, m)
	}
}

// chooseDisk is the disk in box i a copy of gb is written to: of the disks
// in their box, with the room for it, a blank one first, else the one
// holding the oldest copy, the part list's order breaking ties. With no
// disk in the box, the target is unreachable; with none large enough, full.
func (g *Game) chooseDisk(i int, gb float64) (int, string) {
	best, home := -1, false
	var bestPoint int64
	for _, p := range g.removableDisks(i) {
		m := g.medium(p)
		if !m.home() {
			continue
		}
		home = true
		if g.hardware.Reads().RemovableGB(p) < gb {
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
		return -1, reasonTargetFull
	}
	return -1, reasonUnreachable
}

// writeDisk writes copy c on removable disk part at t, the copy it held
// before gone; the courier of a policy that carries leaves when the run
// ends (carryRun), so that a later target still reads the copy from the
// disk in its box.
func (g *Game) writeDisk(part int, c copyState, t int64) {
	m := g.medium(part)
	if m.policy != "" {
		g.dur.copies = slices.DeleteFunc(g.dur.copies, func(o copyState) bool {
			return o.policy == m.policy && o.point == m.point && o.target == c.target
		})
	}
	g.dur.copies = append(g.dur.copies, c)
	m.policy, m.point = c.policy, c.point
	g.setMedium(m)
	g.askHolders()
}

// carryRun sends, at t, the courier of each disk the run of policy made at
// point wrote, when the policy carries to a site (MS v0.5 §14.3): at the
// run's end, so that no later target reads a disk on its way.
func (g *Game) carryRun(policy string, point, t int64) {
	k := g.policyIndex(policy)
	if k < 0 {
		return
	}
	site := g.siteAt(g.dur.policies[k].set.CarryTo)
	if site < 0 {
		return
	}
	for _, m := range slices.Clone(g.dur.media) { // sendCourier changes the list
		if m.policy == policy && m.point == point && m.home() {
			g.sendCourier(m.part, site, t)
		}
	}
}

// siteAt is the index of the site with that id, −1 for none.
func (g *Game) siteAt(id string) int {
	if k, ok := g.hardware.SiteIndex(id); ok {
		return k
	}
	return -1
}

// sendCourier sends a courier at t carrying removable disk part to site to,
// or back to its box's site for −1: it arrives after that site's travel
// time, and its trip costs that site's travel cost, booked at once.
func (g *Game) sendCourier(part, to int, t int64) {
	m := g.medium(part)
	dest := to
	if to < 0 {
		dest = g.hardware.Place(g.hardware.Reads().PartAt(part))
	}
	st := g.sc.Hardware.Sites[dest]
	m.to, m.arrives = to, t+clk.Seconds(st.Travel.Time)
	g.setMedium(m)
	_, failures := g.books.Ledger().Courier(t, st.ID, st.Label, g.hardware.Reads().PartID(part), st.Travel.Cost)
	g.books.AddCash(failures)
}

// arrivals lands, at t, the couriers due, in the part list's order: a disk
// carried to a site rests there, offline; one brought back is in its box.
// When a disk lands at a site and its box then has none left in it nor on
// its way back, the courier brings back the disk of that box resting there
// with the oldest copy, so that the rotation goes on.
func (g *Game) arrivals(t int64) {
	for k := 0; k < len(g.dur.media); k++ {
		m := g.dur.media[k]
		if m.to == noTrip || m.arrives > t {
			continue
		}
		m.at, m.to, m.arrives = m.to, noTrip, 0
		g.setMedium(m)
		if m.at >= 0 {
			g.rotateBack(m, t)
		}
		k = -1 // the list may have changed: scan again
	}
}

// rotateBack brings back to its box, at t, the disk with the oldest copy
// (a blank one first) resting at the site disk m just reached, other than
// m, when m's box has no disk in it nor coming back.
func (g *Game) rotateBack(m medium, t int64) {
	box := g.hardware.Reads().PartAt(m.part)
	back := -1
	var backMedium medium
	for _, p := range g.removableDisks(box) {
		o := g.medium(p)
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
		g.sendCourier(back, -1, t)
	}
}

// tidyMedia clears the copy of each disk whose copy has gone (expired).
func (g *Game) tidyMedia() {
	for k := len(g.dur.media) - 1; k >= 0; k-- {
		m := g.dur.media[k]
		if m.policy == "" || g.diskCopy(m) >= 0 {
			continue
		}
		m.policy, m.point = "", 0
		g.setMedium(m)
	}
}

// diskCopy is the index of the copy disk m holds, −1 for none.
func (g *Game) diskCopy(m medium) int {
	target := registry.WhereRemovable + g.fleet.ID(g.hardware.Reads().PartAt(m.part))
	return slices.IndexFunc(g.dur.copies, func(c copyState) bool {
		return c.policy == m.policy && c.point == m.point && c.target == target
	})
}

func (g *Game) encodeMedia(e *encoder) {
	site := func(k int) string {
		if k < 0 {
			return ""
		}
		return g.sc.Hardware.Sites[k].ID
	}
	e.Int(int64(len(g.dur.media)))
	for _, m := range g.dur.media {
		e.String(g.hardware.Reads().PartID(m.part))
		e.String(site(m.at))
		e.String(m.policy)
		e.Int(m.point)
	}
	var trips []medium
	for _, m := range g.dur.media {
		if m.to != noTrip {
			trips = append(trips, m)
		}
	}
	e.Int(int64(len(trips)))
	for _, m := range trips {
		e.String(g.hardware.Reads().PartID(m.part))
		e.String(site(m.to))
		e.Int(m.arrives)
	}
}

// decodeMedia reads what encodeMedia writes, refusing a part that is no
// removable disk or given twice, a site the scenario does not hold, a copy
// the section does not hold, and a trip landed before now.
func (g *Game) decodeMedia(d *decoder) {
	n := d.Count(8)
	for range n {
		m := medium{part: g.decodeDisk(d), at: g.decodeSite(d), to: noTrip}
		m.policy, m.point = d.String(), d.Int()
		if d.Err() != nil {
			return
		}
		if k := len(g.dur.media); k > 0 && g.dur.media[k-1].part >= m.part {
			d.Fail("durability: disk %s out of order or twice", g.hardware.Reads().PartID(m.part))
			return
		}
		if m.policy != "" && g.diskCopy(m) < 0 {
			d.Fail("durability: disk %s holds a copy the section does not hold", g.hardware.Reads().PartID(m.part))
			return
		}
		g.dur.media = append(g.dur.media, m)
	}
	g.decodeTrips(d)
}

// decodeDisk reads a removable disk's part id, refusing one that is not.
func (g *Game) decodeDisk(d *decoder) int {
	id := d.String()
	if d.Err() != nil {
		return -1
	}
	i, ok := -1, false
	if g.hardware.Reads().HasHardware() {
		i, ok = g.hardware.Reads().PartIndex(id)
	}
	if !ok || g.hardware.Reads().PartKind(i) != kindRemovable {
		d.Fail("durability: %q is no removable disk", id)
		return -1
	}
	return i
}

// decodeSite reads a site's id, −1 for "" (a disk's box), refusing a site
// the scenario does not hold.
func (g *Game) decodeSite(d *decoder) int {
	id := d.String()
	if d.Err() != nil || id == "" {
		return -1
	}
	k := g.siteAt(id)
	if k < 0 {
		d.Fail("durability: a disk at %q, which the scenario does not hold", id)
	}
	return k
}

// decodeTrips reads the courier trips, refusing one given twice or landed.
func (g *Game) decodeTrips(d *decoder) {
	n := d.Count(8)
	for range n {
		p, to, arrives := g.decodeDisk(d), g.decodeSite(d), d.Int()
		if d.Err() != nil {
			return
		}
		m := g.medium(p)
		if m.to != noTrip || arrives < g.tick {
			d.Fail("durability: disk %s's trip twice or landed", g.hardware.Reads().PartID(p))
			return
		}
		m.to, m.arrives = to, arrives
		g.setMedium(m)
	}
}
