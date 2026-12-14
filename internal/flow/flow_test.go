package flow

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/rng"
)

// step01 and input01 are v0.1's flow input: one journey's path of steps,
// each on a box of its own. Most tests write their ticks in this shape;
// classes turns one into the call-class input, one class per box.
type step01 struct {
	Box   Box
	CPU   float64
	Calls float64
}

type input01 struct {
	Tick     int64
	Arrivals float64
	Activity float64
	ApdexT   float64
	Timeout  float64
	Path     []step01
}

// classes is the call-class input of a v0.1 tick: box i carries the class of
// step i, as the simulation builds it (specification_flow_call_single_class).
func classes(in *input01) Input {
	c := Input{
		Tick: in.Tick, Activity: in.Activity,
		Journeys: []Journey{{Arrivals: in.Arrivals, ApdexT: in.ApdexT, Timeout: in.Timeout}},
	}
	for i, s := range in.Path {
		c.Boxes = append(c.Boxes, s.Box)
		c.Journeys[0].Path = append(c.Journeys[0].Path, Class{Box: i, CPU: s.CPU, Calls: s.Calls})
	}
	return c
}

// runOne runs a v0.1 tick through the call-class input into out.
func runOne(in *input01, out *Output) error {
	c := classes(in)
	outs := []Output{*out}
	err := Run(&c, outs)
	*out = outs[0]
	return err
}

// v01Input is a tick of v0.1's journey: the server (one call), then the
// database (q = 4 queries per request).
func v01Input() input01 {
	return input01{
		Tick: 7, Arrivals: 50, Activity: 0.6, ApdexT: 0.3, Timeout: 3,
		Path: []step01{
			{CPU: 0.01, Calls: 1, Box: Box{Serves: true, VCPUs: 2, RAM: 2048, BaseMem: 300, MemPerInFlight: 2, MaxQueue: 500}},
			{CPU: 0.002, Calls: 4, Box: Box{Serves: true, VCPUs: 2, RAM: 4096, BaseMem: 800, MemPerInFlight: 1, MaxQueue: 1000}},
		},
	}
}

func run(t *testing.T, in *input01) *Output {
	t.Helper()
	var out Output
	if err := runOne(in, &out); err != nil {
		t.Fatal(err)
	}
	return &out
}

// runV01 is v0.1's flow step, its expressions kept verbatim as the
// reference of the single-class reduction (rule_flow_reduces_to_single_class);
// only its input check is left out, the inputs given it being valid.
func runV01(in *input01, out *Output) error {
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
	return checkOutput(out, 0)
}

// @test-link [[rule_down_box_fails_every_request]]
// @test-link [[api_flow_step]]
func TestNothingGetsThrough(t *testing.T) {
	cases := []struct {
		name string
		down []bool
	}{
		{"server down", []bool{true, false}},
		{"database down", []bool{false, true}},
		{"every box down", []bool{true, true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := v01Input()
			for i, d := range c.down {
				in.Path[i].Box.Serves = !d
				in.Path[i].Box.Backlog = 40
			}
			out := run(t, &in)
			if out.PAdmit != 0 || out.Apdex != 0 || out.ErrorRate != 1 || !out.Exposure {
				t.Errorf("p_admit %v, X %v, err %v, exposure %v; want 0, 0, 1, true", out.PAdmit, out.Apdex, out.ErrorRate, out.Exposure)
			}
			for i, d := range c.down {
				o := out.Boxes[i]
				if d && (o.Admitted != 0 || o.Backlog != 0 || o.Busy != 0 || o.Response != 0 || o.InFlight != 0 || o.OOM) {
					t.Errorf("down box %d: %+v; want nothing admitted, backlog 0, busy 0", i+1, o)
				}
			}
			if c.down[0] && c.down[1] && out.RTot != 0 {
				t.Errorf("every box down: R_tot %v, want 0", out.RTot)
			}
		})
	}
}

// @test-link [[rule_down_box_fails_every_request]]
// @test-link [[api_flow_step]]
func TestNoExponentialWhenNothingGetsThrough(t *testing.T) {
	calls := 0
	exp := func(x float64) float64 { calls++; return detmath.Exp(x) }

	x, e := apdexAndErrorRate(true, 0, 0, 0.3, 3, exp)
	if x != 0 || e != 1 || calls != 0 {
		t.Errorf("nothing through: X %v, err %v, %d exponentials; want 0, 1, 0", x, e, calls)
	}
	x, e = apdexAndErrorRate(false, 1, 0.05, 0.3, 3, exp)
	if x != 0 || e != 0 || calls != 0 {
		t.Errorf("no exposure: X %v, err %v, %d exponentials; want 0, 0, 0", x, e, calls)
	}
	// The formulas themselves (MS §7.2).
	const p, r, tt, to = 0.9, 0.2, 0.3, 3.0
	x, e = apdexAndErrorRate(true, p, r, tt, to, exp)
	wantX := p * (1 - 0.5*detmath.Exp(-tt/r) - 0.5*detmath.Exp(-4*tt/r))
	wantE := 1 - p*(1-detmath.Exp(-to/r))
	if x != wantX || e != wantE || calls != 3 {
		t.Errorf("X %v, err %v, %d exponentials; want %v, %v, 3", x, e, calls, wantX, wantE)
	}
}

