package validate

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// The calls graph's cycles are the boxes that reach one another through
// calls, each named once, in the boxes' order; a chain has none.
//
// @test-link [[rule_circular_dependencies]]
// @test-link [[rule_validator_more_boxes_warnings]]
func TestCycles(t *testing.T) {
	graph := func(n int, edges ...[2]int) [][]bool {
		g := make([][]bool, n)
		for i := range g {
			g[i] = make([]bool, n)
		}
		for _, e := range edges {
			g[e[0]][e[1]] = true
		}
		return g
	}
	for _, c := range []struct {
		name  string
		calls [][]bool
		want  [][]int
	}{
		{"a chain", graph(3, [2]int{0, 1}, [2]int{1, 2}), nil},
		{"A calls B calls A calls C", graph(3, [2]int{0, 1}, [2]int{1, 0}, [2]int{0, 2}), [][]int{{0, 1}}},
		{"two cycles", graph(6, [2]int{0, 1}, [2]int{1, 0}, [2]int{2, 3}, [2]int{3, 5}, [2]int{5, 4}, [2]int{4, 3}),
			[][]int{{0, 1}, {3, 4, 5}}},
	} {
		if got := cycles(c.calls); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: cycles %v; want %v", c.name, got, c.want)
		}
	}
}

// gateway-six-boxes warns of its one line nothing follows, and of no box:
// the nightly batch, a workload, gives the main database a role, and the
// payment provider's line carries its webhooks.
//
// @test-link [[rule_map_nodes_and_lines]]
// @test-link [[rule_validator_more_boxes_warnings]]
func TestGatewayTopology(t *testing.T) {
	o, err := File(entries(t), nil, validDir+"/gateway-six-boxes/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	topologyWarnings(o.Scenario, func(code, format string, args ...any) {
		got = append(got, code+": "+fmt.Sprintf(format, args...))
	})
	want := []string{"unused_line: the line between service-a-1 and db-main-1 carries nothing: no call and no entering traffic follows it"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("warnings %q; want %q", got, want)
	}
}

// loadsGame is a run whose flow gives the same loads every tick.
type loadsGame struct {
	game
	classes []sim.ClassLoad
	boxes   []sim.BoxLoad
}

func (g loadsGame) ClassLoads(dst []sim.ClassLoad) []sim.ClassLoad { return append(dst, g.classes...) }
func (g loadsGame) BoxLoads(dst []sim.BoxLoad) []sim.BoxLoad       { return append(dst, g.boxes...) }

// A source whose own peak alone asks more than a box's capacity is a heavy
// hitter whatever its share of the calls; a source of half the calls and
// half the load is not, nor is a box one source alone calls.
//
// @test-link [[rule_heavy_hitter_warning]]
func TestHeavyHitterOwnPeak(t *testing.T) {
	s := &scenario.Scenario{Architecture: scenario.Architecture{
		Boxes:     []scenario.Box{{ID: "db"}, {ID: "app"}},
		Workloads: []scenario.Workload{{ID: "sync"}, {ID: "report"}},
	}}
	box := sim.BoxLoad{Reached: true, VCPUs: 2, RAM: 1024}
	for _, c := range []struct {
		name    string
		classes []sim.ClassLoad
		want    string
	}{
		{"above the processor", []sim.ClassLoad{{Tree: 0, Box: 0, Calls: 10, CPU: 0.5}, {Tree: 1, Box: 0, Calls: 10, CPU: 2.5}},
			"workload.report alone asks 2.5000 of db's processor at its peak, above its capacity, 2.0000: a heavy hitter"},
		{"half and half", []sim.ClassLoad{{Tree: 0, Box: 0, Calls: 10, CPU: 0.5, Mem: 10}, {Tree: 1, Box: 0, Calls: 10, CPU: 0.5, Mem: 10}}, ""},
		{"one source", []sim.ClassLoad{{Tree: 1, Box: 0, Calls: 10, CPU: 3}}, ""},
	} {
		w := newLoadWatch(2, 2)
		w.tick(loadsGame{classes: c.classes, boxes: []sim.BoxLoad{box, {}}})
		var got []string
		heavyHitterWarnings(w.shares(s), w, s, func(code, format string, args ...any) {
			got = append(got, fmt.Sprintf(format, args...))
		})
		if strings.Join(got, "\n") != c.want {
			t.Errorf("%s: warnings %q; want %q", c.name, got, c.want)
		}
	}
}

// The text report carries the map's figures in each run and the healthy
// run's shares at each box several sources call, as the JSON does.
//
// @test-link [[rule_validator_report_contents]]
// @test-link [[rule_heavy_hitter_warning]]
func TestReportTextMapFigures(t *testing.T) {
	o, err := File(entries(t), nil, validDir+"/heavy-hitter/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	if err := o.WriteText(&b); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"  workload export: lowest minute success 1.0000\n",
		"  box db: I/O busy share at most 0.0075, I/O backlog at most 0.0\n",
		"loads in the healthy run (share of calls; of each resource at its peak)\n  db\n",
		"    workload.export: calls 7.0%, processor 1.8%, disk I/O 100.0%, memory 11.1%\n",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("the text lacks %q:\n%s", want, b.String())
		}
	}
}
