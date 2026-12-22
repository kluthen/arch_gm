// Package flow is the flow model of MS §7: one tick of requests, as rates,
// through the boxes the journeys' call classes share (v0.3 MS §6.3). It
// knows nothing of box states, customers or money: the simulation maps those
// onto its inputs, keeps each box's backlog between ticks and acts on the
// out-of-memory signal.
package flow

// @spec-link [[req_flow_model]]
// @spec-link [[rule_more_boxes_changes_nothing_for_old_games]]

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
// backlogs and the maximum queue in calls.
//
// A box whose kind has disk input/output has IOPS and MBps, both positive,
// its capacity for the tick (the caller halves a rebuilding array's); with
// none, both are 0. Object storage has no processor and no memory: no
// vCPU, RAM or memory figures are needed of it, only its I/O and Latency.
type Box struct {
	Serves         bool    // up; down, restarting and resizing are all false
	VCPUs          int     // c_b
	RAM            float64 // RAM_b
	BaseMem        float64 // base_mem_b, the memory at idle
	MemPerInFlight float64 // mem_per_inflight_b
	MaxQueue       float64 // Qmax_b, for the processor and the I/O queue alike
	Backlog        float64 // Q_b carried from the previous tick, in [0, MaxQueue]

	ObjectStorage bool    // a box with an I/O queue only
	IOPS          float64 // the device's operations per second; 0 without I/O
	MBps          float64 // the device's throughput in MB/s; 0 without I/O
	IOBacklog     float64 // Q^io_b carried from the previous tick, in [0, MaxQueue]; 0 without I/O
	Latency       float64 // object storage's first-byte latency, seconds; 0 elsewhere
	DiskFull      bool    // the box's data fills its disk: its write classes are rejected
}

// Class is a call class (v0.3 MS §6.3): one step of a journey's path as its
// box sees it. It runs on the input's box at index Box, Calls times per
// request, using CPU seconds of CPU per call, IOOps operations of IOKB each
// on the box's disk when the box has I/O, and holding MemMB of memory per
// call in flight (0: the box's MemPerInFlight).
//
// Caller names the class that calls it, by its index on the path plus one;
// 0 is the class just before it, so a chain leaves it 0, and the first
// class has none. The caller comes earlier on the path, its box at a lower
// index, except for a back edge (MS v0.5 §8.1): a call whose box comes at
// or before its caller's, whose offered calls are Prev, its caller's
// admitted calls of the previous tick, times Calls.
type Class struct {
	Box    int     // the box's index in Input.Boxes
	CPU    float64 // D_c, in seconds; > 0, ignored at object storage
	Calls  float64 // calls per request; 1 for the first step
	Caller int     // p(c) + 1, or 0 for the class just before

	IOOps float64 // io_ops_c, disk operations per call
	IOKB  float64 // io_kb_c, KB per operation
	MemMB float64 // m_c, MB held per call in flight; 0 for the box's own

	Unreached bool // its call cannot reach its box (MS §7.5)
	Writes    bool // it writes to its box's data
	// Lost is the share of the data at its box that is lost (MS v0.5 §19):
	// that share of the calls admitted there fails. 0 for none.
	Lost float64

	Back bool    // a back edge
	Prev float64 // a back edge's caller's admitted calls of the previous tick; 0 for any other class
}

// ClassRef names a class by its journey's index in Input.Journeys and its
// index on the journey's path.
type ClassRef struct {
	J, K int
}

// Journey is one journey's traffic for the tick and its path of call
// classes, a call tree in step order. Each class's box comes after its
// caller's in index order, so every box is computed after the boxes that
// feed it; a box may carry several classes of one path.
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
	// ByBox is the class index, when the caller lays one out (MS v0.5
	// §7.4): per box, every class it carries, in journey then step order.
	// Nil, Run lays one out for the call, scanning the journeys.
	ByBox [][]ClassRef
}

