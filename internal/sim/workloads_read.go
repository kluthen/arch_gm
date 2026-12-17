// @spec-link [[specification_sim_workloads_api]]
package sim

// The read methods of the workloads: what the tests and, once workloads is
// its own package, every other reader ask of them, never their fields.

// ID is the workload's id.
func (w *workload) ID() string { return w.id }

// Tree is the workload's call tree's handle in the flow's plan.
func (w *workload) Tree() handle { return w.tree }

// Arrived is the current minute's sum of the workload's arrivals.
func (w *workload) Arrived() float64 { return w.arr }

// Lost is the third party's events lost.
func (p *thirdParty) Lost() float64 { return p.lost }
