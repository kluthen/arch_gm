// Package flow is the flow model of MS §7: one tick of requests, as rates,
// through the boxes of a journey's path. It knows nothing of box states,
// customers or money: the simulation maps those onto its inputs, keeps each
// box's backlog between ticks and acts on the out-of-memory signal.
package flow

// @spec-link [[api_flow_step]]
// @spec-link [[req_flow_model]]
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

// Box is what the flow needs of one box on the path. Sizes and memory are
// in MB; the backlog and the maximum queue in requests.
type Box struct {
	Serves         bool    // up; down, restarting and resizing are all false
	VCPUs          int     // c_b
	RAM            float64 // RAM_b
	BaseMem        float64 // base_mem_b, the memory at idle
	MemPerInFlight float64 // mem_per_inflight_b
	MaxQueue       float64 // Qmax_b
	Backlog        float64 // Q_b carried from the previous tick, in [0, MaxQueue]
}

// Step is one step of a journey's path: it runs on Box, Calls times per
// request, using CPU seconds of CPU per call. A box appears once on a path.
type Step struct {
	Box   Box
	CPU   float64 // D_i, in seconds; > 0
	Calls float64 // calls_i per request; 1 for the first step
}

// Input is one tick's input to the flow.
type Input struct {
	Tick     int64   // for error reports
	Arrivals float64 // λ_1, requests per second at the first step
	Activity float64 // A(t), for the minute integrals only
	ApdexT   float64 // T, in seconds; > 0
	Timeout  float64 // τ_to, the client timeout in seconds; > 0
	Path     []Step
}

// BoxOutput is one tick's result for the box of the step at the same index
// of the path.
type BoxOutput struct {
	Serves      bool
	Arrivals    float64 // λ_i, calls per second offered to the box
	Admitted    float64 // λadm_i, calls per second admitted
	Backlog     float64 // Q_b after the tick, to carry to the next
	Utilisation float64 // ρ = λ_i / μ, unclamped; 0 when the box does not serve
	Response    float64 // R_i, seconds
	Busy        float64 // busy_b, in [0, 1]
	Hold        float64 // hold_i: R_i plus the time of the calls it makes downstream
	InFlight    float64 // L_b = λadm_i · hold_i (Little's law)
	Mem         float64 // mem_b, MB
	RAM         float64 // RAM_b, MB, copied for the minute integrals
	OOM         bool    // the box serves and Mem > RAM: the out-of-memory killer
}

// Output is one tick's result.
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

