package durability

// The stored totals' holders (MS v0.5.2 §8, §7.4): what each box keeps
// beside its own data is the disks' sum of what its holders say they keep
// there, asked in the fixed order copies, transfers, tests, logs, each
// adding into the same total.
//

import "github.com/kluthen/arch_gm/internal/sim/disks"

// holders are the stored totals' holders in their fixed order: the copies,
// the transfers, the restore tests (the restores) and the continuous
// policies' logs, each the type itself; the disks they are asked for.
// @spec-link [[specification_sim_disk_holder]]
type holders struct {
	disk                           *disks.Disks
	copies, transfers, tests, logs disks.Holder
}

// ask has the disks recompute the stored totals from the holders, in their
// fixed order, whenever one of them changes (MS v0.5 §11.3, §14.1).
// @spec-link [[specification_sim_disk_holder]]
func (h *holders) ask() {
	disks.AskHolders(h.disk, h.copies, h.transfers, h.tests, h.logs)
}
