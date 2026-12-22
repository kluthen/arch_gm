package content

import "github.com/kluthen/arch_gm/internal/registry"

// backup is the action `backup`: it runs a policy now, outside its
// schedule, with all its settings, its target the policy's id. The
// simulation starts the run; what it may run is checked when it is
// submitted.
type backup struct{}

var _ registry.PolicyRun = backup{}

// Available is true: a policy's run bears on no action of the player's on
// a box.
func (backup) Available(bool) bool { return true }

// Apply is never called: backup targets a policy, not a box.
func (backup) Apply(registry.Game, int, registry.Block) {
	panic("content: backup applied to a box")
}

// OnPolicy marks backup as acting on a policy.
func (backup) OnPolicy() {}

// RunsNow marks backup as running its policy now.
// @spec-link [[rule_backup_button]]
func (backup) RunsNow() {}

// @spec-link [[rule_backup_button]]
func backupEntry() registry.Entry[registry.Action] {
	return registry.Entry[registry.Action]{
		Name:   "backup",
		Params: registry.NoParams,
		Impl:   backup{},
		Words:  registry.Words{Default: "Back up now"},
		Doc: registry.Doc{
			Summary: "Run a backup policy now, outside its schedule, with all its settings.",
			Teaches: "A copy taken before a risky change is the one that saves it; a policy is tried by running it " +
				"and reading its report.",
			WhenToUse: "List it in availability.actions, or unlock it, beside set_policy in a scenario about backups.",
			TypicalValues: "Its target is the policy's id; it takes no parameter. A continuous policy has no run, and " +
				"a policy whose run is under way is not run twice.",
			PlayerSees: "A button on each policy; the run's progress and its report, or a backup_failed notice.",
		},
	}
}