// @test-link [[rule_down_box_fails_every_request]]
func TestNoExposure(t *testing.T) {
	in := v01Input()
	in.Arrivals = 0
	in.Activity = 0.25
	out := run(t, &in)
	if out.Exposure || out.Apdex != 0 || out.ErrorRate != 0 {
		t.Errorf("exposure %v, X %v, err %v; want false, 0, 0", out.Exposure, out.Apdex, out.ErrorRate)
	}
}

// @test-link [[rule_saturation_builds_backlog_then_rejects]]
// @test-link [[api_flow_step]]
func TestSaturationBuildsBacklogThenRejects(t *testing.T) {
	// μ = 1 / 0.01 = 100 calls/s; λ = 150: the backlog grows by 50 a second.
	in := input01{
		Arrivals: 150, Activity: 1, ApdexT: 0.3, Timeout: 30,
		Path: []step01{{CPU: 0.01, Calls: 1, Box: Box{Serves: true, VCPUs: 1, RAM: 1e6, BaseMem: 100, MemPerInFlight: 1, MaxQueue: 200}}},
	}
	prevR := 0.0
	for tick := int64(1); tick <= 4; tick++ {
		in.Tick = tick
		out := run(t, &in)
		o := out.Boxes[0]
		if want := in.Path[0].Box.Backlog + 50; o.Backlog != want {
			t.Fatalf("tick %d: backlog %v, want %v", tick, o.Backlog, want)
		}
		if out.PAdmit != 1 || o.Admitted != 150 {
			t.Errorf("tick %d: p_admit %v, admitted %v before the queue is full", tick, out.PAdmit, o.Admitted)
		}
		if o.Busy != 1 || !(o.Response > prevR) {
			t.Errorf("tick %d: busy %v, R %v after %v; want 1 and a rising R", tick, o.Busy, o.Response, prevR)
		}
		prevR = o.Response
		in.Path[0].Box.Backlog = o.Backlog
	}
	// Full: 200 + 150 − 100 = 250, so 50 of the 150 are rejected.
	for tick := int64(5); tick <= 7; tick++ {
		in.Tick = tick
		out := run(t, &in)
		o := out.Boxes[0]
		if o.Backlog != 200 || o.Admitted != 100 || math.Abs(out.PAdmit-2.0/3) > 1e-15 {
			t.Errorf("tick %d: backlog %v, admitted %v, p_admit %v; want 200, 100, 2/3", tick, o.Backlog, o.Admitted, out.PAdmit)
		}
		if !(out.ErrorRate >= 50.0/150) {
			t.Errorf("tick %d: error rate %v below the rejected share", tick, out.ErrorRate)
		}
		in.Path[0].Box.Backlog = o.Backlog
	}
	// The load falls below capacity: the backlog drains by μ − λ a second.
	in.Arrivals = 40
	for _, want := range []float64{140, 80, 20, 0, 0} {
		out := run(t, &in)
		if got := out.Boxes[0].Backlog; got != want {
			t.Fatalf("draining: backlog %v, want %v", got, want)
		}
		in.Path[0].Box.Backlog = out.Boxes[0].Backlog
	}
}

// @test-link [[rule_request_holds_upstream_box]]
// @test-link [[api_flow_step]]
func TestRequestHoldsUpstreamBox(t *testing.T) {
	in := v01Input()
	fast := run(t, &in)
	s, db := fast.Boxes[0], fast.Boxes[1]

	// hold_k = R_k; hold_i = R_i + calls_{i+1} · hold_{i+1}; L = λadm · hold.
	if db.Hold != db.Response || s.Hold != s.Response+4*db.Hold || fast.RTot != s.Hold {
		t.Errorf("holding times: server %v, database %v, R_tot %v", s.Hold, db.Hold, fast.RTot)
	}
	if s.InFlight != s.Admitted*s.Hold || s.Mem != 300+2*s.InFlight {
		t.Errorf("server: L %v, mem %v", s.InFlight, s.Mem)
	}
	if db.Arrivals != 4*s.Admitted {
		t.Errorf("database arrivals %v, want 4 × %v", db.Arrivals, s.Admitted)
	}

	in.Path[1].CPU = 0.004 // a slower database
	slow := run(t, &in)
	if !(slow.Boxes[0].InFlight > s.InFlight) || !(slow.Boxes[0].Mem > s.Mem) {
		t.Errorf("slower database: server L %v → %v, mem %v → %v; want both higher",
			s.InFlight, slow.Boxes[0].InFlight, s.Mem, slow.Boxes[0].Mem)
	}
}