// BoxOutput is one tick's result at the step of the same index of a
// journey's path. Reached, Down, Share, Arrivals, Admitted, Response and
// Hold are the step's call class's own; the other fields are its box's, the
// same for every class the box carries. With a single class at the box the
// two coincide (v0.1).
type BoxOutput struct {
	Serves      bool
	Reached     bool    // reach(c): no earlier child of its caller is down
	Down        bool    // down(c): its call fails before any queue, or a child's is down
	Share       float64 // a_c, the class's admitted share at its box
	Arrivals    float64 // λ_c, calls per second of the class offered to the box
	Admitted    float64 // λadm_c, the class's calls per second admitted
	Backlog     float64 // Q_b after the tick, to carry to the next
	Utilisation float64 // ρ = Λ_b / μ, unclamped; 0 when the box does not serve
	Response    float64 // R_c = W_b + D_c (+ W^io_b + D^io_c), seconds
	Busy        float64 // busy_b, in [0, 1]
	Hold        float64 // hold_c: R_c plus the time of the calls it makes downstream
	InFlight    float64 // L_b = Σ_c λadm_c · hold_c (Little's law)
	Mem         float64 // mem_b, MB
	RAM         float64 // RAM_b, MB, copied for the minute integrals
	OOM         bool    // the box serves and Mem > RAM: the out-of-memory killer

	IOBacklog     float64 // Q^io_b after the tick, to carry to the next
	IOUtilisation float64 // ρ^io = Λ^io_b · D̄^io_b, unclamped; 0 without an I/O queue
	IOWait        float64 // W^io_b, seconds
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

// Run computes one tick of the flow (MS §7.2, §7.3, v0.3 MS §6.3) into out,
// one Output per journey of the input, whose Boxes slices it reuses when
// large enough. Each box is one processor queue: its classes' arrivals
// summed, served at their arrival-weighted mean CPU per call, the same
// queueing wait for every class; a box with I/O classes has an I/O queue
// after it. A box carrying a single class takes that class's CPU per call
// and computes every expression as v0.1 did, bit for bit; a chain computes
// as v0.3 did.
//
// Run changes nothing in the input: the caller carries each box's new
// backlog to the next tick and acts on the OOM signals. An invalid input, or
// a NaN or an infinity in an output, is an error; a non-finite output's
// error is a *detmath.NonFiniteError.
// @spec-link [[api_flow_step]]
func Run(in *Input, out []Output) error {
	in = withIndex(in)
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
		markTree(in, j, o.Boxes)
	}

	// Forward, box by box in index order: the classes' arrivals, then the
	// box's processor queue on their totals and each class's share of it,
	// then its I/O queue.
	for b := range in.Boxes {
		cpuStage(in, b, out)
		ioStage(in, b, out)
		lostStage(in, b, out)
	}

	// Backward along each path: holding times.
	for j := range in.Journeys {
		out[j].RTot = holdTimes(in.Journeys[j].Path, out[j].Boxes)
	}

	// Box by box: in-flight requests and memory.
	for b := range in.Boxes {
		memoryStage(in, b, out)
	}

	for j := range in.Journeys {
		jn := &in.Journeys[j]
		o := &out[j]
		o.Tick = in.Tick
		o.Arrivals = jn.Arrivals
		o.Activity = in.Activity
		o.Exposure = jn.Arrivals > 0
		o.Apdex, o.ErrorRate = apdexAndErrorRate(o.Exposure, o.PAdmit, o.RTot, jn.ApdexT, jn.Timeout, detmath.Exp)
		journey := 0 // unnamed when the tick has one
		if len(in.Journeys) > 1 {
			journey = j + 1
		}
		if err := checkOutput(o, journey); err != nil {
			return err
		}
	}
	return nil
}

