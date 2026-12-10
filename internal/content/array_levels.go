package content

// @spec-link [[specification_hardware_kind_registries]]
// @spec-link [[rule_array_levels_and_states]]
// @spec-link [[module_content]]

import "github.com/kluthen/arch_gm/internal/registry"

// arrayLevel is an array level (MS v0.4 §6.3, §8.3): the number of disks it
// holds.
type arrayLevel struct{ disks registry.Count }

func (l arrayLevel) Disks() registry.Count { return l.disks }

// arrayLevelEntries are v0.4's array levels, in the order of MS v0.4 §8.3.
func arrayLevelEntries() []registry.Entry[registry.ArrayLevel] {
	const values = "None: it takes no parameter; the array lists its disks."
	entry := func(name string, disks registry.Count, summary, teaches, whenToUse, sees string) registry.Entry[registry.ArrayLevel] {
		return registry.Entry[registry.ArrayLevel]{
			Name: name, Params: registry.NoParams, Impl: arrayLevel{disks},
			Doc: registry.Doc{Summary: summary, Teaches: teaches, WhenToUse: whenToUse, TypicalValues: values, PlayerSees: sees},
		}
	}
	return []registry.Entry[registry.ArrayLevel]{
		entry("single", registry.Count{Min: 1, Max: 1},
			"One disk alone: it tolerates no failure, and a failed disk is a lost array.",
			"Without redundancy, one worn-out disk takes the box down until it is replaced and the system reinstalled.",
			"For a box whose lesson is the cost of no redundancy, or a cheap one that matters little.",
			"The box's one disk, single, and the array lost when it fails."),
		entry("raid1", registry.Count{Min: 2, Max: 4},
			"Mirrored disks, 2 to 4: it tolerates all but one failing; a rebuild reads one disk.",
			"A mirror survives a failure and works on degraded, with no margin left, until the player swaps the disk and rebuilds.",
			"For the usual small server: two mirrored disks.",
			"The box's disks, RAID 1, and the array's state: ok, degraded, rebuilding or lost."),
		entry("raid5", registry.Count{Min: 3, Max: 8},
			"Disks with parity, 3 to 8: it tolerates one failure; a rebuild reads every other disk.",
			"More disks for less money than a mirror, and a riskier rebuild: reading every other disk raises the chance of an unrecoverable read error.",
			"For a box whose lesson is rebuild risk: four or more large disks of URE class 14.",
			"The box's disks, RAID 5, and the array's state: ok, degraded, rebuilding or lost."),
	}
}