// @test-link [[rule_out_of_memory_kill]]
// @test-link [[api_flow_step]]
func TestMemoryPastRAMRaisesOOM(t *testing.T) {
	in := v01Input()
	out := run(t, &in)
	mem := out.Boxes[0].Mem
	if out.Boxes[0].OOM || out.Boxes[1].OOM {
		t.Fatalf("OOM at mem %v under RAM", mem)
	}

	in.Path[0].Box.RAM = mem // at RAM, not past it
	if out = run(t, &in); out.Boxes[0].OOM {
		t.Errorf("OOM with memory equal to RAM")
	}
	in.Path[0].Box.RAM = math.Nextafter(mem, 0)
	if out = run(t, &in); !out.Boxes[0].OOM || out.Boxes[1].OOM {
		t.Errorf("memory %v past RAM %v: OOM %v (database %v)", mem, in.Path[0].Box.RAM, out.Boxes[0].OOM, out.Boxes[1].OOM)
	}

	// The cascade: a slow database runs the server out of memory.
	in = v01Input()
	in.Path[0].Box.RAM = 400
	if out = run(t, &in); out.Boxes[0].OOM {
		t.Fatalf("OOM before the database slows: mem %v", out.Boxes[0].Mem)
	}
	in.Path[1].CPU = 0.0099 // ρ_db = 50·4·0.0099/2 = 0.99
	if out = run(t, &in); !out.Boxes[0].OOM {
		t.Errorf("slow database: server mem %v, RAM 400, no OOM", out.Boxes[0].Mem)
	}

	// The flow changes no state: the step leaves the input's backlog alone.
	in.Path[0].Box.Backlog = 10
	run(t, &in)
	if in.Path[0].Box.Backlog != 10 {
		t.Errorf("the step changed the input backlog")
	}
}

// A step's mem_mb is the memory one of its calls holds; a box's memory sums
// its classes', each with its own or the box's per in-flight request.
//
// @test-link [[specification_flow_memory_per_class]]
// @test-link [[rule_step_memory_cost]]
// @test-link [[rule_out_of_memory_kill]]
func TestMemoryPerClass(t *testing.T) {
	in := Input{
		Activity: 1,
		Boxes:    []Box{{Serves: true, VCPUs: 4, RAM: 2048, BaseMem: 300, MemPerInFlight: 2, MaxQueue: 1000}},
		Journeys: []Journey{
			{Arrivals: 100, ApdexT: 0.3, Timeout: 3, Path: []Class{{Box: 0, CPU: 0.004, Calls: 1}}},
			{Arrivals: 20, ApdexT: 0.3, Timeout: 3, Path: []Class{{Box: 0, CPU: 0.004, Calls: 1}}},
		},
	}
	out := runTree(t, &in)
	light := out[0].Boxes[0].Mem
	if light != 300+out[0].Boxes[0].InFlight*2 || out[0].Boxes[0].OOM {
		t.Fatalf("without mem_mb: mem %v, want today's %v", light, 300+out[0].Boxes[0].InFlight*2)
	}

	// One heavy step: the box's memory sums each class's own.
	in.Journeys[1].Path[0].MemMB = 500
	out = runTree(t, &in)
	a, b := out[0].Boxes[0], out[1].Boxes[0]
	want := 300 + (a.Admitted*a.Hold*2 + b.Admitted*b.Hold*500)
	if !closeTo(a.Mem, want) || a.Mem != b.Mem || a.InFlight != b.InFlight {
		t.Errorf("mem %v and %v, want %v", a.Mem, b.Mem, want)
	}
	// 20 calls a second holding ~4 ms each at 500 MB: ~40 MB more.
	if !(a.Mem > light) || a.OOM {
		t.Errorf("a heavy step: mem %v against %v, OOM %v", a.Mem, light, a.OOM)
	}

	// The same rate, at a heavier step: that journey alone kills the box.
	in.Journeys[0].Arrivals = 0
	in.Journeys[1].Path[0].MemMB = 1e6
	if out = runTree(t, &in); !out[1].Boxes[0].OOM || !out[0].Boxes[0].OOM {
		t.Errorf("one journey's mem_mb past RAM: mem %v, no OOM", out[1].Boxes[0].Mem)
	}
	in.Journeys[1].Path[0].MemMB = 0
	if out = runTree(t, &in); out[1].Boxes[0].OOM {
		t.Errorf("the same journey without mem_mb: OOM at mem %v", out[1].Boxes[0].Mem)
	}
}

