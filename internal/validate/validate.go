// Package validate is archgm validate's engine (MS §12): stages 1 to 3 as
// the scenario loader reports them, then stages 4 to 7, which run the
// loaded scenario through sim with no player action and judge what the
// runs show, and the report of it all. It imports scenario, hardware,
// registry, sim, money and version, never session or anything above it.
package validate

// @spec-link [[req_validator]]
// @spec-link [[rule_felt_or_unnoticed_by_ablation]]
// @spec-link [[rule_event_declares_felt_or_unnoticed]]
// @spec-link [[rule_validator_accept_run]]
// @spec-link [[specification_accept_run_entry_point]]
// @spec-link [[specification_run_without_drawn_failures]]

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// The run stages (MS §12.1), after the loader's three file stages.
const (
	StageRuns        = 4 // the idle and healthy runs
	StageEvents      = 5 // every event fires, with effect
	StageFelt        = 6 // each event felt or unnoticed, as declared
	StageDeterminism = 7 // the idle run, repeated, ends on the same state hash
)

// The finding codes of stages 4 to 7. A code, once given, is never reused
// for another rule.
const (
	CodeEngineError       = "engine_error"         // a run stopped on a NaN, an infinity or a broken invariant
	CodeEventAfterEnd     = "event_after_end"      // an event not fired when the idle run ended
	CodeEventWithout      = "event_without_effect" // an event fired without effect in the idle run
	CodeFeltUnnoticed     = "felt_event_unnoticed" // declared felt, measured unnoticed
	CodeUnnoticedFelt     = "unnoticed_event_felt" // declared unnoticed, measured felt
	CodeBarelyFelt        = "event_barely_felt"    // neither felt nor unnoticed
	CodeNotDeterministic  = "not_deterministic"    // the idle run, repeated, ended on another state hash
	expectFelt            = "felt"
	expectUnnoticed       = "unnoticed"
	expectOffered         = "offered"
	feltSatisfactionDelta = 0.01 // the satisfaction difference that is felt (MS §12.2)
)

// game is what validate reads of a run: sim.Game's surface (api_game_reads).
type game interface {
	// step runs up to n ticks, stopping early when the game ends; no player
	// acts and no alert rule is set, so nothing else stops it.
	step(n int64) error
	Tick() int64
	EndTick() int64
	Ended() bool
	Events() []sim.EventStatus
	Objectives() []sim.ObjectiveResult
	Result() (sim.Result, bool)
	Hash() string
	Lookup(name string) (int, bool)
	// OmniscientValue is an observable's real value: the validator measures
	// the scenario, not the player's sight (spec D367).
	OmniscientValue(i int) sim.Value
	Segments() []sim.SegmentStatus
	AccountOutcomes() []sim.AccountOutcome
	CustomerStateHash() [sha256.Size]byte
	SegmentMinuteApdex(i int) (float64, bool)
	SegmentTickResponse(i int) (weighted, arrivals float64)
	RenewalDraws() []sim.RenewalDraw
	PushWon(i int) int64
	DrawnFailures() []sim.PartFailure
	ServiceFees() []ledger.ServiceFee
	// ClassLoads and BoxLoads are the last tick's flow's loads, which the
	// heavy hitters and the map's figures read (MS v0.5 §11.6, §21.5).
	ClassLoads(dst []sim.ClassLoad) []sim.ClassLoad
	BoxLoads(dst []sim.BoxLoad) []sim.BoxLoad
	// Policies and Estimate give the starting policies and their estimates;
	// LossRecords and RestoreOutcomes the run's losses and ended restores
	// (MS v0.5 §15.3, §23).
	Policies() []sim.PolicyInfo
	Estimate(id string, set registry.PolicySettings) sim.Estimate
	LossRecords() []sim.LossRecord
	RestoreOutcomes() []sim.RestoreOutcome
}

// newGame builds a run; the tests replace it.
var newGame = func(s *scenario.Scenario, set *registry.Set, opt sim.Options) (game, error) {
	g, err := sim.New(s, set, opt)
	if err != nil {
		return nil, err
	}
	return simGame{g}, nil
}

// simGame is a sim.Game as a run.
type simGame struct{ *sim.Game }

func (g simGame) step(n int64) error {
	_, err := g.Step(n, false)
	return err
}

