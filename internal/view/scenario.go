package view

// @spec-link [[rule_scenarios_listing]]

import "github.com/kluthen/arch_gm/internal/scenario"

// ObjectiveSpec is one objective of a scenario as a player may know it
// before any game: the state document's objective without its status.
type ObjectiveSpec struct {
	Index  int            `json:"index"`
	Kind   string         `json:"kind"`
	Params map[string]any `json:"params"`
}

// ScenarioObjectives are scenario sc's objectives in file order, indexed
// from 0, their parameters written as the state document writes them.
func ScenarioObjectives(sc *scenario.Scenario) []ObjectiveSpec {
	out := make([]ObjectiveSpec, 0, len(sc.Objectives))
	for i, o := range sc.Objectives {
		out = append(out, ObjectiveSpec{Index: i, Kind: o.Kind, Params: params(o.Params)})
	}
	return out
}
