package traffic

// BoxReads is what the plan says of one box: it holds no state and changes
// none.
// @spec-link [[specification_sim_traffic_box_read]]
type BoxReads struct{ t *Traffic }

// BoxReadsOf gives the plan's reads per box.
func BoxReadsOf(t *Traffic) BoxReads { return BoxReads{t} }

// Resident is box b's resident memory in MB, its base size, whether a class
// reaches the box or not. It is worked out here alone: the flow's input is
// filled from it.
func (r BoxReads) Resident(b int) float64 {
	return float64(r.t.fleet.BoxSpec(b).BaseMemMB)
}