// cpuStage sets the offered calls of every class box b carries, then runs
// the box's processor queue on the calls that reach it: their arrivals
// summed, served at their arrival-weighted mean CPU per call, the same wait
// for every class, the box's rejection share for every class. A class
// blocked before the queue (its box down, its call unreached, a write to a
// full disk) is offered but admitted nowhere. Object storage has no
// processor queue: its classes pass to the I/O queue whole.
// @spec-link [[rule_one_queue_per_box]]
// @spec-link [[rule_flow_reduces_to_single_class]]
// @spec-link [[rule_down_box_fails_every_request]]
// @spec-link [[rule_saturation_builds_backlog_then_rejects]]
func cpuStage(in *Input, b int, out []Output) {
	box := &in.Boxes[b]
	var lambda, work, cpuSum float64 // Λ_b, Σ λ_c · D_c, Σ D_c
	n := 0
	var only *Class
	eachClass(in, b, func(j, k int, cl *Class) {
		co := &out[j].Boxes[k]
		l := offered(&in.Journeys[j], out[j].Boxes, k)
		co.Arrivals = l
		cpuSum += cl.CPU
		n++
		only = cl
		if !blocked(box, cl) {
			lambda += l
			work += l * cl.CPU
		}
	})
	if !box.Serves {
		// Every request through it fails (e_b = 1); it holds no backlog.
		eachClass(in, b, func(j, _ int, _ *Class) { out[j].PAdmit = 0 })
		return
	}
	if box.ObjectStorage {
		eachClass(in, b, func(j, k int, cl *Class) {
			if co := &out[j].Boxes[k]; !blocked(box, cl) {
				co.Admitted, co.Share = co.Arrivals, 1
			} else {
				out[j].PAdmit = 0
			}
		})
		return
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
		switch {
		case blocked(box, cl):
			out[j].PAdmit = 0
		case n == 1:
			co.Admitted = adm
			co.Share = 1 - e
		default:
			co.Admitted = co.Arrivals * (1 - e)
			co.Share = 1 - e
		}
		co.Backlog = q
		co.Utilisation = rho
		co.Response = wait + cl.CPU
		co.Busy = busy
		out[j].PAdmit *= 1 - e
	})
}

// memoryStage sets box b's in-flight requests, Little's law over its
// classes, and its memory: its memory at idle plus, over its classes, the
// calls in flight times each class's memory per call. Without a class's own
// memory per call at the box, the expression is v0.3's. Object storage has
// no memory.
// @spec-link [[rule_request_holds_upstream_box]]
// @spec-link [[rule_out_of_memory_kill]]
// @spec-link [[specification_flow_memory_per_class]]
// @spec-link [[rule_step_memory_cost]]
// @spec-link [[rule_box_used_twice_counts_twice]]
func memoryStage(in *Input, b int, out []Output) {
	box := &in.Boxes[b]
	l, perClass := 0.0, false
	eachClass(in, b, func(j, k int, cl *Class) {
		co := &out[j].Boxes[k]
		l += co.Admitted * co.Hold
		perClass = perClass || cl.MemMB > 0
	})
	var mem float64
	switch {
	case box.ObjectStorage:
	case perClass:
		s := 0.0
		eachClass(in, b, func(j, k int, cl *Class) {
			co := &out[j].Boxes[k]
			m := cl.MemMB
			if m == 0 {
				m = box.MemPerInFlight
			}
			s += co.Admitted * co.Hold * m
		})
		mem = box.BaseMem + s
	default:
		mem = box.BaseMem + l*box.MemPerInFlight
	}
	oom := box.Serves && mem > box.RAM
	eachClass(in, b, func(j, k int, _ *Class) {
		co := &out[j].Boxes[k]
		co.InFlight = l
		co.Mem = mem
		co.OOM = oom
	})
}

// eachClass calls f on every class box b carries, journey by journey, in
// path order: the classes' order is fixed, so every sum over them is. With
// a class index it reads the box's list, in that same order.
// It reads the box's list in the class index, which Run lays out when the
// caller gives none; small enough to inline, so the closures given it are.
// @spec-link [[rule_box_used_twice_counts_twice]]
func eachClass(in *Input, b int, f func(j, k int, cl *Class)) {
	for _, r := range in.ByBox[b] {
		f(r.J, r.K, &in.Journeys[r.J].Path[r.K])
	}
}

