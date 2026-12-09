// Package flow is the flow model of MS §7: one tick of requests, as rates,
// through the boxes the journeys' call classes share (v0.3 MS §6.3). It
// knows nothing of box states, customers or money: the simulation maps those
// onto its inputs, keeps each box's backlog between ticks and acts on the
// out-of-memory signal.
package flow

// @spec-link [[api_flow_step]]
// @spec-link [[req_flow_model]]
// @spec-link [[rule_one_queue_per_box]]
// @spec-link [[rule_flow_reduces_to_single_class]]
// @spec-link [[rule_down_box_fails_every_request]]
// @spec-link [[rule_saturation_builds_backlog_then_rejects]]
// @spec-link [[rule_request_holds_upstream_box]]
// @spec-link [[rule_out_of_memory_kill]]

import (
	"fmt"
	"math"

	"github.com/kluthen/arch_gm/internal/detmath"
)

// Layer is the layer name a non-finite output's error carries (MS §6.5).
const Layer = "flow"

// maxUtilisation clamps the offered load given to Erlang C, so the wait
// stays finite; above it the backlog carries the overload (MS §7.2).
const maxUtilisation = 0.99

// Box is what the flow needs of one box. Sizes and memory are in MB; the
// backlog and the maximum queue in calls.
type Box struct {
	Serves         bool    // up; down, restarting and resizing are all false
	VCPUs          int     // c_b
	RAM            float64 // RAM_b
	BaseMem        float64 // base_mem_b, the memory at idle
	MemPerInFlight float64 // mem_per_inflight_b
	MaxQueue       float64 // Qmax_b
	Backlog        float64 // Q_b carried from the previous tick, in [0, MaxQueue]
}

// Class is a call class (v0.3 MS §6.3): one step of a journey's path as its
// box sees it. It runs on the input's box at index Box, Calls times per
// request, using CPU seconds of CPU per call.
type Class struct {
	Box   int     // the box's index in Input.Boxes
	CPU   float64 // D_c, in seconds; > 0
	Calls float64 // calls per request; 1 for the first step
}

// Journey is one journey's traffic for the tick and its path of call
// classes. Along a path the boxes' indices increase, so every box is
// computed after the boxes that feed it, and a box appears once on a path.
type Journey struct {
	Arrivals float64 // λ_1, requests per second at the first step
	ApdexT   float64 // T, in seconds; > 0
	Timeout  float64 // τ_to, the client timeout in seconds; > 0
	Path     []Class
}

// Input is one tick's call-class input to the flow: the boxes, each one
// FIFO queue carrying at least one class, and the journeys whose classes
// they carry.
type Input struct {
	Tick     int64   // for error reports
	Activity float64 // A(t), for the minute integrals only
	Boxes    []Box
	Journeys []Journey
}

// BoxOutput is one tick's result at the step of the same index of a
// journey's path. Arrivals, Admitted, Response and Hold are the step's call
// class's own; the other fields are its box's, the same for every class the
// box carries. With a single class at the box the two coincide (v0.1).
type BoxOutput struct {
	Serves      bool
	Arrivals    float64 // λ_c, calls per second of the class offered to the box
	Admitted    float64 // λadm_c, the class's calls per second admitted
	Backlog     float64 // Q_b after the tick, to carry to the next
	Utilisation float64 // ρ = Λ_b / μ, unclamped; 0 when the box does not serve
	Response    float64 // R_c = W_b + D_c, seconds
	Busy        float64 // busy_b, in [0, 1]
	Hold        float64 // hold_c: R_c plus the time of the calls it makes downstream
	InFlight    float64 // L_b = Σ_c λadm_c · hold_c (Little's law)
	Mem         float64 // mem_b, MB
	RAM         float64 // RAM_b, MB, copied for the minute integrals
	OOM         bool    // the box serves and Mem > RAM: the out-of-memory killer
}

