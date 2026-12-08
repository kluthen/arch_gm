// The golden replays (MS §15.3): an external test package, so that it may
// replay through session and stream without an import cycle.
package save_test

// @test-link [[specification_golden_layout]]
// @test-link [[rule_golden_replays]]
// @test-link [[rule_daily_state_checkpoints]]
// @test-link [[req_save_and_replay]]
// @test-link [[specification_state_stream]]
// @test-link [[rule_stream_cadence]]

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/stream"
	"github.com/kluthen/arch_gm/internal/view"
)

// updateGolden rewrites the golden files: make golden.
var updateGolden = flag.Bool("update-golden", false, "rewrite testdata/golden's game.save.json, result.json and stream.ndjson")

const goldenDir = "../../testdata/golden"

// A golden case's files.
const (
	saveFile     = "game.save.json"
	resultFile   = "result.json"
	streamFile   = "stream.ndjson"
	scenarioFile = "scenario.yaml"
	actionsFile  = "actions.json"
)

// goldenCadence is the golden streams' cadence, in the omniscient view.
const goldenCadence = time.Hour

// TestGolden replays every case's save with verification and requires its
// checkpoints, its result in the omniscient view, and its headless stream,
// cut by the same replay, identical to the recorded ones. A case written by
// hand is also rebuilt from its sources, and must give the same save. With
// -update-golden it rewrites the files instead: a case with sources rebuilt
// from them, a recorded case re-recorded.
func TestGolden(t *testing.T) {
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	dirs, err := filepath.Glob(filepath.Join(goldenDir, "*", saveFile))
	if err != nil {
		t.Fatal(err)
	}
	sources, err := filepath.Glob(filepath.Join(goldenDir, "*", scenarioFile))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]bool{}
	for _, p := range append(dirs, sources...) {
		cases[filepath.Dir(p)] = true
	}
	if len(cases) == 0 {
		t.Fatal("no golden case")
	}
	for _, dir := range slices.Sorted(maps.Keys(cases)) {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			if *updateGolden {
				rewrite(t, set, dir)
				return
			}
			check(t, set, dir)
		})
	}
}

// check replays the case's save with verification, cutting its stream.
func check(t *testing.T, set *registry.Set, dir string) {
	recorded, err := os.ReadFile(filepath.Join(dir, saveFile))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := save.Read(bytes.NewReader(recorded))
	if err != nil {
		t.Fatal(err)
	}
	s, cut := headless(t, set, doc, session.ReplayOptions{Verify: true})
	wantStream, err := os.ReadFile(filepath.Join(dir, streamFile))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(cut, wantStream) {
		t.Errorf("the headless stream differs from %s: run make golden if the model changed", streamFile)
	}
	if !s.Ended() {
		t.Fatalf("the game has not ended at tick %d: a golden case is played to its end", s.Tick())
	}
	saved, err := save.Encode(s.Save())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(saved, recorded) {
		t.Errorf("the replayed game's save differs from %s", saveFile)
	}
	want, err := os.ReadFile(filepath.Join(dir, resultFile))
	if err != nil {
		t.Fatal(err)
	}
	if got := result(t, s); !bytes.Equal(got, want) {
		t.Errorf("the result differs from %s:\n%s", resultFile, got)
	}
	if hasSources(t, dir) {
		built, err := save.Encode(build(t, set, dir).Save())
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(built, recorded) {
			t.Errorf("the game built from %s and %s differs from %s: run make golden", scenarioFile, actionsFile, saveFile)
		}
	}
}

// rewrite rebuilds a case with sources, re-records a recorded case, and
// writes its save, its result and its stream: a rebuilt case's stream from
// a replay of the new save, a re-recorded case's from the re-recording.
func rewrite(t *testing.T, set *registry.Set, dir string) {
	var s *session.Session
	var cut []byte
	if hasSources(t, dir) {
		s = build(t, set, dir)
		_, cut = headless(t, set, s.Save(), session.ReplayOptions{})
	} else {
		doc, err := save.ReadFile(filepath.Join(dir, saveFile))
		if err != nil {
			t.Fatal(err)
		}
		s, cut = headless(t, set, doc, session.ReplayOptions{Rerecord: true})
	}
	if !s.Ended() {
		t.Fatalf("the game has not ended at tick %d", s.Tick())
	}
	write(t, dir, s, cut)
}

