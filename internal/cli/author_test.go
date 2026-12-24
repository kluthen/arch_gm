package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/version"
	"github.com/kluthen/arch_gm/internal/view"
)

const (
	alertLifecycle = "../../testdata/golden/alert-lifecycle/scenario.yaml" // two days from 2027-01-04; app.cpu has no data at first
	fewDaysYAML    = "../../testdata/scenarios/valid/few-days/scenario.yaml"
)

// author runs an author command and fails the test on a status other than
// want.
func author(t *testing.T, want int, args ...string) string {
	t.Helper()
	status, stdout, stderr := run(append([]string{"author"}, args...)...)
	if status != want {
		t.Fatalf("archgm author %s: status %d, want %d (stdout %q, stderr %q)", strings.Join(args, " "), status, want, stdout, stderr)
	}
	return stdout + stderr
}

// newGame starts a game of the scenario in a temporary save file.
func newGame(t *testing.T, scenarioPath string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "game.json")
	author(t, 0, "new", scenarioPath, "--save", path)
	return path
}

func readBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func readSave(t *testing.T, path string) *save.Document {
	t.Helper()
	doc, err := save.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// play steps an action log on a new game of few-days.
func play(t *testing.T) []byte {
	path := newGame(t, fewDaysYAML)
	author(t, 0, "alert", path, "set", "app-down", "app.cpu=nodata")
	author(t, 0, "advance", path, "1h")
	author(t, 0, "act", path, "resize", "app", "--param", "size=vm-2")
	author(t, 0, "run", path, "--until", "day-end")
	author(t, 0, "alert", path, "delete", "app-down")
	author(t, 0, "run", path, "--until", "time=2027-01-05T12:00:00Z", "--until", "alert")
	author(t, 0, "act", path, "restart", "db")
	author(t, 0, "advance", path, "1d6h")
	return readBytes(t, path)
}

// The same action log stepped twice gives identical saves.
//
// @test-link [[api_author_commands]]
// @test-link [[rule_step_is_the_only_way_time_moves]]
func TestAuthorStepsDeterministically(t *testing.T) {
	first, second := play(t), play(t)
	if !bytes.Equal(first, second) {
		t.Fatal("the same action log stepped twice gives different saves")
	}
	doc, err := save.Read(bytes.NewReader(first))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Tick != 86400+12*3600+30*3600 || len(doc.Actions) != 4 || len(doc.Checkpoints) != 2 {
		t.Fatalf("tick %d, %d actions, %d checkpoints", doc.Tick, len(doc.Actions), len(doc.Checkpoints))
	}
}

// A save labelled with another engine, whose checkpoints match, is written
// back with the running engine, and its snapshot is then used on the next
// load.
//
// @test-link [[api_author_commands]]
// @test-link [[api_session]]
// @test-link [[specification_snapshot_validity]]
func TestAuthorWritesTheRunningEngine(t *testing.T) {
	path := newGame(t, fewDaysYAML)
	author(t, 0, "advance", path, "1d1h")
	doc := readSave(t, path)
	doc.Engine = "0.0.9"
	if err := save.WriteFile(path, doc); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(save.SnapshotPath(path)); err != nil {
		t.Fatal(err)
	}
	author(t, 0, "advance", path, "1d")
	if got := readSave(t, path).Engine; got != version.EngineVersion {
		t.Fatalf("written back with engine %s, want %s", got, version.EngineVersion)
	}
	if !loadsFromSnapshot(t, path) {
		t.Error("the next load does not use the snapshot")
	}
}

// loadsFromSnapshot loads the save as an author command does and reports
// whether the load used the snapshot beside it.
func loadsFromSnapshot(t *testing.T, path string) bool {
	t.Helper()
	snap, err := save.ReadSnapshot(save.SnapshotPath(path))
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.Load(registries(), readSave(t, path), session.LoadOptions{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	return s.FromSnapshot()
}

// An advance across two midnights writes the snapshot of the second
// checkpoint, captured at it, and the next command loads from it.
//
// @test-link [[api_author_commands]]
// @test-link [[specification_snapshot_validity]]
func TestAuthorWritesTheLastCheckpointsSnapshot(t *testing.T) {
	path := newGame(t, fewDaysYAML)
	author(t, 0, "advance", path, "2d1h")
	snap, err := save.ReadSnapshot(save.SnapshotPath(path))
	if err != nil {
		t.Fatal(err)
	}
	if snap.Tick != 2*86400 {
		t.Fatalf("snapshot at tick %d, want the second checkpoint's, %d", snap.Tick, 2*86400)
	}
	if !loadsFromSnapshot(t, path) {
		t.Fatal("the next load does not use the snapshot")
	}
	author(t, 0, "state", path)
	if got := readSave(t, path).Tick; got != 2*86400+3600 {
		t.Fatalf("the save is at tick %d after state", got)
	}
}

// run stops after the first tick a condition holds, and on an alert only
// with alert; advance runs past a firing alert.
//
// @test-link [[specification_author_stop_conditions]]
// @test-link [[rule_run_stop_conditions]]
// @test-link [[rule_stepping_runs_past_alerts]]
func TestAuthorRunStopConditions(t *testing.T) {
	path := newGame(t, alertLifecycle)
	author(t, 0, "alert", path, "set", "many", "customers>5")        // fires at tick 0: 10 customers
	author(t, 0, "alert", path, "set", "app-down", "app.cpu=nodata") // fires in the night crash
	tick := func() int64 { return readSave(t, path).Tick }

	out := author(t, 0, "run", path, "--until", "for=1h")
	if tick() != 3600 || !strings.Contains(out, "stopped (for=1h)") {
		t.Fatalf("for=1h past a firing alert: tick %d, %q", tick(), out)
	}
	out = author(t, 0, "run", path, "--until", "day-end") // past the night crash's alert
	if tick() != 86400 || !strings.Contains(out, "stopped (day-end)") {
		t.Fatalf("day-end: tick %d, %q", tick(), out)
	}
	out = author(t, 0, "run", path, "--until", "time=2027-01-05T06:30:00Z")
	if tick() != 86400+6*3600+1800 {
		t.Fatalf("time=: tick %d, %q", tick(), out)
	}
	out = author(t, 0, "run", path, "--until", "month-end")
	if tick() != 2*86400 || !strings.Contains(out, "stopped (ended)") {
		t.Fatalf("month-end after the game's end: tick %d, %q", tick(), out)
	}

	// alert: after the firing tick, and only with alert.
	path = newGame(t, alertLifecycle)
	author(t, 0, "alert", path, "set", "many", "customers>5")
	out = author(t, 0, "run", path, "--until", "alert")
	if tick() != 1 || !strings.Contains(out, "stopped (alert)") {
		t.Fatalf("alert: tick %d, %q", tick(), out)
	}
	author(t, 0, "advance", path, "1h")
	if tick() != 3601 {
		t.Fatalf("advance past an alert: tick %d", tick())
	}

	// notice>=: after the tick that emits one.
	path = newGame(t, alertLifecycle)
	out = author(t, 0, "run", path, "--until", "notice>=info", "--json")
	if !strings.Contains(out, `"reason": "notice>=info"`) || !strings.Contains(out, `"severity": "info"`) {
		t.Fatalf("notice>=info: %q", out)
	}
	notices := author(t, 0, "notices", path, "--since", "1", "--json")
	if !strings.Contains(notices, `"tick": `) {
		t.Fatalf("notices: %q", notices)
	}
}

// A refused condition steps no tick and leaves the save unchanged, byte
// for byte; so does a refused advance of a zero duration.
//
// @test-link [[specification_author_stop_conditions]]
// @test-link [[api_author_commands]]
func TestAuthorRefusalsLeaveTheSave(t *testing.T) {
	path := newGame(t, fewDaysYAML)
	author(t, 0, "advance", path, "90s")
	before := readBytes(t, path)
	for _, tc := range []struct {
		args []string
		code string
	}{
		{[]string{"run", path, "--until", "nonsense!"}, "invalid_condition"},
		{[]string{"run", path, "--until", "for=1h", "--until", "time=2027-01-04T00:00:00Z"}, "invalid_condition"},
		{[]string{"run", path, "--until", "notice>=loud"}, "invalid_condition"},
		{[]string{"advance", path, "0s"}, "invalid_params"},
		{[]string{"act", path, "restart", "nobox"}, "action_unavailable"},
		{[]string{"alert", path, "ack", "nope"}, "no_such_rule"},
	} {
		out := author(t, 1, tc.args...)
		if !strings.Contains(out, tc.code) {
			t.Errorf("%v: %q does not say %s", tc.args, out, tc.code)
		}
		if !bytes.Equal(readBytes(t, path), before) {
			t.Fatalf("%v changed the save", tc.args)
		}
	}
}

// A game_ended refusal shows the game's result in the player view.
//
// @test-link [[api_author_commands]]
func TestAuthorGameEndedShowsTheResult(t *testing.T) {
	path := newGame(t, alertLifecycle)
	author(t, 0, "advance", path, "3d")
	out := author(t, 1, "act", path, "restart", "app")
	if !strings.Contains(out, "game_ended") || !strings.Contains(out, "result: won (end)") {
		t.Fatalf("%q", out)
	}
	out = author(t, 1, "act", path, "restart", "app", "--json")
	if !strings.Contains(out, `"code": "game_ended"`) || !strings.Contains(out, `"outcome": "won"`) || strings.Contains(out, `"omniscient"`) {
		t.Fatalf("%q", out)
	}
	out = author(t, 0, "result", path, "--view", "omniscient", "--json")
	if !strings.Contains(out, `"omniscient"`) {
		t.Fatalf("the omniscient result: %q", out)
	}
}

// Under ARCHGM_PLAYER_ONLY=1 every author command and every headless
// command is refused with forbidden_for_player and status 1, read from
// the command's class; version still runs.
//
// @test-link [[specification_command_classes]]
// @test-link [[rule_player_only_mode]]
func TestPlayerOnlyRefusesAuthorAndHeadlessCommands(t *testing.T) {
	t.Setenv(PlayerOnlyEnv, "1")
	seen := map[string]bool{}
	for _, c := range commands {
		if c.class == 0 {
			t.Errorf("%s has no class", c.fullName())
		}
		if c.class != classAuthor && c.class != classHeadless {
			continue
		}
		seen[c.fullName()] = true
		status, stdout, stderr := run(strings.Fields(c.fullName())...)
		if status != 1 || stdout != "" || !strings.Contains(stderr, "forbidden_for_player") {
			t.Errorf("%s: status %d, stdout %q, stderr %q", c.fullName(), status, stdout, stderr)
		}
	}
	for _, name := range []string{"validate", "schema", "replay", "bench", "serve", "author new", "author run", "author advance"} {
		if !seen[name] {
			t.Errorf("%s is not refused", name)
		}
	}
	if status, stdout, _ := run("version"); status != 0 || !strings.HasPrefix(stdout, "engine ") {
		t.Errorf("version under player-only: status %d, %q", status, stdout)
	}
}

// scenarioWith writes a copy of the scenario at path, each pair of edits
// replacing one text that must be there exactly once.
func scenarioWith(t *testing.T, path string, edits ...string) string {
	t.Helper()
	text := string(readBytes(t, path))
	for i := 0; i+1 < len(edits); i += 2 {
		if n := strings.Count(text, edits[i]); n != 1 {
			t.Fatalf("edit %q: found %d times", edits[i], n)
		}
		text = strings.Replace(text, edits[i], edits[i+1], 1)
	}
	dir := filepath.Join(t.TempDir(), filepath.Base(filepath.Dir(path))) // a scenario's folder is its id
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "scenario.yaml")
	if err := os.WriteFile(out, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return out
}

// firstMinuteEnd steps a session of the scenario, from tick from, minute
// by minute, and gives the first minute's end after from at which holds
// says yes of observable name's value in view v, read as a number (false
// for no data): the oracle the run's stop is compared with.
func firstMinuteEnd(t *testing.T, scenarioPath string, from int64, v view.View, name string, holds func(f float64, data bool) bool) int64 {
	t.Helper()
	set := registries()
	sc, err := scenario.LoadFile(set, nil, scenarioPath)
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.New(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	var obs *session.Observable
	for _, o := range s.Observables(v) {
		if o.Name == name {
			obs = &o
		}
	}
	if obs == nil {
		t.Fatalf("no observable %s in the %v view", name, v)
	}
	if from > 0 {
		if _, err := s.Step(from, false); err != nil {
			t.Fatal(err)
		}
	}
	for !s.Ended() {
		now := s.Tick()
		if _, err := s.Step(60-now%60, false); err != nil {
			t.Fatal(err)
		}
		if f, ok := s.Read(*obs); holds(f, ok) {
			return s.Tick()
		}
	}
	t.Fatalf("%s never holds", name)
	return 0
}

// Conditions on an observable stop the run at the first minute's end they
// hold, level-triggered, judged in the run's view; one outside the view is
// refused before any tick and leaves the save unchanged, byte for byte.
//
// @test-link [[specification_author_stop_conditions]]
// @test-link [[rule_run_stop_conditions]]
// @test-link [[api_author_commands]]
func TestAuthorRunOnObservables(t *testing.T) {
	tick := func(path string) int64 { return readSave(t, path).Tick }
	saturation := "../../testdata/golden/saturation/scenario.yaml"

	// journey.apdex, an omniscient observable in the number unit.
	path := newGame(t, saturation)
	before := readBytes(t, path)
	out := author(t, 1, "run", path, "--until", "journey.apdex<0.85")
	if !strings.Contains(out, "unknown_observable") || !bytes.Equal(readBytes(t, path), before) {
		t.Fatalf("journey.apdex<0.85 in the player view: %q, or the save changed", out)
	}
	want := firstMinuteEnd(t, saturation, 0, view.Omniscient, "journey.apdex", func(f float64, data bool) bool { return data && f < 0.85 })
	out = author(t, 0, "run", path, "--view", "omniscient", "--until", "journey.apdex<0.85")
	if tick(path) != want || !strings.Contains(out, "stopped (journey.apdex<0.85)") {
		t.Fatalf("journey.apdex<0.85: tick %d, want %d: %q", tick(path), want, out)
	}

	// customers<9, already true, stops at the next minute's end.
	fewer := scenarioWith(t, fewDaysYAML, "initial_customers: 10", "initial_customers: 5")
	path = newGame(t, fewer)
	author(t, 0, "advance", path, "90s")
	out = author(t, 0, "run", path, "--until", "customers<9")
	if tick(path) != 120 || !strings.Contains(out, "stopped (customers<9)") {
		t.Fatalf("customers<9: tick %d: %q", tick(path), out)
	}
	author(t, 0, "run", path, "--until", "customers<9")
	if tick(path) != 180 {
		t.Fatalf("customers<9 again: tick %d, want 180", tick(path))
	}

	// cash<100.00 stops after the billing tick that takes the cash below
	// it: the tick that starts at 00:00 UTC on the 1st, tick 86400 of
	// bankruptcy's game, which ends no minute.
	lean := scenarioWith(t, "../../testdata/golden/bankruptcy/scenario.yaml", `starting_cash: "10.00"`, `starting_cash: "150.00"`)
	path = newGame(t, lean)
	out = author(t, 0, "run", path, "--until", "cash<100.00", "--json")
	if tick(path) != 86401 || !strings.Contains(out, `"reason": "cash<100.00"`) || !strings.Contains(out, `"kind": "billing"`) {
		t.Fatalf("cash<100.00: tick %d: %q", tick(path), out)
	}

	// Every money condition is judged after the billing tick too (spec
	// D137): unbilled, which the billing empties, stops right after it; a
	// customer threshold, already true, still waits for the minute's end.
	path = newGame(t, lean)
	author(t, 0, "advance", path, "1d") // to tick 86400, the billing tick's start, hosting unbilled
	atBilling := readBytes(t, path)
	out = author(t, 0, "run", path, "--until", "unbilled<0.01", "--json")
	if tick(path) != 86401 || !strings.Contains(out, `"reason": "unbilled<0.01"`) {
		t.Fatalf("unbilled<0.01: tick %d: %q", tick(path), out)
	}
	if err := os.WriteFile(path, atBilling, 0o600); err != nil {
		t.Fatal(err)
	}
	author(t, 0, "run", path, "--until", "customers<100000")
	if tick(path) != 86460 {
		t.Fatalf("customers<100000 over the billing tick: tick %d, want 86460", tick(path))
	}

	// With day-level cash, a money condition is judged after every daily
	// batch too, not only the 1st's (spec D245): a payroll on the last
	// working day, Friday 2027-01-29, tick 345600 of a game started on
	// Monday 2027-01-25, takes the cash below 100.00 at that batch.
	payroll := scenarioWith(t, lean, `start: "2027-01-31T00:00:00Z"`, `start: "2027-01-25T00:00:00Z"`,
		`amount: "600.00"}`, `amount: "600.00"}`+"\n"+`    - {id: salaries, label: "Salaries", amount: "100.00", due: last_working_day}`)
	path = newGame(t, payroll)
	out = author(t, 0, "run", path, "--until", "cash<100.00", "--json")
	if tick(path) != 345601 || !strings.Contains(out, `"reason": "cash<100.00"`) || !strings.Contains(out, `"kind": "billing"`) {
		t.Fatalf("cash<100.00 at the last working day's batch: tick %d: %q", tick(path), out)
	}

	// app.cpu>80 and app.cpu=nodata, at the minute's end they first hold.
	path = newGame(t, saturation)
	want = firstMinuteEnd(t, saturation, 0, view.Player, "app.cpu", func(f float64, data bool) bool { return data && f > 80 })
	author(t, 0, "run", path, "--until", "app.cpu>80")
	if tick(path) != want {
		t.Fatalf("app.cpu>80: tick %d, want %d", tick(path), want)
	}
	path = newGame(t, alertLifecycle)
	author(t, 0, "advance", path, "1h") // past the first minutes without data
	want = firstMinuteEnd(t, alertLifecycle, 3600, view.Player, "app.cpu", func(_ float64, data bool) bool { return !data })
	author(t, 0, "run", path, "--until", "app.cpu=nodata")
	if tick(path) != want || want <= 3600+60 {
		t.Fatalf("app.cpu=nodata: tick %d, want %d, past the first minute", tick(path), want)
	}

	// A run steps at least one tick.
	path = newGame(t, fewDaysYAML)
	before = readBytes(t, path)
	for _, cond := range []string{"time=2027-01-04T00:00:00Z", "for=0s", "cash=nodata", "app.cpu>80.5"} {
		if out := author(t, 1, "run", path, "--until", cond); !strings.Contains(out, "invalid_condition") {
			t.Errorf("%s: %q", cond, out)
		}
	}
	if !bytes.Equal(readBytes(t, path), before) {
		t.Fatal("a refused condition changed the save")
	}
}

// state prints each segment's utc_offset; a text time prints in UTC and
// in each distinct segment offset's local time, a JSON time in UTC only.
//
// @test-link [[api_author_commands]]
// @test-link [[entity_state_document]]
func TestAuthorLocalTimes(t *testing.T) {
	path := newGame(t, fewDaysYAML) // bakeries at +01:00, from 2027-01-04T00:00:00Z
	out := author(t, 0, "state", path)
	for _, want := range []string{"segment bakeries (UTC+01:00)", "2027-01-04T00:00:00Z (2027-01-04 01:00:00 +01:00)"} {
		if !strings.Contains(out, want) {
			t.Errorf("state: %q lacks %q", out, want)
		}
	}
	out = author(t, 0, "state", path, "--json")
	if !strings.Contains(out, `"price_per_month": "49.00",
      "utc_offset": "+01:00",
      "customers": 10`) || strings.Contains(out, "01:00:00 +01:00") {
		t.Errorf("state --json: %q", out)
	}
	out = author(t, 0, "advance", path, "90s")
	if !strings.Contains(out, "advanced 90 ticks to tick 90, 2027-01-04T00:01:30Z (2027-01-04 01:01:30 +01:00)") {
		t.Errorf("advance: %q", out)
	}

	z := zonesOf([]view.Segment{{ID: "a", UTCOffset: "+01:00"}, {ID: "b", UTCOffset: "-05:30"}, {ID: "c", UTCOffset: "+01:00"}})
	if got, want := z.at("2027-01-04T10:00:00Z"), "2027-01-04T10:00:00Z (2027-01-04 11:00:00 +01:00, 2027-01-04 04:30:00 -05:30)"; got != want {
		t.Errorf("at = %q, want %q", got, want)
	}
}

// state prints each segment's MRR on its line, from the state document;
// the signals (tickets, social) are not in it: they are read with
// history.
//
// @test-link [[api_author_commands]]
// @test-link [[specification_v03_view_documents]]
func TestAuthorStateSegmentMRR(t *testing.T) {
	path := newGame(t, fewDaysYAML) // bakeries: 10 customers at 49.00
	author(t, 0, "advance", path, "2m")
	out := author(t, 0, "state", path)
	if want := "segment bakeries (UTC+01:00): 10 customers at 49.00 a month, MRR 490.00\n"; !strings.Contains(out, want) {
		t.Errorf("state: %q lacks %q", out, want)
	}
	if strings.Contains(out, "tickets") || strings.Contains(out, "\nsocial ") {
		t.Errorf("state prints the signals: %q", out)
	}
}

// A contract segment's line counts its active accounts, with no monthly
// price; each account's line gives its contract value.
//
// @test-link [[api_author_commands]]
// @test-link [[specification_v03_view_documents]]
func TestAuthorStateContractSegment(t *testing.T) {
	path := newGame(t, "../../testdata/scenarios/valid/account-not-renewed-in-healthy-run/scenario.yaml")
	out := author(t, 0, "state", path)
	for _, want := range []string{
		"segment bakeries (UTC+01:00): 10 customers at 49.00 a month, MRR 490.00\n",
		"segment cafes (UTC+01:00): accounts under contract, 1 active, MRR 500.00\n",
		"account cafes/crumb (Crumb & Co): 40 users, 6000.00 a year,",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("state: %q lacks %q", out, want)
		}
	}
	if strings.Contains(out, "0.00 a month, MRR 500.00") {
		t.Errorf("state prints a monthly price for the contract segment: %q", out)
	}
}

// With a hardware block, state prints the sites, where the player is,
// each site's inventory as known, the shop, the service fees, the
// suppliers and the repair tickets; the omniscient view adds the parts'
// statuses and the boxes' causes.
//
// @test-link [[specification_v04_view_documents]]
// @test-link [[api_author_commands]]
func TestAuthorStateHardware(t *testing.T) {
	path := filepath.Join(t.TempDir(), "game.json")
	scenarioPath := filepath.Join(t.TempDir(), "ui-hardware", "scenario.yaml")
	if err := os.MkdirAll(filepath.Dir(scenarioPath), 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../testdata/scenarios/ui/ui-hardware/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(data), "  actions: [restart]\n", "  actions: [restart, open_ticket]\n", 1)
	if err := os.WriteFile(scenarioPath, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	author(t, 0, "new", scenarioPath, "--hardware", "../../hardware", "--save", path)
	author(t, 0, "advance", path, "2m")
	author(t, 0, "act", path, "open_ticket", "line1")
	author(t, 0, "advance", path, "1s")
	out := author(t, 0, "state", path)
	for _, want := range []string{
		"site office (The office, office, UTC+01:00): known, travel 40m0s for 6.00, remote hands 60.00, contractor 90.00\n",
		"site colo (The colo, shared, UTC+01:00): not known, travel 2h0m0s for 20.00, contractor 120.00\n",
		"player: elsewhere\n",
		"power office: on\n",
		"power colo: not known\n",
		"part d1 (Disk d1 of App server, 4 TB NAS hard drive): working\n",
		"part line2 (Internet line line2 at The colo, Pro internet line): not known\n",
		"array app (raid1): ok\n",
		"spares office: 1 hdd-4tb-nas\n",
		"shop ssd-1tb (1 TB SSD, disk): ",
		"service fee line1: Pro internet line, The office, 70.00 a month\n",
		"service fee app: Next-business-day hardware support, App server, 25.00 a month\n",
		"supplier landlord:colo (The colo's landlord, landlord): within 9 business hours, covers line2\n",
		"supplier vendor:support-nbd (Next-business-day hardware support, vendor): within 9 business hours, covers d1, d2, p1\n",
		"ticket ticket-1 (Internet line line1 at The office) with isp:isp-pro: open, opened 2027-01-04T00:02:00Z",
		", expected by 2027-01-04T17:00:00Z",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("state: %q lacks %q", out, want)
		}
	}
	if strings.Contains(out, "service fee line2") || strings.Contains(out, "cause") {
		t.Errorf("player state: %q", out)
	}
	if out := author(t, 0, "state", path, "--view", "omniscient"); !strings.Contains(out, "part line2: working\n") {
		t.Errorf("omniscient state: %q lacks line2's status", out)
	}
}

// An offer's text on several lines prints each line indented as the
// first: its terms, its requirements and its effects.
//
// @test-link [[specification_v03_view_documents]]
func TestStateOfferIndent(t *testing.T) {
	var b strings.Builder
	writeOffers(&b, nil, []view.Offer{{
		ID: "deal", Category: "business", Title: "A deal", Status: "open", Deadline: "2027-01-04T02:00:00Z",
		Offer:        "Two years.\nPaid yearly.\n",
		Requirements: "Uptime.\nSupport.",
		Effects:      []view.Effect{{Kind: "cash", Text: "Adds 5000.00.\nOnce."}},
	}})
	want := "offer deal (business): A deal, open, answer by 2027-01-04T02:00:00Z\n" +
		"  Two years.\n  Paid yearly.\n" +
		"  requires: Uptime.\n  Support.\n" +
		"  if accepted: Adds 5000.00.\n  Once.\n"
	if b.String() != want {
		t.Errorf("offers:\n%s\nwant:\n%s", b.String(), want)
	}
}

// A --param value is read as JSON when it parses as JSON, else as a
// string; nothing is coerced afterwards.
//
// @test-link [[api_author_commands]]
func TestAuthorParams(t *testing.T) {
	ps := params{}
	for _, kv := range []string{"replicas=2", "size=large", `label="2"`, "on=true"} {
		if err := ps.Set(kv); err != nil {
			t.Fatal(err)
		}
	}
	for k, want := range map[string]string{"replicas": `2`, "size": `"large"`, "label": `"2"`, "on": `true`} {
		if got := string(ps[k]); got != want {
			t.Errorf("--param %s: %s, want %s", k, got, want)
		}
	}
	if err := ps.Set("size=small"); err == nil {
		t.Error("a parameter given twice is accepted")
	}

	path := newGame(t, fewDaysYAML)
	if out := author(t, 1, "act", path, "resize", "app", "--param", "size=2"); !strings.Contains(out, "invalid_params") {
		t.Errorf("a number for a size: %q", out)
	}
	author(t, 0, "act", path, "resize", "app", "--param", `size="vm-2"`)
}

// author new removes a snapshot left beside its save by an earlier game.
//
// @test-link [[api_author_commands]]
// @test-link [[specification_snapshot_validity]]
func TestAuthorNewRemovesTheSnapshot(t *testing.T) {
	path := newGame(t, fewDaysYAML)
	author(t, 0, "advance", path, "1d1h")
	if _, err := os.Stat(save.SnapshotPath(path)); err != nil {
		t.Fatalf("no snapshot after a checkpoint: %v", err)
	}
	author(t, 0, "new", fewDaysYAML, "--save", path)
	if _, err := os.Stat(save.SnapshotPath(path)); !os.IsNotExist(err) {
		t.Fatalf("the snapshot is left beside the new save: %v", err)
	}
}

// The list commands print the documents the server's list routes return,
// {api, tick, <name>}, tick where the game stands, so that a read with
// since set to it repeats no entry.
//
// @test-link [[api_author_commands]]
func TestAuthorListDocuments(t *testing.T) {
	path := newGame(t, alertLifecycle)
	author(t, 0, "alert", path, "set", "app-down", "app.cpu=nodata")
	author(t, 0, "advance", path, "1d")
	for _, tc := range []struct {
		args []string
		name string
	}{
		{[]string{"notices", path, "--json"}, "notices"},
		{[]string{"ledger", path, "--json"}, "ledger"},
		{[]string{"alert", path, "list", "--json"}, "alerts"},
	} {
		var doc map[string]json.RawMessage
		if err := json.Unmarshal([]byte(author(t, 0, tc.args...)), &doc); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		var entries []map[string]any
		keys := 3
		if tc.name == "alerts" {
			keys = 4 // and the game's limit on alert rules
		}
		if string(doc["api"]) != "1" || string(doc["tick"]) != "86400" || len(doc) != keys {
			t.Fatalf("%s: %v", tc.name, doc)
		}
		// No cash entry is booked before the month's billing: the ledger is
		// [], a list all the same.
		if err := json.Unmarshal(doc[tc.name], &entries); err != nil || entries == nil || (len(entries) == 0 && tc.name != "ledger") {
			t.Fatalf("%s: %s (%v)", tc.name, doc[tc.name], err)
		}
		if tc.name == "alerts" {
			continue
		}
		var next map[string]json.RawMessage
		args := append(slices.Clone(tc.args), "--since", "86400")
		if err := json.Unmarshal([]byte(author(t, 0, args...)), &next); err != nil {
			t.Fatal(err)
		}
		if string(next[tc.name]) != "[]" {
			t.Fatalf("%s since the returned tick: %s", tc.name, next[tc.name])
		}
	}
}

// A money condition is judged right after the tick an accepted offer's
// payment ran the cash checks, inside a minute (spec D245): the stride
// ends after the accepting tick, the run's first, not at the minute's end.
//
// @test-link [[specification_offer_speed_wait_and_strides]]
func TestAuthorRunStopsAfterAnOffersPayment(t *testing.T) {
	deal := scenarioWith(t, fewDaysYAML,
		"actions: [restart, resize]", "actions: [restart, resize, accept_offer, decline_offer]",
		"events:\n", `events:
  - id: deal
    kind: opportunity
    timing: {at: "2027-01-04T01:00:00Z"}
    params: {category: business, title: "A grant", offer: "Money.", answer_within: "1h", effects: [{kind: cash, amount: "5000.00"}]}
    expect: offered
`)
	path := newGame(t, deal)
	author(t, 0, "advance", path, "3601s") // the offer opened at tick 3600
	author(t, 0, "act", path, "accept_offer", "deal")
	out := author(t, 0, "run", path, "--until", "cash>5000.00", "--json")
	if tick := readSave(t, path).Tick; tick != 3602 || !strings.Contains(out, `"reason": "cash>5000.00"`) {
		t.Fatalf("cash>5000.00 after the payment: tick %d: %q", tick, out)
	}
}

// A command whose snapshot is over the size limit warns on stderr and exits
// as it would without it, its save written and its snapshot on disk, which
// the next command ignores. A snapshot that cannot be written still fails
// the command.
//
// @test-link [[api_author_commands]]
// @test-link [[rule_snapshot_is_a_load_cache]]
func TestAuthorWarnsOfAnOversizedSnapshot(t *testing.T) {
	plain := newGame(t, fewDaysYAML)
	wantOut := author(t, 0, "advance", plain, "2d1h")

	limit := save.MaxSnapshotSize
	t.Cleanup(func() { save.MaxSnapshotSize = limit })
	save.MaxSnapshotSize = 100
	path := newGame(t, fewDaysYAML)
	status, stdout, stderr := run("author", "advance", path, "2d1h")
	if status != 0 || stdout != wantOut {
		t.Fatalf("status %d, stdout %q, want 0 and %q (stderr %q)", status, stdout, wantOut, stderr)
	}
	if !strings.Contains(stderr, "warning") || !strings.Contains(stderr, "too large") {
		t.Fatalf("stderr %q", stderr)
	}
	if !bytes.Equal(readBytes(t, path), readBytes(t, plain)) {
		t.Fatal("the save written is not the one written without the warning")
	}
	snap := save.SnapshotPath(path)
	if n := int64(len(readBytes(t, snap))); n <= save.MaxSnapshotSize {
		t.Fatalf("the snapshot on disk is %d bytes, not over the limit", n)
	}
	// The next load ignores it and replays the save.
	author(t, 0, "state", path)

	if err := os.Remove(snap); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(snap, "in-the-way"), 0o755); err != nil {
		t.Fatal(err)
	}
	author(t, 2, "advance", path, "1d")
}
