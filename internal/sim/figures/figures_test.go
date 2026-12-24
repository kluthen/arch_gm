package figures

import (
	"math"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	"github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/site"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// The rig's boxes: app is called by the one tree, spare by none, store has
// no memory model and no tree.
const (
	app = iota
	spare
	store
	boxCount
)

// The boxes' sizes and base memory, in MB.
const (
	ramMB  = 2048
	baseMB = 512
)

// kind is a component whose boxes have the profile and the base memory.
type kind struct {
	registry.Component
	prof registry.Profile
	base int64
}

func (k kind) Profile() registry.Profile { return k.prof }

func (k kind) Box(registry.Block) registry.BoxSpec {
	return registry.BoxSpec{BaseMemMB: k.base, MemPerInflightMB: 2, MaxQueue: 100}
}

// rig is the figures over real boxes, their life and a flow's plan, all the
// boxes in the cloud and up.
type rig struct {
	figures Figures
	fleet   boxes.Fleet
	life    boxlife.Boxlife
	traffic traffic.Traffic
	tree    traffic.Handle
	tick    int64
}

// newRig builds the rig, the spare box's RAM as given.
func newRig(t *testing.T, spareRAM int64) *rig {
	t.Helper()
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	kinds := registry.New[registry.Component]("component")
	host := registry.Profile{CPU: true, Memory: true, Caller: true, Entry: true}
	for _, e := range []registry.Entry[registry.Component]{
		{Name: "host", Impl: kind{prof: host, base: baseMB}},
		{Name: "bucket", Impl: kind{prof: registry.Profile{IO: true, Space: true}}},
	} {
		if err := kinds.Register(e); err != nil {
			t.Fatal(err)
		}
	}
	sc := &scenario.Scenario{}
	sc.Catalogue.Sizes = []scenario.Size{{ID: "small", VCPU: 1, RAMMB: ramMB}, {ID: "spare", VCPU: 1, RAMMB: spareRAM}, {ID: "bucket"}}
	sc.Architecture.Boxes = []scenario.Box{{ID: "app", Kind: "host", Size: "small"}, {ID: "spare", Kind: "host", Size: "spare"},
		{ID: "store", Kind: "bucket", Size: "bucket"}}

	r := &rig{}
	var hw site.Hardware
	var dk disks.Disks
	if err := r.fleet.Build(sc.Catalogue.Sizes, sc.Architecture.Boxes, kinds); err != nil {
		t.Fatal(err)
	}
	if err := hw.Build(sc, set, clock.Clock{}, &r.fleet, true); err != nil {
		t.Fatal(err)
	}
	r.life.Build(&r.fleet, &hw, &dk)
	dk.Build(&r.fleet, &hw, sc, false)
	l := traffic.NewLayout(sc)
	r.traffic.Build(&l, r.fleet.Count(), &r.fleet, &r.life, &dk)
	r.tree = r.traffic.Add(r.traffic.Group(), traffic.CallTree{ApdexT: 1, Timeout: 10, OwnsBoxes: true,
		Path: []traffic.PathStep{{Box: app, CPU: 0.01, Calls: 1, Caller: -1}}})
	reached := make([]bool, r.fleet.Count())
	r.traffic.Reach(reached)
	r.traffic.Layout(reached)
	r.traffic.Index()
	r.figures.Build(&r.fleet, &r.life, &r.traffic)
	return r
}

// run runs one tick's flow, 50 requests a second on app, and adds it to the
// minute, giving app's output.
func (r *rig) run(t *testing.T) flow.BoxOutput {
	t.Helper()
	r.traffic.SetTick(r.tick)
	r.traffic.Ask(r.tree, 50)
	if err := r.traffic.Run(); err != nil {
		t.Fatal(err)
	}
	if err := r.figures.AddMinute(r.tick, []int{app, spare, store}); err != nil {
		t.Fatal(err)
	}
	r.tick++
	return *r.traffic.BoxOut(app)
}

func (r *rig) want(t *testing.T, name string, b int, want flow.BoxMinute) {
	t.Helper()
	if got := r.fleet.BoxMinute(b); got != want {
		t.Errorf("%s: minute sums %+v, want %+v", name, got, want)
	}
}

// @test-link [[module_sim_figures]]
// @test-link [[entity_flow_minute_integrals]]
func TestAServingBoxAddsItsShareOfTheRunEachTick(t *testing.T) {
	r := newRig(t, ramMB)
	var want flow.BoxMinute
	for range 3 {
		o := r.run(t)
		if !o.Serves || !(o.Busy > 0) || !(o.Mem > baseMB) {
			t.Fatalf("app's output %+v; want it serving, busy, its calls in memory", o)
		}
		want.Up++
		want.BusySum += o.Busy
		want.MemShareSum += o.Mem / o.RAM
	}
	r.want(t, "app", app, want)
}

// A box up that serves nobody is idle at its resident memory: one no tree
// reaches, and one its callers no longer reach, which the flow still has.
//
// @test-link [[entity_flow_minute_integrals]]
// @test-link [[specification_sim_traffic_box_read]]
func TestAnUpBoxThatServesNobodyIsIdleAtItsResidentMemory(t *testing.T) {
	r := newRig(t, ramMB)
	idle := flow.BoxMinute{Up: 1, MemShareSum: float64(baseMB) / ramMB}
	r.life.ForceRegionUntil(100)
	if o := r.run(t); o.Serves {
		t.Fatalf("app's output %+v; want it cut off", o)
	}
	r.want(t, "cut off", app, idle)
	r.want(t, "no tree", spare, idle)
	r.want(t, "no memory model", store, flow.BoxMinute{Up: 1})
}

// @test-link [[entity_flow_minute_integrals]]
func TestABoxCountsUpByItsState(t *testing.T) {
	up := flow.BoxMinute{Up: 1, MemShareSum: float64(baseMB) / ramMB}
	cases := []struct {
		name string
		do   func(r *rig, b int)
		want flow.BoxMinute
	}{
		{"up", func(*rig, int) {}, up},
		{"down", func(r *rig, b int) { r.fleet.ForceState(b, registry.BoxDown) }, flow.BoxMinute{}},
		{"restarting", func(r *rig, b int) { r.fleet.ForceState(b, registry.BoxRestarting) }, flow.BoxMinute{}},
		{"resizing", func(r *rig, b int) { r.fleet.ForceState(b, registry.BoxResizing) }, flow.BoxMinute{}},
		{"restoring its data", func(r *rig, b int) { r.fleet.ForceState(b, registry.BoxRestoring) }, up},
		{"under an image restore", func(r *rig, b int) { r.life.BeginImage(b, 0); r.life.StartRecovery(b) }, flow.BoxMinute{}},
		{"under a reinstall", func(r *rig, b int) { r.life.BeginReinstall(b, 0, 600) }, flow.BoxMinute{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, ramMB)
			c.do(r, spare)
			r.run(t)
			r.want(t, c.name, spare, c.want)
		})
	}
	// A recovery is down even where the flow has the box serving.
	r := newRig(t, ramMB)
	r.life.BeginReinstall(app, 0, 600)
	if o := r.run(t); !o.Serves {
		t.Fatalf("app's output %+v; want the flow to have it serving", o)
	}
	r.want(t, "a reinstall the flow serves", app, flow.BoxMinute{})
}

