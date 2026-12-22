package session

// @spec-link [[req_save_and_replay]]

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/version"
)

// ReplayOptions are how a save is replayed.
// @spec-link [[rule_replay_events_and_rerecord]]
type ReplayOptions struct {
	// Verify compares every checkpoint the replay records with the save's.
	Verify bool
	// Observer, when set, is called after every tick replayed; the replay
	// then steps one tick at a time, and in strides without it.
	Observer func(*Session)
	// Rerecord replays without comparing the checkpoints: the session's
	// are the ones this engine records, and its Save carries them with
	// this engine's version. It excludes Verify.
	Rerecord bool
}

// ActionError is a save's action the replay could not submit: refused by
// the submission checks, stamped before the tick the game was at, or
// stamped after the save's tick.
type ActionError struct {
	Index int   // its place in the save's actions
	Tick  int64 // its stamp
	Kind  string
	Err   error // why: an *Error for a refusal
}

func (e *ActionError) Error() string {
	return fmt.Sprintf("action %d (%s, tick %d): %v", e.Index, e.Kind, e.Tick, e.Err)
}

func (e *ActionError) Unwrap() error { return e.Err }

// DivergenceError is the first checkpoint where the replay and the
// recording differ, or that the recording has and the replay does not.
type DivergenceError struct {
	Tick     int64  // the checkpoint's tick
	Day      string // the UTC day that ended there, YYYY-MM-DD
	Recorded string // the engine that recorded the save
	Running  string // this engine
}

func (e *DivergenceError) Error() string {
	msg := fmt.Sprintf("state differs from the recording at the end of %s (tick %d)", e.Day, e.Tick)
	if e.Recorded != e.Running {
		msg += fmt.Sprintf(" (recorded with archgm %s, replayed with %s)", e.Recorded, e.Running)
	}
	return msg
}

// EndedError is the replayed game ending before the save's tick: under
// another engine, or another scenario, the save's actions no longer last
// as long. It carries the replayed game's result, so that a re-recorded
// reference solution is reported as no longer winning, with its new end.
type EndedError struct {
	Tick     int64      // the tick the replayed game ended at
	SaveTick int64      // the save's tick
	Result   sim.Result // the replayed game's result
}

func (e *EndedError) Error() string {
	return fmt.Sprintf("session: the game ended at tick %d (%s, %s), before the save's tick %d",
		e.Tick, e.Result.Outcome, e.Result.Reason, e.SaveTick)
}

// Replay builds the game from the save's embedded scenario, refused when
// it does not hash to the save's sha256, and replays the save in full.
// Load, archgm replay, the golden tests and the headless stream all go
// through it.
// @spec-link [[specification_session_replay]]
func Replay(set *registry.Set, doc *save.Document, opt ReplayOptions) (*Session, error) {
	if opt.Verify && opt.Rerecord {
		return nil, fmt.Errorf("session: a replay verifies or re-records, not both")
	}
	if err := doc.Check(); err != nil {
		return nil, err
	}
	sc, err := scenario.Load(set, doc.Scenario.Document, scenario.Input{JSON: true})
	if err != nil {
		return nil, fmt.Errorf("session: the save's scenario: %w", err)
	}
	hash, err := scenario.Hash(set, sc)
	if err != nil {
		return nil, fmt.Errorf("session: the save's scenario: %w", err)
	}
	if hash != doc.Scenario.SHA256 {
		return nil, fmt.Errorf("session: the save's scenario hashes to %s, not to the save's sha256 %s", hash, doc.Scenario.SHA256)
	}
	embed := doc.Scenario
	embed.Document = append(json.RawMessage(nil), doc.Scenario.Document...)
	s, err := start(set, sc, embed)
	if err != nil {
		return nil, err
	}
	if err := s.replay(doc, opt); err != nil {
		return nil, err
	}
	return s, nil
}

