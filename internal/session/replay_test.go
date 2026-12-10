package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/version"
	"github.com/kluthen/arch_gm/internal/view"
)

// twoDays is few-days cut to two days, its events kept: a night crash on
// the 5th at 02:00, a day crash between 09:00 and 14:00.
var twoDays = []string{`end:   "2027-01-07T00:00:00Z"`, `end:   "2027-01-06T00:00:00Z"`}

// played is a two-day game with actions of every kind, played to tick
// 150000, and its save.
func played(t *testing.T) (*Session, *save.Document) {
	t.Helper()
	s := newSession(t, fewDays, twoDays...)
	if _, err := s.AlertSet("app-down", "app.cpu=nodata"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AlertSet("poor", "customers<5"); err != nil {
		t.Fatal(err)
	}
	step(t, s, 90_000)
	if _, err := s.Act("resize", "app", map[string]json.RawMessage{"size": json.RawMessage(`"vm-2"`)}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AlertDelete("poor"); err != nil {
		t.Fatal(err)
	}
	step(t, s, 60_000)
	if _, err := s.Act("restart", "db", map[string]json.RawMessage{}); err != nil {
		t.Fatal(err)
	}
	return s, s.Save()
}

func encode(t *testing.T, d *save.Document) []byte {
	t.Helper()
	b, err := save.Encode(d)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// reread is the save written and read back, as a file would give it.
func reread(t *testing.T, d *save.Document) *save.Document {
	t.Helper()
	out, err := save.Read(bytes.NewReader(encode(t, d)))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// @test-link [[specification_session_replay]]
// @test-link [[req_save_and_replay]]
// @test-link [[rule_action_stamped_with_current_tick]]
// @test-link [[rule_alert_actions_are_player_actions]]
func TestLoadReplaysTheSave(t *testing.T) {
	s, d := played(t)
	if len(d.Actions) != 5 || len(d.Checkpoints) != 1 || d.Checkpoints[0].Tick != 86400 {
		t.Fatalf("the save: %d actions, checkpoints %+v", len(d.Actions), d.Checkpoints)
	}
	if a := d.Actions[0]; a.Kind != sim.AlertSet || a.Tick != 0 || string(a.Params["condition"]) != `"app.cpu=nodata"` {
		t.Errorf("the first action: %+v", a)
	}
	loaded, err := Load(s.set, reread(t, d), LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Tick() != s.Tick() || loaded.g.Hash() != s.g.Hash() {
		t.Fatalf("loaded at %d, %s; played at %d, %s", loaded.Tick(), loaded.g.Hash(), s.Tick(), s.g.Hash())
	}
	if !bytes.Equal(encode(t, loaded.Save()), encode(t, d)) {
		t.Errorf("the loaded game's save differs:\n%s\nwant\n%s", encode(t, loaded.Save()), encode(t, d))
	}
	// The restart stamped with the save's tick is queued, not yet run:
	// both games apply it on the next tick alike.
	step(t, s, 1000)
	step(t, loaded, 1000)
	if loaded.g.Hash() != s.g.Hash() {
		t.Error("the games differ after the queued restart")
	}
	if len(loaded.Notices(0)) != len(s.Notices(0)) || len(loaded.AlertLog(0)) != len(s.AlertLog(0)) {
		t.Error("the journals differ")
	}
	got, _ := loaded.History(view.Player, "customers", loaded.sc.Start, loaded.sc.End)
	want, _ := s.History(view.Player, "customers", s.sc.Start, s.sc.End)
	if len(got.Samples) != len(want.Samples) || got.Samples[len(got.Samples)-1] != want.Samples[len(want.Samples)-1] {
		t.Error("the histories differ")
	}
}

// @test-link [[specification_session_replay]]
func TestReplayObserverSeesEveryTick(t *testing.T) {
	s, d := played(t)
	calls := int64(0)
	last := int64(0)
	r, err := Replay(s.set, d, ReplayOptions{Verify: true, Observer: func(o *Session) {
		calls++
		if o.Tick() != last+1 {
			t.Fatalf("the observer at tick %d after %d", o.Tick(), last)
		}
		last = o.Tick()
	}})
	if err != nil {
		t.Fatal(err)
	}
	if calls != d.Tick {
		t.Errorf("the observer was called %d times, want %d", calls, d.Tick)
	}
	if !bytes.Equal(encode(t, r.Save()), encode(t, d)) || r.g.Hash() != s.g.Hash() {
		t.Error("the replay with an observer differs")
	}
}

// A tampered save fails to load, naming the first diverging day.
//
// @test-link [[rule_replay_verifies_checkpoints]]
// @test-link [[req_save_and_replay]]
// @test-link [[specification_session_replay]]
func TestTamperedSaveNamesTheFirstDivergingDay(t *testing.T) {
	s, d := played(t)
	divergence := func(t *testing.T, edit func(*save.Document)) *DivergenceError {
		t.Helper()
		doc := reread(t, d)
		edit(doc)
		_, err := Load(s.set, doc, LoadOptions{})
		var de *DivergenceError
		if !errors.As(err, &de) {
			t.Fatalf("Load: %v, want a divergence", err)
		}
		return de
	}
	t.Run("checkpoint", func(t *testing.T) {
		de := divergence(t, func(doc *save.Document) {
			doc.Checkpoints[0].State = "sha256:" + strings.Repeat("0", 64)
		})
		want := "state differs from the recording at the end of 2027-01-04 (tick 86400)"
		if de.Tick != 86400 || de.Day != "2027-01-04" || de.Error() != want {
			t.Errorf("got %q (%+v)", de.Error(), de)
		}
	})
	t.Run("action moved", func(t *testing.T) {
		de := divergence(t, func(doc *save.Document) { doc.Actions[2].Tick = 50_000 })
		if de.Tick != 86400 {
			t.Errorf("got %v", de)
		}
	})
	t.Run("checkpoint missing from the replay", func(t *testing.T) {
		de := divergence(t, func(doc *save.Document) {
			doc.Checkpoints = append(doc.Checkpoints, save.Checkpoint{Tick: 120000, State: doc.Checkpoints[0].State})
		})
		if de.Tick != 120000 || de.Day != "2027-01-05" {
			t.Errorf("got %v", de)
		}
	})
	t.Run("checkpoint missing from the save", func(t *testing.T) {
		de := divergence(t, func(doc *save.Document) { doc.Checkpoints = doc.Checkpoints[:0] })
		if de.Tick != 86400 {
			t.Errorf("got %v", de)
		}
	})
	t.Run("another engine", func(t *testing.T) {
		de := divergence(t, func(doc *save.Document) {
			doc.Engine = "0.0.9"
			doc.Checkpoints[0].State = "sha256:" + strings.Repeat("1", 64)
		})
		want := "state differs from the recording at the end of 2027-01-04 (tick 86400) (recorded with archgm 0.0.9, replayed with " + version.EngineVersion + ")"
		if de.Error() != want {
			t.Errorf("got %q", de.Error())
		}
	})
	// Without verification the same save replays.
	doc := reread(t, d)
	doc.Checkpoints[0].State = "sha256:" + strings.Repeat("0", 64)
	if _, err := Replay(s.set, doc, ReplayOptions{}); err != nil {
		t.Errorf("Replay without Verify: %v", err)
	}
}

// A save whose actions a player could not have taken fails to replay with
// an ActionError, never a panic; a save that does not fit its scenario or
// its status fails too.
//
// @test-link [[specification_session_replay]]
// @test-link [[rule_one_action_per_box_or_rule_per_tick]]
func TestReplayRefusesWhatAPlayerCouldNot(t *testing.T) {
	s, d := played(t)
	actionError := func(t *testing.T, edit func(*save.Document)) *ActionError {
		t.Helper()
		doc := reread(t, d)
		edit(doc)
		_, err := Load(s.set, doc, LoadOptions{})
		var ae *ActionError
		if !errors.As(err, &ae) {
			t.Fatalf("Load: %v, want an ActionError", err)
		}
		return ae
	}
	resize := d.Actions[2]
	cases := []struct {
		name  string
		edit  func(*save.Document)
		index int
		code  string
	}{
		{"second action on a box in one tick", func(doc *save.Document) {
			doc.Actions = append(doc.Actions[:3], append([]save.Action{{Tick: resize.Tick, Kind: "restart", Target: "app", Params: map[string]json.RawMessage{}}}, doc.Actions[3:]...)...)
		}, 3, CodeAlreadyPending},
		{"unavailable action", func(doc *save.Document) { doc.Actions[2].Kind = "scale_out" }, 2, CodeActionUnavailable},
		{"size not allowed", func(doc *save.Document) { doc.Actions[2].Params["size"] = json.RawMessage(`"vm-1"`) }, 2, CodeInvalidParams},
		{"second alert action on a rule", func(doc *save.Document) {
			doc.Actions = append(doc.Actions[:1], append([]save.Action{{Tick: 0, Kind: sim.AlertDelete, Params: map[string]json.RawMessage{"rule": json.RawMessage(`"app-down"`)}}}, doc.Actions[1:]...)...)
		}, 1, CodeAlreadyPending},
		{"alert action with a target", func(doc *save.Document) { doc.Actions[1].Target = "app" }, 1, CodeInvalidParams},
		{"alert action without its rule", func(doc *save.Document) { delete(doc.Actions[3].Params, "rule") }, 3, CodeInvalidParams},
		{"deleting a rule twice", func(doc *save.Document) {
			doc.Actions = append(doc.Actions, save.Action{Tick: doc.Tick, Kind: sim.AlertDelete, Params: map[string]json.RawMessage{"rule": json.RawMessage(`"poor"`)}})
		}, 5, CodeNoSuchRule},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ae := actionError(t, c.edit)
			if ae.Index != c.index || code(ae) != c.code {
				t.Errorf("got %v (index %d), want %s at %d", ae, ae.Index, c.code, c.index)
			}
		})
	}
	t.Run("33rd rule", func(t *testing.T) {
		ae := actionError(t, func(doc *save.Document) {
			var rules []save.Action
			for i := range 31 {
				rules = append(rules, save.Action{Tick: 0, Kind: sim.AlertSet, Params: map[string]json.RawMessage{
					"rule": jsonString("r" + string(rune('a'+i/26)) + string(rune('a'+i%26))), "condition": jsonString("cash<1.00")}})
			}
			doc.Actions = append(doc.Actions[:2], append(rules, doc.Actions[2:]...)...)
		})
		if ae.Index != 32 || code(ae) != CodeTooManyRules {
			t.Errorf("got %v (index %d)", ae, ae.Index)
		}
	})
	t.Run("stamped after the save's tick", func(t *testing.T) {
		ae := actionError(t, func(doc *save.Document) { doc.Actions[4].Tick = doc.Tick + 1 })
		if ae.Index != 4 {
			t.Errorf("got %v", ae)
		}
	})
	t.Run("stamped out of order", func(t *testing.T) {
		doc := reread(t, d)
		doc.Actions[3].Tick = 10
		if _, err := Load(s.set, doc, LoadOptions{}); !errors.Is(err, save.ErrInvalid) {
			t.Errorf("Load: %v, want the save refused", err)
		}
	})
	t.Run("scenario hash", func(t *testing.T) {
		doc := reread(t, d)
		doc.Scenario.SHA256 = strings.Repeat("a", 64)
		if _, err := Load(s.set, doc, LoadOptions{}); err == nil || !strings.Contains(err.Error(), "hashes to") {
			t.Errorf("Load: %v", err)
		}
	})
	t.Run("status", func(t *testing.T) {
		doc := reread(t, d)
		doc.Status = save.StatusEnded
		if _, err := Load(s.set, doc, LoadOptions{}); err == nil || !strings.Contains(err.Error(), "ended at tick") {
			t.Errorf("Load: %v", err)
		}
	})
	t.Run("past the end", func(t *testing.T) {
		doc := reread(t, d)
		doc.Tick = 3 * 86400
		if _, err := Replay(s.set, doc, ReplayOptions{}); err == nil || !strings.Contains(err.Error(), "game ended at tick") {
			t.Errorf("Load: %v", err)
		}
	})
}

// An ended game's save replays to its end.
//
// @test-link [[specification_session_replay]]
func TestEndedSaveReplays(t *testing.T) {
	s := newSession(t, fewDays, short...)
	step(t, s, 5000)
	d := s.Save()
	loaded, err := Load(s.set, reread(t, d), LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.Ended() || !bytes.Equal(encode(t, loaded.Save()), encode(t, d)) {
		t.Error("the ended game's save does not replay to itself")
	}
}

// Re-recording replays without comparing, and its save carries this
// engine's checkpoints and version, which a verified load then accepts.
//
// @test-link [[rule_replay_events_and_rerecord]]
// @test-link [[specification_session_replay]]
func TestRerecordRewritesCheckpointsAndEngine(t *testing.T) {
	s, d := played(t)
	doc := reread(t, d)
	doc.Engine = "0.0.9"
	doc.Checkpoints[0].State = "sha256:" + strings.Repeat("1", 64)
	if _, err := Load(s.set, reread(t, doc), LoadOptions{}); err == nil {
		t.Fatal("the tampered save loads")
	}
	r, err := Replay(s.set, doc, ReplayOptions{Rerecord: true})
	if err != nil {
		t.Fatal(err)
	}
	out := r.Save()
	if out.Engine != version.EngineVersion || !slices.Equal(out.Checkpoints, d.Checkpoints) {
		t.Fatalf("re-recorded: engine %s, checkpoints %+v; want %s, %+v", out.Engine, out.Checkpoints, version.EngineVersion, d.Checkpoints)
	}
	if !bytes.Equal(encode(t, out), encode(t, d)) {
		t.Error("the re-recorded save differs from the one this engine recorded")
	}
	if _, err := Load(s.set, reread(t, out), LoadOptions{}); err != nil {
		t.Errorf("the re-recorded save fails to load: %v", err)
	}
	if _, err := Replay(s.set, d, ReplayOptions{Verify: true, Rerecord: true}); err == nil {
		t.Error("Verify with Rerecord accepted")
	}
}

// Events gives each event's drawn tick and outcome after a replay: a
// crash on a box that was not up fired without effect.
//
// @test-link [[rule_replay_events_and_rerecord]]
// @test-link [[specification_session_replay]]
func TestEventsAfterReplay(t *testing.T) {
	s := newSession(t, fewDays, `params: {recovery: auto, recover_after: "25m"}`, `params: {recovery: manual}`)
	step(t, s, 140_000) // past the day crash's window, the app still down
	r, err := Replay(s.set, reread(t, s.Save()), ReplayOptions{Verify: true})
	if err != nil {
		t.Fatal(err)
	}
	ev := r.Events()
	if len(ev) != 2 {
		t.Fatalf("events: %+v", ev)
	}
	if ev[0].ID != "night-crash" || ev[0].Outcome != sim.EventFiredWithEffect || ev[0].Tick != 93600 || ev[0].Target != "app" {
		t.Errorf("the night crash: %+v", ev[0])
	}
	if ev[1].ID != "day-crash" || ev[1].Outcome != sim.EventFiredWithoutEffect || ev[1].Tick < 118800 || ev[1].Tick >= 136800 {
		t.Errorf("the day crash on a box already down: %+v", ev[1])
	}
	if !reflect.DeepEqual(ev, s.Events()) {
		t.Error("the replayed game's events differ from the played game's")
	}
}

// bankruptcyScenario is the short set's bankruptcy: a month's expenses,
// billed on 1 February, take its 10.00 below the overdraft at tick 86401.
const bankruptcyScenario = "../../testdata/golden/bankruptcy/scenario.yaml"

// A won game re-recorded under a model where it now goes bankrupt before
// the save's tick fails with an *EndedError carrying the new end: its
// tick, its outcome and its reason. The model change is stood in for by
// the save's embedded scenario, edited and its hash recomputed.
//
// @test-link [[specification_session_replay]]
// @test-link [[rule_reference_solutions_follow_model_changes]]
func TestRerecordOfAGameNowEndingEarlier(t *testing.T) {
	end := []string{`end:   "2027-02-05T00:00:00Z"`, `end:   "2027-02-01T06:00:00Z"`}
	won := newSession(t, bankruptcyScenario, append(end, `starting_cash: "10.00"`, `starting_cash: "5000.00"`)...)
	step(t, won, 200_000)
	if r, ok := won.Result(view.Omniscient); !ok || r.Outcome != sim.OutcomeWon {
		t.Fatalf("the fixture is not won: %+v", r)
	}
	doc := reread(t, won.Save())
	poor := newSession(t, bankruptcyScenario, end...)
	doc.Scenario = poor.Save().Scenario

	for _, opt := range []ReplayOptions{{Rerecord: true}, {}} {
		_, err := Replay(won.set, doc, opt)
		var ee *EndedError
		if !errors.As(err, &ee) {
			t.Fatalf("Replay(%+v): %v, want an *EndedError", opt, err)
		}
		if ee.Tick != 86401 || ee.SaveTick != doc.Tick || ee.Result.Outcome != sim.OutcomeLost || ee.Result.Reason != "bankrupt" {
			t.Errorf("Replay(%+v): %+v", opt, ee)
		}
		want := "session: the game ended at tick 86401 (lost, bankrupt), before the save's tick 108000"
		if err.Error() != want {
			t.Errorf("Replay(%+v): %q, want %q", opt, err, want)
		}
	}
}
