package boxlife

import "github.com/kluthen/arch_gm/internal/registry"

// The forces below are a test seam (specification_sim_boxlife_api, spec
// D611): each is a plain assignment that only test files call, held by a
// guard test that fails on any other caller.

// ForceRegionUntil sets the tick the cloud region's outage ends.
func (l *Boxlife) ForceRegionUntil(at int64) { l.regionUntil = at }

// ForceEncrypted marks box i encrypted.
func (l *Boxlife) ForceEncrypted(i int) { l.record(i).encrypted = true }

// ForceReinstall puts a reinstall on box i, from the state before, ending at
// the tick.
func (l *Boxlife) ForceReinstall(i int, before registry.BoxState, end int64) {
	r := l.record(i)
	r.kind, r.before, r.end = RecoveryReinstall, before, end
}