// Outcome is what validating a scenario found: the findings of the last
// stage run, and, once the runs have passed, what they measured.
type Outcome struct {
	// Scenario is the loaded scenario, nil when stages 1 to 3 refused it;
	// Hash is its scenario hash.
	Scenario *scenario.Scenario
	Hash     string
	// Stage is the last stage run: 7 when the scenario is valid.
	Stage int
	// Findings are the last stage's, in its order; none when valid.
	Findings scenario.Findings
	// Idle and Healthy are the two runs of stage 4, set once it passed.
	Idle, Healthy *Run
	// Events are each event's measurements, in file order, set once stage
	// 6 has measured them all.
	Events []EventResult
	// Facts are the segment parameters the measures and warnings read.
	Facts []SegmentFacts
	// PerSegment reports whether the report gives the per-segment figures:
	// unless the scenario has one segment with one journey whose
	// remembered satisfaction is its stock, which v0.1's figures say whole.
	PerSegment bool
	// policies are the starting policies' estimates, for the durability
	// warnings.
	policies []policyFact
	// pushes reports, per event in file order, whether its kind starts a
	// marketing push.
	pushes []bool
}

// Valid reports whether every stage passed.
func (o *Outcome) Valid() bool {
	return o.Scenario != nil && o.Stage == StageDeterminism && len(o.Findings) == 0
}

// SegmentFacts are a segment's parameters the validator reads, from its
// kind and trait models.
type SegmentFacts struct {
	ID             string
	UTCOffset      int // minutes east of UTC
	Adequacy       float64
	ApdexT         time.Duration // its first journey's
	ChurnThreshold float64
	// RenewalThreshold is a contract segment's renewal threshold, 0
	// without a renewal model.
	RenewalThreshold float64
	// Active is whether it is active at the start.
	Active bool
}

// File validates the scenario file at path: as JSON when its name ends in
// .json, and as its folder's scenario when it is named scenario.yaml, its
// models resolved against cat (nil for none). An error is an I/O error; a
// refused scenario is an Outcome with findings.
//
// @spec-link [[specification_hardware_directory]]
func File(set *registry.Set, cat *hardware.Catalogue, path string) (*Outcome, error) {
	s, err := scenario.LoadFile(set, cat, path)
	var fs scenario.Findings
	if errors.As(err, &fs) {
		return &Outcome{Stage: fs.Stage(), Findings: fs}, nil
	}
	if err != nil {
		return nil, err
	}
	return Scenario(set, s)
}

// Scenario runs stages 4 to 7 on a scenario the loader accepted against
// set. An error is a scenario the engine cannot describe, which is a bug.
// @spec-link [[module_validate]]
func Scenario(set *registry.Set, s *scenario.Scenario) (*Outcome, error) {
	hash, err := scenario.Hash(set, s)
	if err != nil {
		return nil, err
	}
	facts, err := segmentFacts(set, s)
	if err != nil {
		return nil, err
	}
	o := &Outcome{Scenario: s, Hash: hash, Facts: facts}
	v := &validator{set: set, s: s, o: o}
	v.scenarioShape()
	o.PerSegment = perSegment(s)
	for _, e := range s.Events {
		k, err := set.EventKinds.Lookup(e.Kind)
		if err != nil {
			return nil, fmt.Errorf("validate: event %s: %w", e.ID, err)
		}
		_, push := k.Impl.(registry.PushKind)
		o.pushes = append(o.pushes, push)
	}
	v.stages()
	return o, nil
}

// perSegment reports whether a scenario's report gives per-segment
// figures: more than one segment, more than one journey, or a remembered
// satisfaction that is not the stock.
func perSegment(s *scenario.Scenario) bool {
	segs := s.Customers.Segments
	if len(segs) != 1 {
		return true
	}
	for _, t := range segs[0].Traits {
		switch {
		case t.Trait == registry.TraitSatisfaction && t.Model == customers.ModelPeakEnd,
			t.Trait == registry.TraitJourney && t.Model != modelRequestResponse,
			t.Trait == registry.TraitRenewal:
			return true
		}
	}
	return false
}

// modelRequestResponse is v0.1's one-journey model.
const modelRequestResponse = "request_response"

type validator struct {
	set *registry.Set
	s   *scenario.Scenario
	o   *Outcome
	// What the scenario has that the runs record more for.
	inactive, contract, delayedSignals bool
}

// sequential runs the validator's runs one after another; the tests set it
// to compare with the runs in parallel.
var sequential = false

// parallel runs jobs, each on its own goroutine, at most GOMAXPROCS at a
// time, and returns when all have finished. Runs share nothing, so each
// result is the same as run alone (rule_validator_runs_in_parallel).
// @spec-link [[rule_validator_runs_in_parallel]]
func parallel(jobs []func()) {
	if sequential {
		for _, j := range jobs {
			j()
		}
		return
	}
	sem := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for _, j := range jobs {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			j()
		}()
	}
	wg.Wait()
}

