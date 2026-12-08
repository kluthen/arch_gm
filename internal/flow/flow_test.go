package flow

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/rng"
)

// v01Input is a tick of v0.1's journey: the server (one call), then the
// database (q = 4 queries per request).
func v01Input() Input {
	return Input{
		Tick: 7, Arrivals: 50, Activity: 0.6, ApdexT: 0.3, Timeout: 3,
		Path: []Step{
			{CPU: 0.01, Calls: 1, Box: Box{Serves: true, VCPUs: 2, RAM: 2048, BaseMem: 300, MemPerInFlight: 2, MaxQueue: 500}},
			{CPU: 0.002, Calls: 4, Box: Box{Serves: true, VCPUs: 2, RAM: 4096, BaseMem: 800, MemPerInFlight: 1, MaxQueue: 1000}},
		},
	}
}

func run(t *testing.T, in *Input) *Output {
	t.Helper()
	var out Output
	if err := Run(in, &out); err != nil {
		t.Fatal(err)
	}
	return &out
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
// @test-link [[rule_slow_layers_read_minute_integrals]]
// @test-link [[entity_flow_minute_integrals]]
func TestNoExposure(t *testing.T) {
	in := v01Input()
	in.Arrivals = 0
	in.Activity = 0.25
	out := run(t, &in)
	if out.Exposure || out.Apdex != 0 || out.ErrorRate != 0 {
		t.Errorf("exposure %v, X %v, err %v; want false, 0, 0", out.Exposure, out.Apdex, out.ErrorRate)
	}
	m := Minute{E: 10, XE: 9, ErrE: 1}
	if err := m.Add(out); err != nil {
		t.Fatal(err)
	}
	if m.E != 10 || m.XE != 9 || m.ErrE != 1 || m.Asum != 0.25 {
		t.Errorf("minute after a tick without exposure: %+v", m)
	}
	var empty Minute
	for range 60 {
		if err := empty.Add(out); err != nil {
			t.Fatal(err)
		}
	}
	if empty.E != 0 {
		t.Errorf("a minute without arrivals: E = %v, want 0", empty.E)
	}
}

// @test-link [[rule_saturation_builds_backlog_then_rejects]]
// @test-link [[api_flow_step]]
func TestSaturationBuildsBacklogThenRejects(t *testing.T) {
	// μ = 1 / 0.01 = 100 calls/s; λ = 150: the backlog grows by 50 a second.
	in := Input{
		Arrivals: 150, Activity: 1, ApdexT: 0.3, Timeout: 30,
		Path: []Step{{CPU: 0.01, Calls: 1, Box: Box{Serves: true, VCPUs: 1, RAM: 1e6, BaseMem: 100, MemPerInFlight: 1, MaxQueue: 200}}},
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

// @test-link [[api_flow_step]]
func TestNonFiniteOutputFailsLoud(t *testing.T) {
	in := Input{
		Tick: 42, Arrivals: 1e200, Activity: 1, ApdexT: 0.3, Timeout: 3,
		Path: []Step{{CPU: 1, Calls: 1, Box: Box{Serves: true, VCPUs: 1, RAM: 1, MemPerInFlight: 1, MaxQueue: 1e300}}},
	}
	var out Output
	err := Run(&in, &out)
	var nf *detmath.NonFiniteError
	if !errors.As(err, &nf) {
		t.Fatalf("err = %v, want a *detmath.NonFiniteError", err)
	}
	if nf.Tick != 42 || nf.Layer != "flow" || nf.Quantity != "step 1 L" {
		t.Errorf("error %+v, want tick 42, layer flow, quantity step 1 L", nf)
	}

	m := Minute{E: math.Inf(1)}
	ok := v01Input()
	if err := Run(&ok, &out); err != nil {
		t.Fatal(err)
	}
	if err := m.Add(&out); !errors.As(err, &nf) || nf.Quantity != "minute E" {
		t.Errorf("overflowing minute: err %v", err)
	}
}

// @test-link [[api_flow_step]]
func TestInvalidInputRefused(t *testing.T) {
	cases := []struct {
		name string
		edit func(*Input)
		want string
	}{
		{"empty path", func(in *Input) { in.Path = nil }, "empty path"},
		{"negative arrivals", func(in *Input) { in.Arrivals = -1 }, "arrivals"},
		{"NaN arrivals", func(in *Input) { in.Arrivals = math.NaN() }, "arrivals"},
		{"zero threshold", func(in *Input) { in.ApdexT = 0 }, "Apdex threshold"},
		{"zero timeout", func(in *Input) { in.Timeout = 0 }, "timeout"},
		{"first step called twice", func(in *Input) { in.Path[0].Calls = 2 }, "step 1: calls"},
		{"zero calls", func(in *Input) { in.Path[1].Calls = 0 }, "step 2: calls"},
		{"zero CPU", func(in *Input) { in.Path[1].CPU = 0 }, "step 2: CPU"},
		{"no vCPU", func(in *Input) { in.Path[0].Box.VCPUs = 0 }, "step 1: 0 vCPUs"},
		{"no RAM", func(in *Input) { in.Path[0].Box.RAM = 0 }, "step 1: RAM"},
		{"backlog past the queue", func(in *Input) { in.Path[1].Box.Backlog = 1001 }, "step 2: backlog"},
		{"negative backlog", func(in *Input) { in.Path[1].Box.Backlog = -1 }, "step 2: backlog"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := v01Input()
			c.edit(&in)
			var out Output
			err := Run(&in, &out)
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
		in := Input{ApdexT: uniform(st, 0.05, 1)}
		in.Timeout = in.ApdexT * uniform(st, 4, 20)
		for i := range n {
			s := Step{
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
		var m Minute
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
			if err := Run(&in, &out); err != nil {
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
			if err := m.Add(&out); err != nil {
				t.Fatalf("seed %d: %v", seed, err)
			}
			if (tick+1)%60 == 0 {
				if m.E > 0 && !(m.XE/m.E >= 0 && m.XE/m.E <= 1) {
					t.Fatalf("seed %d tick %d: minute Apdex %v", seed, tick, m.XE/m.E)
				}
				m.Reset()
			}
		}
	}
}

// @test-link [[rule_slow_layers_read_minute_integrals]]
// @test-link [[entity_flow_minute_integrals]]
func TestTwentySecondOutageInsideAMinute(t *testing.T) {
	minute := func(outage bool) Minute {
		var m Minute
		var out Output
		for tick := int64(60); tick < 120; tick++ {
			in := v01Input()
			in.Tick = tick
			in.Path[0].Box.Serves = !(outage && tick >= 85 && tick < 105)
			if err := Run(&in, &out); err != nil {
				t.Fatal(err)
			}
			if err := m.Add(&out); err != nil {
				t.Fatal(err)
			}
		}
		return m
	}
	clean, hit := minute(false), minute(true)
	if clean.E != 60*50 || hit.E != 60*50 || hit.Asum != clean.Asum {
		t.Errorf("E %v and %v, Asum %v and %v; want 3000 each and equal activity", clean.E, hit.E, clean.Asum, hit.Asum)
	}
	if !(hit.XE/hit.E < clean.XE/clean.E) || !(hit.ErrE/hit.E > clean.ErrE/clean.E) {
		t.Errorf("minute Apdex %v → %v, error rate %v → %v; the outage must lower the first and raise the second",
			clean.XE/clean.E, hit.XE/hit.E, clean.ErrE/clean.E, hit.ErrE/hit.E)
	}
	if hit.Boxes[0].Up != 40 || hit.Boxes[1].Up != 60 || clean.Boxes[0].Up != 60 {
		t.Errorf("ticks up: server %d, database %d (clean server %d); want 40, 60, 60",
			hit.Boxes[0].Up, hit.Boxes[1].Up, clean.Boxes[0].Up)
	}
	if !(hit.Boxes[0].BusySum < clean.Boxes[0].BusySum) || !(hit.Boxes[0].MemShareSum < clean.Boxes[0].MemShareSum) {
		t.Errorf("server sums over the ticks up: busy %v, memory share %v", hit.Boxes[0].BusySum, hit.Boxes[0].MemShareSum)
	}
	hit.Reset()
	if hit.E != 0 || hit.XE != 0 || hit.ErrE != 0 || hit.Asum != 0 || len(hit.Boxes) != 2 || hit.Boxes[0] != (BoxMinute{}) {
		t.Errorf("after Reset: %+v", hit)
	}
}

// M2a (build plan): one tick of the flow step on v0.1's path, for an early
// warning on the tick budget (MS §17.4). Measured at the wave gate on the
// reference machine; never gated in CI.
func BenchmarkFlowStepV01(b *testing.B) {
	in := v01Input()
	var out Output
	var m Minute
	b.ReportAllocs()
	for b.Loop() {
		if err := Run(&in, &out); err != nil {
			b.Fatal(err)
		}
		if err := m.Add(&out); err != nil {
			b.Fatal(err)
		}
	}
}
