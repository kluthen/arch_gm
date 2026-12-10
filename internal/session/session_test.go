package session

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/version"
	"github.com/kluthen/arch_gm/internal/view"
)

const (
	firstScenario = "../../testdata/scenarios/valid/first-server/scenario.yaml"
	fewDays       = "../../testdata/scenarios/valid/few-days/scenario.yaml"
	uiAccounts    = "../../testdata/scenarios/ui/ui-accounts/scenario.yaml"
)

func registries(t testing.TB) *registry.Set {
	t.Helper()
	s := registry.NewSet()
	if err := content.Register(s); err != nil {
		t.Fatal(err)
	}
	return s
}

// noEvents, as load's last edit, empties the scenario's events.
const noEvents = "<no events>"

// load reads a scenario file, each pair of edits replacing one text that
// must be there exactly once.
func load(t testing.TB, set *registry.Set, path string, edits ...string) *scenario.Scenario {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if len(edits)%2 == 1 && edits[len(edits)-1] == noEvents {
		at := strings.Index(text, "\nevents:\n")
		if at < 0 {
			t.Fatal("no events block")
		}
		text = text[:at] + "\nevents: []\n"
		edits = edits[:len(edits)-1]
	}
	for i := 0; i < len(edits); i += 2 {
		if n := strings.Count(text, edits[i]); n != 1 {
			t.Fatalf("edit %q: found %d times", edits[i], n)
		}
		text = strings.Replace(text, edits[i], edits[i+1], 1)
	}
	sc, err := scenario.Load(set, []byte(text), scenario.Input{})
	if err != nil {
		t.Fatal(err)
	}
	return sc
}