// withIndex returns in when it has a class index, else a copy of it with
// one laid out by scanning the journeys, a class whose box is not the
// input's left out for checkInput to refuse.
func withIndex(in *Input) *Input {
	if in.ByBox != nil {
		return in
	}
	cp := *in
	cp.ByBox = make([][]ClassRef, len(in.Boxes))
	for j := range in.Journeys {
		for k, c := range in.Journeys[j].Path {
			if c.Box >= 0 && c.Box < len(in.Boxes) {
				cp.ByBox[c.Box] = append(cp.ByBox[c.Box], ClassRef{J: j, K: k})
			}
		}
	}
	return &cp
}

// apdexAndErrorRate returns the tick's Apdex and error rate, the response
// time treated as exponential with mean rTot. Without exposure both are
// undefined (0 here); when no request gets through, the Apdex is 0 and the
// error rate 1, and exp is not called. exp is detmath.Exp; a test passes
// another to count its calls.
// @spec-link [[rule_down_box_fails_every_request]]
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

// finite reports v neither NaN nor an infinity: v−v is 0 for a finite v,
// NaN for any other.
func finite(v float64) bool {
	return v-v == 0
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
		if err := checkBox(&in.Boxes[i], i+1, bad); err != nil {
			return err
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
			if err := checkClass(in, jn.Path, k, journey, bad); err != nil {
				return err
			}
		}
	}
	if err := checkIndex(in, bad); err != nil {
		return err
	}
	for b := range in.Boxes {
		if len(in.ByBox[b]) == 0 {
			return bad("box %d: carries no call class", b+1)
		}
	}
	return nil
}

// checkIndex checks the class index, when there is one: a list per box,
// each its own classes in strictly increasing journey then step order, and
// every class of the input listed, so each exactly once.
func checkIndex(in *Input, bad func(string, ...any) error) error {
	if in.ByBox == nil {
		return nil
	}
	if len(in.ByBox) != len(in.Boxes) {
		return bad("class index: %d boxes for %d", len(in.ByBox), len(in.Boxes))
	}
	listed, classes := 0, 0
	for b, refs := range in.ByBox {
		if i := badIndexEntry(in, b, refs); i >= 0 {
			r := refs[i]
			return bad("class index: box %d: entry %d (journey %d step %d) is not its next class", b+1, i+1, r.J+1, r.K+1)
		}
		listed += len(refs)
	}
	for j := range in.Journeys {
		classes += len(in.Journeys[j].Path)
	}
	if listed != classes {
		return bad("class index: %d classes of %d", listed, classes)
	}
	return nil
}

// badIndexEntry returns the index of the first entry of box b's list that
// is not one of its classes after the entry before it, −1 for none.
func badIndexEntry(in *Input, b int, refs []ClassRef) int {
	for i, r := range refs {
		ok := r.J >= 0 && r.J < len(in.Journeys) && r.K >= 0 && r.K < len(in.Journeys[r.J].Path) &&
			in.Journeys[r.J].Path[r.K].Box == b
		if ok && i > 0 {
			p := refs[i-1]
			ok = p.J < r.J || (p.J == r.J && p.K < r.K)
		}
		if !ok {
			return i
		}
	}
	return -1
}

// checkBox checks box number box (from 1) of the input.
func checkBox(b *Box, box int, bad func(string, ...any) error) error {
	if !b.ObjectStorage {
		switch {
		case b.VCPUs < 1:
			return bad("box %d: %d vCPUs: must be at least 1", box, b.VCPUs)
		case !finitePositive(b.RAM):
			return bad("box %d: RAM %v: must be finite and positive", box, b.RAM)
		case b.Latency != 0:
			return bad("box %d: latency %v: only object storage has one", box, b.Latency)
		}
	}
	switch {
	case !finiteNonNegative(b.RAM):
		return bad("box %d: RAM %v: must be finite and non-negative", box, b.RAM)
	case !finiteNonNegative(b.BaseMem):
		return bad("box %d: memory at idle %v: must be finite and non-negative", box, b.BaseMem)
	case !finiteNonNegative(b.MemPerInFlight):
		return bad("box %d: memory per in-flight request %v: must be finite and non-negative", box, b.MemPerInFlight)
	case !finiteNonNegative(b.MaxQueue):
		return bad("box %d: maximum queue %v: must be finite and non-negative", box, b.MaxQueue)
	case !finiteNonNegative(b.Backlog) || b.Backlog > b.MaxQueue:
		return bad("box %d: backlog %v: must be within [0, %v]", box, b.Backlog, b.MaxQueue)
	}
	return checkBoxIO(b, box, bad)
}