// @test-link [[api_flow_step]]
func TestNonFiniteOutputFailsLoud(t *testing.T) {
	in := input01{
		Tick: 42, Arrivals: 1e200, Activity: 1, ApdexT: 0.3, Timeout: 3,
		Path: []step01{{CPU: 1, Calls: 1, Box: Box{Serves: true, VCPUs: 1, RAM: 1, MemPerInFlight: 1, MaxQueue: 1e300}}},
	}
	var out Output
	err := runOne(&in, &out)
	var nf *detmath.NonFiniteError
	if !errors.As(err, &nf) {
		t.Fatalf("err = %v, want a *detmath.NonFiniteError", err)
	}
	if nf.Tick != 42 || nf.Layer != "flow" || nf.Quantity != "step 1 L" {
		t.Errorf("error %+v, want tick 42, layer flow, quantity step 1 L", nf)
	}
}

// @test-link [[api_flow_step]]
func TestInvalidInputRefused(t *testing.T) {
	cases := []struct {
		name string
		edit func(*Input)
		want string
	}{
		{"no box", func(in *Input) { in.Boxes = nil }, "no box"},
		{"no journey", func(in *Input) { in.Journeys = nil }, "no journey"},
		{"empty path", func(in *Input) { in.Journeys[0].Path = nil }, "journey 1: empty path"},
		{"negative arrivals", func(in *Input) { in.Journeys[0].Arrivals = -1 }, "journey 1: arrivals"},
		{"NaN arrivals", func(in *Input) { in.Journeys[0].Arrivals = math.NaN() }, "journey 1: arrivals"},
		{"zero threshold", func(in *Input) { in.Journeys[0].ApdexT = 0 }, "journey 1: Apdex threshold"},
		{"zero timeout", func(in *Input) { in.Journeys[0].Timeout = 0 }, "journey 1: timeout"},
		{"first step called twice", func(in *Input) { in.Journeys[0].Path[0].Calls = 2 }, "journey 1 step 1: calls"},
		{"zero calls", func(in *Input) { in.Journeys[0].Path[1].Calls = 0 }, "journey 1 step 2: calls"},
		{"zero CPU", func(in *Input) { in.Journeys[0].Path[1].CPU = 0 }, "journey 1 step 2: CPU"},
		{"no such box", func(in *Input) { in.Journeys[0].Path[1].Box = 2 }, "journey 1 step 2: box index 2: no such box"},
		{"boxes out of order", func(in *Input) {
			in.Journeys[0].Path[0].Box, in.Journeys[0].Path[1].Box = 1, 0
		}, "journey 1 step 2: box index 0: a class's box comes after its caller's in index order"},
		{"a box without a class", func(in *Input) { in.Boxes = append(in.Boxes, in.Boxes[0]) }, "box 3: carries no call class"},
		{"no vCPU", func(in *Input) { in.Boxes[0].VCPUs = 0 }, "box 1: 0 vCPUs"},
		{"no RAM", func(in *Input) { in.Boxes[0].RAM = 0 }, "box 1: RAM"},
		{"negative activity", func(in *Input) { in.Activity = -1 }, "activity"},
		{"negative memory at idle", func(in *Input) { in.Boxes[0].BaseMem = -1 }, "box 1: memory at idle"},
		{"negative memory per request", func(in *Input) { in.Boxes[0].MemPerInFlight = -1 }, "box 1: memory per in-flight request"},
		{"negative maximum queue", func(in *Input) { in.Boxes[0].MaxQueue = -1 }, "box 1: maximum queue"},
		{"backlog past the queue", func(in *Input) { in.Boxes[1].Backlog = 1001 }, "box 2: backlog"},
		{"negative backlog", func(in *Input) { in.Boxes[1].Backlog = -1 }, "box 2: backlog"},
		{"an output per journey", func(in *Input) {
			in.Journeys = append(in.Journeys, in.Journeys[0])
		}, "1 outputs for 2 journeys"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := v01Input()
			in := classes(&v)
			c.edit(&in)
			out := make([]Output, 1)
			err := Run(&in, out)
			if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "tick 7") {
				t.Errorf("err = %v, want one naming tick 7 and %q", err, c.want)
			}
		})
	}
}

// uniform returns a float64 in [lo, hi) from the stream.
func uniform(st *rng.Stream, lo, hi float64) float64 {
	return lo + (hi-lo)*float64(st.Uint64()>>11)*0x1p-53
}

