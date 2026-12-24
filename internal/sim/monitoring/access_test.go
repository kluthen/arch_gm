package monitoring

import (
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// gated is a source and an access the test sets, counting what the gate
// asks of each.
type gated struct {
	v            Value
	how          Answer
	reads, asked int
}

func (g *gated) Read(Ref, int64) Value    { g.reads++; return g.v }
func (g *gated) Answer(Ref, int64) Answer { g.asked++; return g.how }

// gatedMonitoring lists "load", granted by a sensor, "won", the game's own
// for segment 0, and "secret", hidden, all over g; the segment is active as
// *active says.
func gatedMonitoring(g *gated, active *bool) *Monitoring {
	m := &Monitoring{}
	m.Open(func(int) bool { return *active })
	m.Add(ObservableInfo{Name: "load", Unit: UnitCount, Grant: "sensor"}, g, Ref{}, g)
	m.AddOfSegment(0, ObservableInfo{Name: "won", Unit: UnitCount, Grant: GrantGame}, g, Ref{}, Own{})
	m.Add(ObservableInfo{Name: "secret", Unit: UnitCount}, g, Ref{}, nil)
	return m
}

const (
	loadAt = iota
	wonAt
	secretAt
)

// The gate gives a value on Arriving alone, reads the source on no other
// answer, and says itself that there is nothing to measure.
//
// @test-link [[specification_sim_figure_access]]
// @test-link [[rule_figure_states]]
func TestTheFiveAnswers(t *testing.T) {
	seven := Value{Data: true, Int: 7}
	for _, c := range []struct {
		access Answer
		source Value
		want   Answer
		value  Value
		reads  int
	}{
		{NotMonitored, seven, NotMonitored, Value{}, 0},
		{NoReadingYet, seven, NoReadingYet, Value{}, 0},
		{Stopped, seven, Stopped, Value{}, 0},
		{Arriving, Value{Int: 7}, NothingToMeasure, Value{}, 1},
		{Arriving, seven, Arriving, seven, 1},
	} {
		on := true
		g := &gated{v: c.source, how: c.access}
		m := gatedMonitoring(g, &on)
		if v, how := m.Read(loadAt, 60); v != c.value || how != c.want || g.reads != c.reads {
			t.Errorf("access %v, source %+v: %+v, %v after %d reads; want %+v, %v after %d",
				c.access, c.source, v, how, g.reads, c.value, c.want, c.reads)
		}
		if in := m.InPlayerView(loadAt, 60); in != (c.want != NotMonitored) {
			t.Errorf("access %v: in the player view %v", c.access, in)
		}
		if v := m.OmniscientRead(loadAt, 60); v != c.source {
			t.Errorf("access %v: the omniscient read gives %+v, want the source's %+v", c.access, v, c.source)
		}
	}
}

// A figure nothing grants, or of a segment not active, is not monitored
// without its access or its source being asked.
//
// @test-link [[specification_sim_figure_access]]
func TestUngrantedIsNotAsked(t *testing.T) {
	on := false
	g := &gated{v: Value{Data: true, Int: 7}, how: Arriving}
	m := gatedMonitoring(g, &on)
	for _, i := range []int{wonAt, secretAt} {
		if v, how := m.Read(i, 60); v != (Value{}) || how != NotMonitored || m.InPlayerView(i, 60) {
			t.Errorf("figure %d: %+v, %v; want not monitored", i, v, how)
		}
	}
	if g.asked != 0 || g.reads != 0 {
		t.Errorf("the access was asked %d times, the source %d", g.asked, g.reads)
	}
	on = true
	if v, how := m.Read(wonAt, 0); v != g.v || how != Arriving {
		t.Errorf("the active segment's: %+v, %v; want arriving", v, how)
	}
}

// Every figure is registered with its access: a grant without one, an access
// without a grant, and the game's own access exchanged with another refuse.
//
// @test-link [[specification_sim_figure_access]]
// @test-link [[rule_observables_granted_by_sensors]]
func TestRegistrationNeedsItsAccess(t *testing.T) {
	g := &gated{}
	for _, c := range []struct {
		name, grant string
		access      Access
		refusal     string
	}{
		{"a sensor's without its access", "sensor", nil, "without its access"},
		{"the game's without its access", GrantGame, nil, "without its access"},
		{"a hidden one with an access", "", g, "nothing grants it"},
		{"a hidden one with the game's", "", Own{}, "nothing grants it"},
		{"the game's, closable", GrantGame, g, "another's access"},
		{"a sensor's, the game's access", "sensor", Own{}, "another's access"},
		{"a sensor's", "sensor", g, ""},
		{"the game's", GrantGame, Own{}, ""},
		{"a hidden one", "", nil, ""},
	} {
		func() {
			defer func() {
				text, _ := recover().(string)
				if (text == "") != (c.refusal == "") || !strings.Contains(text, c.refusal) {
					t.Errorf("%s: refused with %q, want %q", c.name, text, c.refusal)
				}
			}()
			m := &Monitoring{}
			m.Open(func(int) bool { return true })
			m.Add(ObservableInfo{Name: "x", Unit: UnitCount, Grant: c.grant}, g, Ref{}, c.access)
		}()
	}
}

// A rule needs a monitored figure to be set, not to be kept: once its figure
// is not monitored it is not judged, and it loads as it was. A save's rule on
// a figure the player can never have is refused.
//
// @test-link [[specification_sim_figure_access]]
// @test-link [[rule_alert_lifecycle]]
func TestRuleOutlivesItsFigure(t *testing.T) {
	on := true
	g := &gated{v: Value{Data: true, Int: 7}, how: Arriving}
	m := gatedMonitoring(g, &on)
	for rule, text := range map[string]string{"high": "load>5", "gone": "load=nodata"} {
		c, err := m.CheckPlayer(text, 60)
		if err != nil {
			t.Fatal(err)
		}
		m.Apply(AlertAction{Kind: AlertSet, Rule: rule}, c, 60)
	}
	m.Evaluate(119, true)
	g.how = NotMonitored
	before := m.Statuses()
	if m.Evaluate(179, true) || m.Statuses()[0] != before[0] || m.Statuses()[1] != before[1] {
		t.Errorf("judged on a figure not monitored: %+v, then %+v", before, m.Statuses())
	}
	if _, err := m.CheckPlayer("load>5", 180); err == nil {
		t.Error("a new rule is accepted on a figure not monitored")
	}
	restore := func() (*Monitoring, error) {
		e := &codec.Encoder{}
		m.Encode(e)
		back, d := gatedMonitoring(g, &on), codec.NewDecoder(e.Bytes())
		back.Decode(d)
		back.CheckRules(d)
		return back, d.Err()
	}
	back, err := restore()
	if err != nil {
		t.Fatalf("the rules do not load: %v", err)
	}
	g.how = Arriving
	if back.Evaluate(239, true); back.Statuses()[0] != before[0] || back.Statuses()[1] != before[1] {
		t.Errorf("judged again after loading: %+v, want %+v", back.Statuses(), before)
	}
	c, err := m.CheckOmniscient("secret>1")
	if err != nil {
		t.Fatal(err)
	}
	m.Apply(AlertAction{Kind: AlertSet, Rule: "leak"}, c, 180)
	if _, err := restore(); err == nil {
		t.Error("a save's rule on a hidden figure loads")
	}
}
