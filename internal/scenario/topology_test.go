package scenario

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
)

const sixBoxes = validDir + "/gateway-six-boxes/scenario.yaml"

// registered is the real registry set, the content package's.
func registered(t testing.TB) *registry.Set {
	t.Helper()
	reg := registry.NewSet()
	if err := content.Register(reg); err != nil {
		t.Fatal(err)
	}
	return reg
}

// editSix replaces each old by its new, given in pairs, each old in the
// six-box fixture exactly once.
func editSix(t testing.TB, pairs ...string) []byte {
	t.Helper()
	data := readFile(t, sixBoxes)
	for i := 0; i+1 < len(pairs); i += 2 {
		if bytes.Count(data, []byte(pairs[i])) != 1 {
			t.Fatalf("%q is not in the six-box fixture exactly once", pairs[i])
		}
		data = bytes.Replace(data, []byte(pairs[i]), []byte(pairs[i+1]), 1)
	}
	return data
}

// The six-box map loads: a gateway, three services, two databases, three
// segments and a third party, a gated login, workloads of the three
// drivers and a step called by one that is not the step before it. One
// server and one database still load.
//
// @test-link [[req_more_boxes]]
// @test-link [[rule_supported_topology]]
// @test-link [[rule_topology_several_segments]]
// @test-link [[rule_map_nodes_and_lines]]
// @test-link [[rule_journey_call_tree]]
// @test-link [[rule_workloads_beyond_customers]]
// @test-link [[rule_workload_drivers]]
// @test-link [[specification_scenario_call_tree_types]]
// @test-link [[specification_scenario_third_parties]]
// @test-link [[specification_scenario_workloads]]
// @test-link [[specification_scenario_journey_requires]]
func TestSixBoxesLoad(t *testing.T) {
	reg := registered(t)
	s, err := LoadFile(reg, nil, sixBoxes)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	a := s.Architecture
	if len(a.Boxes) != 6 || len(s.Customers.Segments) != 3 || len(a.ThirdParties) != 1 || len(a.Workloads) != 3 {
		t.Fatalf("%d boxes, %d segments, %d third parties, %d workloads", len(a.Boxes), len(s.Customers.Segments), len(a.ThirdParties), len(a.Workloads))
	}
	var drivers []string
	for _, w := range a.Workloads {
		drivers = append(drivers, w.Driver.Kind)
	}
	if got := strings.Join(drivers, " "); got != "scheduled per_active_customer steady" || a.Workloads[1].Source != "payment-provider" {
		t.Errorf("drivers %s, source %q", got, a.Workloads[1].Source)
	}
	if d := a.Boxes[4].Data; d == nil || d.ID != "main" || d.GB != 50 {
		t.Errorf("db-main-1's data: %+v", d)
	}
	mix, err := reg.TraitModels.Lookup("journey_mix")
	if err != nil {
		t.Fatal(err)
	}
	journeys := mix.Impl.(registry.JourneyModel).Journeys(s.Customers.Segments[0].Traits[1].Params)
	browse := journeys[1]
	var callers []int
	for _, st := range browse.Steps {
		callers = append(callers, st.Caller)
	}
	if fmt.Sprint(callers) != "[-1 0 1 0 3]" || browse.Requires != 0 || journeys[0].Requires != -1 {
		t.Errorf("browse's callers %v, requires %d; login's requires %d", callers, browse.Requires, journeys[0].Requires)
	}
	if st := browse.Steps[1]; !st.OwnMem || st.MemMB != 4 {
		t.Errorf("service-a-1's mem_mb: %+v", st)
	}
	if st := browse.Steps[4]; st.IOOps != 4 || st.IOKB != 16 || st.WritesKB != 0 {
		t.Errorf("db-main-1's I/O: %+v", st)
	}
	if _, err := LoadFile(reg, nil, example); err != nil {
		t.Errorf("one server and one database: %v", err)
	}
}

