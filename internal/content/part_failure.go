package content

// @spec-link [[api_hardware_game_surface]]

import "github.com/kluthen/arch_gm/internal/registry"

// partFailure is the event kind part_failure (MS v0.4 §8.2): its part fails
// at its timing, through the same path as a drawn failure.
type partFailure struct{}

// @spec-link [[rule_part_failure_event]]
// @spec-link [[rule_event_target_and_expect_by_kind]]
func (partFailure) Target() registry.TargetKind { return registry.TargetPart }

// @spec-link [[rule_event_target_and_expect_by_kind]]
// @spec-link [[rule_event_declares_felt_or_unnoticed]]
func (partFailure) Expects() []string { return []string{expectFelt, expectUnnoticed} }

// Fire fails the part; a part already failed is left as it is, without
// effect.
// @spec-link [[rule_part_failure_event]]
func (partFailure) Fire(g registry.Game, part int, _ registry.Block) bool {
	return g.FailPart(part)
}

func partFailureEntry() registry.Entry[registry.EventKind] {
	return registry.Entry[registry.EventKind]{
		Name:   "part_failure",
		Params: registry.NoParams,
		Impl:   partFailure{},
		Doc: registry.Doc{
			Summary: "A part fails at the event's tick: a disk, a power supply, a switch, an internet line or a UPS, " +
				"with what failing does for its kind. A part already failed is unaffected, and the event fires without effect.",
			Teaches: "Hardware fails, and what it costs depends on what covers for it: a mirrored disk failing is " +
				"felt by nobody, a box's only power supply failing takes the box down.",
			WhenToUse: "To make a hardware lesson land at a chosen moment on a chosen part, on top of the parts' own " +
				"drawn failures, which continue. Declare expect: felt for a failure meant to be noticed, unnoticed " +
				"for one something covers for.",
			TypicalValues: "One disk of a RAID 1 in the second week, expect unnoticed; the only power supply of the " +
				"app server in business hours, expect felt.",
			PlayerSees: "Nothing announces it: the player learns of it through what they watch, a box going down " +
				"or a site going quiet, and what they find when someone looks.",
		},
	}
}
