package flow

import (
	"reflect"
	"strings"
	"testing"
)

// treeBox is a serving box with room enough not to reject at the tests'
// loads.
func treeBox() Box {
	return Box{Serves: true, VCPUs: 4, RAM: 1e6, BaseMem: 100, MemPerInFlight: 1, MaxQueue: 1e4}
}

// treeInput is a gateway (box 0) calling an account service (box 1), which
// calls its database (box 3), then a catalogue (box 2):
//
//	0 gateway ─┬─ 1 accounts ── 3 accounts database
//	           └─ 2 catalogue
//
// The path lists the classes in step order: gateway, accounts, catalogue,
// accounts database; the catalogue's caller is the gateway, the database's
// the accounts service.
func treeInput() Input {
	return Input{
		Activity: 1,
		Boxes:    []Box{treeBox(), treeBox(), treeBox(), treeBox()},
		Journeys: []Journey{{Arrivals: 100, ApdexT: 0.3, Timeout: 3, Path: []Class{
			{Box: 0, CPU: 0.002, Calls: 1},
			{Box: 1, CPU: 0.003, Calls: 1, Caller: 1},
			{Box: 2, CPU: 0.001, Calls: 2, Caller: 1},
			{Box: 3, CPU: 0.004, Calls: 3, Caller: 2},
		}}},
	}
}

func runTree(t *testing.T, in *Input) []Output {
	t.Helper()
	out := make([]Output, len(in.Journeys))
	if err := Run(in, out); err != nil {
		t.Fatal(err)
	}
	return out
}

// @test-link [[specification_flow_call_tree]]
// @test-link [[req_flow_model]]
// @test-link [[rule_request_holds_upstream_box]]
func TestTreeArrivalsAndHold(t *testing.T) {
	in := treeInput()
	o := runTree(t, &in)[0]
	gw, acc, cat, db := o.Boxes[0], o.Boxes[1], o.Boxes[2], o.Boxes[3]
	if acc.Arrivals != gw.Admitted*1 || cat.Arrivals != gw.Admitted*2 || db.Arrivals != acc.Admitted*3 {
		t.Errorf("arrivals: accounts %v, catalogue %v, database %v from gateway %v and accounts %v",
			acc.Arrivals, cat.Arrivals, db.Arrivals, gw.Admitted, acc.Admitted)
	}
	for k, b := range o.Boxes {
		if !b.Reached || b.Down || b.Share != 1 {
			t.Errorf("step %d: reached %v, down %v, a_n %v; want reached, up, 1", k+1, b.Reached, b.Down, b.Share)
		}
	}
	// hold_n = R_n, then each reached child in list order.
	if db.Hold != db.Response || acc.Hold != acc.Response+3*db.Hold || cat.Hold != cat.Response {
		t.Errorf("holds: accounts %v, catalogue %v, database %v", acc.Hold, cat.Hold, db.Hold)
	}
	if want := gw.Response + 1*acc.Hold + 2*cat.Hold; gw.Hold != want || o.RTot != want {
		t.Errorf("gateway hold %v, R_tot %v; want %v", gw.Hold, o.RTot, want)
	}
	if o.PAdmit != 1 {
		t.Errorf("p_admit %v, want 1", o.PAdmit)
	}
}