// The call tree rules of MS v0.5 §6 and §7.1 on the six-box map, beyond
// the fixtures: where a tree may start, calls along a line in either
// direction, the costs a kind's profile refuses.
//
// @test-link [[rule_call_tree_start_points]]
// @test-link [[rule_map_nodes_and_lines]]
// @test-link [[rule_kind_gives_resources_step_gives_costs]]
// @test-link [[specification_scenario_step_costs]]
// @test-link [[specification_component_resource_profile]]
func TestCallTreeRules(t *testing.T) {
	reg := registered(t)
	webhook := "        - {box: api-gateway-1, cpu_ms: 2}\n        - {box: service-c-1, cpu_ms: 10}\n"
	t.Run("a third party's traffic starts at a server", func(t *testing.T) {
		data := editSix(t, webhook, "", "{from: payment-provider, to: api-gateway-1}", "{from: payment-provider, to: db-main-1}")
		one(t, findings(t, reg, data, Input{}), StageSemantics, CodeTreeStart, "architecture.workloads[1].steps[0].box")
	})
	for _, c := range []struct {
		name, old, new string
		code, path     string
	}{
		{"a third party's traffic needs its line", "    - {from: payment-provider, to: api-gateway-1}\n", "",
			CodeCallNoLine, "architecture.workloads[1].steps[0].box"},
		{"a call between boxes needs a line", "    - {from: service-a-1, to: db-auth-1}\n", "",
			CodeCallNoLine, "customers.segments[0].journey.journeys[1].steps[2].box"},
		{"writes on a server", "{box: service-a-1, cpu_ms: 5, mem_mb: 4}", "{box: service-a-1, cpu_ms: 5, writes_kb: 4}",
			CodeCostNotForKind, "customers.segments[0].journey.journeys[1].steps[1].writes_kb"},
		{"an I/O size on a server", "{box: service-a-1, cpu_ms: 5, mem_mb: 4}", "{box: service-a-1, cpu_ms: 5, io_kb: 4}",
			CodeCostNotForKind, "customers.segments[0].journey.journeys[1].steps[1].io_kb"},
		{"a line to an unknown third party", "{from: payment-provider, to: api-gateway-1}", "{from: bank, to: api-gateway-1}",
			CodeUnknownReference, "architecture.lines[3].from"},
		{"a driver following an unknown segment", "follows: hotels", "follows: motels",
			CodeUnknownReference, "architecture.workloads[2].driver.follows"},
	} {
		t.Run(c.name, func(t *testing.T) {
			one(t, findings(t, reg, editSix(t, c.old, c.new), Input{}), StageSemantics, c.code, c.path)
		})
	}

	// A line serves calls in either direction; an internal workload starts
	// at any box with no line; a cost written at its default reads as none.
	for name, data := range map[string][]byte{
		"a line written the other way":       editSix(t, "{from: service-b-1, to: db-main-1}", "{from: db-main-1, to: service-b-1}"),
		"an internal workload at a database": editSix(t, "        - {box: api-gateway-1, cpu_ms: 1}", "        - {box: db-auth-1, cpu_ms: 1}"),
		"defaults on a server":               editSix(t, "{box: service-a-1, cpu_ms: 5, mem_mb: 4}", "{box: service-a-1, cpu_ms: 5, io_ops: 0, io_kb: 16, writes_kb: 0}"),
	} {
		if _, err := Load(reg, data, Input{}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// The caps: a map above one is refused naming it, at the first item past
// it; a map at every cap loads.
//
// @test-link [[rule_topology_caps_are_performance_limits]]
// @test-link [[specification_scenario_caps]]
func TestCaps(t *testing.T) {
	reg := registered(t)
	at := func(boxes, segments, workloads, thirdParties int) []byte {
		data := bytes.Replace(readFile(t, sixBoxes), []byte("actions: [restart, resize]"), []byte("actions: [restart]"), 1)
		var b strings.Builder
		for i := 6; i < boxes; i++ {
			fmt.Fprintf(&b, "    - {id: extra-%d, kind: server, label: \"Extra\", size: vm-1}\n", i)
		}
		data = bytes.Replace(data, []byte("  lines:\n"), []byte(b.String()+"  lines:\n"), 1)
		b.Reset()
		for i := 1; i < thirdParties; i++ {
			fmt.Fprintf(&b, "    - {id: partner-%d, label: \"Partner\"}\n", i)
		}
		b.WriteString("  workloads:\n")
		for i := 3; i < workloads; i++ {
			fmt.Fprintf(&b, "    - {id: batch-%d, label: \"Batch\", driver: {kind: steady, rate: 1}, steps: [{box: db-main-1, cpu_ms: 1}]}\n", i)
		}
		data = bytes.Replace(data, []byte("  workloads:\n"), []byte(b.String()), 1)
		b.Reset()
		for i := 3; i < segments; i++ {
			fmt.Fprintf(&b, `    - id: seg-%d
      kind: self_serve
      label: "Segment"
      initial_customers: 1
      price_per_month: "9.00"
      utc_offset: "+00:00"
      activity: {model: weekly_table, weekdays: [0,0,0,0,0,0,0,0,1,1,1,1,1,1,1,1,1,1,0,0,0,0,0,0], weekend: [0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]}
      journey: {model: request_response, requests_per_customer_per_second: 0.1, apdex_t: "500ms", timeout: "30s", steps: [{box: api-gateway-1, cpu_ms: 1}]}
`, i)
		}
		data = bytes.Replace(data, []byte("\neconomy:"), []byte(b.String()+"\neconomy:"), 1)
		b.Reset()
		for i := 3; i < segments; i++ {
			fmt.Fprintf(&b, "    - {from: seg-%d, to: api-gateway-1}\n", i)
		}
		return bytes.Replace(data, []byte("  third_parties:\n"), []byte(b.String()+"  third_parties:\n"), 1)
	}
	if _, err := Load(reg, at(MaxBoxes, MaxSegments, MaxWorkloads, MaxThirdParties), Input{}); err != nil {
		t.Fatalf("a map at every cap: %v", err)
	}
	for _, c := range []struct {
		name string
		data []byte
		path string
	}{
		{"boxes", at(MaxBoxes+1, 3, 3, 1), fmt.Sprintf("architecture.boxes[%d]", MaxBoxes)},
		{"segments", at(6, MaxSegments+1, 3, 1), fmt.Sprintf("customers.segments[%d]", MaxSegments)},
		{"workloads", at(6, 3, MaxWorkloads+1, 1), fmt.Sprintf("architecture.workloads[%d]", MaxWorkloads)},
		{"third parties", at(6, 3, 3, MaxThirdParties+1), fmt.Sprintf("architecture.third_parties[%d]", MaxThirdParties)},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := one(t, findings(t, reg, c.data, Input{}), StageSemantics, CodeLimitExceeded, c.path)
			if !strings.Contains(f.Message, "the cap is") {
				t.Errorf("the finding does not name the cap: %s", f.Message)
			}
		})
	}
}

// Object storage: a static-file journey may start at it, it makes no
// calls, and a step there gives io_ops above 0 and takes no cpu_ms, mem_mb
// or writes_kb; its size has no vCPUs and a price per GB-month.
//
// @test-link [[rule_object_storage_kind]]
// @test-link [[specification_object_storage_component]]
// @test-link [[specification_component_resource_profile]]
func TestObjectStorage(t *testing.T) {
	reg := registered(t)
	data := objectStorageScenario(t, "{box: assets-1, io_ops: 1, io_kb: 256}")
	s, err := Load(reg, data, Input{})
	if err != nil {
		t.Fatalf("a static-file journey at object storage: %v", err)
	}
	z := s.Catalogue.Sizes[2]
	if z.IOPS != 5500 || z.MBs != 1000 || z.PriceGBMonth != 23_000 || z.VCPU != 0 {
		t.Errorf("the object storage size: %+v", z)
	}
	b, err := reg.Components.Lookup("object_storage")
	if err != nil {
		t.Fatal(err)
	}
	if spec := b.Impl.Box(s.Architecture.Boxes[2].Params); spec.LatencyMs != 20 {
		t.Errorf("latency_ms %v, want 20 by default", spec.LatencyMs)
	}
	for _, c := range []struct{ step, path, code string }{
		{"{box: assets-1, io_ops: 1, cpu_ms: 1}", "customers.segments[1].journey.steps[0].cpu_ms", CodeCostNotForKind},
		{"{box: assets-1}", "customers.segments[1].journey.steps[0].io_ops", CodeCostRequired},
		{"{box: assets-1, io_ops: 0}", "customers.segments[1].journey.steps[0].io_ops", CodeCostRequired},
		{"{box: assets-1, io_ops: 1, writes_kb: 8}", "customers.segments[1].journey.steps[0].writes_kb", CodeCostNotForKind},
		{"{box: assets-1, io_ops: 1, mem_mb: 2}", "customers.segments[1].journey.steps[0].mem_mb", CodeCostNotForKind},
		{"{box: assets-1, io_ops: 1}, {box: app, cpu_ms: 1}", "customers.segments[1].journey.steps[1].box", CodeCallFromLeaf},
	} {
		one(t, findings(t, reg, objectStorageScenario(t, c.step), Input{}), StageSemantics, c.code, c.path)
	}
	for _, c := range []struct{ old, new, path string }{
		{`price_gb_month: "0.023"}`, `price_gb_month: "0.023", vcpu: 1}`, "catalogue.sizes[2].vcpu"},
		{`{id: vm-2, for: server,`, `{id: vm-2, for: server, price_gb_month: "0.01",`, "catalogue.sizes[1].price_gb_month"},
	} {
		data := bytes.Replace(objectStorageScenario(t, "{box: assets-1, io_ops: 1}"), []byte(c.old), []byte(c.new), 1)
		one(t, findings(t, reg, data, Input{}), StageSchema, CodeBadValue, c.path)
	}
}

// objectStorageScenario is the example with an object storage box, assets-1,
// and a second segment whose journey is steps.
func objectStorageScenario(t testing.TB, steps string) []byte {
	t.Helper()
	data := readFile(t, example)
	for _, r := range []struct{ old, new string }{
		{"    - {id: db-1, for: database", "    - {id: obj-1, for: object_storage, price_gb_month: \"0.023\"}\n    - {id: db-1, for: database"},
		{"    - {id: db,  kind: database, label: \"Database\",   size: db-1}\n",
			"    - {id: db,  kind: database, label: \"Database\",   size: db-1}\n    - {id: assets-1, kind: object_storage, label: \"Static files\", size: obj-1}\n"},
		{"    - {from: app, to: db}\n", "    - {from: app, to: db}\n    - {from: tourists, to: assets-1}\n    - {from: app, to: assets-1}\n"},
		{"\neconomy:", `    - id: tourists
      kind: self_serve
      label: "Tourists"
      initial_customers: 5
      price_per_month: "9.00"
      utc_offset: "+00:00"
      activity: {model: weekly_table, weekdays: [0,0,0,0,0,0,0,0,1,1,1,1,1,1,1,1,1,1,0,0,0,0,0,0], weekend: [0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]}
      journey: {model: request_response, requests_per_customer_per_second: 0.1, apdex_t: "500ms", timeout: "30s", steps: [` + steps + `]}

economy:`},
		{"actions: [restart, resize]", "actions: [restart]"},
	} {
		if bytes.Count(data, []byte(r.old)) != 1 {
			t.Fatalf("%q is not in the example exactly once", r.old)
		}
		data = bytes.Replace(data, []byte(r.old), []byte(r.new), 1)
	}
	return data
}