// replay runs the save's actions on s from the tick s is at to the save's
// tick: those stamped before that tick are already in s's state and its
// action log. Each action is submitted through the session's own checks
// once the game is at its tick.
// @spec-link [[specification_session_replay]]
// @spec-link [[rule_action_stamped_with_current_tick]]
func (s *Session) replay(doc *save.Document, opt ReplayOptions) error {
	from := s.g.Tick()
	for i, a := range doc.Actions {
		if a.Tick < from {
			continue
		}
		if a.Tick < s.g.Tick() {
			return &ActionError{Index: i, Tick: a.Tick, Kind: a.Kind,
				Err: fmt.Errorf("stamped before tick %d, which the game is at", s.g.Tick())}
		}
		if a.Tick > doc.Tick {
			return &ActionError{Index: i, Tick: a.Tick, Kind: a.Kind,
				Err: fmt.Errorf("stamped after the save's tick %d", doc.Tick)}
		}
		if err := s.replayTo(a.Tick, doc, opt); err != nil {
			return err
		}
		if err := s.submit(a); err != nil {
			return &ActionError{Index: i, Tick: a.Tick, Kind: a.Kind, Err: err}
		}
	}
	if err := s.replayTo(doc.Tick, doc, opt); err != nil {
		return err
	}
	ended := doc.Status == save.StatusEnded
	if ended != s.g.Ended() {
		return fmt.Errorf("session: the save is %s at tick %d, the replayed game is not", doc.Status, doc.Tick)
	}
	if opt.Verify && len(s.checkpoints) < len(doc.Checkpoints) {
		return s.divergence(doc, doc.Checkpoints[len(s.checkpoints)].Tick)
	}
	return nil
}

// replayTo steps the game to tick target, verifying each checkpoint it
// records when asked to.
// @spec-link [[specification_session_replay]]
func (s *Session) replayTo(target int64, doc *save.Document, opt ReplayOptions) error {
	for s.g.Tick() < target {
		if s.g.Ended() {
			r, _ := s.g.Result()
			return &EndedError{Tick: s.g.Tick(), SaveTick: doc.Tick, Result: r}
		}
		n := target - s.g.Tick()
		if opt.Observer != nil {
			n = 1
		}
		checked := len(s.checkpoints)
		if _, err := s.Step(n, false); err != nil {
			return err
		}
		if opt.Verify {
			if err := s.verify(doc, checked); err != nil {
				return err
			}
		}
		if opt.Observer != nil {
			opt.Observer(s)
		}
	}
	return nil
}

// verify compares the checkpoints recorded from index from on with the
// save's at the same places.
// @spec-link [[rule_replay_verifies_checkpoints]]
func (s *Session) verify(doc *save.Document, from int) error {
	for i := from; i < len(s.checkpoints); i++ {
		c := s.checkpoints[i]
		if i >= len(doc.Checkpoints) || doc.Checkpoints[i] != c {
			tick := c.Tick
			if i < len(doc.Checkpoints) {
				tick = min(tick, doc.Checkpoints[i].Tick)
			}
			return s.divergence(doc, tick)
		}
	}
	return nil
}

// divergence is the error naming the checkpoint at tick and the day that
// ended there.
// @spec-link [[rule_replay_verifies_checkpoints]]
func (s *Session) divergence(doc *save.Document, tick int64) error {
	end := calendar.Instant(s.sc.Start, tick)
	return &DivergenceError{Tick: tick, Day: end.Add(-time.Second).UTC().Format(time.DateOnly),
		Recorded: doc.Engine, Running: version.EngineVersion}
}

// Events lists each scenario event, in file order, with its drawn tick
// and its outcome so far: not yet fired, fired with or without effect, or
// left out.
// @spec-link [[rule_replay_events_and_rerecord]]
func (s *Session) Events() []sim.EventStatus { return s.g.Events() }

// submit submits a save's action through the submission check its kind
// names.
func (s *Session) submit(a save.Action) error {
	var err error
	switch a.Kind {
	case sim.AlertSet, sim.AlertDelete, sim.AlertAck:
		var rule, condition string
		if err := alertParams(a, &rule, &condition); err != nil {
			return err
		}
		switch a.Kind {
		case sim.AlertSet:
			_, err = s.AlertSet(rule, condition)
		case sim.AlertDelete:
			_, err = s.AlertDelete(rule)
		default:
			_, err = s.AlertAck(rule)
		}
	default:
		_, err = s.Act(a.Kind, a.Target, a.Params)
	}
	return err
}

// alertParams reads an alert action's parameters from a save: rule, and
// condition for alert_set, each a string, and nothing else.
func alertParams(a save.Action, rule, condition *string) error {
	names, into := []string{"rule"}, []*string{rule}
	if a.Kind == sim.AlertSet {
		names, into = append(names, "condition"), append(into, condition)
	}
	if a.Target != "" {
		return &Error{Code: CodeInvalidParams, Path: "target", Message: "an alert action has no target"}
	}
	for _, name := range slices.Sorted(maps.Keys(a.Params)) {
		if !slices.Contains(names, name) {
			return invalidParam(name, "is not a parameter of this action")
		}
	}
	for i, name := range names {
		v, ok := a.Params[name]
		if !ok {
			return invalidParam(name, "is missing")
		}
		r, err := rawOf(v)
		if err != nil || r.Kind != registry.RawString {
			return invalidParam(name, "must be a string")
		}
		*into[i] = r.Text
	}
	return nil
}