// Output is one journey's result for the tick; Boxes holds one entry per
// step of its path.
type Output struct {
	Tick     int64
	Arrivals float64 // λ_1
	Activity float64 // A(t)
	// Exposure is λ_1 > 0. Without it Apdex and ErrorRate are undefined,
	// left at 0 and not to be used.
	Exposure  bool
	PAdmit    float64 // the admitted share, in [0, 1]
	RTot      float64 // the mean response time, seconds
	Apdex     float64 // X, in [0, 1]
	ErrorRate float64 // err, in [0, 1]: rejections and timeouts
	Boxes     []BoxOutput
}

// Run computes one tick of the flow (MS §7.2, v0.3 MS §6.3) into out, one
// Output per journey of the input, whose Boxes slices it reuses when large
// enough. Each box is one queue: its classes' arrivals summed, served at
// their arrival-weighted mean CPU per call, the same queueing wait for every
// class. A box carrying a single class takes that class's CPU per call and
// computes every expression as v0.1 did, bit for bit.
//
// Run changes nothing in the input: the caller carries each box's new
// backlog to the next tick and acts on the OOM signals. An invalid input, or
// a NaN or an infinity in an output, is an error; a non-finite output's
// error is a *detmath.NonFiniteError.
func Run(in *Input, out []Output) error {
	if err := checkInput(in); err != nil {
		return err
	}
	if len(out) != len(in.Journeys) {
		return fmt.Errorf("flow: tick %d: %d outputs for %d journeys", in.Tick, len(out), len(in.Journeys))
	}
	for j := range in.Journeys {
		n := len(in.Journeys[j].Path)
		o := &out[j]
		if cap(o.Boxes) < n {
			o.Boxes = make([]BoxOutput, n)
		}
		o.Boxes = o.Boxes[:n]
		o.PAdmit = 1
	}

	// Forward, box by box in index order: the classes' arrivals, then the
	// box's one queue on their totals, then each class's share of it.
	for b := range in.Boxes {
		box := &in.Boxes[b]
		var lambda, work, cpuSum float64 // Λ_b, Σ λ_c · D_c, Σ D_c
		n := 0
		var only *Class
		eachClass(in, b, func(j, k int, cl *Class) {
			l := in.Journeys[j].Arrivals
			if k > 0 {
				l = out[j].Boxes[k-1].Admitted * cl.Calls
			}
			out[j].Boxes[k] = BoxOutput{Serves: box.Serves, Arrivals: l, RAM: box.RAM}
			lambda += l
			work += l * cl.CPU
			cpuSum += cl.CPU
			n++
			only = cl
		})
		if !box.Serves {
			// Every request through it fails (e_b = 1); it holds no backlog.
			eachClass(in, b, func(j, _ int, _ *Class) { out[j].PAdmit = 0 })
			continue
		}
		var d float64 // D̄_b
		switch {
		case n == 1:
			d = only.CPU // taken, not divided: the single-class reduction
		case lambda > 0:
			d = work / lambda
		default:
			d = cpuSum / float64(n)
		}
		c := float64(box.VCPUs)
		mu := c / d
		q := max(0, box.Backlog+lambda-mu)
		// rej ≤ Λ_b holds exactly; the min keeps it so under rounding at
		// extreme magnitudes, so e_b stays within [0, 1].
		rej := min(max(0, q-box.MaxQueue), lambda)
		q = min(q, box.MaxQueue)
		e := 0.0
		if lambda > 0 {
			e = rej / lambda
		}
		adm := lambda - rej
		rho := lambda / mu
		a := min(rho, maxUtilisation) * c
		wait := q/mu + ErlangCWait(box.VCPUs, a, d) // W_b, the same for every class
		busy := 1.0
		if q == 0 {
			busy = min(1, adm*d/c)
		}
		eachClass(in, b, func(j, k int, cl *Class) {
			co := &out[j].Boxes[k]
			if n == 1 {
				co.Admitted = adm
			} else {
				co.Admitted = co.Arrivals * (1 - e)
			}
			co.Backlog = q
			co.Utilisation = rho
			co.Response = wait + cl.CPU
			co.Busy = busy
			out[j].PAdmit *= 1 - e
		})
	}

	// Backward along each path: holding times.
	for j := range in.Journeys {
		path := in.Journeys[j].Path
		o := &out[j]
		hold := 0.0
		for k := len(path) - 1; k >= 0; k-- {
			co := &o.Boxes[k]
			if k == len(path)-1 {
				hold = co.Response
			} else {
				hold = co.Response + path[k+1].Calls*hold
			}
			co.Hold = hold
		}
		o.RTot = hold
	}

	// Box by box: in-flight requests and memory.
	for b := range in.Boxes {
		box := &in.Boxes[b]
		l := 0.0
		eachClass(in, b, func(j, k int, _ *Class) {
			co := &out[j].Boxes[k]
			l += co.Admitted * co.Hold
		})
		mem := box.BaseMem + l*box.MemPerInFlight
		oom := box.Serves && mem > box.RAM
		eachClass(in, b, func(j, k int, _ *Class) {
			co := &out[j].Boxes[k]
			co.InFlight = l
			co.Mem = mem
			co.OOM = oom
		})
	}

	for j := range in.Journeys {
		jn := &in.Journeys[j]
		o := &out[j]
		o.Tick = in.Tick
		o.Arrivals = jn.Arrivals
		o.Activity = in.Activity
		o.Exposure = jn.Arrivals > 0
		o.Apdex, o.ErrorRate = apdexAndErrorRate(o.Exposure, o.PAdmit, o.RTot, jn.ApdexT, jn.Timeout, detmath.Exp)
		prefix := ""
		if len(in.Journeys) > 1 {
			prefix = fmt.Sprintf("journey %d ", j+1)
		}
		if err := checkOutput(o, prefix); err != nil {
			return err
		}
	}
	return nil
}

