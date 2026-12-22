// Package session is the game every client plays through (MS §14.1): one
// Session holds a simulation, the scenario and registry set it was checked
// against, and what the operations need beside the game (the action log,
// the checkpoints, the journals, the minute histories, the actions accepted
// for the tick the game is at). It checks every submission when it is made,
// so an accepted action always applies, and moves the clock only through
// Step. It never reads the wall clock and is not safe for concurrent use:
// its caller serialises the calls. Replay lives here too (replay.go); save
// holds the documents and their files, and never imports this package.
package session

// @spec-link [[req_engine_api]]
// @spec-link [[req_session_operations]]
// @spec-link [[rule_speed_never_changes_the_game]]

import (
	"encoding/json"
	"fmt"

	"github.com/kluthen/arch_gm/internal/avail"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/view"
)

// The error codes this package raises, with the names of
// rule_api_errors_have_stable_codes.
// @spec-link [[rule_api_errors_have_stable_codes]]
const (
	CodeGameEnded         = "game_ended"
	CodeActionUnavailable = "action_unavailable"
	CodeInvalidParams     = "invalid_params"
	CodeAlreadyPending    = "already_pending"
	CodeInvalidCondition  = sim.CodeInvalidCondition
	CodeUnknownObservable = sim.CodeUnknownObservable
	CodeRuleExists        = "rule_exists"
	CodeTooManyRules      = "too_many_rules"
	CodeNoSuchRule        = "no_such_rule"
	CodeNotFiring         = "not_firing"
)

// API is the version every document carries.
const API = 1

// Error is a refused operation: a stable code, a message for people, the
// path of what was refused where it applies, and, for game_ended only,
// the game's result. A refused operation changes nothing.
// @spec-link [[rule_api_errors_have_stable_codes]]
// @spec-link [[rule_denials_visible_but_blocked]]
type Error struct {
	Code    string
	Message string
	Path    string
	// Result is the ended game's result, for game_ended only. The
	// submissions take no view, so it is the player view's, the one a
	// player is given; a caller in the omniscient view sets it to
	// Result(view.Omniscient) before handing the error on.
	Result *Result
}

func (e *Error) Error() string {
	if e.Path != "" {
		return fmt.Sprintf("%s: %s: %s", e.Code, e.Path, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// MarshalJSON writes the error document: {"api": 1, "code", "message",
// "path" when it applies, "result" for game_ended only}.
// @spec-link [[rule_api_errors_have_stable_codes]]
func (e *Error) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		API     int     `json:"api"`
		Code    string  `json:"code"`
		Message string  `json:"message"`
		Path    string  `json:"path,omitempty"`
		Result  *Result `json:"result,omitempty"`
	}{API, e.Code, e.Message, e.Path, e.Result})
}

// Result is the end-of-game result as the state document in a view
// carries it: the player's result and, in the omniscient view, the
// omniscient part's.
// @spec-link [[rule_end_of_game_result]]
type Result struct {
	view.Result
	Omniscient *view.OmniscientResult `json:"omniscient,omitempty"`
}

// LoadOptions are how a save is loaded beyond its content.
type LoadOptions struct {
	// Snapshot, when set, is the snapshot read beside the save
	// (save.ReadSnapshot). Load uses it only when it is valid for the save
	// and this engine, and ignores it otherwise
	// (specification_snapshot_validity).
	Snapshot *save.Snapshot
}

// Session is one game and what its operations keep beside it.
// @spec-link [[api_session]]
type Session struct {
	set   *registry.Set
	sc    *scenario.Scenario
	g     *sim.Game
	embed save.Scenario // the save's scenario block, as given

	actions     []save.Action
	checkpoints []save.Checkpoint
	simCheck    int // the simulation's checkpoints already appended
	notices     []sim.Notice
	alertLog    []sim.AlertChange
	hist        *histories

	pending pending // the actions accepted for the tick the game is at

	fromSnapshot bool // Load restored it from a snapshot
}

// pending is what was accepted for the tick the game is at.
type pending struct {
	boxes    map[string]bool // boxes, sites and parts with an action, by id (one namespace)
	offers   map[string]bool // offers with an answer
	rules    map[string]bool // rules with an alert action
	policies map[string]bool // policies with a policy action, by id
	sets     int             // alert_set actions
}

