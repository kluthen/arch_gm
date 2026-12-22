package flow

// @spec-link [[req_flow_model]]

// ErlangCWait returns the mean wait in queue of an M/M/c queue (MS §7.2):
// c servers, an offered load of a erlangs (0 ≤ a < c) and a service time
// of d seconds. The probability of waiting comes from the Erlang B
// recursion, so no factorial and no power is formed:
//
//	B = 1;  for j = 1 … c:  B = a·B / (j + a·B)
//	C = c·B / (c − a·(1 − B))
//	W = C · d / (c − a)
//
// The caller clamps a below c (utilisation at most 0.99).
// @spec-link [[api_flow_step]]
func ErlangCWait(c int, a, d float64) float64 {
	b := 1.0
	for j := 1; j <= c; j++ {
		ab := a * b
		b = ab / (float64(j) + ab)
	}
	cf := float64(c)
	prob := cf * b / (cf - a*(1-b))
	return prob * d / (cf - a)
}
