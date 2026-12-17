package sim

// The stored totals' holders (MS v0.5.2 §8, §7.4): what each box keeps
// beside its own data is the disks' sum of what its holders say they keep
// there, asked in the fixed order copies, transfers, tests, logs, each
// adding into the same total.
//
// @spec-link [[specification_sim_disk_holder]]

import "github.com/kluthen/arch_gm/internal/sim/disks"

// holders are the stored totals' holders in their fixed order: the copies,
// the transfers, the restore tests and the continuous policies' logs, each
// the type itself; the disks they are asked for.
type holders struct {
	disk                           *disks.Disks
	copies, transfers, tests, logs disks.Holder
}

// ask has the disks recompute the stored totals from the holders, in their
// fixed order, whenever one of them changes (MS v0.5 §11.3, §14.1).
func (h *holders) ask() {
	disks.AskHolders(h.disk, h.copies, h.transfers, h.tests, h.logs)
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