// write writes a case's save, its result and its stream.
func write(t *testing.T, dir string, s *session.Session, cut []byte) {
	t.Helper()
	if err := save.WriteFile(filepath.Join(dir, saveFile), s.Save()); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, resultFile), result(t, s), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, streamFile), cut, 0o644); err != nil {
		t.Fatal(err)
	}
}

// headless replays doc once with opt, cutting its headless stream at the
// golden cadence in the omniscient view, as NDJSON.
func headless(t *testing.T, set *registry.Set, doc *save.Document, opt session.ReplayOptions) (*session.Session, []byte) {
	t.Helper()
	s, cut, err := replayHeadless(set, doc, opt)
	if err != nil {
		t.Fatalf("the replay: %v", err)
	}
	return s, cut
}

// replayHeadless is headless returning the replay's error.
func replayHeadless(set *registry.Set, doc *save.Document, opt session.ReplayOptions) (*session.Session, []byte, error) {
	var b bytes.Buffer
	s, err := stream.Headless(set, doc, opt, view.Omniscient, goldenCadence, func(m stream.Message) error {
		return stream.WriteNDJSON(&b, m)
	})
	return s, b.Bytes(), err
}

func hasSources(t *testing.T, dir string) bool {
	_, err := os.Stat(filepath.Join(dir, scenarioFile))
	if errors.Is(err, os.ErrNotExist) {
		return false
	}
	if err != nil {
		t.Fatal(err)
	}
	return true
}

// build plays a hand-written case: its scenario from tick 0, each action
// of its log submitted at its tick through the session's checks, the game
// stepped to its end.
func build(t *testing.T, set *registry.Set, dir string) *session.Session {
	t.Helper()
	sc, err := scenario.LoadFile(set, filepath.Join(dir, scenarioFile))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, actionsFile))
	if err != nil {
		t.Fatal(err)
	}
	var actions []save.Action
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&actions); err != nil {
		t.Fatalf("%s: %v", actionsFile, err)
	}
	s, err := session.New(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	for i, a := range actions {
		if a.Tick < s.Tick() {
			t.Fatalf("%s: action %d at tick %d, before tick %d", actionsFile, i, a.Tick, s.Tick())
		}
		if a.Tick > s.Tick() {
			if _, err := s.Step(a.Tick-s.Tick(), false); err != nil {
				t.Fatal(err)
			}
			if s.Tick() != a.Tick {
				t.Fatalf("%s: action %d at tick %d: the game ended at tick %d", actionsFile, i, a.Tick, s.Tick())
			}
		}
		if err := submit(s, a); err != nil {
			t.Fatalf("%s: action %d (%s at tick %d): %v", actionsFile, i, a.Kind, a.Tick, err)
		}
	}
	for !s.Ended() {
		if _, err := s.Step(86400, false); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

// submit submits an action of the log through the operation its kind
// names, as a player would.
func submit(s *session.Session, a save.Action) error {
	str := func(name string) (string, error) {
		var v string
		if err := json.Unmarshal(a.Params[name], &v); err != nil {
			return "", fmt.Errorf("params.%s: %v", name, err)
		}
		return v, nil
	}
	switch a.Kind {
	case sim.AlertSet, sim.AlertDelete, sim.AlertAck:
		rule, err := str("rule")
		if err != nil {
			return err
		}
		switch a.Kind {
		case sim.AlertSet:
			cond, err := str("condition")
			if err != nil {
				return err
			}
			_, err = s.AlertSet(rule, cond)
			return err
		case sim.AlertDelete:
			_, err = s.AlertDelete(rule)
		default:
			_, err = s.AlertAck(rule)
		}
		return err
	}
	if a.Params == nil {
		a.Params = map[string]json.RawMessage{}
	}
	_, err := s.Act(a.Kind, a.Target, a.Params)
	return err
}

// result is the game's result in the omniscient view, as archgm replay
// --json --view omniscient prints it.
func result(t *testing.T, s *session.Session) []byte {
	t.Helper()
	r, ok := s.Result(view.Omniscient)
	if !ok {
		t.Fatal("no result")
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
