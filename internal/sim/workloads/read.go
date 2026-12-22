package workloads

// The read methods of the workloads: what the tests and every other reader
// ask of them, never their fields.
//

import "github.com/kluthen/arch_gm/internal/sim/traffic"

// ID is the workload's id.
func (w *Workload) ID() string { return w.id }

// Tree is the workload's call tree's handle in the flow's plan.
// @spec-link [[specification_sim_workloads_api]]
func (w *Workload) Tree() traffic.Handle { return w.tree }

// Arrived is the current minute's sum of the workload's arrivals.
// @spec-link [[specification_sim_workloads_api]]
func (w *Workload) Arrived() float64 { return w.arr }

// Lost is the third party's events lost.
// @spec-link [[specification_sim_workloads_api]]
func (p *ThirdParty) Lost() float64 { return p.lost }

// ID is the third party's id.
func (p *ThirdParty) ID() string { return p.id }
