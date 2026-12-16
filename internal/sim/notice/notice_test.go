package notice

import (
	"reflect"
	"testing"
)

// @test-link [[specification_sim_notice_outbox]]
func TestOutboxKeepsEmissionOrderAndEmptiesOnTake(t *testing.T) {
	var o Outbox
	o.Notify(0, "a", Info, "first")
	o.Notify(3, "b", Critical, "second", Field{"k", "v"})
	if o.Len() != 2 || len(o.Pending()) != 2 {
		t.Fatalf("%d waiting", o.Len())
	}
	got := o.Take()
	want := []Notice{
		{Tick: 0, Kind: "a", Severity: Info, Text: "first"},
		{Tick: 3, Kind: "b", Severity: Critical, Text: "second", Fields: []Field{{"k", "v"}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if o.Len() != 0 || o.Take() != nil {
		t.Error("a second hand-out is not empty")
	}
}

// @test-link [[specification_sim_notice_outbox]]
func TestSeverityNames(t *testing.T) {
	for s, want := range map[Severity]string{Info: "info", Warning: "warning", Critical: "critical", 9: "Severity(9)"} {
		if s.String() != want {
			t.Errorf("%d is %q", int(s), s.String())
		}
	}
}