func (p *pending) reset() {
	p.boxes, p.offers, p.rules, p.sets = map[string]bool{}, map[string]bool{}, map[string]bool{}, 0
	p.policies = map[string]bool{}
}

// New gives the game at tick 0 of a scenario already read and checked by
// scenario.Load or LoadFile (validator stages 1 to 3) against set, with its
// save begun and the game_started notice journaled.
// @spec-link [[api_session]]
func New(set *registry.Set, sc *scenario.Scenario) (*Session, error) {
	canonical, err := scenario.Canonical(set, sc)
	if err != nil {
		return nil, fmt.Errorf("session: %w", err)
	}
	hash, err := scenario.Hash(set, sc)
	if err != nil {
		return nil, fmt.Errorf("session: %w", err)
	}
	return start(set, sc, save.New(sc.ID, hash, canonical).Scenario)
}

// start builds the session of a new game of sc, embedded in its saves as
// embed; its saves record the running engine (Save).
func start(set *registry.Set, sc *scenario.Scenario, embed save.Scenario) (*Session, error) {
	g, err := sim.New(sc, set, sim.Options{})
	if err != nil {
		return nil, fmt.Errorf("session: %w", err)
	}
	s := &Session{
		set: set, sc: sc, g: g, embed: embed,
		actions: []save.Action{}, checkpoints: []save.Checkpoint{},
		hist: newHistories(g, sc.Start),
	}
	s.pending.reset()
	s.collect()
	return s, nil
}

// Load loads a save: its embedded scenario, refused when it does not hash
// to the save's sha256, replayed to the save's tick through the one replay,
// always verifying its checkpoints. With a snapshot valid for the save,
// the session is restored from it and only the save's ticks after it are
// replayed, every later checkpoint verified; any other snapshot is
// ignored, and the save replayed in full.
func Load(set *registry.Set, doc *save.Document, opt LoadOptions) (*Session, error) {
	if opt.Snapshot != nil {
		if s := fromSnapshot(set, doc, opt.Snapshot); s != nil {
			if err := s.replay(doc, ReplayOptions{Verify: true}); err != nil {
				return nil, err
			}
			return s, nil
		}
	}
	return Replay(set, doc, ReplayOptions{Verify: true})
}

// Tick is the tick the game is at.
func (s *Session) Tick() int64 { return s.g.Tick() }

// Ended reports whether the game has ended.
func (s *Session) Ended() bool { return s.g.Ended() }

// State is the state document in view v, each of the player's actions in
// progress with the tick it started at: the tick of the last action of its
// kind on its box in the action log (a rebuild_array's for a rebuild or a
// reinstall), applied before the tick the game is at; a boot gives its own.
// A rebuild's progress on its array is read from the same start.
func (s *Session) State(v view.View) view.Document {
	d := view.State(s.g, s.sc, v)
	for i := range d.Boxes {
		a := d.Boxes[i].Action
		if a == nil {
			continue
		}
		kind := a.Kind
		if logged, ok := workActions[kind]; ok {
			kind = logged
		}
		for j := len(s.actions) - 1; j >= 0; j-- {
			if l := s.actions[j]; l.Target == d.Boxes[i].ID && l.Kind == kind && l.Tick < s.g.Tick() {
				a.StartedTick = l.Tick
				break
			}
		}
		if a.Kind == workRebuild && a.DoneTick > a.StartedTick {
			setProgress(d.Inventory, d.Boxes[i].ID, (s.g.Tick()-a.StartedTick)*100/(a.DoneTick-a.StartedTick))
		}
	}
	return d
}

// workRebuild is the box action kind of a rebuild in progress.
const workRebuild = "rebuild"

// workActions are the action logged for each box action kind of the
// player's work on a site box's array.
var workActions = map[string]string{workRebuild: "rebuild_array", "reinstall": "rebuild_array"}

// setProgress sets the progress of box's rebuild where the inventory
// shows it.
func setProgress(inventory []view.Inventory, box string, progress int64) {
	for k := range inventory {
		for n := range inventory[k].Arrays {
			if a := &inventory[k].Arrays[n]; a.Box == box && a.Rebuild != nil {
				a.Rebuild.Progress = progress
			}
		}
	}
}

// Actions is the actions listing: avail.List's while the game runs and,
// once it has ended, the empty listing. It is the same in both views.
// @spec-link [[rule_denials_visible_but_blocked]]
func (s *Session) Actions(v view.View) avail.Listing {
	if s.g.Ended() {
		return avail.Listing{API: avail.API, Tick: s.g.Tick(), Actions: []avail.ListedAction{}}
	}
	return avail.List(s.g, s.sc, s.set)
}

