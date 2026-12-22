package durability

// The estimates' read methods (MS v0.5.2 §12): what the tests ask of the
// estimates, never their fields.
//

// LineMBs is the rate in MB/s of the line between boxes a and b.
// @spec-link [[specification_durability_api]]
func (es *estimates) LineMBs(a, b int) float64 { return es.lineMBs(a, b) }
