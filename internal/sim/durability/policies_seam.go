package durability

// The policies' read and force methods (MS v0.5.2 §12): what the tests ask
// of the policies' records and the states they set by hand, never their
// fields. The forces are a test seam (spec D611): each is a plain write that
// only test files call, held by TestNoGameCodeCallsAForce.
//

import "github.com/kluthen/arch_gm/internal/registry"

// PolicyRec is a policy as its records keep it: its id and its settings; its
// time saved and its run reports travel with it unread.
// @spec-link [[specification_durability_api]]
type PolicyRec struct {
	ID  string
	Set registry.PolicySettings

	savedAt int64
	reports []runReport
}

func policyRec(p policyState) PolicyRec {
	return PolicyRec{ID: p.id, Set: p.set, savedAt: p.savedAt, reports: p.reports}
}

func (r PolicyRec) state() policyState {
	return policyState{id: r.ID, set: r.Set, savedAt: r.savedAt, reports: r.reports}
}

// Index is the index of the policy with that id, −1 for none.
func (ps *policies) Index(id string) int { return ps.list.index(id) }

// Recs are the policies' records, in creation order.
// @spec-link [[specification_durability_api]]
func (ps *policies) Recs() []PolicyRec {
	out := make([]PolicyRec, len(*ps.list))
	for k, p := range *ps.list {
		out[k] = policyRec(p)
	}
	return out
}

// ForceEdit has edit change policy k's record.
// @spec-link [[specification_durability_api]]
func (ps *policies) ForceEdit(k int, edit func(*PolicyRec)) {
	r := policyRec((*ps.list)[k])
	edit(&r)
	(*ps.list)[k] = r.state()
}

// ForceAppend appends a policy of policy k's settings, with no report, that
// edit changes.
func (ps *policies) ForceAppend(k int, edit func(*PolicyRec)) {
	r := PolicyRec{ID: (*ps.list)[k].id, Set: (*ps.list)[k].set}
	edit(&r)
	*ps.list = append(*ps.list, r.state())
}

// ForceReportsSkipped has policy id report n runs skipped.
func (ps *policies) ForceReportsSkipped(id string, n int) {
	for range n {
		ps.list.report(id, runReport{outcome: runSkipped})
	}
}
