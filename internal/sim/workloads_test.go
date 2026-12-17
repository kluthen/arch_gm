package sim

import (
	"bytes"
	"slices"
	"testing"
)

// The six-box fixture's workloads, in file order, and their blocks.
const (
	nightly  = 0
	webhooks = 1

	nightlyBlock = `    - id: nightly-batch
      label: "Nightly invoice run"
      driver: {kind: scheduled, rate: 20, every: "1d", at: "2027-01-04T02:00:00Z", runs_for: "2h"}
      steps:
        - {box: db-main-1, cpu_ms: 30, io_ops: 40, io_kb: 64}
`
	webhooksDriver = "driver: {kind: per_active_customer, segments: [bakeries, cafes], rate: 0.002}"
	// floodDriver sends the gateway more webhooks than it serves.
	floodDriver = "driver: {kind: steady, rate: 2000}"
)

// omniscient is the omniscient value of the observable of that name.
func omniscient(t testing.TB, g *Game, name string) Value {
	t.Helper()
	i, ok := g.Lookup(name)
	if !ok {
		t.Fatalf("no observable %s", name)
	}
	return g.OmniscientValue(i)
}

// stepTill runs g up to tick at.
func stepTill(t testing.TB, g *Game, at int64) {
	t.Helper()
	step(t, g, at-g.Tick())
}

// A nightly workload loads the main database only in its window, 02:00 to
// 04:00 UTC: its class there is offered its rate, and the database is
// busier than without it; outside the window it is offered nothing and
// the database's figures are those of the game without it.
//
// @test-link [[rule_workload_drivers]]
// @test-link [[rule_workloads_beyond_customers]]
// @test-link [[specification_sim_class_index]]
func TestNightlyWorkloadLoadsTheDatabaseInItsWindow(t *testing.T) {
	g := fixtureGame(t, sixBoxes)
	without := fixtureGame(t, sixBoxes, nightlyBlock, "")
	db := boxIndex(t, g, "db-main-1")
	busy := func(g *Game) float64 {
		return g.traffic.BoxOut(db).Utilisation
	}
	for _, c := range []struct {
		name string
		at   int64
		in   bool
	}{
		{"01:59", tickAt(5, 1, 59), false},
		{"02:00", tickAt(5, 2, 0), true},
		{"03:59", tickAt(5, 3, 59), true},
		{"04:00", tickAt(5, 4, 0), false},
	} {
		stepTill(t, g, c.at+1)
		stepTill(t, without, c.at+1)
		offered := g.traffic.Outputs()[g.place(g.workloads.Workload(nightly).Tree())].Boxes[0].Arrivals
		switch {
		case c.in && (offered != 20 || busy(g) <= busy(without)):
			t.Errorf("%s, in the window: offered %v, the database's utilisation %v against %v without it; want 20, higher",
				c.name, offered, busy(g), busy(without))
		case !c.in && (offered != 0 || busy(g) != busy(without)):
			t.Errorf("%s, outside the window: offered %v, the database's utilisation %v against %v without it; want 0, equal",
				c.name, offered, busy(g), busy(without))
		}
	}
	stepTill(t, g, tickAt(5, 3, 0))
	if v := omniscient(t, g, "workload.nightly-batch.rate"); !v.Data || v.Float != 20 {
		t.Errorf("workload.nightly-batch.rate in the window: %+v, want 20", v)
	}
	if v := omniscient(t, g, "workload.nightly-batch.success"); !v.Data || v.Float != 1 {
		t.Errorf("workload.nightly-batch.success in the window: %+v, want 1", v)
	}
	stepTill(t, g, tickAt(5, 5, 0))
	if v := omniscient(t, g, "workload.nightly-batch.success"); v.Data {
		t.Errorf("workload.nightly-batch.success outside the window: %+v, want no data", v)
	}
}