func newSession(t testing.TB, path string, edits ...string) *Session {
	t.Helper()
	set := registries(t)
	s, err := New(set, load(t, set, path, edits...))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func step(t testing.TB, s *Session, n int64) sim.Stop {
	t.Helper()
	stop, err := s.Step(n, false)
	if err != nil {
		t.Fatalf("Step(%d) at tick %d: %v", n, s.Tick(), err)
	}
	return stop
}

// short is few-days cut to its first hour, without events: a game that
// ends quickly.
var short = []string{`end:   "2027-01-07T00:00:00Z"`, `end:   "2027-01-04T01:00:00Z"`, noEvents}

func code(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

// @test-link [[api_session]]
// @test-link [[req_session_operations]]
func TestNewIsTickZero(t *testing.T) {
	s := newSession(t, fewDays)
	if s.Tick() != 0 || s.Ended() {
		t.Fatalf("a new game at tick %d, ended %v", s.Tick(), s.Ended())
	}
	notices := s.Notices(0)
	if len(notices) != 1 || notices[0].Kind != sim.NoticeGameStarted {
		t.Fatalf("notices at tick 0: %+v", notices)
	}
	d := s.Save()
	if d.Tick != 0 || d.Status != save.StatusInProgress || len(d.Actions) != 0 || len(d.Checkpoints) != 0 {
		t.Fatalf("the new game's save: %+v", d)
	}
	if err := d.Check(); err != nil {
		t.Fatal(err)
	}
	hash, err := scenario.Hash(s.set, s.sc)
	if err != nil {
		t.Fatal(err)
	}
	if d.Scenario.ID != "few-days" || d.Scenario.SHA256 != hash {
		t.Errorf("the embedded scenario: %s %s", d.Scenario.ID, d.Scenario.SHA256)
	}
	if got := s.State(view.Player); got.Tick != 0 || got.View != "player" {
		t.Errorf("State: tick %d, view %s", got.Tick, got.View)
	}
}

// Tick 0's start-time notices are journaled at the game's creation, right
// after game_started and before anyone joins or steps (MS v0.3 §11): an
// account whose renewal_upcoming falls at the start has it in the journal
// of the new game, at tick 0, and only once after stepping.
//
// @test-link [[api_session]]
func TestNewJournalsTickZeroNotices(t *testing.T) {
	s := newSession(t, uiAccounts, `started: "2026-02-03T00:05:00Z"`, `started: "2026-02-03T00:00:00Z"`)
	notices := s.Notices(0)
	if len(notices) < 2 || notices[0].Kind != sim.NoticeGameStarted || notices[1].Kind != sim.NoticeRenewalUpcoming ||
		notices[1].Tick != 0 {
		t.Fatalf("the new game's notices: %+v", notices)
	}
	if f := notices[1].Fields; len(f) < 2 || f[1].Value != "acme" {
		t.Errorf("renewal_upcoming's fields: %+v", f)
	}
	step(t, s, 120)
	n := 0
	for _, x := range s.Notices(0) {
		if x.Kind == sim.NoticeRenewalUpcoming {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d renewal_upcoming notices after stepping", n)
	}
}

// @test-link [[rule_step_is_the_only_way_time_moves]]
func TestStepSaysWhyItStopped(t *testing.T) {
	s := newSession(t, fewDays, short...)
	if _, err := s.Step(0, false); code(err) != CodeInvalidParams {
		t.Fatalf("Step(0): %v, want invalid_params", err)
	}
	if stop := step(t, s, 125); stop.Reason != sim.StopDone || stop.Ticks != 125 || s.Tick() != 125 {
		t.Fatalf("Step(125): %+v at tick %d", stop, s.Tick())
	}
	if stop := step(t, s, 10_000); stop.Reason != sim.StopEnded || stop.Ticks != 3600-125 || s.Tick() != 3600 {
		t.Fatalf("Step past the end: %+v at tick %d", stop, s.Tick())
	}
	if stop := step(t, s, 10); stop.Reason != sim.StopEnded || stop.Ticks != 0 {
		t.Fatalf("Step on an ended game: %+v", stop)
	}
	notices := s.Notices(1)
	if len(notices) == 0 || notices[len(notices)-1].Kind != sim.NoticeGameEnded {
		t.Errorf("the last notice: %+v, want game_ended", notices)
	}
}

// @test-link [[rule_step_is_the_only_way_time_moves]]
func TestStepStopsOnAlert(t *testing.T) {
	s := newSession(t, fewDays, noEvents)
	if _, err := s.AlertSet("few", "customers<100"); err != nil {
		t.Fatal(err)
	}
	stop, err := s.Step(500, true)
	if err != nil {
		t.Fatal(err)
	}
	if stop.Reason != sim.StopAlert || stop.Ticks != 1 {
		t.Fatalf("Step with an alert firing at tick 0: %+v", stop)
	}
	log := s.AlertLog(0)
	if len(log) != 1 || log[0].Rule != "few" || log[0].Change != sim.ChangeFired {
		t.Fatalf("the alert log: %+v", log)
	}
	if got := s.Alerts(view.Player); len(got) != 1 || got[0].State != "firing" {
		t.Errorf("Alerts: %+v", got)
	}
	if got := s.AlertLog(1); len(got) != 0 {
		t.Errorf("AlertLog(1): %+v", got)
	}
}

// Every player observable has a series, business figures included, one
// sample per minute: each the value at the minute's end, dated by the
// minute's start; anything else is refused with unknown_observable.
//
// @test-link [[api_session]]
// @test-link [[req_session_operations]]
// @test-link [[rule_business_observables_history]]
func TestHistoryServesEveryPlayerObservable(t *testing.T) {
	s := newSession(t, firstScenario)
	player := view.Observables(s.g, view.Player)
	if len(player) != 12 {
		t.Fatalf("the first scenario has %d player observables, want 12", len(player))
	}
	names := []string{}
	for _, o := range player {
		names = append(names, o.Name)
	}
	for _, want := range []string{"cash", "customers", "bakeries.mrr"} {
		if !slices.Contains(names, want) {
			t.Fatalf("no %s among %v", want, names)
		}
	}
	start := s.sc.Start
	// After 3 minutes and a half, at each minute's end, the value then.
	want := map[string][]sim.Value{}
	for range 3 {
		step(t, s, 60)
		for _, o := range player {
			i, _ := s.g.Lookup(o.Name)
			want[o.Name] = append(want[o.Name], s.g.Value(i))
		}
	}
	step(t, s, 30)
	far := start.Add(time.Hour)
	for _, o := range player {
		got, err := s.History(view.Player, o.Name, start, far)
		if err != nil {
			t.Fatalf("%s: %v", o.Name, err)
		}
		if got.Observable != o.Name || got.Unit != o.Unit || len(got.Samples) != 3 {
			t.Fatalf("%s: %+v", o.Name, got)
		}
		for k, smp := range got.Samples {
			if !smp.Time.Equal(start.Add(time.Duration(k) * time.Minute)) {
				t.Errorf("%s: sample %d dated %v", o.Name, k, smp.Time)
			}
			if smp.Value != want[o.Name][k] {
				t.Errorf("%s: sample %d is %+v, want %+v", o.Name, k, smp.Value, want[o.Name][k])
			}
		}
		omni, err := s.History(view.Omniscient, o.Name, start, far)
		if err != nil || len(omni.Samples) != 3 {
			t.Errorf("%s in the omniscient view: %+v, %v", o.Name, omni, err)
		}
	}
	// [from, to): the minutes starting at 00:01, not the one at 00:02.
	got, _ := s.History(view.Player, "cash", start.Add(time.Minute), start.Add(2*time.Minute))
	if len(got.Samples) != 1 || !got.Samples[0].Time.Equal(start.Add(time.Minute)) {
		t.Errorf("[00:01, 00:02): %+v", got.Samples)
	}
	if got, _ := s.History(view.Player, "cash", far, start); len(got.Samples) != 0 {
		t.Errorf("an empty span gives %+v", got.Samples)
	}
	hidden := ""
	for _, o := range view.Observables(s.g, view.Omniscient) {
		if !slices.Contains(names, o.Name) {
			hidden = o.Name
			break
		}
	}
	for _, name := range []string{hidden, "nothing", ""} {
		if _, err := s.History(view.Omniscient, name, start, far); code(err) != CodeUnknownObservable {
			t.Errorf("History(%q): %v, want unknown_observable", name, err)
		}
	}
}

// The ring keeps the last samples only, oldest first.
//
// @test-link [[api_session]]
func TestHistoryKeepsTheLastSamples(t *testing.T) {
	s := newSession(t, fewDays, noEvents)
	s.hist.size = 5
	step(t, s, 8*60)
	got, err := s.History(view.Player, "customers", s.sc.Start, s.sc.End)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Samples) != 5 {
		t.Fatalf("%d samples, want 5", len(got.Samples))
	}
	for k, smp := range got.Samples {
		if want := s.sc.Start.Add(time.Duration(3+k) * time.Minute); !smp.Time.Equal(want) {
			t.Errorf("sample %d dated %v, want %v", k, smp.Time, want)
		}
	}
}

// The journals give the entries at or after a tick; the ledger's is the
// game's.
//
// @test-link [[api_session]]
// @test-link [[api_game_reads]]
func TestJournalsSince(t *testing.T) {
	s := newSession(t, fewDays,
		`start: "2027-01-04T00:00:00Z"`, `start: "2027-01-31T00:00:00Z"`,
		`end:   "2027-01-07T00:00:00Z"`, `end:   "2027-02-02T00:00:00Z"`, noEvents)
	if got := s.Ledger(0); got == nil || len(got) != 0 {
		t.Fatalf("the ledger before any booking: %#v", got)
	}
	step(t, s, 86401)
	all := s.Ledger(0)
	if len(all) == 0 || all[0].Tick != 86400 {
		t.Fatalf("the ledger on the 1st: %+v", all)
	}
	if got := s.Ledger(86400); len(got) != len(all) {
		t.Errorf("Ledger(86400) gives %d entries, want %d", len(got), len(all))
	}
	if got := s.Ledger(86401); len(got) != 0 {
		t.Errorf("Ledger(86401): %+v", got)
	}
	billing := 0
	for _, n := range s.Notices(86400) {
		if n.Tick < 86400 {
			t.Errorf("Notices(86400) gives %+v", n)
		}
		if n.Kind == sim.NoticeBilling {
			billing++
		}
	}
	if billing == 0 {
		t.Error("no billing notice on the 1st")
	}
	if got := s.Notices(0); got[0].Kind != sim.NoticeGameStarted {
		t.Errorf("the first notice: %+v", got[0])
	}
}

// The result exists only once the game has ended, in the omniscient view
// with its omniscient part; the listing of an ended game is empty.
//
// @test-link [[rule_end_of_game_result]]
// @test-link [[rule_unavailable_actions_absent]]
// @test-link [[entity_actions_listing]]
func TestResultAndListingOnceEnded(t *testing.T) {
	s := newSession(t, fewDays, short...)
	if _, ok := s.Result(view.Player); ok {
		t.Fatal("a result while the game runs")
	}
	if l := s.Actions(view.Player); len(l.Actions) == 0 {
		t.Fatal("no action listed while the game runs")
	}
	step(t, s, 3600)
	if !s.Ended() {
		t.Fatal("the game has not ended")
	}
	r, ok := s.Result(view.Player)
	if !ok || r.Outcome == "" || r.Omniscient != nil {
		t.Fatalf("the player result: %+v, %v", r, ok)
	}
	o, ok := s.Result(view.Omniscient)
	if !ok || o.Omniscient == nil || len(o.Omniscient.Segments) != 1 || o.Outcome != r.Outcome {
		t.Fatalf("the omniscient result: %+v", o)
	}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(b), `{"outcome":`) || strings.Contains(string(b), "omniscient") {
		t.Errorf("the player result's JSON: %s", b)
	}
	for _, v := range []view.View{view.Player, view.Omniscient} {
		l := s.Actions(v)
		if l.Actions == nil || len(l.Actions) != 0 || l.MoreLocked || l.Tick != 3600 {
			t.Errorf("the listing of an ended game, %s view: %+v", v, l)
		}
		b, _ := json.Marshal(l)
		if !strings.Contains(string(b), `"actions":[]`) {
			t.Errorf("the listing's JSON: %s", b)
		}
	}
	if d := s.Save(); d.Status != save.StatusEnded || d.Tick != 3600 {
		t.Errorf("the ended game's save: %s at %d", d.Status, d.Tick)
	}
}

// The error document: api, code, message, path when it applies, result
// for game_ended only.
//
// @test-link [[rule_api_errors_have_stable_codes]]
func TestErrorDocument(t *testing.T) {
	b, err := json.Marshal(&Error{Code: CodeInvalidParams, Message: "parameter size is missing", Path: "params.size"})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"api":1,"code":"invalid_params","message":"parameter size is missing","path":"params.size"}`; string(b) != want {
		t.Errorf("got %s\nwant %s", b, want)
	}
	b, _ = json.Marshal(&Error{Code: CodeNoSuchRule, Message: "no rule"})
	if want := `{"api":1,"code":"no_such_rule","message":"no rule"}`; string(b) != want {
		t.Errorf("got %s\nwant %s", b, want)
	}
}

// refused checks that err carries want and that the refusal left the
// save as it was.
func refused(t *testing.T, s *Session, before []byte, err error, want string) {
	t.Helper()
	if code(err) != want {
		t.Errorf("got %v, want %s", err, want)
	}
	b, encErr := save.Encode(s.Save())
	if encErr != nil {
		t.Fatal(encErr)
	}
	if string(b) != string(before) {
		t.Errorf("the refused %s changed the save", want)
	}
}

func saved(t *testing.T, s *Session) []byte {
	t.Helper()
	b, err := save.Encode(s.Save())
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func size(id string) map[string]json.RawMessage {
	return map[string]json.RawMessage{"size": json.RawMessage(`"` + id + `"`)}
}

// An accepted action answers the tick it is stamped with, is logged with
// that stamp and applies in that tick's queue phase.
//
// @test-link [[rule_action_stamped_with_current_tick]]
// @test-link [[api_session]]
func TestActionStampedWithTheCurrentTick(t *testing.T) {
	s := newSession(t, fewDays, noEvents)
	step(t, s, 100)
	n, err := s.Act("restart", "app", nil)
	if err != nil || n != 100 {
		t.Fatalf("Act: %d, %v", n, err)
	}
	if a := s.Save().Actions; len(a) != 1 || a[0].Tick != 100 || a[0].Kind != "restart" || a[0].Target != "app" || a[0].Params == nil {
		t.Fatalf("the action log: %+v", a)
	}
	step(t, s, 1)
	started := false
	for _, n := range s.Notices(100) {
		started = started || (n.Kind == sim.NoticeActionStarted && n.Tick == 100)
	}
	if !started || s.g.BoxState(0) != registry.BoxRestarting {
		t.Errorf("the restart did not apply at tick 100: %+v", s.Notices(100))
	}
	// The state's action in progress started at its stamp and completes at
	// up_at's tick.
	a := s.State(view.Player).Boxes[0].Action
	if o := s.State(view.Omniscient).Omniscient.Boxes[0]; a == nil || a.StartedTick != 100 || o.PendingTick == nil || a.DoneTick != *o.PendingTick {
		t.Errorf("the action in progress %+v, the box %+v", a, o)
	}
	// The listing no longer offers the box's actions, and Act refuses them.
	if _, ok := s.Actions(view.Player).Find("resize", "app"); ok {
		t.Fatal("resize listed during the restart")
	}
	before := saved(t, s)
	_, err = s.Act("resize", "app", size("vm-2"))
	refused(t, s, before, err, CodeActionUnavailable)
}

// One action per box, and one alert action per rule, per tick: a second
// is refused with already_pending and not logged; every accepted action
// applies.
//
// @test-link [[rule_one_action_per_box_or_rule_per_tick]]
// @test-link [[rule_alert_actions_are_player_actions]]
func TestSecondActionInATickAlreadyPending(t *testing.T) {
	s := newSession(t, fewDays, noEvents)
	step(t, s, 60)
	if _, err := s.Act("resize", "app", size("vm-2")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AlertSet("busy", "app.cpu>80"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AlertSet("gone", "app.cpu=nodata"); err != nil {
		t.Fatal(err)
	}
	before := saved(t, s)
	_, err := s.Act("restart", "app", nil)
	refused(t, s, before, err, CodeAlreadyPending)
	_, err = s.Act("resize", "app", size("vm-2"))
	refused(t, s, before, err, CodeAlreadyPending)
	_, err = s.AlertDelete("busy")
	refused(t, s, before, err, CodeAlreadyPending)
	_, err = s.AlertSet("busy", "app.cpu>90")
	refused(t, s, before, err, CodeAlreadyPending)
	// Another box, another rule: accepted.
	if _, err := s.Act("restart", "db", nil); err != nil {
		t.Fatal(err)
	}
	step(t, s, 1)
	if s.g.BoxState(0) != registry.BoxResizing || s.g.BoxState(1) != registry.BoxRestarting {
		t.Errorf("the boxes after the tick: %v, %v", s.g.BoxState(0), s.g.BoxState(1))
	}
	if a := s.Alerts(view.Player); len(a) != 2 || a[0].Rule != "busy" || a[1].Rule != "gone" {
		t.Errorf("the rules after the tick: %+v", a)
	}
	if got := len(s.Save().Actions); got != 4 {
		t.Errorf("%d actions logged, want 4", got)
	}
	// The next tick takes an action on the rule again.
	if _, err := s.AlertDelete("busy"); err != nil {
		t.Errorf("AlertDelete on the next tick: %v", err)
	}
}

// The rule count includes the rules set in the tick; a refused alert_set
// never reaches the simulation.
//
// @test-link [[rule_one_action_per_box_or_rule_per_tick]]
// @test-link [[api_session]]
func TestTooManyRulesCountsThoseSetInTheTick(t *testing.T) {
	s := newSession(t, fewDays, noEvents)
	rule := func(i int) string { return "r" + string(rune('a'+i/26)) + string(rune('a'+i%26)) }
	for i := range 30 {
		if _, err := s.AlertSet(rule(i), "cash<1.00"); err != nil {
			t.Fatal(err)
		}
	}
	step(t, s, 1)
	for i := 30; i < 32; i++ {
		if _, err := s.AlertSet(rule(i), "cash<1.00"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.AlertDelete(rule(0)); err != nil {
		t.Fatal(err)
	}
	before := saved(t, s)
	_, err := s.AlertSet(rule(32), "cash<1.00")
	refused(t, s, before, err, CodeTooManyRules)
	step(t, s, 1)
	if got := len(s.Alerts(view.Player)); got != 31 {
		t.Errorf("%d rules, want 31", got)
	}
	if _, err := s.AlertSet(rule(32), "cash<1.00"); err != nil {
		t.Errorf("the 32nd rule once one was deleted: %v", err)
	}
}

// Each alert action's refusals, in their cases, leave the save unchanged.
//
// @test-link [[rule_alert_actions_are_player_actions]]
// @test-link [[rule_api_errors_have_stable_codes]]
// @test-link [[rule_denials_visible_but_blocked]]
func TestAlertActionRefusals(t *testing.T) {
	s := newSession(t, fewDays, noEvents)
	if _, err := s.AlertSet("quiet", "customers<1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AlertSet("loud", "customers>1"); err != nil {
		t.Fatal(err)
	}
	step(t, s, 1)
	hidden := ""
	for _, o := range view.Observables(s.g, view.Omniscient) {
		if _, err := s.g.CheckCondition(o.Name + "<1"); err != nil {
			hidden = o.Name
			break
		}
	}
	before := saved(t, s)
	for _, c := range []struct {
		name string
		do   func() (int64, error)
		want string
	}{
		{"rule id not an identifier", func() (int64, error) { return s.AlertSet("Bad Rule", "cash<1.00") }, CodeInvalidParams},
		{"empty rule id", func() (int64, error) { return s.AlertAck("") }, CodeInvalidParams},
		{"condition syntax", func() (int64, error) { return s.AlertSet("x", "cash < 1") }, CodeInvalidCondition},
		{"limit in the wrong unit", func() (int64, error) { return s.AlertSet("x", "customers<1.5") }, CodeInvalidCondition},
		{"hidden observable", func() (int64, error) { return s.AlertSet("x", hidden+"<1") }, CodeUnknownObservable},
		{"rule exists", func() (int64, error) { return s.AlertSet("quiet", "cash<1.00") }, CodeRuleExists},
		{"delete no such rule", func() (int64, error) { return s.AlertDelete("none") }, CodeNoSuchRule},
		{"ack no such rule", func() (int64, error) { return s.AlertAck("none") }, CodeNoSuchRule},
		{"ack a resolved alert", func() (int64, error) { return s.AlertAck("quiet") }, CodeNotFiring},
	} {
		_, err := c.do()
		if code(err) != c.want {
			t.Errorf("%s: %v, want %s", c.name, err, c.want)
		}
		refused(t, s, before, err, c.want)
	}
	if _, err := s.AlertAck("loud"); err != nil {
		t.Fatalf("acknowledging a firing alert: %v", err)
	}
	step(t, s, 1)
	before = saved(t, s)
	_, err := s.AlertAck("loud")
	refused(t, s, before, err, CodeNotFiring)
	if a := s.Alerts(view.Player); a[1].State != "acknowledged" {
		t.Errorf("the acknowledged alert: %+v", a[1])
	}
}

// A box action's parameters must fit the listed action's.
//
// @test-link [[rule_unavailable_actions_absent]]
// @test-link [[rule_api_errors_have_stable_codes]]
func TestActChecksTheListing(t *testing.T) {
	s := newSession(t, fewDays, noEvents)
	before := saved(t, s)
	for _, c := range []struct {
		name         string
		kind, target string
		params       map[string]json.RawMessage
		want, path   string
	}{
		{"unknown kind", "scale_out", "app", nil, CodeActionUnavailable, ""},
		{"unknown box", "restart", "cache", nil, CodeActionUnavailable, ""},
		{"no size to move to", "resize", "db", size("db-1"), CodeActionUnavailable, ""},
		{"size missing", "resize", "app", nil, CodeInvalidParams, "params.size"},
		{"the current size", "resize", "app", size("vm-1"), CodeInvalidParams, "params.size"},
		{"a size not allowed", "resize", "app", size("db-1"), CodeInvalidParams, "params.size"},
		{"a size as a number", "resize", "app", map[string]json.RawMessage{"size": json.RawMessage(`2`)}, CodeInvalidParams, "params.size"},
		{"not JSON", "resize", "app", map[string]json.RawMessage{"size": json.RawMessage(`"vm-2`)}, CodeInvalidParams, "params.size"},
		{"a parameter not listed", "restart", "app", map[string]json.RawMessage{"force": json.RawMessage(`true`)}, CodeInvalidParams, "params.force"},
	} {
		_, err := s.Act(c.kind, c.target, c.params)
		var e *Error
		if !errors.As(err, &e) || e.Code != c.want || e.Path != c.path {
			t.Errorf("%s: %v, want %s at %q", c.name, err, c.want, c.path)
		}
		refused(t, s, before, err, c.want)
	}
	// A size accepted is logged as given.
	if _, err := s.Act("resize", "app", map[string]json.RawMessage{"size": json.RawMessage(` "vm-2" `)}); err != nil {
		t.Fatal(err)
	}
	if got := string(s.Save().Actions[0].Params["size"]); got != `"vm-2"` {
		t.Errorf("the logged size: %s", got)
	}
}

