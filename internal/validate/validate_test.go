package validate

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

const (
	validDir   = "../../testdata/scenarios/valid"
	invalidDir = "../../testdata/scenarios/invalid"
	// fewDays is the first scenario cut to three days: a night crash
	// declared unnoticed, a day crash, manual, declared felt.
	fewDays = validDir + "/few-days/scenario.yaml"
)

func entries(t testing.TB) *registry.Set {
	t.Helper()
	reg := registry.NewSet()
	if err := content.Register(reg); err != nil {
		t.Fatal(err)
	}
	return reg
}

func readFile(t testing.TB, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// edited validates the few-days fixture with each old text replaced by its
// new one, each found exactly once.
func edited(t testing.TB, pairs ...string) *Outcome {
	t.Helper()
	data := readFile(t, fewDays)
	for i := 0; i < len(pairs); i += 2 {
		if bytes.Count(data, []byte(pairs[i])) != 1 {
			t.Fatalf("%q is not in the fixture exactly once", pairs[i])
		}
		data = bytes.Replace(data, []byte(pairs[i]), []byte(pairs[i+1]), 1)
	}
	reg := entries(t)
	s, err := scenario.Load(reg, data, scenario.Input{})
	if err != nil {
		t.Fatalf("the edited fixture does not load: %v", err)
	}
	o, err := Scenario(reg, s)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

// refused checks that o was refused at stage with exactly one finding, of
// code at path, and returns it.
func refused(t testing.TB, o *Outcome, stage int, code, path string) scenario.Finding {
	t.Helper()
	if o.Valid() || o.Stage != stage || len(o.Findings) != 1 || o.Findings[0].Code != code || o.Findings[0].Path != path {
		t.Fatalf("stage %d, findings %v; want one at stage %d: %s at %q", o.Stage, o.Findings, stage, code, path)
	}
	f := o.Findings[0]
	if f.Stage != stage || f.Line != 0 || f.Column != 0 || f.Message == "" {
		t.Errorf("finding %+v: want stage %d, no line or column, a message", f, stage)
	}
	if o.Events != nil {
		t.Errorf("a refused scenario has event measurements: %+v", o.Events)
	}
	return f
}

// The few-days fixture passes every stage: its night crash, declared
// unnoticed, leaves satisfaction bit for bit, customers and cash as they
// are; its day crash, declared felt, costs customers or 0.01 of
// satisfaction. Each event fired with effect in the idle run, and none in
// the healthy run.
//
// @test-link [[req_validator]]
// @test-link [[rule_felt_or_unnoticed_by_ablation]]
// @test-link [[rule_event_declares_felt_or_unnoticed]]
// @test-link [[module_validate]]
func TestFewDaysIsValid(t *testing.T) {
	o, err := File(entries(t), nil, fewDays)
	if err != nil {
		t.Fatal(err)
	}
	if !o.Valid() || o.Stage != StageDeterminism || o.Findings != nil {
		t.Fatalf("stage %d, findings %v; want valid", o.Stage, o.Findings)
	}
	if len(o.Hash) != 64 {
		t.Errorf("scenario hash %q", o.Hash)
	}
	night, day := o.Events[0], o.Events[1]
	if night.Measured != Unnoticed || night.MaxSatisfactionDifference != 0 || night.CustomersLost != 0 {
		t.Errorf("night crash: %+v; want unnoticed, nothing lost", night)
	}
	if day.Measured != Felt || (day.MaxSatisfactionDifference < 0.01 && day.CustomersLost == 0) {
		t.Errorf("day crash: %+v; want felt", day)
	}
	for i, e := range o.Idle.Events {
		if e.Outcome != sim.EventFiredWithEffect {
			t.Errorf("idle run, event %d: %s", i, e.Outcome)
		}
	}
	for i, e := range o.Healthy.Events {
		if e.Outcome != sim.EventLeftOut {
			t.Errorf("healthy run, event %d: %s", i, e.Outcome)
		}
	}
	if o.Idle.End != 3*86400 || o.Healthy.End != 3*86400 {
		t.Errorf("ends %d and %d; want both at the scenario's end", o.Idle.End, o.Healthy.End)
	}
}

// An event whose measured effect contradicts its declaration is refused,
// either way; a barely-felt one is refused as ambiguous, its message naming
// its instant (MS §12.2: "the crash at 08:58 is barely felt").
//
// @test-link [[rule_felt_or_unnoticed_by_ablation]]
// @test-link [[rule_event_declares_felt_or_unnoticed]]
// @test-link [[module_validate]]
func TestFeltOrUnnoticed(t *testing.T) {
	t.Run("night crash declared felt", func(t *testing.T) {
		o := edited(t, "recover_after: \"25m\"}\n    expect: unnoticed", "recover_after: \"25m\"}\n    expect: felt")
		refused(t, o, StageFelt, CodeFeltUnnoticed, "events[0]")
	})
	t.Run("day crash declared unnoticed", func(t *testing.T) {
		o := edited(t, "{recovery: manual}\n    expect: felt", "{recovery: manual}\n    expect: unnoticed")
		refused(t, o, StageFelt, CodeUnnoticedFelt, "events[1]")
	})
	t.Run("barely felt", func(t *testing.T) {
		// A one-minute crash at 08:58 local, when a third of the
		// customers are active: satisfaction dips by less than 0.01, and
		// no customer count moves. The day crash moves a day later, so
		// that the dip shifts none of its losses.
		o := edited(t, `2027-01-05T02:00:00Z`, `2027-01-05T07:58:00Z`, `recover_after: "25m"`, `recover_after: "1m"`,
			`from: "2027-01-05T09:00:00Z", to: "2027-01-05T14:00:00Z"`, `from: "2027-01-06T09:00:00Z", to: "2027-01-06T14:00:00Z"`)
		f := refused(t, o, StageFelt, CodeBarelyFelt, "events[0]")
		for _, want := range []string{"2027-01-05T07:58:00Z", "08:58 local", "move it, or declare it unnoticed and move it out of active hours"} {
			if !strings.Contains(f.Message, want) {
				t.Errorf("message %q lacks %q", f.Message, want)
			}
		}
	})
}

// The comparison itself: unnoticed only when the customers' whole state is
// bit for bit the same and cash equal at every minute; felt at a
// remembered satisfaction difference of 0.01, a customer count apart,
// customers not won one apart or cash apart; anything between is barely
// felt (MS v0.3 §12).
//
// @test-link [[rule_felt_or_unnoticed_by_ablation]]
// @test-link [[rule_felt_on_whole_customer_state]]
func TestAblationThresholds(t *testing.T) {
	const ticks = 3 * ticksPerMinute
	idle := fakeRun(ticks, func(m int) (float64, int64, int64) { return 0.9, 10, 100 })
	cases := []struct {
		name   string
		sat    func(m int) float64
		cust   func(m int) int64
		cash   func(m int) int64
		notWon func(m int) float64
		want   Measured
	}{
		{"customers not won one apart", nil, nil, nil, func(m int) float64 { return float64(m) }, Felt},
		{"customers not won half apart", nil, nil, nil, func(m int) float64 { return 0.5 }, BarelyFelt},
		{"identical", nil, nil, nil, nil, Unnoticed},
		{"satisfaction one ulp apart", func(m int) float64 { return math.Nextafter(0.9, 1) }, nil, nil, nil, BarelyFelt},
		{"satisfaction just under 0.01 apart", func(m int) float64 { return 0.9 - 0.0099 }, nil, nil, nil, BarelyFelt},
		{"satisfaction 0.01 apart", func(m int) float64 {
			if m == 2 {
				return 0.9 + 0.01
			}
			return 0.9
		}, nil, nil, nil, Felt},
		{"a customer apart at one minute", nil, func(m int) int64 {
			if m == 1 {
				return 9
			}
			return 10
		}, nil, nil, Felt},
		{"cash apart only", nil, nil, func(m int) int64 { return 101 }, nil, Felt},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			restore := newGame
			t.Cleanup(func() { newGame = restore })
			newGame = func(*scenario.Scenario, *registry.Set, sim.Options) (game, error) {
				return &fakeGame{end: ticks, value: func(m int, what string) sim.Value {
					s, n, cash, notWon := 0.9, int64(10), int64(100), 0.0
					switch {
					case what == "sat" && c.sat != nil:
						s = c.sat(m)
					case what == "cust" && c.cust != nil:
						n = c.cust(m)
					case what == "cash" && c.cash != nil:
						cash = c.cash(m)
					case what == "notwon" && c.notWon != nil:
						notWon = c.notWon(m)
					}
					return sim.Value{Data: true, Float: map[string]float64{"sat": s, "notwon": notWon}[what], Int: map[string]int64{"cust": n, "cash": cash}[what]}
				}}, nil
			}
			v := &validator{s: fakeScenario(), o: &Outcome{}}
			res, err := v.ablate(idle, 0)
			if err != nil {
				t.Fatal(err)
			}
			if res.Measured != c.want {
				t.Errorf("measured %s (%+v), want %s", res.Measured, res, c.want)
			}
		})
	}
}