// Alerts lists the alert rules in the order they were set, each with its
// alert's state. Rules and alerts are the player's own, the same in both
// views.
func (s *Session) Alerts(v view.View) []view.Alert {
	out := []view.Alert{}
	for _, a := range s.g.Alerts() {
		out = append(out, view.Alert{Rule: a.Rule, Condition: a.Condition, State: a.State.String()})
	}
	return out
}

// Result is the end-of-game result in view v, as the state document
// carries it; false while the game runs.
// @spec-link [[rule_end_of_game_result]]
func (s *Session) Result(v view.View) (Result, bool) {
	d := view.State(s.g, s.sc, v)
	if d.Result == nil {
		return Result{}, false
	}
	r := Result{Result: *d.Result}
	if d.Omniscient != nil {
		r.Omniscient = d.Omniscient.Result
	}
	return r, true
}

// Save is the save at the tick the game is at. It records the running
// engine's version, whatever engine wrote the save loaded: a load has
// verified every checkpoint under this engine, so a save written back
// carries this engine's version and its snapshot can be used.
func (s *Session) Save() *save.Document {
	d := save.New(s.embed.ID, s.embed.SHA256, s.embed.Document)
	d.Tick = s.g.Tick()
	if s.g.Ended() {
		d.Status = save.StatusEnded
	}
	for _, a := range s.actions {
		d.Actions = append(d.Actions, cloneAction(a))
	}
	d.Checkpoints = append(d.Checkpoints, s.checkpoints...)
	return d
}

// cloneAction is a copy of a that shares nothing with it.
func cloneAction(a save.Action) save.Action {
	c := a
	c.Params = make(map[string]json.RawMessage, len(a.Params))
	for k, v := range a.Params {
		c.Params[k] = append(json.RawMessage(nil), v...)
	}
	return c
}

// Step runs up to ticks ticks, and stops early, after the tick, when the
// game ends or, with stopOnAlert, when an alert fires. It is the only
// operation that moves the clock. It runs the simulation in strides that
// end at every minute's end, so each history sample is taken at its tick.
// @spec-link [[rule_step_is_the_only_way_time_moves]]
func (s *Session) Step(ticks int64, stopOnAlert bool) (sim.Stop, error) {
	return s.StepOn(ticks, sim.StopOn{Alert: stopOnAlert})
}

// StepOn runs up to ticks ticks as Step does, and stops early on what on
// names (sim.Game.StepOn): the live driver also stops on an offer opening.
// @spec-link [[rule_step_is_the_only_way_time_moves]]
func (s *Session) StepOn(ticks int64, on sim.StopOn) (sim.Stop, error) {
	if ticks < 1 {
		return sim.Stop{}, &Error{Code: CodeInvalidParams, Path: "ticks",
			Message: fmt.Sprintf("ticks must be at least 1, not %d", ticks)}
	}
	if s.g.Ended() {
		return sim.Stop{Reason: sim.StopEnded}, nil
	}
	var run int64
	for run < ticks {
		stride := min(ticks-run, 60-s.g.Tick()%60)
		before := s.g.Tick()
		stop, err := s.g.StepOn(stride, on)
		run += stop.Ticks
		if s.g.Tick() != before {
			s.pending.reset()
		}
		s.collect()
		if err != nil {
			return sim.Stop{Reason: stop.Reason, Ticks: run}, err
		}
		if stop.Reason != sim.StopDone {
			return sim.Stop{Reason: stop.Reason, Ticks: run}, nil
		}
	}
	return sim.Stop{Reason: sim.StopDone, Ticks: run}, nil
}

// collect journals what the game produced since the last call: its
// notices, its alert changes and its new checkpoints, and the minute's
// sample when the game is at a minute's end.
func (s *Session) collect() {
	s.notices = append(s.notices, s.g.TakeNotices()...)
	s.alertLog = append(s.alertLog, s.g.TakeAlertChanges()...)
	cps := s.g.Checkpoints()
	for _, c := range cps[s.simCheck:] {
		s.checkpoints = append(s.checkpoints, save.Checkpoint{Tick: c.Tick, State: c.Hash})
	}
	s.simCheck = len(cps)
	s.hist.sample(s.g)
}
