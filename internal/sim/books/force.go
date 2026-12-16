package books

// ForceNextBilling sets the tick of the next billing. A test seam
// (specification_sim_boxes_state_route, spec D611): a plain assignment that
// only test files call; a guard test fails on any other caller.
func (b *Books) ForceNextBilling(at int64) { b.nextBilling = at }