// A game that ends on a renewal ends off a minute's end, with the account
// lost on that tick: both runs' customers are compared at that same tick
// (ISS-002). A weekend crash nobody is active for is unnoticed, nothing
// lost; the day crash costs a bakery, which the account both runs lose on
// the renewal's tick no longer cancels.
//
// @test-link [[rule_felt_on_whole_customer_state]]
// @test-link [[rule_felt_or_unnoticed_by_ablation]]
func TestAblationAtARenewalEnd(t *testing.T) {
	o, err := File(entries(t), nil, validDir+"/ends-on-renewal/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !o.Valid() {
		t.Fatalf("stage %d, findings %v; want valid", o.Stage, o.Findings)
	}
	if o.Idle.End%ticksPerMinute == 0 || o.Idle.Result.Outcome != sim.OutcomeLost {
		t.Fatalf("idle run ends at tick %d, %s; want lost off a minute's end", o.Idle.End, o.Idle.Result.Outcome)
	}
	m := int(o.Idle.End / ticksPerMinute)
	n := o.Idle.segments
	if slices.Equal(o.Idle.customers[m*n:(m+1)*n], o.Idle.endCustomers) {
		t.Fatalf("the idle run's customers do not move after its last minute's end: %v", o.Idle.endCustomers)
	}
	weekend, day := o.Events[0], o.Events[1]
	if weekend.Measured != Unnoticed || weekend.CustomersLost != 0 {
		t.Errorf("weekend crash: %+v; want unnoticed, nothing lost", weekend)
	}
	if day.Measured != Felt || day.CustomersLost != 1 {
		t.Errorf("day crash: %+v; want felt, one customer lost", day)
	}
}

