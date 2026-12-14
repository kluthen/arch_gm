package content

// @spec-link [[rule_set_policy_action]]
// @spec-link [[specification_scenario_policies]]

import "github.com/kluthen/arch_gm/internal/registry"

// The set_policy flags: a creation's, a delete's (MS v0.5 §21.3).
const (
	paramCreate = "create"
	paramDelete = "delete"
)

// setPolicy is the action `set_policy`: it creates, changes or deletes a
// backup policy, its target the policy's id. The simulation applies it
// from its parameters; what they may be is checked when it is submitted.
type setPolicy struct{}

var _ registry.PolicyAction = setPolicy{}

// Available is true: a policy's settings are the player's own, and no
// action of theirs on a box bears on them.
func (setPolicy) Available(bool) bool { return true }

// Apply is never called: set_policy targets a policy, not a box.
func (setPolicy) Apply(registry.Game, int, registry.Block) {
	panic("content: set_policy applied to a box")
}

// OnPolicy marks set_policy as acting on a policy.
func (setPolicy) OnPolicy() {}

// setPolicyParams are a policy's settings, each optional here since a
// delete sends none, then the create and delete flags.
func setPolicyParams() registry.Spec {
	var out registry.Spec
	for _, p := range registry.PolicyFields() {
		p.Required = false
		out = append(out, p)
	}
	return append(out,
		registry.Param{Name: paramCreate, Type: registry.Boolean,
			Doc: "true for a new policy: refused policy_exists when the id has one, too_many_policies past 16."},
		registry.Param{Name: paramDelete, Type: registry.Boolean,
			Doc: "true, alone, deletes the policy: its runs stop, its copies are kept to their retention and any lock."})
}

func setPolicyEntry() registry.Entry[registry.Action] {
	return registry.Entry[registry.Action]{
		Name:   "set_policy",
		Params: setPolicyParams(),
		Impl:   setPolicy{},
		Words:  registry.Words{Default: "Set backup policy"},
		Doc: registry.Doc{
			Summary: "Create, change or delete a backup policy: what is copied, when, where, and for how long.",
			Teaches: "Protection is a policy, not a button: it costs space, money and load, shown in its estimate " +
				"before it is saved, and it protects only what it names, as often as it runs.",
			WhenToUse: "List it in availability.actions, or unlock it, in a scenario about backups: with data to lose " +
				"and somewhere to keep copies (object storage, another database, removable disks).",
			TypicalValues: "Its target is the policy's id. A creation sends create: true and the settings; a change the " +
				"settings, replacing them whole; a delete only delete: true.",
			PlayerSees: "The policy editor with its estimate; a refusal under the setting it names, policy_exists and " +
				"too_many_policies under the name.",
		},
	}
}
