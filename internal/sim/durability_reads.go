package sim

// Durability's exported reads (MS v0.5.2 §10.3): the reads the view, the
// session, the availability and the validator make of the backups, each a
// one-line delegation to the type that answers it, on the coordinator until
// durability is a package of its own.
//
// @spec-link [[specification_sim_durability_receivers]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// RunReports are policy id's last runs' reports, oldest first.
func (g *Game) RunReports(id string) []RunReport { return g.front.policies.reports(id) }

// Policies are the game's policies, in creation order.
func (g *Game) Policies() []PolicyInfo { return g.front.policies.infos(g.revealedBroken) }

// CheckPolicyAction checks a policy action of that kind on the policy id
// with the checked parameters b, given the names the player sent; it gives
// the refusal, or nil.
func (g *Game) CheckPolicyAction(kind, id string, b registry.Block, given []string) *PolicyRefusal {
	return g.front.policies.checkAction(kind, id, b, given)
}

// CheckBackup checks a backup of the policy id (MS v0.5 §14.4); it gives
// the refusal, or nil.
func (g *Game) CheckBackup(id string) *PolicyRefusal { return g.front.policies.checkBackup(id) }

// Copies are the game's copies, in the order they were made.
func (g *Game) Copies() []CopyInfo { return g.front.copies.infos() }

// Estimate is the estimate of a policy with these checked settings, saved
// under id: from the game as it is now.
func (g *Game) Estimate(id string, set registry.PolicySettings) Estimate {
	return g.front.estimates.estimate(id, set)
}

// Runs are the runs in progress, in the order their transfers are visited.
func (g *Game) Runs() []RunInfo { return g.front.transfers.runs() }

// Disks are the game's removable disks, in the part list's order.
func (g *Game) Disks() []DiskInfo { return g.front.media.infos() }

// Window is continuous policy id's restorable window (MS v0.5 §14.2); ok
// false while there is none.
func (g *Game) Window(id string) (from, to time.Time, ok bool) { return g.front.shipping.window(id) }