// eachClass calls f on every class box b carries, journey by journey, in
// path order: the classes' order is fixed, so every sum over them is.
func eachClass(in *Input, b int, f func(j, k int, cl *Class)) {
	for j := range in.Journeys {
		path := in.Journeys[j].Path
		for k := range path {
			if path[k].Box == b {
				f(j, k, &path[k])
			}
		}
	}
}

// apdexAndErrorRate returns the tick's Apdex and error rate, the response
// time treated as exponential with mean rTot. Without exposure both are
// undefined (0 here); when no request gets through, the Apdex is 0 and the
// error rate 1, and exp is not called. exp is detmath.Exp; a test passes
// another to count its calls.
func apdexAndErrorRate(exposure bool, pAdmit, rTot, t, timeout float64, exp func(float64) float64) (x, errRate float64) {
	switch {
	case !exposure:
		return 0, 0
	case pAdmit == 0:
		return 0, 1
	}
	x = pAdmit * (1 - 0.5*exp(-t/rTot) - 0.5*exp(-4*t/rTot))
	errRate = 1 - pAdmit*(1-exp(-timeout/rTot))
	return x, errRate
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// finiteNonNegative reports v ≥ 0 and finite (false for a NaN).
func finiteNonNegative(v float64) bool {
	return v >= 0 && !math.IsInf(v, 1)
}

func finitePositive(v float64) bool {
	return v > 0 && !math.IsInf(v, 1)
}

func checkInput(in *Input) error {
	bad := func(format string, args ...any) error {
		return fmt.Errorf("flow: tick %d: %s", in.Tick, fmt.Sprintf(format, args...))
	}
	switch {
	case len(in.Boxes) == 0:
		return bad("no box")
	case len(in.Journeys) == 0:
		return bad("no journey")
	case !finiteNonNegative(in.Activity):
		return bad("activity %v: must be finite and non-negative", in.Activity)
	}
	for i := range in.Boxes {
		b := &in.Boxes[i]
		box := i + 1
		switch {
		case b.VCPUs < 1:
			return bad("box %d: %d vCPUs: must be at least 1", box, b.VCPUs)
		case !finitePositive(b.RAM):
			return bad("box %d: RAM %v: must be finite and positive", box, b.RAM)
		case !finiteNonNegative(b.BaseMem):
			return bad("box %d: memory at idle %v: must be finite and non-negative", box, b.BaseMem)
		case !finiteNonNegative(b.MemPerInFlight):
			return bad("box %d: memory per in-flight request %v: must be finite and non-negative", box, b.MemPerInFlight)
		case !finiteNonNegative(b.MaxQueue):
			return bad("box %d: maximum queue %v: must be finite and non-negative", box, b.MaxQueue)
		case !finiteNonNegative(b.Backlog) || b.Backlog > b.MaxQueue:
			return bad("box %d: backlog %v: must be within [0, %v]", box, b.Backlog, b.MaxQueue)
		}
	}
	for j := range in.Journeys {
		jn := &in.Journeys[j]
		journey := j + 1
		switch {
		case !finiteNonNegative(jn.Arrivals):
			return bad("journey %d: arrivals %v: must be finite and non-negative", journey, jn.Arrivals)
		case !finitePositive(jn.ApdexT):
			return bad("journey %d: Apdex threshold %v: must be finite and positive", journey, jn.ApdexT)
		case !finitePositive(jn.Timeout):
			return bad("journey %d: timeout %v: must be finite and positive", journey, jn.Timeout)
		case len(jn.Path) == 0:
			return bad("journey %d: empty path", journey)
		}
		for k := range jn.Path {
			cl := &jn.Path[k]
			step := k + 1
			switch {
			case cl.Box < 0 || cl.Box >= len(in.Boxes):
				return bad("journey %d step %d: box index %d: no such box", journey, step, cl.Box)
			case k > 0 && cl.Box <= jn.Path[k-1].Box:
				return bad("journey %d step %d: box index %d: a path's boxes come in increasing index order", journey, step, cl.Box)
			case !finitePositive(cl.CPU):
				return bad("journey %d step %d: CPU per call %v: must be finite and positive", journey, step, cl.CPU)
			case k == 0 && cl.Calls != 1:
				return bad("journey %d step 1: calls %v: the first step is called once per request", journey, cl.Calls)
			case !finitePositive(cl.Calls):
				return bad("journey %d step %d: calls %v: must be finite and positive", journey, step, cl.Calls)
			}
		}
	}
	for b := range in.Boxes {
		carried := false
		eachClass(in, b, func(int, int, *Class) { carried = true })
		if !carried {
			return bad("box %d: carries no call class", b+1)
		}
	}
	return nil
}

// checkOutput fails loud on a NaN or an infinity in any of a journey's
// outputs (MS §6.5, rule 5), naming the tick, the layer and the quantity,
// prefixed with the journey when the tick has several.
func checkOutput(out *Output, prefix string) error {
	for _, q := range [...]struct {
		name string
		v    float64
	}{
		{"lambda_1", out.Arrivals},
		{"p_admit", out.PAdmit},
		{"R_tot", out.RTot},
		{"X", out.Apdex},
		{"err", out.ErrorRate},
	} {
		if !finite(q.v) {
			return detmath.CheckFinite(out.Tick, Layer, prefix+q.name, q.v)
		}
	}
	for i := range out.Boxes {
		o := &out.Boxes[i]
		for _, q := range [...]struct {
			name string
			v    float64
		}{
			{"lambda", o.Arrivals},
			{"lambda_adm", o.Admitted},
			{"Q", o.Backlog},
			{"rho", o.Utilisation},
			{"R", o.Response},
			{"busy", o.Busy},
			{"hold", o.Hold},
			{"L", o.InFlight},
			{"mem", o.Mem},
		} {
			if !finite(q.v) {
				return detmath.CheckFinite(out.Tick, Layer, fmt.Sprintf("%sstep %d %s", prefix, i+1, q.name), q.v)
			}
		}
	}
	return nil
}
