package durability

// The copies' read and force methods (MS v0.5.2 §12): what the tests ask of
// the copies' records and the states they set by hand, never their fields.
// The forces are a test seam (spec D611): each is a plain write that only test
// files call, held by TestNoGameCodeCallsAForce.
//

// CopyRec is a copy as its records keep it; its test state travels with it.
// @spec-link [[specification_durability_api]]
type CopyRec struct {
	Policy, What, Target string
	Point, Chain         int64
	GB                   float64
	LockEnd, Expires     int64
	Usable               bool

	test copyTest
}

func copyRec(c copyState) CopyRec {
	return CopyRec{Policy: c.policy, What: c.what, Target: c.target, Point: c.point, Chain: c.chain, GB: c.gb,
		LockEnd: c.lockEnd, Expires: c.expires, Usable: c.usable, test: c.test}
}

func (r CopyRec) state() copyState {
	return copyState{policy: r.Policy, what: r.What, target: r.Target, point: r.Point, chain: r.Chain, gb: r.GB,
		lockEnd: r.LockEnd, expires: r.Expires, usable: r.Usable, test: r.test}
}

// Prove marks the copy tested and proved.
func (r *CopyRec) Prove() { r.test = copyProved }

// Fail marks the copy tested and failed.
func (r *CopyRec) Fail() { r.test = copyFailed }

// Recs are the copies' records, in the order they were made.
// @spec-link [[specification_durability_api]]
func (cs *copies) Recs() []CopyRec {
	out := make([]CopyRec, len(*cs.list))
	for k, c := range *cs.list {
		out[k] = copyRec(c)
	}
	return out
}

// Count is the number of copies kept.
func (cs *copies) Count() int { return len(*cs.list) }

// ForceSet replaces the copies by these.
// @spec-link [[specification_durability_api]]
func (cs *copies) ForceSet(recs ...CopyRec) {
	*cs.list = nil
	for _, r := range recs {
		*cs.list = append(*cs.list, r.state())
	}
}

// ForceEdit has edit change copy k's record.
func (cs *copies) ForceEdit(k int, edit func(*CopyRec)) {
	r := copyRec((*cs.list)[k])
	edit(&r)
	(*cs.list)[k] = r.state()
}

// ForceAppend appends a copy, a copy of copy k's record that edit changes.
func (cs *copies) ForceAppend(k int, edit func(*CopyRec)) {
	r := copyRec((*cs.list)[k])
	edit(&r)
	*cs.list = append(*cs.list, r.state())
}

// Last is the record of the copy made last.
func (cs *copies) Last() CopyRec { return copyRec((*cs.list)[len(*cs.list)-1]) }