// An error from Step is the finding engine_error, naming the run and the
// error's tick, layer and quantity; an idle run that ends on another state
// hash when repeated is not_deterministic.
//
// @test-link [[req_validator]]
// @test-link [[module_validate]]
func TestRunFailures(t *testing.T) {
	reg := entries(t)
	s, err := scenario.LoadFile(reg, nil, fewDays)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("engine error", func(t *testing.T) {
		restore := newGame
		t.Cleanup(func() { newGame = restore })
		newGame = func(s *scenario.Scenario, set *registry.Set, opt sim.Options) (game, error) {
			g, err := restore(s, set, opt)
			if err != nil || opt.Without == nil {
				return g, err
			}
			return failing{g}, nil // the healthy run
		}
		o, err := Scenario(reg, s)
		if err != nil {
			t.Fatal(err)
		}
		f := refused(t, o, StageRuns, CodeEngineError, "")
		if !strings.Contains(f.Message, "healthy run") || !strings.Contains(f.Message, "tick 7: layer flow, quantity") {
			t.Errorf("message %q", f.Message)
		}
		if o.Idle != nil || o.Healthy != nil {
			t.Errorf("a refused stage 4 kept its runs")
		}
	})
	t.Run("a run that panics", func(t *testing.T) {
		restore := newGame
		t.Cleanup(func() { newGame = restore })
		newGame = func(s *scenario.Scenario, set *registry.Set, opt sim.Options) (game, error) {
			g, err := restore(s, set, opt)
			if err != nil || opt.Without == nil {
				return g, err
			}
			return panicking{g}, nil // the healthy run, in parallel with the idle run
		}
		o, err := Scenario(reg, s)
		if err != nil {
			t.Fatal(err)
		}
		f := refused(t, o, StageRuns, CodeEngineError, "")
		if !strings.Contains(f.Message, "healthy run") || !strings.Contains(f.Message, "panic: injected") {
			t.Errorf("message %q", f.Message)
		}
	})
	t.Run("an ablation that panics", func(t *testing.T) {
		restore := newGame
		t.Cleanup(func() { newGame = restore })
		newGame = func(s *scenario.Scenario, set *registry.Set, opt sim.Options) (game, error) {
			g, err := restore(s, set, opt)
			if err != nil || len(opt.Without) != 1 || opt.Without[0] != 0 {
				return g, err
			}
			return panicking{g}, nil // an ablation run, on its own goroutine
		}
		o, err := Scenario(reg, s)
		if err != nil {
			t.Fatal(err)
		}
		f := refused(t, o, StageFelt, CodeEngineError, "")
		if !strings.Contains(f.Message, "ablation of") || !strings.Contains(f.Message, "panic: injected") {
			t.Errorf("message %q", f.Message)
		}
	})
	t.Run("not deterministic", func(t *testing.T) {
		restore := newGame
		t.Cleanup(func() { newGame = restore })
		built := 0
		newGame = func(s *scenario.Scenario, set *registry.Set, opt sim.Options) (game, error) {
			g, err := restore(s, set, opt)
			if err != nil || opt.Without != nil {
				return g, err
			}
			if built++; built == 2 {
				return otherHash{g}, nil // the repeat
			}
			return g, nil
		}
		o, err := Scenario(reg, s)
		if err != nil {
			t.Fatal(err)
		}
		refused(t, o, StageDeterminism, CodeNotDeterministic, "")
	})
}