// checkBoxIO checks box number box's disk and object storage figures.
func checkBoxIO(b *Box, box int, bad func(string, ...any) error) error {
	switch {
	case !finiteNonNegative(b.IOPS) || !finiteNonNegative(b.MBps) || (b.IOPS > 0) != (b.MBps > 0):
		return bad("box %d: I/O capacity %v IOPS, %v MB/s: both finite and positive, or both 0", box, b.IOPS, b.MBps)
	case b.ObjectStorage && !hasIO(b):
		return bad("box %d: object storage without I/O capacity", box)
	case !finiteNonNegative(b.Latency):
		return bad("box %d: latency %v: must be finite and non-negative", box, b.Latency)
	case !finiteNonNegative(b.IOBacklog) || b.IOBacklog > b.MaxQueue || (b.IOBacklog > 0 && !hasIO(b)):
		return bad("box %d: I/O backlog %v: must be within [0, %v], and 0 without I/O", box, b.IOBacklog, b.MaxQueue)
	}
	return nil
}

// checkClass checks class k of a journey's path (journey numbered from 1).
func checkClass(in *Input, path []Class, k, journey int, bad func(string, ...any) error) error {
	cl := &path[k]
	step := k + 1
	switch {
	case cl.Box < 0 || cl.Box >= len(in.Boxes):
		return bad("journey %d step %d: box index %d: no such box", journey, step, cl.Box)
	case cl.Caller < 0 || cl.Caller > k:
		return bad("journey %d step %d: caller %d: must name an earlier step, or 0 for the one before", journey, step, cl.Caller)
	case k == 0 && cl.Calls != 1:
		return bad("journey %d step 1: calls %v: the first step is called once per request", journey, cl.Calls)
	case !finitePositive(cl.Calls):
		return bad("journey %d step %d: calls %v: must be finite and positive", journey, step, cl.Calls)
	case !finiteNonNegative(cl.IOOps):
		return bad("journey %d step %d: I/O operations %v: must be finite and non-negative", journey, step, cl.IOOps)
	case !finiteNonNegative(cl.IOKB):
		return bad("journey %d step %d: I/O size %v KB: must be finite and non-negative", journey, step, cl.IOKB)
	case !finiteNonNegative(cl.Lost) || cl.Lost > 1:
		return bad("journey %d step %d: lost share %v: must be within [0, 1]", journey, step, cl.Lost)
	case !finiteNonNegative(cl.MemMB):
		return bad("journey %d step %d: memory per call %v: must be finite and non-negative", journey, step, cl.MemMB)
	}
	if err := checkBackEdge(cl, k, journey, bad); err != nil {
		return err
	}
	return checkClassTree(in, path, k, journey, bad)
}

// checkBackEdge checks class k's back-edge fields: only a later step is a
// back edge, and only a back edge has previous calls, finite and
// non-negative.
func checkBackEdge(cl *Class, k, journey int, bad func(string, ...any) error) error {
	step := k + 1
	switch {
	case k == 0 && cl.Back:
		return bad("journey %d step 1: the first step has no caller to call back", journey)
	case !cl.Back && cl.Prev != 0:
		return bad("journey %d step %d: previous calls %v: only a back edge has them", journey, step, cl.Prev)
	case !finiteNonNegative(cl.Prev):
		return bad("journey %d step %d: previous calls %v: must be finite and non-negative", journey, step, cl.Prev)
	}
	return nil
}