// The invariants over seeded inputs (MS §17.1): every backlog within
// [0, max_queue], p_admit, X and the error rate within [0, 1], busy within
// [0, 1], carried tick to tick on random paths, loads and outages.
//
// @test-link [[req_flow_model]]
// @test-link [[api_flow_step]]
// @test-link [[rule_saturation_builds_backlog_then_rejects]]
func TestInvariantsOverSeededInputs(t *testing.T) {
	for seed := uint64(1); seed <= 20; seed++ {
		st := rng.New(seed, "flow-invariants")
		n := 1 + int(st.Uint64n(4))
		in := input01{ApdexT: uniform(st, 0.05, 1)}
		in.Timeout = in.ApdexT * uniform(st, 4, 20)
		for i := range n {
			s := step01{
				CPU:   uniform(st, 0.0005, 0.05),
				Calls: 1,
				Box: Box{
					VCPUs: 1 + int(st.Uint64n(32)), RAM: uniform(st, 512, 65536),
					BaseMem: uniform(st, 50, 500), MemPerInFlight: uniform(st, 0, 8),
					MaxQueue: float64(st.Uint64n(2000)),
				},
			}
			if i > 0 {
				s.Calls = uniform(st, 0.5, 12)
			}
			in.Path = append(in.Path, s)
		}
		var out Output
		for tick := int64(0); tick < 2000; tick++ {
			in.Tick = tick
			in.Activity = uniform(st, 0, 1)
			in.Arrivals = 0
			if st.Uint64n(10) > 0 {
				in.Arrivals = uniform(st, 0, 4000) * in.Activity
			}
			for i := range in.Path {
				in.Path[i].Box.Serves = st.Uint64n(20) > 0
			}
			if err := runOne(&in, &out); err != nil {
				t.Fatalf("seed %d: %v", seed, err)
			}
			in01 := func(name string, v float64) {
				if !(v >= 0 && v <= 1) {
					t.Fatalf("seed %d tick %d: %s = %v outside [0, 1]", seed, tick, name, v)
				}
			}
			in01("p_admit", out.PAdmit)
			if out.Exposure {
				in01("X", out.Apdex)
				in01("err", out.ErrorRate)
			}
			for i := range out.Boxes {
				o := &out.Boxes[i]
				if q := in.Path[i].Box.MaxQueue; !(o.Backlog >= 0 && o.Backlog <= q) {
					t.Fatalf("seed %d tick %d step %d: backlog %v outside [0, %v]", seed, tick, i+1, o.Backlog, q)
				}
				in01("busy", o.Busy)
				if !(o.Admitted >= 0 && o.Admitted <= o.Arrivals) {
					t.Fatalf("seed %d tick %d step %d: admitted %v of %v", seed, tick, i+1, o.Admitted, o.Arrivals)
				}
				in.Path[i].Box.Backlog = o.Backlog
			}
		}
	}
}

// diffBits returns where two values differ, bit for bit ("" when they do
// not): every float64 is compared by its bits, so a −0 against a 0 or a
// last-place difference counts.
func diffBits(a, b reflect.Value, path string) string {
	switch a.Kind() {
	case reflect.Float64:
		x, y := math.Float64bits(a.Float()), math.Float64bits(b.Float())
		if x != y {
			return fmt.Sprintf("%s: %v (%#x) against %v (%#x)", path, a.Float(), x, b.Float(), y)
		}
	case reflect.Struct:
		for i := range a.NumField() {
			if d := diffBits(a.Field(i), b.Field(i), path+"."+a.Type().Field(i).Name); d != "" {
				return d
			}
		}
	case reflect.Slice:
		if a.Len() != b.Len() {
			return fmt.Sprintf("%s: length %d against %d", path, a.Len(), b.Len())
		}
		for i := range a.Len() {
			if d := diffBits(a.Index(i), b.Index(i), fmt.Sprintf("%s[%d]", path, i)); d != "" {
				return d
			}
		}
	default:
		if !a.Equal(b) {
			return fmt.Sprintf("%s: %v against %v", path, a, b)
		}
	}
	return ""
}

// reduces runs one v0.1 tick through the call-class input and through
// v0.1's expressions, fails on the first output differing bit for bit, and
// returns the class path's output.
func reduces(t *testing.T, name string, in *input01) *Output {
	t.Helper()
	var got, want Output
	if err := runOne(in, &got); err != nil {
		t.Fatalf("%s: call-class input: %v", name, err)
	}
	if err := runV01(in, &want); err != nil {
		t.Fatalf("%s: v0.1: %v", name, err)
	}
	if err := chainTree(in, &got, &want); err != nil {
		t.Fatalf("%s: tick %d: %v", name, in.Tick, err)
	}
	if d := diffBits(reflect.ValueOf(got), reflect.ValueOf(want), "Output"); d != "" {
		t.Fatalf("%s: tick %d: %s", name, in.Tick, d)
	}
	return &got
}

