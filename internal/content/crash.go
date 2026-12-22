package content

// @spec-link [[api_entry_state_access]]

import "github.com/kluthen/arch_gm/internal/registry"

// The crash's parameters (MS §11.4). The scenario loader keys its stage 3
// check, recover_after with auto only, on these names.
const (
	paramRecovery     = "recovery"
	paramRecoverAfter = "recover_after"
	recoveryAuto      = "auto"
	recoveryManual    = "manual"
	expectFelt        = "felt"
	expectUnnoticed   = "unnoticed"
)

// crash is the event kind `crash` (MS §11.4): the box stops.
type crash struct{}

// Target is a box: the crash stops it.
// @spec-link [[api_registry_entry_interfaces]]
// @spec-link [[rule_event_target_and_expect_by_kind]]
// @spec-link [[specification_event_target_kind]]
func (crash) Target() registry.TargetKind { return registry.TargetBox }

// Expects are felt and unnoticed: whether customers are meant to feel it.
// @spec-link [[rule_event_declares_felt_or_unnoticed]]
// @spec-link [[api_registry_entry_interfaces]]
// @spec-link [[rule_event_target_and_expect_by_kind]]
// @spec-link [[specification_event_target_kind]]
func (crash) Expects() []string { return []string{expectFelt, expectUnnoticed} }

// Fire puts an up box down from the current tick, back up recover_after
// later with auto recovery and never by itself with manual. A box that is
// not up is left as it is: the crash fired without effect.
// @spec-link [[rule_crash_event]]
// @spec-link [[api_registry_entry_interfaces]]
func (crash) Fire(g registry.Game, box int, p registry.Block) bool {
	if g.BoxState(box) != registry.BoxUp {
		return false
	}
	c := registry.BoxChange{To: registry.BoxDown}
	if value(p, paramRecovery, registry.Enum).Text == recoveryAuto {
		c.For = value(p, paramRecoverAfter, registry.Duration).Duration
	}
	g.Change(box, c)
	return true
}

func crashEntry() registry.Entry[registry.EventKind] {
	return registry.Entry[registry.EventKind]{
		Name: "crash",
		Params: registry.Spec{
			{Name: paramRecovery, Type: registry.Enum, Values: []string{recoveryAuto, recoveryManual}, Required: true,
				Doc: "auto: the provider or a watchdog brings the box back; manual: it stays down until the player restarts or resizes it."},
			{Name: paramRecoverAfter, Type: registry.Duration, Unit: "s", Min: "1m", Max: "7d",
				Doc: "With auto recovery, and only then (required): how long after the crash the box is back up."},
		},
		Impl: crash{},
		Doc: registry.Doc{
			Summary: "The box stops: from the event's tick it is down and serves nothing, until it recovers or the player brings it back.",
			Teaches: "Crashes happen, and only perceived failures count: a crash at night may go unnoticed, " +
				"the same crash in business hours is felt. Some fix themselves, some need the player, " +
				"who learns of a crash only through the metrics going blank and the alert rules they set.",
			WhenToUse: "To show a failure and what it costs. Declare expect: felt for one meant to be noticed, " +
				"unnoticed for one meant to pass; target a box that is up at the event's tick, or it fires without effect.",
			TypicalValues: "A night crash with recovery auto and recover_after 25m, expect unnoticed; a business-hours " +
				"crash with recovery manual, in a window of a few hours, expect felt.",
			PlayerSees: "Nothing announces it: the box's cpu and mem show no data from the first full minute it is down, " +
				"customers start to leave, and an alert rule on no data fires.",
		},
	}
}