// A webhook source's lost events rise when the gateway it enters
// saturates: none while it serves them all, then the events it rejects,
// the arrivals its success share leaves out.
//
// @test-link [[rule_third_party_events_lost_when_rejected]]
// @test-link [[specification_scenario_third_parties]]
func TestWebhookLostEventsRiseWhenItsBoxSaturates(t *testing.T) {
	g := fixtureGame(t, sixBoxes)
	stepTill(t, g, tickAt(5, 10, 0))
	if v := omniscient(t, g, "third_party.payment-provider.lost"); !v.Data || v.Float != 0 {
		t.Errorf("lost events while the gateway serves: %+v, want 0", v)
	}
	if v := omniscient(t, g, "workload.webhooks.success"); !v.Data || v.Float != 1 {
		t.Errorf("the webhooks' success while the gateway serves: %+v, want 1", v)
	}
	flood := fixtureGame(t, sixBoxes, webhooksDriver, floodDriver)
	stepTill(t, flood, tickAt(5, 10, 0))
	lost := omniscient(t, flood, "third_party.payment-provider.lost")
	rate := omniscient(t, flood, "workload.webhooks.rate")
	success := omniscient(t, flood, "workload.webhooks.success")
	if !lost.Data || lost.Float <= 0 || !success.Data || success.Float >= 1 {
		t.Fatalf("the gateway saturated: lost %+v, success %+v; want events lost, a success under 1", lost, success)
	}
	if want := rate.Float * secondsPerMinute * (1 - success.Float); !near(lost.Float, want, 1e-9*want) {
		t.Errorf("lost %v, want the minute's arrivals not succeeding, %v", lost.Float, want)
	}
}

// A scenario with no workload and no third party has no workloads section
// and none of their state or observables.
//
// @test-link [[specification_state_workloads_section]]
// @test-link [[rule_more_boxes_changes_nothing_for_old_games]]
func TestNoWorkloadNoChange(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	if slices.Contains(g.optional, workloadsSection) || g.workloads.Len() > 0 || g.workloads.ThirdPartyLen() > 0 {
		t.Error("a game without workloads has their section or their state")
	}
	for _, o := range g.Observables() {
		if bytes.HasPrefix([]byte(o.Name), []byte("workload.")) || bytes.HasPrefix([]byte(o.Name), []byte("third_party.")) {
			t.Errorf("observable %s in a game without workloads", o.Name)
		}
	}
	if s := fixtureGame(t, sixBoxes); !slices.Contains(s.optional, workloadsSection) {
		t.Error("the six-box game has no workloads section")
	}
}

// A save taken mid-minute restores each workload's arrivals and successes
// and each third party's lost events: the minute ends with the same
// figures, and the same state, as the uninterrupted game's.
//
// @test-link [[specification_state_workloads_section]]
// @test-link [[rule_third_party_events_lost_when_rejected]]
func TestWorkloadsSaveMidMinute(t *testing.T) {
	g := fixtureGame(t, sixBoxes, webhooksDriver, floodDriver)
	stepTill(t, g, tickAt(5, 2, 30)+25)
	if g.workloads.Workload(webhooks).Arrived() == 0 || g.workloads.ThirdParty(0).Lost() == 0 || g.workloads.Workload(nightly).Arrived() == 0 {
		t.Fatal("mid-minute, nothing summed yet")
	}
	r := restored(t, g)
	end := tickAt(5, 2, 31)
	stepTill(t, g, end)
	stepTill(t, r, end)
	for _, name := range []string{
		"workload.nightly-batch.rate", "workload.nightly-batch.success",
		"workload.webhooks.rate", "workload.webhooks.success", "workload.health-checks.rate",
		"third_party.payment-provider.lost",
	} {
		if a, b := omniscient(t, g, name), omniscient(t, r, name); a != b {
			t.Errorf("%s: %+v uninterrupted, %+v restored", name, a, b)
		}
	}
	if g.Hash() != r.Hash() {
		t.Error("the restored game's state differs at the minute's end")
	}
	if again := restored(t, r); omniscient(t, again, "third_party.payment-provider.lost") != omniscient(t, r, "third_party.payment-provider.lost") {
		t.Error("the restored outputs lose the last minute's lost events")
	}
}

// The workloads section refuses a count negative or not finite.
//
// @test-link [[specification_state_workloads_section]]
func TestWorkloadsSectionRefusesBadCounts(t *testing.T) {
	g := fixtureGame(t, sixBoxes)
	stepTill(t, g, tickAt(5, 2, 30)+10)
	state := g.Encode()
	// The section is the last; the third party's lost events its last float.
	for _, bad := range []uint64{0xbff0000000000000 /* −1 */, 0x7ff0000000000000 /* +Inf */, 0x7ff8000000000001 /* NaN */} {
		b := slices.Clone(state)
		for i := range 8 {
			b[len(b)-8+i] = byte(bad >> (8 * i))
		}
		if _, err := Restore(g.sc, g.set, b, g.EncodeOutputs()); err == nil {
			t.Errorf("lost events %#x: restored", bad)
		}
	}
}