// chainTree checks the outputs v0.5's trees added against what a chain
// gives them, then copies them into v0.1's outputs, so that the comparison
// bit for bit is on v0.1's own: every step reached; a step down when its
// box does not serve or one after it is down; a_n the box's admitted share
// (to 1e−12, v0.1 not forming it), 0 when it does not serve; no I/O.
func chainTree(in *input01, got, want *Output) error {
	down := false
	for i := len(in.Path) - 1; i >= 0; i-- {
		g, w := &got.Boxes[i], &want.Boxes[i]
		serves := in.Path[i].Box.Serves
		down = down || !serves
		share := 0.0
		switch {
		case serves && w.Arrivals > 0:
			share = w.Admitted / w.Arrivals
		case serves:
			share = 1
		}
		if !g.Reached || g.Down != down || !closeTo(g.Share, share) {
			return fmt.Errorf("step %d: reached %v, down %v, a_n %v; want reached, %v, %v", i+1, g.Reached, g.Down, g.Share, down, share)
		}
		if g.IOBacklog != 0 || g.IOUtilisation != 0 || g.IOWait != 0 {
			return fmt.Errorf("step %d: an I/O queue on a chain without I/O", i+1)
		}
		w.Reached, w.Down, w.Share = g.Reached, g.Down, g.Share
	}
	return nil
}

// The single-class reduction (v0.3 MS §6.3, item 4 of its definition of
// done): one class per box through the call-class input gives v0.1's
// outputs bit for bit, at saturation, with a box down and with no arrivals,
// each box's backlog carried tick to tick; then over seeded random paths.
//
// @test-link [[rule_flow_reduces_to_single_class]]
// @test-link [[specification_flow_call_single_class]]
// @test-link [[req_flow_model]]
func TestSingleClassReducesToV01(t *testing.T) {
	cases := []struct {
		name string
		edit func(*input01)
		// check the case reaches its regime, on the last tick's output.
		check func(*Output) bool
	}{
		{"v0.1's journey", func(*input01) {}, func(o *Output) bool { return o.Exposure && o.PAdmit == 1 }},
		{"saturation", func(in *input01) { in.Arrivals = 400 }, func(o *Output) bool {
			return o.Boxes[0].Backlog == 500 && o.PAdmit < 1 && o.Boxes[0].Busy == 1
		}},
		{"database saturated", func(in *input01) { in.Path[1].CPU = 0.03 }, func(o *Output) bool {
			return o.Boxes[1].Backlog == 1000 && o.PAdmit < 1
		}},
		{"server down", func(in *input01) { in.Path[0].Box.Serves = false }, func(o *Output) bool {
			return o.PAdmit == 0 && o.Boxes[1].Arrivals == 0
		}},
		{"database down", func(in *input01) { in.Path[1].Box.Serves = false }, func(o *Output) bool {
			return o.PAdmit == 0 && o.Boxes[0].Admitted == 50
		}},
		{"no arrivals", func(in *input01) {
			in.Arrivals = 0
			in.Path[0].Box.Backlog = 450
		}, func(o *Output) bool { return !o.Exposure && o.Boxes[0].Backlog == 0 }},
	}
	for _, c := range cases {
		in := v01Input()
		c.edit(&in)
		var out *Output
		for tick := int64(1); tick <= 8; tick++ {
			in.Tick = tick
			out = reduces(t, c.name, &in)
			for i := range in.Path {
				in.Path[i].Box.Backlog = out.Boxes[i].Backlog
			}
		}
		if !c.check(out) {
			t.Errorf("%s: the case does not reach its regime: %+v", c.name, *out)
		}
	}

	// Seeded paths, loads and outages, every regime counted.
	var saturated, down, idle int
	for seed := uint64(1); seed <= 20; seed++ {
		st := rng.New(seed, "flow-reduction")
		in := input01{ApdexT: uniform(st, 0.05, 1)}
		in.Timeout = in.ApdexT * uniform(st, 4, 20)
		for i := range 1 + int(st.Uint64n(4)) {
			s := step01{
				CPU: uniform(st, 0.0005, 0.05), Calls: 1,
				Box: Box{
					VCPUs: 1 + int(st.Uint64n(32)), RAM: uniform(st, 512, 65536),
					BaseMem: uniform(st, 50, 500), MemPerInFlight: uniform(st, 0, 8),
					MaxQueue: float64(st.Uint64n(2000)),
				},
			}
			if i > 0 {
				s.Calls = uniform(st, 0.5, 12)
			}
			in.Path = append(in.Path, s)
		}
		for tick := int64(0); tick < 1000; tick++ {
			in.Tick = tick
			in.Activity = uniform(st, 0, 1)
			in.Arrivals = 0
			if st.Uint64n(10) > 0 {
				in.Arrivals = uniform(st, 0, 4000) * in.Activity
			}
			for i := range in.Path {
				in.Path[i].Box.Serves = st.Uint64n(20) > 0
			}
			out := reduces(t, fmt.Sprintf("seed %d", seed), &in)
			for i := range in.Path {
				o := &out.Boxes[i]
				switch {
				case !o.Serves:
					down++
				case o.Backlog > 0:
					saturated++
				}
				in.Path[i].Box.Backlog = o.Backlog
			}
			if !out.Exposure {
				idle++
			}
		}
	}
	if saturated == 0 || down == 0 || idle == 0 {
		t.Errorf("seeded ticks: %d saturated boxes, %d down, %d without arrivals; want each above 0", saturated, down, idle)
	}
}

