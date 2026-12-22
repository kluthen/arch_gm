package durability

// The restore choices' read methods (MS v0.5.2 §12): what the tests ask of
// the choices, never their fields.
//

import "github.com/kluthen/arch_gm/internal/registry"

// LogKBBetween is the KB of log k shipped between the two ticks.
// @spec-link [[specification_durability_api]]
func (cs *restoreChoices) LogKBBetween(k int, from, to int64) float64 {
	return cs.logKBBetween(&(*cs.ships)[k], from, to)
}

// FindPointInTime is the refusal a point-in-time restore of what, by policy
// id from where, to the tick, meets, nil when none.
// @spec-link [[specification_durability_api]]
func (cs *restoreChoices) FindPointInTime(id, from, what string, at int64) *registry.Refusal {
	req := restoreReq{Policy: id, From: from, At: at}
	return cs.findPointInTime(&req, (*cs.policies)[cs.policies.index(id)].Set(), what)
}
