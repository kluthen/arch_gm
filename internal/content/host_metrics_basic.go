package content

import (
	"math"

	"github.com/kluthen/arch_gm/internal/registry"
)

// hostMetricsBasic is the sensor `host_metrics_basic` (MS §11.5): the basic
// host metrics a hosting provider shows, on every box.
type hostMetricsBasic struct{}

// Observables: cpu and mem.
func (hostMetricsBasic) Observables() []string { return []string{"cpu", "mem"} }

// Sample gives cpu, the mean busy share over the minute's ticks the box was
// up, and mem, the mean memory ÷ RAM over the same ticks, each as an
// integer percent rounded half up, mem capped at 100; no data for both when
// the box was up for none of the minute's ticks.
// @spec-link [[rule_host_metrics_basic_sensor]]
// @spec-link [[rule_absent_data_is_data]]
func (hostMetricsBasic) Sample(m registry.BoxMinute) []registry.Reading {
	if m.Up <= 0 {
		return []registry.Reading{{}, {}}
	}
	up := float64(m.Up)
	return []registry.Reading{
		{Value: percent(m.BusySum / up), Data: true},
		{Value: min(percent(m.MemShareSum/up), 100), Data: true},
	}
}

// percent is a share as an integer percent, rounded half up.
// @spec-link [[rule_host_metrics_basic_sensor]]
func percent(share float64) int64 {
	return int64(math.Floor(share*100 + 0.5))
}

// @spec-link [[module_content]]
func hostMetricsBasicEntry() registry.Entry[registry.Sensor] {
	return registry.Entry[registry.Sensor]{
		Name:   "host_metrics_basic",
		Params: registry.NoParams,
		Impl:   hostMetricsBasic{},
		Doc: registry.Doc{
			Summary: "The basic host metrics a hosting provider shows: each minute, the box's cpu and mem as integer percents, and its <box>.disk gauge " +
				"(the share of a data-holding box's capacity in use).",
			Teaches: "Metrics show load, not customers' experience, and they fail with the box they watch: " +
				"a box that stopped shows no data, and an alert rule on no data is how a crash is noticed.",
			WhenToUse:     "On every box, free and not removable; a scenario does not name it.",
			TypicalValues: "None: it takes no parameter. History is kept for 14 days.",
			PlayerSees: "cpu (the mean busy share over the minute's ticks the box was up) and mem (the mean memory " +
				"over RAM, capped at 100) each minute, or no data for a minute the box was never up. <box>.disk is the share of a data-holding box's capacity " +
				"in use, a whole percent rounded half up, at most 100, or no data when the box is down or unreachable; " +
				"it is shown on a database that declares data, on a NAS, and on every database when a backup can run; " +
				"cloud object storage has none.",
		},
	}
}