// @spec-link [[module_validate]]
// @spec-link [[rule_validator_runs_with_hardware]]
func (v *validator) stages() {
	o := v.o
	if f := v.conditions(); f != nil {
		o.Stage, o.Findings = scenario.StageSemantics, scenario.Findings{*f}
		return
	}
	o.Stage = StageRuns
	all := make([]int, len(v.s.Events))
	for i := range all {
		all[i] = i
	}
	var idle, healthy *Run
	var idleF, healthyF *scenario.Finding
	parallel([]func(){
		func() { idle, idleF = v.record(StageRuns, runIdle, sim.Options{}, watchIdle) },
		func() {
			healthy, healthyF = v.record(StageRuns, runHealthy, sim.Options{Without: all, WithoutFailureDraws: true}, watchHealthy)
		},
	})
	for _, f := range []*scenario.Finding{idleF, healthyF} {
		if f != nil {
			o.Findings = append(o.Findings, *f)
		}
	}
	if o.Findings != nil {
		return
	}
	o.Idle, o.Healthy = idle, healthy
	var err error
	if o.policies, err = v.policyFacts(); err != nil {
		o.Findings = scenario.Findings{engineError(StageRuns, "estimate", err)}
		return
	}

	o.Stage = StageEvents
	if o.Findings = v.fired(idle); o.Findings != nil {
		return
	}

	o.Stage = StageFelt
	o.Events, o.Findings = v.ablations(idle)
	if o.Findings != nil {
		o.Events = nil
		return
	}

	o.Stage = StageDeterminism
	if f := v.repeat(idle); f != nil {
		o.Findings, o.Events = scenario.Findings{*f}, nil
	}
}

// conditions finishes stage 3 for the conditional events: each names an
// omniscient observable of the game, with a value in its unit, which only
// a game built from the scenario knows (rule_conditional_timing). Another
// error building the game is left to the runs.
func (v *validator) conditions() *scenario.Finding {
	_, err := newGame(v.s, v.set, sim.Options{})
	var ce *sim.ConditionalError
	if !errors.As(err, &ce) {
		return nil
	}
	field := "value"
	if ce.Err.Code == sim.CodeUnknownObservable {
		field = "observable"
	}
	f := finding(scenario.StageSemantics, ce.Err.Code, fmt.Sprintf("events[%d].timing.when.%s", ce.Event, field), ce.Err.Reason)
	return &f
}

// fired is stage 5: in the idle run, each event fired, and with effect; a
// background event at least once, and with effect at least once; a
// conditional event that does not fire is a warning, not a finding
// (rule_validator_events_fire_by_timing).
func (v *validator) fired(idle *Run) scenario.Findings {
	var fs scenario.Findings
	for i, e := range idle.Events {
		path := fmt.Sprintf("events[%d]", i)
		switch v.s.Events[i].Timing.Kind {
		case scenario.TimingBackground:
			fs = append(fs, v.firedBackground(idle, path, e)...)
			continue
		case scenario.TimingWhen:
			if e.Outcome == sim.EventNotFired {
				continue // a warning: it may be meant for a line of play only
			}
		}
		switch e.Outcome {
		case sim.EventNotFired:
			fs = append(fs, finding(StageEvents, CodeEventAfterEnd, path, fmt.Sprintf(
				"the %s %s is due at %s, and the idle run ended at %s (%s) before it fired",
				e.Kind, e.ID, v.when(e.Tick), v.when(idle.End), idle.Result.Reason)))
		case sim.EventFiredWithoutEffect:
			fs = append(fs, finding(StageEvents, CodeEventWithout, path, fmt.Sprintf(
				"the %s %s fired at %s without effect: its target %s was not in a state it acts on",
				e.Kind, e.ID, v.when(e.Tick), e.Target)))
		}
	}
	return fs
}

// firedBackground is stage 5 for a background event, whose outcome sums its
// occurrences': one at least fired before the idle run ended, and one at
// least with effect.
func (v *validator) firedBackground(idle *Run, path string, e sim.EventStatus) scenario.Findings {
	switch {
	case len(e.Occurrences) == 0:
		return scenario.Findings{finding(StageEvents, CodeEventAfterEnd, path, fmt.Sprintf(
			"the background %s %s draws no occurrence before its to: lower its mean_interval or widen from and to",
			e.Kind, e.ID))}
	case e.Outcome == sim.EventNotFired:
		return scenario.Findings{finding(StageEvents, CodeEventAfterEnd, path, fmt.Sprintf(
			"the background %s %s first occurs at %s, and the idle run ended at %s (%s) before it fired",
			e.Kind, e.ID, v.when(e.Tick), v.when(idle.End), idle.Result.Reason))}
	case e.Outcome == sim.EventFiredWithoutEffect:
		return scenario.Findings{finding(StageEvents, CodeEventWithout, path, fmt.Sprintf(
			"none of the background %s %s's occurrences had an effect: its target %s was never in a state it acts on",
			e.Kind, e.ID, e.Target))}
	}
	return nil
}