// A workload's call whose box comes before its caller's is a back edge:
// offered its caller's admitted calls of the previous tick, kept across a
// save.
//
// @test-link [[specification_sim_class_index]]
// @test-link [[rule_circular_dependencies]]
func TestWorkloadBackEdge(t *testing.T) {
	sync := `    - id: sync
      label: "Payments sync"
      driver: {kind: steady, rate: 5}
      steps:
        - {box: service-c-1, cpu_ms: 1}
        - {box: api-gateway-1, cpu_ms: 1}
    - id: health-checks
`
	g := fixtureGame(t, sixBoxes, "    - id: health-checks\n", sync)
	w := g.workloads.Workload(2)
	back := g.traffic.BackStep(w.Tree(), 1) // traffic's copy of the path (spec D618)
	if w.ID() != "sync" || !back || g.backOf(w.Tree()) == nil {
		t.Fatalf("workload %s: back edge %v", w.ID(), back)
	}
	stepTill(t, g, 1)
	if got := g.traffic.Outputs()[g.place(w.Tree())].Boxes[1].Arrivals; got != 0 {
		t.Errorf("the back edge at the first tick: offered %v, want 0", got)
	}
	stepTill(t, g, 2)
	if got := g.traffic.Outputs()[g.place(w.Tree())].Boxes[1].Arrivals; got != 5 {
		t.Errorf("the back edge at the second tick: offered %v, want the previous tick's 5", got)
	}
	r := restored(t, g)
	stepTill(t, g, 3)
	stepTill(t, r, 3)
	if g.Hash() != r.Hash() || r.backOf(r.workloads.Workload(2).Tree())[1] != 5 {
		t.Error("the back edge's previous admitted calls are lost across a save")
	}
}

// A workload on a map with a hardware block builds, its call to a site box
// marked for reach once laid out: the hardware's first reach, built before
// the layout, has no workload class to mark yet.
//
// @test-link [[rule_workloads_beyond_customers]]
func TestWorkloadOnAMapWithHardware(t *testing.T) {
	g := newHardwareGame(t, Options{}, "    - {from: app, to: db}\n", `    - {from: app, to: db}
  workloads:
    - id: sync
      label: "Nightly sync"
      driver: {kind: steady, rate: 2}
      steps:
        - {box: app, cpu_ms: 1}
        - {box: db, cpu_ms: 1}
`)
	w := g.workloads.Workload(0)
	if g.place(w.Tree()) < 0 {
		t.Fatal("the workload is not laid out")
	}
	stepTill(t, g, 1)
	if got := g.traffic.Outputs()[g.place(w.Tree())].Boxes[0].Arrivals; got != 2 {
		t.Errorf("the workload's first step offered %v, want its rate 2", got)
	}
}

// A box only a workload calls has its own calls, admitted calls and
// response: its workload's class's, never a mean over no class.
//
// @test-link [[rule_workloads_beyond_customers]]
func TestBoxOnlyAWorkloadCalls(t *testing.T) {
	g := fixtureGame(t, sixBoxes,
		`    - {id: db-auth-1,     kind: database, label: "Auth database", size: db-1, data: {id: accounts, gb: 2}}
`, `    - {id: db-auth-1,     kind: database, label: "Auth database", size: db-1, data: {id: accounts, gb: 2}}
    - {id: batch-1,       kind: server,   label: "Batch",         size: vm-1}
`,
		"    - id: health-checks\n", `    - id: batch
      label: "Batch run"
      driver: {kind: steady, rate: 3}
      steps:
        - {box: batch-1, cpu_ms: 10}
    - id: health-checks
`,
		"    db-auth-1: [db-1]\n", "    db-auth-1: [db-1]\n    batch-1: [vm-1]\n")
	stepTill(t, g, 1)
	for name, want := range map[string]float64{"batch-1.calls": 3, "batch-1.admitted_calls": 3} {
		if v := omniscient(t, g, name); !v.Data || v.Float != want {
			t.Errorf("%s %+v; want %v", name, v, want)
		}
	}
	if v := omniscient(t, g, "batch-1.response"); !v.Data || !(v.Float > 0) {
		t.Errorf("batch-1.response %+v; want its class's response", v)
	}
}