// On an ended game every action and alert action is refused with
// game_ended, carrying the result, before the listing is checked.
//
// @test-link [[rule_denials_visible_but_blocked]]
// @test-link [[rule_unavailable_actions_absent]]
// @test-link [[rule_end_of_game_result]]
func TestEndedGameRefusesEveryAction(t *testing.T) {
	s := newSession(t, fewDays, short...)
	if _, err := s.AlertSet("loud", "customers>1"); err != nil {
		t.Fatal(err)
	}
	step(t, s, 3600)
	result, ok := s.Result(view.Player)
	if !ok {
		t.Fatal("no result")
	}
	before := saved(t, s)
	for name, do := range map[string]func() (int64, error){
		"act":              func() (int64, error) { return s.Act("restart", "app", nil) },
		"act not listed":   func() (int64, error) { return s.Act("scale_out", "nowhere", nil) },
		"alert_set":        func() (int64, error) { return s.AlertSet("x", "cash<1.00") },
		"alert_set broken": func() (int64, error) { return s.AlertSet("Bad Rule", "nonsense") },
		"alert_delete":     func() (int64, error) { return s.AlertDelete("loud") },
		"alert_ack":        func() (int64, error) { return s.AlertAck("loud") },
	} {
		_, err := do()
		var e *Error
		if !errors.As(err, &e) || e.Code != CodeGameEnded {
			t.Errorf("%s: %v, want game_ended", name, err)
			continue
		}
		if e.Result == nil || e.Result.Outcome != result.Outcome || e.Result.Omniscient != nil {
			t.Errorf("%s: the result carried: %+v", name, e.Result)
		}
		b, _ := json.Marshal(e)
		if !strings.Contains(string(b), `"result":{"outcome":`) {
			t.Errorf("%s: the error document: %s", name, b)
		}
		refused(t, s, before, err, CodeGameEnded)
	}
}

// A save labelled with another engine whose checkpoints match loads, and
// its Save records the running engine, so the snapshot taken then is used
// on the next load (spec D123).
//
// @test-link [[api_session]]
// @test-link [[specification_snapshot_validity]]
func TestSaveRecordsTheRunningEngine(t *testing.T) {
	s := newSession(t, fewDays)
	if _, err := s.AlertSet("app-down", "app.cpu=nodata"); err != nil {
		t.Fatal(err)
	}
	step(t, s, 100_000)
	doc := reread(t, s.Save())
	doc.Engine = "0.0.9"
	loaded, err := Load(s.set, doc, LoadOptions{})
	if err != nil {
		t.Fatalf("a save of another engine whose checkpoints match: %v", err)
	}
	step(t, loaded, 2*86400-loaded.Tick())
	snap, err := loaded.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	out := loaded.Save()
	if out.Engine != version.EngineVersion {
		t.Fatalf("Save records engine %s, want the running %s", out.Engine, version.EngineVersion)
	}
	again, err := Load(s.set, reread(t, out), LoadOptions{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	if !again.FromSnapshot() {
		t.Error("the save written back does not load from its snapshot")
	}
}