// An event that fires without effect in the idle run is refused: a crash
// on a box a manual crash has already taken down. One the idle run ends
// before is refused too.
//
// @test-link [[req_validator]]
// @test-link [[module_validate]]
//
// @test-link [[rule_validator_events_fire_by_timing]]
func TestEventsFire(t *testing.T) {
	t.Run("without effect", func(t *testing.T) {
		o := edited(t, "    expect: felt\n", "    expect: felt\n"+
			"  - {id: late-crash, kind: crash, target: app, timing: {at: \"2027-01-05T17:00:00Z\"}, params: {recovery: manual}, expect: felt}\n")
		f := refused(t, o, StageEvents, CodeEventWithout, "events[2]")
		if !strings.Contains(f.Message, "late-crash") {
			t.Errorf("message %q", f.Message)
		}
	})
	t.Run("background without occurrence", func(t *testing.T) {
		o := edited(t, "    expect: felt\n", "    expect: felt\n"+
			"  - {id: rare, kind: crash, target: db, timing: {background: {mean_interval: \"365d\", from: \"2027-01-05T00:00:00Z\", to: \"2027-01-05T00:01:00Z\"}}, params: {recovery: auto, recover_after: \"25m\"}, expect: felt}\n")
		f := refused(t, o, StageEvents, CodeEventAfterEnd, "events[2]")
		if !strings.Contains(f.Message, "rare") || !strings.Contains(f.Message, "no occurrence") {
			t.Errorf("message %q", f.Message)
		}
	})
	t.Run("background firing", func(t *testing.T) {
		o := edited(t, "    expect: felt\n", "    expect: felt\n"+
			"  - {id: flaky, kind: crash, target: db, timing: {background: {mean_interval: \"12h\"}}, params: {recovery: auto, recover_after: \"25m\"}, expect: felt}\n")
		if !o.Valid() && o.Stage <= StageEvents {
			t.Fatalf("stage %d, findings %v; want past stage 5", o.Stage, o.Findings)
		}
	})
	t.Run("conditional on an unknown observable", func(t *testing.T) {
		o := edited(t, "    expect: felt\n", "    expect: felt\n"+
			"  - {id: rush, kind: crash, target: db, timing: {when: {observable: nowhere, op: \">\", value: 1}}, params: {recovery: manual}, expect: felt}\n")
		refused(t, o, scenario.StageSemantics, sim.CodeUnknownObservable, "events[2].timing.when.observable")
	})
	t.Run("conditional value outside its unit", func(t *testing.T) {
		o := edited(t, "    expect: felt\n", "    expect: felt\n"+
			"  - {id: rush, kind: crash, target: db, timing: {when: {observable: customers, op: \">\", value: 1.5}}, params: {recovery: manual}, expect: felt}\n")
		refused(t, o, scenario.StageSemantics, sim.CodeInvalidCondition, "events[2].timing.when.value")
	})
	t.Run("conditional not firing", func(t *testing.T) {
		o := edited(t, "    expect: felt\n", "    expect: felt\n"+
			"  - {id: rush, kind: crash, target: db, timing: {when: {observable: customers, op: \">\", value: 1000}}, params: {recovery: manual}, expect: felt}\n")
		if !o.Valid() && o.Stage <= StageFelt {
			t.Fatalf("stage %d, findings %v; want past stages 5 and 6", o.Stage, o.Findings)
		}
		if ws := o.Warnings(); o.Valid() && !slices.ContainsFunc(ws, func(w Warning) bool { return w.Code == WarnConditionalNotFired }) {
			t.Errorf("warnings %v", ws)
		}
	})
	t.Run("after the end", func(t *testing.T) {
		// Lost at midnight on the first night: neither crash fires.
		o := edited(t, "params: {at_least: 8}}", `params: {at_least: 11, on: "2027-01-05T00:00:00Z"}}`)
		if o.Valid() || o.Stage != StageEvents || len(o.Findings) != 2 {
			t.Fatalf("stage %d, findings %v; want two at stage 5", o.Stage, o.Findings)
		}
		for i, f := range o.Findings {
			if f.Code != CodeEventAfterEnd || f.Path != fmt.Sprintf("events[%d]", i) || !strings.Contains(f.Message, "objective_failed:1") {
				t.Errorf("finding %d: %+v", i, f)
			}
		}
	})
}