// @test-link [[rule_call_children_sequential_and_hard]]
// @test-link [[rule_failure_follows_call_tree]]
// @test-link [[specification_flow_call_tree]]
func TestTreeSiblingStopsAfterDownSubtree(t *testing.T) {
	in := treeInput()
	in.Boxes[3].Serves = false // the accounts database
	o := runTree(t, &in)[0]
	gw, acc, cat, db := o.Boxes[0], o.Boxes[1], o.Boxes[2], o.Boxes[3]
	if !db.Down || !acc.Down || !gw.Down {
		t.Errorf("down: gateway %v, accounts %v, database %v; want all", gw.Down, acc.Down, db.Down)
	}
	if cat.Reached || cat.Arrivals != 0 || cat.Admitted != 0 || cat.Busy != 0 {
		t.Errorf("catalogue after a down subtree: reached %v, arrivals %v, admitted %v, busy %v; want none",
			cat.Reached, cat.Arrivals, cat.Admitted, cat.Busy)
	}
	if cat.Hold != cat.Response || gw.Hold != gw.Response+acc.Hold {
		t.Errorf("an unreached child holds nothing: gateway %v = %v + %v?", gw.Hold, gw.Response, acc.Hold)
	}
	if !(acc.Arrivals > 0) || !(acc.Admitted > 0) || db.Admitted != 0 || db.Share != 0 {
		t.Errorf("accounts arrivals %v admitted %v, database admitted %v a_n %v", acc.Arrivals, acc.Admitted, db.Admitted, db.Share)
	}
	if o.PAdmit != 0 || o.Apdex != 0 || o.ErrorRate != 1 {
		t.Errorf("p_admit %v, X %v, err %v; want 0, 0, 1", o.PAdmit, o.Apdex, o.ErrorRate)
	}

	// The catalogue down, after the accounts subtree: the earlier sibling
	// is still called, and the request fails.
	in = treeInput()
	in.Boxes[2].Serves = false
	o = runTree(t, &in)[0]
	if !o.Boxes[1].Reached || !(o.Boxes[3].Arrivals > 0) || !o.Boxes[2].Reached || o.PAdmit != 0 {
		t.Errorf("a later sibling down: accounts reached %v, database arrivals %v, p_admit %v",
			o.Boxes[1].Reached, o.Boxes[3].Arrivals, o.PAdmit)
	}
}

// @test-link [[rule_call_children_sequential_and_hard]]
// @test-link [[specification_flow_call_tree]]
func TestTreeSiblingCalledAfterQueueRejection(t *testing.T) {
	in := treeInput()
	in.Boxes[1].VCPUs = 1
	in.Boxes[1].MaxQueue = 0 // the accounts service rejects past μ
	in.Journeys[0].Arrivals = 1000
	o := runTree(t, &in)[0]
	acc, cat := o.Boxes[1], o.Boxes[2]
	if !(acc.Share < 1) || acc.Down {
		t.Fatalf("accounts: a_n %v, down %v; want rejections, not down", acc.Share, acc.Down)
	}
	if !cat.Reached || cat.Arrivals != o.Boxes[0].Admitted*2 {
		t.Errorf("catalogue after a rejecting sibling: reached %v, arrivals %v", cat.Reached, cat.Arrivals)
	}
	if !(o.PAdmit < 1) || !(o.PAdmit > 0) {
		t.Errorf("p_admit %v, want within (0, 1)", o.PAdmit)
	}
}

// A call that cannot reach its box fails its journey and stops its later
// siblings; the box serves its other calls.
//
// @test-link [[rule_reach_per_call]]
// @test-link [[rule_failure_follows_call_tree]]
// @test-link [[specification_flow_call_tree]]
func TestTreeUnreachedCall(t *testing.T) {
	in := treeInput()
	in.Journeys = append(in.Journeys, Journey{Arrivals: 10, ApdexT: 0.3, Timeout: 3, Path: []Class{
		{Box: 1, CPU: 0.003, Calls: 1},
		{Box: 3, CPU: 0.004, Calls: 1},
	}})
	in.Journeys[0].Path[3].Unreached = true // the accounts service cannot reach its database
	out := runTree(t, &in)
	o := out[0]
	if !o.Boxes[3].Down || o.Boxes[3].Admitted != 0 || o.Boxes[2].Reached || o.PAdmit != 0 {
		t.Errorf("unreached call: database down %v admitted %v, catalogue reached %v, p_admit %v",
			o.Boxes[3].Down, o.Boxes[3].Admitted, o.Boxes[2].Reached, o.PAdmit)
	}
	other := out[1]
	if other.PAdmit != 1 || other.Boxes[1].Admitted != other.Boxes[1].Arrivals {
		t.Errorf("the database's other call: p_admit %v, admitted %v of %v", other.PAdmit, other.Boxes[1].Admitted, other.Boxes[1].Arrivals)
	}
	// The unreached call does not load the database's queue.
	if want := other.Boxes[1].Admitted * 0.004 / 4; !closeTo(other.Boxes[1].Busy, want) {
		t.Errorf("database busy %v, want %v from the reached call alone", other.Boxes[1].Busy, want)
	}
}

