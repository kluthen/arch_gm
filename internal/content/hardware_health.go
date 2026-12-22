package content

import (
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/registry"
)

// hardwareHealth is the sensor `hardware_health` (MS v0.4 §12): the RAID
// controller's and the UPS's own alerts, on the sites a scenario grants it.
type hardwareHealth struct{}

// hardwareCodes are each observable's states, in words, by their code.
var hardwareCodes = map[string][]string{
	"status": {"working", "failed"},
	"array":  {"ok", "degraded", "rebuilding", "lost"},
	"power":  {"on", "battery", "off"},
}

// Observables: none on a box.
func (hardwareHealth) Observables() []string { return nil }

// Sample: no box reading.
func (hardwareHealth) Sample(registry.BoxMinute) []registry.Reading { return nil }

// HardwareObservables: each part's status, each site box's array, each
// site's power.
// @spec-link [[rule_hardware_health_sensor]]
// @spec-link [[rule_observables_granted_by_sensors]]
func (hardwareHealth) HardwareObservables() []registry.HardwareObservable {
	return []registry.HardwareObservable{
		{On: registry.TargetPart, Name: "status"},
		{On: registry.TargetBox, Name: "array"},
		{On: registry.TargetSite, Name: "power"},
	}
}

// Read is the state's code: status 0 working, 1 failed; array 0 ok,
// 1 degraded, 2 rebuilding, 3 lost; power 0 on, 1 on battery, 2 off.
// @spec-link [[rule_hardware_health_sensor]]
func (hardwareHealth) Read(name, state string) registry.Reading {
	k := slices.Index(hardwareCodes[name], state)
	if k < 0 {
		panic(fmt.Sprintf("content: hardware_health has no code for %s %q", name, state))
	}
	return registry.Reading{Value: int64(k), Data: true}
}

// @spec-link [[rule_hardware_health_sensor]]
// @spec-link [[module_content]]
func hardwareHealthEntry() registry.Entry[registry.Sensor] {
	return registry.Entry[registry.Sensor]{
		Name:   "hardware_health",
		Params: registry.NoParams,
		Impl:   hardwareHealth{},
		Doc: registry.Doc{
			Summary: "The RAID controller's and the UPS's own alerts: each part's status, each site box's array " +
				"and each site's power, on the sites whose sensors name it.",
			Teaches: "Nobody hears a disk fail unless something watches it: without the sensor, the first " +
				"failure of a mirror is silent, and the second is the outage.",
			WhenToUse: "Grant it site by site with the site's sensors trait, sensors: [hardware_health], when the " +
				"lesson is what monitoring the hardware buys; leave a site without it to teach that an unwatched " +
				"array fails in silence. It covers the scenario's own parts: a part installed in play has no " +
				"<part>.status.",
			TypicalValues: "None: it takes no parameter.",
			PlayerSees: "<part>.status (0 working, 1 failed), <box>.array (0 ok, 1 degraded, 2 rebuilding, " +
				"3 lost) and <site>.power (0 on, 1 on battery, 2 off), as they are now, or no data while the " +
				"player cannot reach the site; alert rules may watch them and their no data.",
		},
	}
}
