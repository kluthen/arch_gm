package sim

import (
	"reflect"
	"testing"

	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// The group of the bought tools' requests is registered and laid out after
// every other: each box's sums add its classes in the layout's order, so a
// tools' request placed before another source's changes the saved state of
// games that buy a tool (design v0.6 §10). A test source stands for the
// tools: its group is registered where theirs is to be, after the groups a
// built game has, and its requests stay last when a transfer starts later.
//
// @test-link [[specification_sim_traffic_plan]]
// @test-link [[specification_flow_call_classes_from_journeys]]
func TestToolsGroupIsLaidOutLast(t *testing.T) {
	g := backupGame(t, mainToCloud)
	// The build's groups, in order. A new one is appended here.
	built := []traffic.Group{g.groups.segments, g.groups.pushes, g.groups.workloads, g.groups.transfers}
	for i, grp := range built {
		if int(grp) != i {
			t.Fatalf("the build's groups %+v are not registered in the layout's order", g.groups)
		}
	}
	if n := reflect.TypeOf(g.groups).NumField(); n != len(built) {
		t.Fatalf("the build registers %d groups, %d listed here", n, len(built))
	}
	source := g.traffic.Group()
	if int(source) != len(built) {
		t.Fatalf("the test source's group is %d: the build registers a group this test does not list", source)
	}
	// One request on the first box, which the journeys cross too.
	h := g.traffic.Add(source, traffic.CallTree{ApdexT: traffic.WorkloadThreshold, Timeout: traffic.WorkloadThreshold,
		Path: []traffic.PathStep{{Box: 0, CPU: 0.001, Calls: 1, Caller: -1}}, Unmarked: true})
	g.layoutFlow()

	g.Queue(Action{Kind: "backup", Target: "main-full"})
	step(t, g, 1)
	transfers := g.traffic.GroupTrees(g.groups.transfers)
	if len(transfers) == 0 || transfers[0] < h {
		t.Fatalf("no transfer started after the test source was added: %v", transfers)
	}
	in := g.traffic.Input()
	place := g.place(h)
	if place != len(in.Journeys)-1 {
		t.Errorf("the test source's request is laid out at %d of %d, not last", place, len(in.Journeys))
	}
	for _, x := range transfers {
		if g.place(x) < 0 || g.place(x) > place {
			t.Errorf("a transfer's request is at %d, the test source's at %d", g.place(x), place)
		}
	}
	// The box's classes, summed in this order.
	at := in.ByBox[g.traffic.BoxIndex(0)]
	if len(at) < 2 || at[len(at)-1].J != place {
		t.Errorf("box 0's classes %+v do not end with the test source's", at)
	}
}