// A box appearing twice in a tree carries both classes in its one queue.
//
// @test-link [[rule_box_used_twice_counts_twice]]
// @test-link [[specification_flow_call_tree]]
func TestTreeBoxUsedTwice(t *testing.T) {
	// The gateway calls the accounts service and the catalogue, and both
	// call one cache (box 3).
	twice := Input{
		Activity: 1,
		Boxes:    []Box{treeBox(), treeBox(), treeBox(), treeBox()},
		Journeys: []Journey{{Arrivals: 50, ApdexT: 0.3, Timeout: 3, Path: []Class{
			{Box: 0, CPU: 0.002, Calls: 1},
			{Box: 1, CPU: 0.003, Calls: 1, Caller: 1},
			{Box: 3, CPU: 0.001, Calls: 1, Caller: 2},
			{Box: 2, CPU: 0.001, Calls: 1, Caller: 1},
			{Box: 3, CPU: 0.001, Calls: 1, Caller: 4},
		}}},
	}
	once := twice
	once.Journeys = []Journey{twice.Journeys[0]}
	once.Journeys[0].Path = append([]Class(nil), twice.Journeys[0].Path[:4]...)

	t2 := runTree(t, &twice)[0]
	t1 := runTree(t, &once)[0]
	a, b := t2.Boxes[2], t2.Boxes[4]
	if a.Backlog != b.Backlog || a.Utilisation != b.Utilisation || a.Busy != b.Busy || a.InFlight != b.InFlight || a.Mem != b.Mem {
		t.Errorf("the cache's two classes see different box figures: %+v against %+v", a, b)
	}
	if a.Response != b.Response {
		t.Errorf("the same CPU per call at one queue: responses %v and %v", a.Response, b.Response)
	}
	if want := 2 * t1.Boxes[2].Busy; !closeTo(a.Busy, want) {
		t.Errorf("cache busy %v called twice, want twice %v", a.Busy, t1.Boxes[2].Busy)
	}
	if !(a.InFlight >= 2*t1.Boxes[2].InFlight) || !(a.Mem-100 >= 2*(t1.Boxes[2].Mem-100)) {
		t.Errorf("cache in flight %v, memory %v; want at least twice %v, %v",
			a.InFlight, a.Mem, t1.Boxes[2].InFlight, t1.Boxes[2].Mem)
	}
}

// A chain written with explicit callers computes as one without, bit for bit.
//
// @test-link [[specification_flow_call_tree]]
// @test-link [[rule_more_boxes_changes_nothing_for_old_games]]
func TestTreeExplicitChainIsAChain(t *testing.T) {
	v := v01Input()
	implicit := classes(&v)
	explicit := classes(&v)
	for k := 1; k < len(explicit.Journeys[0].Path); k++ {
		explicit.Journeys[0].Path[k].Caller = k // the class just before
	}
	a, b := runTree(t, &implicit), runTree(t, &explicit)
	if d := diffBits(reflect.ValueOf(a), reflect.ValueOf(b), "Output"); d != "" {
		t.Error(d)
	}
}

// @test-link [[specification_flow_call_tree]]
// @test-link [[api_flow_step]]
func TestTreeInvalidInputRefused(t *testing.T) {
	cases := []struct {
		name string
		edit func(*Input)
		want string
	}{
		{"a first step with a caller", func(in *Input) { in.Journeys[0].Path[0].Caller = 1 }, "journey 1 step 1: caller 1"},
		{"a caller after the step", func(in *Input) { in.Journeys[0].Path[1].Caller = 3 }, "journey 1 step 2: caller 3"},
		{"a negative caller", func(in *Input) { in.Journeys[0].Path[1].Caller = -1 }, "journey 1 step 2: caller -1"},
		{"a box before its caller's", func(in *Input) {
			in.Journeys[0].Path[3].Box = 0
		}, "journey 1 step 4: box index 0: a class's box comes after its caller's in index order"},
		{"negative memory per call", func(in *Input) { in.Journeys[0].Path[1].MemMB = -1 }, "journey 1 step 2: memory per call"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := treeInput()
			c.edit(&in)
			err := Run(&in, make([]Output, 1))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want one naming %q", err, c.want)
			}
		})
	}
}