// The resident memory answers for every box, and is what the flow is given.
//
// @test-link [[specification_sim_traffic_box_read]]
func TestTheResidentMemoryAnswersForEveryBox(t *testing.T) {
	r := newRig(t, ramMB)
	r.run(t)
	reads := traffic.BoxReadsOf(&r.traffic)
	for b, want := range [boxCount]float64{app: baseMB, spare: baseMB, store: 0} {
		if got := reads.Resident(b); got != want {
			t.Errorf("box %d: resident memory %v, want %v", b, got, want)
		}
		in, reached := r.traffic.BoxInput(b)
		if reached != (b == app) || (reached && in.BaseMem != want) {
			t.Errorf("box %d: in the flow's input %v, at %v; want app alone, at %v", b, reached, in.BaseMem, want)
		}
	}
}

// @test-link [[entity_flow_minute_integrals]]
func TestAnInfiniteSumIsAnErrorNamingTheTickAndTheBox(t *testing.T) {
	r := newRig(t, 0)
	err := r.figures.AddMinute(7, []int{app, spare})
	if err == nil || !strings.Contains(err.Error(), "7") || !strings.Contains(err.Error(), "spare") {
		t.Fatalf("error %v; want one naming tick 7 and box spare", err)
	}
	if s := r.fleet.BoxMinute(spare).MemShareSum; !math.IsInf(s, 1) {
		t.Errorf("memory share sum %v, want an infinity", s)
	}
}