// fakeRun is an idle run of ticks, sampled at every minute's end by f.
func fakeRun(ticks int64, f func(m int) (float64, int64, int64)) *Run {
	r := &Run{End: ticks, segments: 1}
	for m := 0; int64(m)*ticksPerMinute <= ticks; m++ {
		s, n, cash := f(m)
		r.satisfaction = append(r.satisfaction, s)
		r.remembered = append(r.remembered, s)
		r.notWon = append(r.notWon, 0)
		r.customers = append(r.customers, n)
		r.cash = append(r.cash, money.Amount(cash))
		r.state = append(r.state, fakeState(s, n, 0))
	}
	r.endCustomers = r.customers[len(r.customers)-1:]
	return r
}

// fakeScenario has one segment and one event, enough for an ablation.
func fakeScenario() *scenario.Scenario {
	return &scenario.Scenario{
		Customers: scenario.Customers{Segments: []scenario.Segment{{ID: "seg"}}},
		Events:    []scenario.Event{{ID: "e", Expect: expectFelt}},
	}
}

// fakeGame is a run with no simulation behind it: each observable reads
// value(minute, what) of the minute it is in.
type fakeGame struct {
	tick, end int64
	value     func(m int, what string) sim.Value
}

var fakeNames = map[string]int{"cash": 0, "seg.satisfaction": 1, "seg.customers": 2, "journey.apdex": 3, "journey.arrivals": 4, "journey.response_time": 5,
	"seg.remembered": 1, "seg.not_won": 6}