// checkClassTree checks class k's place in its tree and its costs at its
// box.
// @spec-link [[specification_flow_call_tree]]
func checkClassTree(in *Input, path []Class, k, journey int, bad func(string, ...any) error) error {
	cl := &path[k]
	step := k + 1
	box := &in.Boxes[cl.Box]
	if p := callerOf(path, k); p >= 0 {
		caller := path[p].Box
		switch {
		case cl.Back && cl.Box > caller:
			return bad("journey %d step %d: a back edge's box comes at or before its caller's in index order", journey, step)
		case !cl.Back && cl.Box <= caller:
			return bad("journey %d step %d: box index %d: a class's box comes after its caller's in index order", journey, step, cl.Box)
		case in.Boxes[caller].ObjectStorage:
			return bad("journey %d step %d: called from step %d: object storage is a leaf", journey, step, p+1)
		}
	}
	switch {
	case box.ObjectStorage && !(cl.IOOps > 0):
		return bad("journey %d step %d: I/O operations %v: a call to object storage reads or writes", journey, step, cl.IOOps)
	case box.ObjectStorage && !finiteNonNegative(cl.CPU):
		return bad("journey %d step %d: CPU per call %v: must be finite and non-negative", journey, step, cl.CPU)
	case !box.ObjectStorage && !finitePositive(cl.CPU):
		return bad("journey %d step %d: CPU per call %v: must be finite and positive", journey, step, cl.CPU)
	}
	return nil
}

// checkOutput fails loud on a NaN or an infinity in any of a journey's
// outputs (MS §6.5, rule 5), naming the tick, the layer and the quantity,
// prefixed with the journey when the tick has several (journey, from 1; 0
// for none). The prefix is only written on a failure.
func checkOutput(out *Output, journey int) error {
	for n, v := range [...]float64{out.Arrivals, out.PAdmit, out.RTot, out.Apdex, out.ErrorRate} {
		if !finite(v) {
			return detmath.CheckFinite(out.Tick, Layer, journeyPrefix(journey)+journeyQuantities[n], v)
		}
	}
	for i := range out.Boxes {
		o := &out.Boxes[i]
		for n, v := range [...]float64{o.Share, o.Arrivals, o.Admitted, o.Backlog, o.Utilisation, o.Response,
			o.Busy, o.Hold, o.InFlight, o.Mem, o.IOBacklog, o.IOUtilisation, o.IOWait} {
			if !finite(v) {
				return detmath.CheckFinite(out.Tick, Layer, fmt.Sprintf("%sstep %d %s", journeyPrefix(journey), i+1, stepQuantities[n]), v)
			}
		}
	}
	return nil
}

// The names checkOutput gives the quantities it checks, in its order; only
// a failure reads them.
var (
	journeyQuantities = [...]string{"lambda_1", "p_admit", "R_tot", "X", "err"}
	stepQuantities    = [...]string{"a", "lambda", "lambda_adm", "Q", "rho", "R", "busy", "hold", "L", "mem", "Q_io", "rho_io", "W_io"}
)

// journeyPrefix names journey (from 1) in an error, nothing for 0.
func journeyPrefix(journey int) string {
	if journey == 0 {
		return ""
	}
	return fmt.Sprintf("journey %d ", journey)
}

// lostStage fails, at box b, the lost share of the calls its classes
// admitted (MS v0.5 §19): a class's admitted calls and admitted share are
// multiplied by 1 − Lost, and the journey's admitted share with them. A
// class blocked before any queue, or without a lost share, is left as it is.
func lostStage(in *Input, b int, out []Output) {
	box := &in.Boxes[b]
	if !box.Serves {
		return
	}
	eachClass(in, b, func(j, k int, cl *Class) {
		if cl.Lost <= 0 || blocked(box, cl) {
			return
		}
		co := &out[j].Boxes[k]
		co.Admitted *= 1 - cl.Lost
		co.Share *= 1 - cl.Lost
		out[j].PAdmit *= 1 - cl.Lost
	})
}