// oneBoxTwoClasses is a tick of one box of 4 vCPUs carrying a cheap journey
// (100 requests a second, 2 ms each) and a heavy one (heavy requests a
// second, 100 ms each).
func oneBoxTwoClasses(t *testing.T, heavy, backlog float64) []Output {
	t.Helper()
	in := Input{
		Activity: 1,
		Boxes:    []Box{{Serves: true, VCPUs: 4, RAM: 1e6, BaseMem: 100, MemPerInFlight: 1, MaxQueue: 1e4, Backlog: backlog}},
		Journeys: []Journey{
			{Arrivals: 100, ApdexT: 0.3, Timeout: 3, Path: []Class{{Box: 0, CPU: 0.002, Calls: 1}}},
			{Arrivals: heavy, ApdexT: 2, Timeout: 20, Path: []Class{{Box: 0, CPU: 0.1, Calls: 1}}},
		},
	}
	out := make([]Output, 2)
	if err := Run(&in, out); err != nil {
		t.Fatal(err)
	}
	return out
}

// closeTo reports a and b equal to 1e−12, relative or, under 1, absolute.
func closeTo(a, b float64) bool {
	return math.Abs(a-b) <= 1e-12*max(1, math.Abs(a), math.Abs(b))
}

// @test-link [[rule_one_queue_per_box]]
// @test-link [[req_flow_model]]
func TestHeavyClassSlowsCheapClass(t *testing.T) {
	prev := 0.0
	for _, heavy := range []float64{0, 10, 20, 30} {
		out := oneBoxTwoClasses(t, heavy, 0)
		cheap, hv := out[0].Boxes[0], out[1].Boxes[0]
		if !(cheap.Response > prev) {
			t.Errorf("heavy at %v/s: the cheap class's R %v, not above %v", heavy, cheap.Response, prev)
		}
		prev = cheap.Response
		// One queue: the same wait for both, the box's figures shared.
		if !closeTo(cheap.Response-0.002, hv.Response-0.1) {
			t.Errorf("heavy at %v/s: waits %v and %v differ", heavy, cheap.Response-0.002, hv.Response-0.1)
		}
		if cheap.Backlog != hv.Backlog || cheap.Utilisation != hv.Utilisation || cheap.Busy != hv.Busy ||
			cheap.InFlight != hv.InFlight || cheap.Mem != hv.Mem || cheap.OOM != hv.OOM {
			t.Errorf("heavy at %v/s: the box's figures differ between its classes: %+v, %+v", heavy, cheap, hv)
		}
		// ρ = Λ_b · D̄_b / c = Σ λ_c · D_c / c; L_b = Σ λadm_c · hold_c.
		if want := (100*0.002 + heavy*0.1) / 4; !closeTo(cheap.Utilisation, want) {
			t.Errorf("heavy at %v/s: ρ %v, want %v", heavy, cheap.Utilisation, want)
		}
		if want := cheap.Admitted*cheap.Hold + hv.Admitted*hv.Hold; cheap.InFlight != want || cheap.Mem != 100+want {
			t.Errorf("heavy at %v/s: L %v, mem %v; want %v, %v", heavy, cheap.InFlight, cheap.Mem, want, 100+want)
		}
		if cheap.Arrivals != 100 || hv.Arrivals != heavy {
			t.Errorf("heavy at %v/s: the classes' arrivals %v, %v", heavy, cheap.Arrivals, hv.Arrivals)
		}
	}
}

// With no arrivals the backlog is served at the classes' unweighted mean
// CPU per call (v0.3 MS §6.3): 2 ms and 100 ms give 51 ms, so 4 vCPUs serve
// 4 / 0.051 calls a second.
//
// @test-link [[rule_one_queue_per_box]]
func TestUnweightedMeanWithoutArrivals(t *testing.T) {
	in := Input{
		Activity: 0,
		Boxes:    []Box{{Serves: true, VCPUs: 4, RAM: 1e6, BaseMem: 100, MemPerInFlight: 1, MaxQueue: 1e4, Backlog: 500}},
		Journeys: []Journey{
			{ApdexT: 0.3, Timeout: 3, Path: []Class{{Box: 0, CPU: 0.002, Calls: 1}}},
			{ApdexT: 2, Timeout: 20, Path: []Class{{Box: 0, CPU: 0.1, Calls: 1}}},
		},
	}
	out := make([]Output, 2)
	if err := Run(&in, out); err != nil {
		t.Fatal(err)
	}
	// The same float64 operations as the flow's, not Go's exact constants.
	cpu := [...]float64{0.002, 0.1}
	mu := 4 / ((cpu[0] + cpu[1]) / 2)
	q := 500 - mu
	o := out[0].Boxes[0]
	if o.Backlog != q || o.Busy != 1 || o.Utilisation != 0 || o.Response != q/mu+0.002 {
		t.Errorf("backlog %v, busy %v, ρ %v, R %v; want %v, 1, 0, %v", o.Backlog, o.Busy, o.Utilisation, o.Response, q, q/mu+0.002)
	}
	if out[0].Exposure || out[1].Exposure {
		t.Errorf("exposure without arrivals")
	}
}

