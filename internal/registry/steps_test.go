package registry

import (
	"fmt"
	"testing"
)

// A call tree's steps are read with each id resolved, its box's when
// absent, and each caller the step from names, else the step before it;
// the costs carry their defaults, mem_mb only when given.
//
// @test-link [[specification_scenario_call_tree_types]]
// @test-link [[specification_scenario_step_costs]]
func TestReadSteps(t *testing.T) {
	step := func(fields map[string]Raw) Raw { return Raw{Kind: RawBlock, Fields: fields} }
	str := func(s string) Raw { return Raw{Kind: RawString, Text: s} }
	num := func(s string) Raw { return Raw{Kind: RawNumber, Text: s} }
	spec := Spec{{Name: "steps", Type: List, MinItems: 1, Required: true, Fields: StepFields(), Doc: "Steps."}}
	b, errs := spec.Check(step(map[string]Raw{"steps": {Kind: RawList, Items: []Raw{
		step(map[string]Raw{"box": str("gw"), "cpu_ms": num("2")}),
		step(map[string]Raw{"box": str("auth"), "cpu_ms": num("1"), "io_ops": num("2"), "mem_mb": num("8")}),
		step(map[string]Raw{"box": str("svc"), "cpu_ms": num("20"), "from": str("gw")}),
		step(map[string]Raw{"box": str("db"), "id": str("main"), "cpu_ms": num("3"), "writes_kb": num("1")}),
	}}}))
	if errs != nil {
		t.Fatal(errs)
	}
	var got []string
	for _, s := range ReadSteps(b["steps"].Blocks) {
		got = append(got, fmt.Sprintf("%s<-%d mem=%v/%v io=%v×%v w=%v", s.ID, s.Caller, s.OwnMem, s.MemMB, s.IOOps, s.IOKB, s.WritesKB))
	}
	want := "[gw<--1 mem=false/0 io=0×16 w=0 auth<-0 mem=true/8 io=2×16 w=0 svc<-0 mem=false/0 io=0×16 w=0 main<-2 mem=false/0 io=0×16 w=1]"
	if fmt.Sprint(got) != want {
		t.Errorf("%v\nwant %s", got, want)
	}
}

// A parameter left out at its default has a scalar default, which
// DefaultValue reads by its type.
//
// @test-link [[specification_scenario_canonical_v05_defaults]]
func TestOmitDefault(t *testing.T) {
	p := Param{Name: "io_kb", Type: Decimal, Min: "0.5", Max: "64", Default: "16", OmitDefault: true, Doc: "Size."}
	if v, ok := p.DefaultValue(); !ok || v.Decimal != 16 {
		t.Errorf("DefaultValue = %+v, %v", v, ok)
	}
	if errs := (Spec{p}).Validate(); errs != nil {
		t.Errorf("a parameter left out at its default: %v", errs)
	}
	p.Default = ""
	if _, ok := p.DefaultValue(); ok {
		t.Error("DefaultValue without a default: ok")
	}
	if errs := (Spec{p}).Validate(); errs == nil {
		t.Error("left out at a default it lacks: no error")
	}
}
