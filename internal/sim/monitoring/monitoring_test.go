package monitoring

import (
	"testing"

	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// fake is a source whose one figure the test sets.
type fake struct{ v Value }

// @test-link [[specification_sim_monitoring_source]]
func (f *fake) Read(Ref, int64, bool) Value { return f.v }

func newMonitoring(src Source) *Monitoring {
	m := &Monitoring{}
	m.Open(func(int) bool { return true })
	m.Add(ObservableInfo{Name: "load", Unit: UnitCount, Grant: "sensor"}, src, Ref{})
	m.Add(ObservableInfo{Name: "secret", Unit: UnitNumber}, src, Ref{})
	return m
}

// @test-link [[module_alert_engine]]
func TestRuleFiresAndResolves(t *testing.T) {
	f := &fake{Value{Data: true, Int: 3}}
	m := newMonitoring(f)
	c, err := m.CheckCondition("load>5", false)
	if err != nil {
		t.Fatal(err)
	}
	m.Apply(AlertAction{Kind: AlertSet, Rule: "high"}, c, 0)
	if all, ev := m.Due(1, false); all || !ev {
		t.Fatalf("Due = %v, %v; want the fresh rule alone", all, ev)
	}
	if m.Evaluate(1, false) {
		t.Fatal("fired on a value under the limit")
	}
	m.ClearFresh()
	f.v.Int = 9
	if all, ev := m.Due(59, false); !all || !ev {
		t.Fatalf("Due at a minute's end = %v, %v", all, ev)
	}
	if !m.Evaluate(59, true) || m.Statuses()[0].State != AlertFiring {
		t.Fatalf("no firing alert: %+v", m.Statuses())
	}
	m.Apply(AlertAction{Kind: AlertAck, Rule: "high"}, Condition{}, 59)
	f.v.Int = 1
	m.Evaluate(119, true)
	ch := m.TakeChanges()
	if len(ch) != 3 || ch[0].Change != ChangeFired || ch[1].Change != ChangeAcknowledged || ch[2].Change != ChangeResolved {
		t.Fatalf("changes %+v; want fired, acknowledged, resolved", ch)
	}
	if len(m.TakeChanges()) != 0 {
		t.Error("the outbox was not emptied")
	}
}

// @test-link [[specification_sim_monitoring_source]]
func TestScopeAndLookup(t *testing.T) {
	m := newMonitoring(&fake{})
	if i, ok := m.Lookup("secret"); !ok || i != 1 || m.InPlayerView(i) {
		t.Errorf("secret: %d %v, in view %v", i, ok, m.InPlayerView(i))
	}
	if _, err := m.CheckCondition("secret>1", false); err == nil {
		t.Error("the player scope accepted an omniscient observable")
	}
	if _, err := m.CheckCondition("secret>1", true); err != nil {
		t.Errorf("the omniscient scope refused it: %v", err)
	}
}

func TestRulesRoundTrip(t *testing.T) {
	m := newMonitoring(&fake{})
	c, _ := m.CheckCondition("load<=4", false)
	m.Apply(AlertAction{Kind: AlertSet, Rule: "r"}, c, 0)
	m.ForceRuleState(0, AlertFiring)
	e := &codec.Encoder{}
	m.Encode(e)
	back := newMonitoring(&fake{})
	d := codec.NewDecoder(e.Bytes())
	back.Decode(d)
	if d.Err() != nil || back.RuleCount() != 1 || back.Statuses()[0] != (AlertStatus{Rule: "r", Condition: "load<=4", State: AlertFiring}) {
		t.Fatalf("decoded %+v, %v", back.Statuses(), d.Err())
	}
}