// Two journeys through a server then a database: the database's classes
// arrive as their journey's admitted server calls times the step's calls,
// a saturated server rejects the same share of both, and a database down
// fails both.
//
// @test-link [[rule_one_queue_per_box]]
// @test-link [[rule_down_box_fails_every_request]]
func TestClassesAcrossServerAndDatabase(t *testing.T) {
	in := Input{
		Activity: 1,
		Boxes: []Box{
			{Serves: true, VCPUs: 1, RAM: 1e6, BaseMem: 300, MemPerInFlight: 2, MaxQueue: 100, Backlog: 100},
			{Serves: true, VCPUs: 2, RAM: 1e6, BaseMem: 800, MemPerInFlight: 1, MaxQueue: 1000},
		},
		Journeys: []Journey{
			{Arrivals: 80, ApdexT: 0.3, Timeout: 3, Path: []Class{{Box: 0, CPU: 0.005, Calls: 1}, {Box: 1, CPU: 0.001, Calls: 4}}},
			{Arrivals: 20, ApdexT: 1, Timeout: 10, Path: []Class{{Box: 0, CPU: 0.02, Calls: 1}, {Box: 1, CPU: 0.004, Calls: 10}}},
		},
	}
	out := make([]Output, 2)
	if err := Run(&in, out); err != nil {
		t.Fatal(err)
	}
	// Server: Λ = 100, D̄ = (80·0.005 + 20·0.02) / 100 = 0.008, μ = 125;
	// Q = 100 + 100 − 125 = 75, under the queue: nothing rejected.
	for j, calls := range []float64{4, 10} {
		s, db := out[j].Boxes[0], out[j].Boxes[1]
		if db.Arrivals != s.Admitted*calls {
			t.Errorf("journey %d: database arrivals %v, want %v × %v", j+1, db.Arrivals, s.Admitted, calls)
		}
		if out[j].PAdmit != 1 || s.Backlog != 75 {
			t.Errorf("journey %d: p_admit %v, server backlog %v; want 1, 75", j+1, out[j].PAdmit, s.Backlog)
		}
		if want := s.Response + calls*db.Hold; s.Hold != want || out[j].RTot != want {
			t.Errorf("journey %d: hold %v, R_tot %v; want %v", j+1, s.Hold, out[j].RTot, want)
		}
	}
	if want := 80*4 + 20*10.0; out[0].Boxes[1].Arrivals+out[1].Boxes[1].Arrivals != want {
		t.Errorf("database Λ %v, want %v", out[0].Boxes[1].Arrivals+out[1].Boxes[1].Arrivals, want)
	}

	// The server's queue full: both journeys lose the same share there.
	in.Journeys[0].Arrivals = 160
	if err := Run(&in, out); err != nil {
		t.Fatal(err)
	}
	if !(out[0].PAdmit < 1) || !closeTo(out[0].PAdmit, out[1].PAdmit) {
		t.Errorf("a full server queue: p_admit %v and %v; want equal and below 1", out[0].PAdmit, out[1].PAdmit)
	}

	in.Boxes[1].Serves = false
	if err := Run(&in, out); err != nil {
		t.Fatal(err)
	}
	for j := range out {
		if out[j].PAdmit != 0 || out[j].Apdex != 0 || out[j].ErrorRate != 1 {
			t.Errorf("database down: journey %d p_admit %v, X %v, err %v", j+1, out[j].PAdmit, out[j].Apdex, out[j].ErrorRate)
		}
	}
}

// M2a (build plan): one tick of the flow step on v0.1's path, through the
// call-class input as the simulation calls it, for an early warning on the
// tick budget (MS §17.4). Measured at the wave gate on the reference
// machine; never gated in CI.
func BenchmarkFlowStepV01(b *testing.B) {
	v := v01Input()
	in := classes(&v)
	in.ByBox = withIndex(&in).ByBox // the class index, laid out once as the simulation does
	out := make([]Output, 1)
	b.ReportAllocs()
	for b.Loop() {
		if err := Run(&in, out); err != nil {
			b.Fatal(err)
		}
	}
}