// Run computes one tick of the flow (MS §7.2) into out, whose Boxes slice it
// reuses when large enough. It changes nothing in the input: the caller
// carries each box's new backlog to the next tick and acts on the OOM
// signals. An invalid input, or a NaN or an infinity in an output, is an
// error; a non-finite output's error is a *detmath.NonFiniteError.
func Run(in *Input, out *Output) error {
	if err := checkInput(in); err != nil {
		return err
	}
	n := len(in.Path)
	if cap(out.Boxes) < n {
		out.Boxes = make([]BoxOutput, n)
	}
	out.Boxes = out.Boxes[:n]

	// Forward along the path: arrivals, backlog, rejections, response time.
	lambda := in.Arrivals
	pAdmit := 1.0
	for i := range in.Path {
		s := &in.Path[i]
		b := &s.Box
		o := &out.Boxes[i]
		if i > 0 {
			lambda = out.Boxes[i-1].Admitted * s.Calls
		}
		*o = BoxOutput{Serves: b.Serves, Arrivals: lambda, RAM: b.RAM}
		if !b.Serves {
			// Every request through it fails (e_i = 1); it holds no backlog.
			pAdmit = 0
			continue
		}
		c := float64(b.VCPUs)
		mu := c / s.CPU
		q := max(0, b.Backlog+lambda-mu)
		// rej ≤ λ_i holds exactly; the min keeps it so under rounding at
		// extreme magnitudes, so e_i stays within [0, 1].
		rej := min(max(0, q-b.MaxQueue), lambda)
		q = min(q, b.MaxQueue)
		e := 0.0
		if lambda > 0 {
			e = rej / lambda
		}
		adm := lambda - rej
		rho := lambda / mu
		a := min(rho, maxUtilisation) * c
		o.Admitted = adm
		o.Backlog = q
		o.Utilisation = rho
		o.Response = q/mu + ErlangCWait(b.VCPUs, a, s.CPU) + s.CPU
		if q > 0 {
			o.Busy = 1
		} else {
			o.Busy = min(1, adm*s.CPU/c)
		}
		pAdmit *= 1 - e
	}

	// Backward along the path: holding times, in-flight requests, memory.
	hold := 0.0
	for i := n - 1; i >= 0; i-- {
		b := &in.Path[i].Box
		o := &out.Boxes[i]
		if i == n-1 {
			hold = o.Response
		} else {
			hold = o.Response + in.Path[i+1].Calls*hold
		}
		o.Hold = hold
		o.InFlight = o.Admitted * hold
		o.Mem = b.BaseMem + o.InFlight*b.MemPerInFlight
		o.OOM = b.Serves && o.Mem > b.RAM
	}

	out.Tick = in.Tick
	out.Arrivals = in.Arrivals
	out.Activity = in.Activity
	out.Exposure = in.Arrivals > 0
	out.PAdmit = pAdmit
	out.RTot = hold
	out.Apdex, out.ErrorRate = apdexAndErrorRate(out.Exposure, pAdmit, hold, in.ApdexT, in.Timeout, detmath.Exp)
	return checkOutput(out)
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
	if len(in.Path) == 0 {
		return bad("empty path")
	}
	if !finiteNonNegative(in.Arrivals) {
		return bad("arrivals %v: must be finite and non-negative", in.Arrivals)
	}
	if !finiteNonNegative(in.Activity) {
		return bad("activity %v: must be finite and non-negative", in.Activity)
	}
	if !finitePositive(in.ApdexT) {
		return bad("Apdex threshold %v: must be finite and positive", in.ApdexT)
	}
	if !finitePositive(in.Timeout) {
		return bad("timeout %v: must be finite and positive", in.Timeout)
	}
	for i := range in.Path {
		s := &in.Path[i]
		b := &s.Box
		step := i + 1
		switch {
		case !finitePositive(s.CPU):
			return bad("step %d: CPU per call %v: must be finite and positive", step, s.CPU)
		case i == 0 && s.Calls != 1:
			return bad("step 1: calls %v: the first step is called once per request", s.Calls)
		case !finitePositive(s.Calls):
			return bad("step %d: calls %v: must be finite and positive", step, s.Calls)
		case b.VCPUs < 1:
			return bad("step %d: %d vCPUs: must be at least 1", step, b.VCPUs)
		case !finitePositive(b.RAM):
			return bad("step %d: RAM %v: must be finite and positive", step, b.RAM)
		case !finiteNonNegative(b.BaseMem):
			return bad("step %d: memory at idle %v: must be finite and non-negative", step, b.BaseMem)
		case !finiteNonNegative(b.MemPerInFlight):
			return bad("step %d: memory per in-flight request %v: must be finite and non-negative", step, b.MemPerInFlight)
		case !finiteNonNegative(b.MaxQueue):
			return bad("step %d: maximum queue %v: must be finite and non-negative", step, b.MaxQueue)
		case !finiteNonNegative(b.Backlog) || b.Backlog > b.MaxQueue:
			return bad("step %d: backlog %v: must be within [0, %v]", step, b.Backlog, b.MaxQueue)
		}
	}
	return nil
}

// checkOutput fails loud on a NaN or an infinity in any output (MS §6.5,
// rule 5), naming the tick, the layer and the quantity.
func checkOutput(out *Output) error {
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
		if err := detmath.CheckFinite(out.Tick, Layer, q.name, q.v); err != nil {
			return err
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
				return detmath.CheckFinite(out.Tick, Layer, fmt.Sprintf("step %d %s", i+1, q.name), q.v)
			}
		}
	}
	return nil
}