// repeat is stage 7: the idle run, run again, ends on the same state hash.
func (v *validator) repeat(idle *Run) *scenario.Finding {
	g, err := newGame(v.s, v.set, sim.Options{})
	if err != nil {
		f := engineError(StageDeterminism, runRepeat, err)
		return &f
	}
	if err := g.step(g.EndTick()); err != nil {
		f := engineError(StageDeterminism, runRepeat, err)
		return &f
	}
	if h := g.Hash(); h != idle.Hash {
		f := finding(StageDeterminism, CodeNotDeterministic, "", fmt.Sprintf(
			"the idle run, run again, ended at tick %d on state %s; the first ended at tick %d on state %s",
			g.Tick(), h, idle.End, idle.Hash))
		return &f
	}
	return nil
}

// segmentFacts reads each segment's parameters through its kind and trait
// models, and the churn threshold by its parameter's name, as stage 3 does.
func segmentFacts(set *registry.Set, s *scenario.Scenario) ([]SegmentFacts, error) {
	var out []SegmentFacts
	for _, sg := range s.Customers.Segments {
		kind, err := set.SegmentKinds.Lookup(sg.Kind)
		if err != nil {
			return nil, fmt.Errorf("validate: segment %s: %w", sg.ID, err)
		}
		f := SegmentFacts{ID: sg.ID, UTCOffset: kind.Impl.Segment(sg.Params).UTCOffset, Active: sg.Active}
		for _, tr := range sg.Traits {
			e, err := set.TraitModel(sg.Kind, tr.Trait, tr.Model)
			if err != nil {
				return nil, fmt.Errorf("validate: segment %s: %w", sg.ID, err)
			}
			switch impl := e.Impl.(type) {
			case registry.SatisfactionModel:
				_, f.Adequacy = impl.Satisfaction(tr.Params)
			case registry.JourneyModel:
				f.ApdexT = impl.Journeys(tr.Params)[0].ApdexT
			case registry.ChurnModel:
				f.ChurnThreshold = tr.Params[paramChurnThreshold].Decimal
			case registry.RenewalModel:
				f.RenewalThreshold = impl.Renewal(tr.Params).Threshold()
			}
		}
		out = append(out, f)
	}
	return out, nil
}

// paramChurnThreshold is the churn models' threshold parameter, θ.
const paramChurnThreshold = "threshold"

// when writes tick t as an instant in UTC and in each segment's local time.
func (v *validator) when(t int64) string { return When(v.s, v.o.Facts, t) }

// When writes tick t of scenario s as an instant in UTC and in each
// segment's local time: 2027-01-20T08:58:00Z (Wed 09:58 local) with one
// segment, 2027-01-20T08:58:00Z (bakeries Wed 09:58, cafes Wed 03:58
// local) with several.
func When(s *scenario.Scenario, facts []SegmentFacts, t int64) string {
	at := s.Start.Add(time.Duration(t) * time.Second).UTC()
	text := at.Format(time.RFC3339)
	local := func(f SegmentFacts) string {
		return at.In(time.FixedZone("", f.UTCOffset*60)).Format("Mon 15:04")
	}
	switch len(facts) {
	case 0:
	case 1:
		text += fmt.Sprintf(" (%s local)", local(facts[0]))
	default:
		times := make([]string, len(facts))
		for i, f := range facts {
			times[i] = f.ID + " " + local(f)
		}
		text += fmt.Sprintf(" (%s local)", strings.Join(times, ", "))
	}
	return text
}

func finding(stage int, code, path, msg string) scenario.Finding {
	return scenario.Finding{Stage: stage, Code: code, Path: path, Message: msg}
}

// engineError is a run that could not be built or stopped on an error, at
// the stage that ran it: the error names the tick, the layer and the
// quantity.
func engineError(stage int, run string, err error) scenario.Finding {
	return finding(stage, CodeEngineError, "", fmt.Sprintf("the %s run: %v", run, err))
}

// panicError is the error a recovered panic p of a run is reported as, in
// the run's engine_error finding (ISS-009).
func panicError(p any) error { return fmt.Errorf("panic: %v", p) }

// catchRun, deferred by a parallel run, turns the run's panic into its
// error: a run that panics is its engine_error finding, not the end of the
// process.
func catchRun(err *error) {
	if p := recover(); p != nil {
		*err = panicError(p)
	}
}