func (g *fakeGame) step(n int64) error                { g.tick = min(g.tick+n, g.end); return nil }
func (g *fakeGame) Tick() int64                       { return g.tick }
func (g *fakeGame) EndTick() int64                    { return g.end }
func (g *fakeGame) Ended() bool                       { return g.tick >= g.end }
func (g *fakeGame) Events() []sim.EventStatus         { return nil }
func (g *fakeGame) Objectives() []sim.ObjectiveResult { return nil }
func (g *fakeGame) Result() (sim.Result, bool)        { return sim.Result{}, g.Ended() }
func (g *fakeGame) Hash() string                      { return "" }
func (g *fakeGame) Lookup(name string) (int, bool) {
	i, ok := fakeNames[name]
	return i, ok
}
func (g *fakeGame) OmniscientValue(i int) sim.Value {
	return g.value(int(g.tick/ticksPerMinute), []string{"cash", "sat", "cust", "apdex", "arrivals", "response", "notwon"}[i])
}
func (g *fakeGame) Segments() []sim.SegmentStatus          { return nil }
func (g *fakeGame) AccountOutcomes() []sim.AccountOutcome  { return nil }
func (g *fakeGame) SegmentMinuteApdex(int) (float64, bool) { return 0, false }
func (g *fakeGame) SegmentTickResponse(int) (float64, float64) {
	return 0, 0
}
func (g *fakeGame) RenewalDraws() []sim.RenewalDraw  { return nil }
func (g *fakeGame) PushWon(int) int64                { return 0 }
func (g *fakeGame) DrawnFailures() []sim.PartFailure { return nil }
func (g *fakeGame) ServiceFees() []ledger.ServiceFee { return nil }
func (g *fakeGame) ClassLoads(dst []sim.ClassLoad) []sim.ClassLoad {
	return dst
}
func (g *fakeGame) BoxLoads(dst []sim.BoxLoad) []sim.BoxLoad { return dst }
func (g *fakeGame) Policies() []sim.PolicyInfo               { return nil }
func (g *fakeGame) Estimate(string, registry.PolicySettings) sim.Estimate {
	return sim.Estimate{}
}
func (g *fakeGame) LossRecords() []sim.LossRecord         { return nil }
func (g *fakeGame) RestoreOutcomes() []sim.RestoreOutcome { return nil }

// CustomerStateHash is the hash of the satisfaction's bits, the customers
// and the customers not won.
func (g *fakeGame) CustomerStateHash() [sha256.Size]byte {
	m := int(g.tick / ticksPerMinute)
	return fakeState(g.value(m, "sat").Float, g.value(m, "cust").Int, g.value(m, "notwon").Float)
}

func fakeState(sat float64, cust int64, notWon float64) [sha256.Size]byte {
	b := binary.LittleEndian.AppendUint64(nil, math.Float64bits(sat))
	b = binary.LittleEndian.AppendUint64(b, uint64(cust))
	b = binary.LittleEndian.AppendUint64(b, math.Float64bits(notWon))
	return sha256.Sum256(b)
}

// panicking is a run whose Step panics.
type panicking struct{ game }

func (g panicking) step(int64) error { panic("injected") }

// failing is a run whose Step fails at tick 7, as on a NaN.
type failing struct{ game }

func (g failing) step(n int64) error {
	if g.Tick()+n >= 7 {
		return errors.New("non-finite value at tick 7: layer flow, quantity journey response time is NaN")
	}
	return g.game.step(n)
}

// otherHash is a run that ends on another state hash.
type otherHash struct{ game }

func (g otherHash) Hash() string { return "sha256:" + strings.Repeat("0", 64) }

