package save_test

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/view"
)

// rerecordSolution re-records a reference solution (the replay's Rerecord,
// its end checks kept) and requires it to still win (MS §15.3). A game
// that now ends before the save's tick, or ends lost, is reported as a
// reference solution that no longer wins, naming the new end: its tick,
// instant, outcome and reason.
// @test-link [[rule_reference_solutions_follow_model_changes]]
func rerecordSolution(set *registry.Set, doc *save.Document) (*session.Session, []byte, error) {
	s, cut, err := replayHeadless(set, doc, session.ReplayOptions{Rerecord: true})
	var ee *session.EndedError
	if errors.As(err, &ee) {
		r := ee.Result
		return nil, nil, noLongerWins(ee.Tick, r.End.UTC().Format(time.RFC3339), r.Outcome, r.Reason)
	}
	if err != nil {
		return nil, nil, err
	}
	r, ok := s.Result(view.Omniscient)
	if !ok {
		return nil, nil, fmt.Errorf("the re-recorded game has not ended at tick %d", s.Tick())
	}
	if r.Outcome != sim.OutcomeWon {
		return nil, nil, noLongerWins(s.Tick(), r.End, r.Outcome, r.Reason)
	}
	return s, cut, nil
}

// @test-link [[rule_reference_solutions_follow_model_changes]]
func noLongerWins(tick int64, end, outcome, reason string) error {
	return fmt.Errorf("the reference solution no longer wins: its game now ends at tick %d, %s, %s (%s); its scenario goes back to a playtest",
		tick, end, outcome, reason)
}

// A won save whose embedded scenario is edited (its hash recomputed) so
// that the game now goes bankrupt earlier, standing in for a model change,
// is reported as no longer winning, naming the new end; the same save
// under its own scenario re-records and still wins.
// @test-link [[rule_reference_solutions_follow_model_changes]]
// @test-link [[specification_session_replay]]
func TestReferenceSolutionNoLongerWins(t *testing.T) {
	set := registries(t)
	end := strings.NewReplacer(`end:   "2027-02-05T00:00:00Z"`, `end:   "2027-02-01T06:00:00Z"`)
	rich := strings.NewReplacer(`starting_cash: "10.00"`, `starting_cash: "5000.00"`)
	won := newGame(t, set, rich.Replace(end.Replace(bankruptcyYAML(t))))
	for !won.Ended() {
		if _, err := won.Step(86400, false); err != nil {
			t.Fatal(err)
		}
	}
	doc := won.Save()
	if _, _, err := rerecordSolution(set, doc); err != nil {
		t.Fatalf("the won save, re-recorded: %v", err)
	}

	model := *doc
	model.Scenario = newGame(t, set, end.Replace(bankruptcyYAML(t))).Save().Scenario
	_, _, err := rerecordSolution(set, &model)
	want := "the reference solution no longer wins: its game now ends at tick 86401, 2027-02-01T00:00:01Z, lost (bankrupt); its scenario goes back to a playtest"
	if err == nil || err.Error() != want {
		t.Errorf("re-recorded under the changed model: %v\nwant %s", err, want)
	}
}

func registries(t *testing.T) *registry.Set {
	t.Helper()
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	return set
}

func bankruptcyYAML(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(goldenDir + "/bankruptcy/" + scenarioFile)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// newGame is a new game of the scenario text, at tick 0.
func newGame(t *testing.T, set *registry.Set, text string) *session.Session {
	t.Helper()
	sc, err := scenario.Load(set, []byte(text), scenario.Input{})
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.New(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
