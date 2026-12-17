package sim

// The stored totals' holders (MS v0.5.2 §8, §7.4): what each box keeps
// beside its own data is the disks' sum of what its holders say they keep
// there, asked in the fixed order copies, transfers, tests, logs, each
// adding into the same total.
//
// @spec-link [[specification_sim_disk_holder]]

import "github.com/kluthen/arch_gm/internal/sim/disks"

// askHolders has the disks recompute the stored totals from the holders, in
// their fixed order, whenever one of them changes (MS v0.5 §11.3, §14.1).
func (g *Game) askHolders() {
	disks.AskHolders(&g.disk, heldCopies{g}, heldTransfers{g}, heldTests{g}, heldLogs{g})
}

// heldCopies is the copies as a holder: each copy's GB on its target box; a
// removable disk's copy is on no box disk.
type heldCopies struct{ g *Game }

// Hold adds each copy's GB on its target box.
func (h heldCopies) Hold(s disks.Stored) {
	for _, c := range h.g.dur.copies {
		if i, ok := h.g.fleet.Index(c.target); ok {
			s.Add(i, c.gb)
		}
	}
}

// heldTransfers is the transfers as a holder: each run's reservation at its
// target box.
type heldTransfers struct{ g *Game }

// Hold adds each transfer's reservation at its target box.
func (h heldTransfers) Hold(s disks.Stored) {
	for _, x := range h.g.dur.transfers {
		if i, ok := h.g.fleet.Index(x.to); ok {
			s.Add(i, x.reserved)
		}
	}
}

// heldTests is the restore tests as a holder, asked through the coordinator
// until the restores are a type of their own: a test's copy and log use the
// room of its box while it runs; the other restores hold nothing.
type heldTests struct{ g *Game }

// Hold adds each running test's copy and log GB on its box.
func (h heldTests) Hold(s disks.Stored) {
	for _, r := range h.g.dur.restores {
		if r.test {
			s.Add(r.box, r.copyGB+r.logGB)
		}
	}
}

// heldLogs is the continuous policies' logs as a holder: per policy, in the
// policies' order, its closed segments waiting at its source box, then its
// shipped log at its first target.
type heldLogs struct{ g *Game }

// Hold adds each continuous policy's waiting and shipped log.
func (h heldLogs) Hold(s disks.Stored) {
	g := h.g
	for k := range g.dur.ships {
		sh := &g.dur.ships[k]
		set := g.dur.policies[g.policyIndex(sh.policy)].set
		if i := g.sourceBox(set.What, 0); i >= 0 {
			s.Add(i, sh.waitingKB()/kbPerGB)
		}
		if i, ok := g.fleet.Index(set.Where[0]); ok {
			s.Add(i, sh.logGB())
		}
	}
}