// An offer declared offered has an accept run, the idle run with the offer
// accepted as it opens, whose outcome and customers the report gives
// beside the idle run's; an engine error in it is the event's finding at
// stage 6.
//
// @test-link [[rule_validator_accept_run]]
// @test-link [[specification_accept_run_entry_point]]
func TestAcceptRun(t *testing.T) {
	const offerLost = validDir + "/offer-accept-run-lost/scenario.yaml"
	reg := entries(t)
	t.Run("lost where the idle run is won", func(t *testing.T) {
		o, err := File(reg, nil, offerLost)
		if err != nil {
			t.Fatal(err)
		}
		if !o.Valid() {
			t.Fatalf("stage %d, findings %v; want valid", o.Stage, o.Findings)
		}
		i := len(o.Scenario.Events) - 1
		a := o.Events[i].Accept
		if a == nil || a.Result.Outcome != sim.OutcomeLost || o.Idle.Result.Outcome != sim.OutcomeWon {
			t.Fatalf("accept run %+v, idle %s; want lost beside a won idle run", a, o.Idle.Result.Outcome)
		}
		for k := range i {
			if o.Events[k].Accept != nil {
				t.Errorf("event %d is no offer and has an accept run", k)
			}
		}
		e := o.Report().Events[i]
		if e.Accept == nil || e.Accept.Outcome != sim.OutcomeLost || e.Accept.Customers != customersEnd(a) {
			t.Errorf("report event %+v", e)
		}
	})
	t.Run("engine error", func(t *testing.T) {
		restore := newGame
		t.Cleanup(func() { newGame = restore })
		newGame = func(s *scenario.Scenario, set *registry.Set, opt sim.Options) (game, error) {
			g, err := restore(s, set, opt)
			if err != nil || opt.Accept == nil {
				return g, err
			}
			return failing{g}, nil
		}
		o, err := File(reg, nil, offerLost)
		if err != nil {
			t.Fatal(err)
		}
		f := refused(t, o, StageFelt, CodeEngineError, fmt.Sprintf("events[%d]", len(o.Scenario.Events)-1))
		if !strings.Contains(f.Message, "accept run") {
			t.Errorf("message %q", f.Message)
		}
	})
}

// The runs in parallel give the report the runs one after another give,
// and the same idle state hash (rule_validator_runs_in_parallel).
//
// @test-link [[rule_validator_runs_in_parallel]]
func TestRunsInParallel(t *testing.T) {
	reg := entries(t)
	for _, name := range []string{"offer-accept-run-lost", "account-not-renewed-in-healthy-run", "two-segments"} {
		t.Run(name, func(t *testing.T) {
			path := validDir + "/" + name + "/scenario.yaml"
			report := func(seq bool) ([]byte, string) {
				t.Cleanup(func() { sequential = false })
				sequential = seq
				o, err := File(reg, nil, path)
				if err != nil {
					t.Fatal(err)
				}
				b, err := Encode(o.Report())
				if err != nil {
					t.Fatal(err)
				}
				return b, o.Idle.Hash
			}
			par, parHash := report(false)
			seq, seqHash := report(true)
			if !bytes.Equal(par, seq) || parHash != seqHash {
				t.Errorf("the runs in parallel and in sequence differ:\n%s\n%s", par, seq)
			}
		})
	}
}

// The scenario-writing skill's YAML files pass validation as they stand,
// against the game master's catalogue, so the game master starts from a
// scenario the validator passes.
//
// @test-link [[user_story_game_master_writes_a_scenario]]
func TestScenarioWritingFilesValidate(t *testing.T) {
	set := entries(t)
	cat := catalogue(t, set)
	for _, name := range []string{"template.yaml", "example-v03.yaml", "example-v04.yaml", "example-v05.yaml"} {
		t.Run(name, func(t *testing.T) {
			o, err := File(set, cat, "../../.claude/skills/scenario-writing/"+name)
			if err != nil {
				t.Fatal(err)
			}
			if !o.Valid() {
				t.Errorf("stage %d, findings %v; want valid", o.Stage, o.Findings)
			}
		})
	}
}

// catalogue is the game master's catalogue, read against set.
func catalogue(t testing.TB, set *registry.Set) *hardware.Catalogue {
	t.Helper()
	cat, faults, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil || faults != nil {
		t.Fatalf("the catalogue: %v %v", err, faults)
	}
	return cat
}

// A conditional event naming the processor of a NAS is refused at stage 3:
// object storage has no <box>.cpu observable (the same name on a server is
// the validator's own, read by the idle run).
//
// @test-link [[rule_object_storage_kind]]
func TestConditionalEventOnObjectStorageCPU(t *testing.T) {
	set := entries(t)
	o, err := File(set, catalogue(t, set), invalidDir+"/conditional-nas-cpu.yaml")
	if err != nil {
		t.Fatal(err)
	}
	refused(t, o, scenario.StageSemantics, sim.CodeUnknownObservable, "events[0].timing.when.observable")
}
