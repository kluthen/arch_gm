package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/version"
)

const goldenDir = "../../testdata/golden"

// goldenSave copies a golden case's save into a temporary directory, an
// edit applied to it, and returns its path.
func goldenSave(t *testing.T, name string, edit func(*save.Document)) string {
	t.Helper()
	doc, err := save.ReadFile(filepath.Join(goldenDir, name, "game.save.json"))
	if err != nil {
		t.Fatal(err)
	}
	if edit != nil {
		edit(doc)
	}
	path := filepath.Join(t.TempDir(), "game.save.json")
	if err := save.WriteFile(path, doc); err != nil {
		t.Fatal(err)
	}
	return path
}

// archgm replay prints the tick reached and the result; --json --view
// omniscient prints the golden case's result.json, byte for byte.
//
// @test-link [[api_replay_command]]
// @test-link [[req_headless_tools]]
// @test-link [[specification_golden_layout]]
func TestReplayPrintsTheResult(t *testing.T) {
	cases, err := filepath.Glob(filepath.Join(goldenDir, "*", "result.json"))
	if err != nil || len(cases) == 0 {
		t.Fatalf("no golden case: %v", err)
	}
	for _, res := range cases {
		dir := filepath.Dir(res)
		want, err := os.ReadFile(res)
		if err != nil {
			t.Fatal(err)
		}
		status, stdout, stderr := run("replay", filepath.Join(dir, "game.save.json"), "--json", "--view", "omniscient")
		if status != 0 || stdout != string(want) {
			t.Errorf("%s: status %d, stderr %q, stdout differs from result.json:\n%s", dir, status, stderr, stdout)
		}
	}
	status, stdout, _ := run("replay", filepath.Join(goldenDir, "bankruptcy", "game.save.json"))
	for _, want := range []string{"replayed to tick 86401, 2027-02-01T00:00:01Z: ended\n", "result: lost (bankrupt)", "objective 0, survive: failed"} {
		if status != 0 || !strings.Contains(stdout, want) {
			t.Errorf("status %d, stdout %q; want %q", status, stdout, want)
		}
	}
	if strings.Contains(stdout, "satisfaction") {
		t.Error("the player view prints the omniscient result")
	}
	if _, stdout, _ := run("replay", "--view", "omniscient", filepath.Join(goldenDir, "bankruptcy", "game.save.json")); !strings.Contains(stdout, "satisfaction") {
		t.Errorf("the omniscient view: %q", stdout)
	}
}

// --verify names the first diverging day of a tampered save, and both
// engine versions across versions.
//
// @test-link [[api_replay_command]]
// @test-link [[rule_replay_verifies_checkpoints]]
// @test-link [[rule_daily_state_checkpoints]]
func TestReplayVerifyNamesTheFirstDivergingDay(t *testing.T) {
	status, stdout, stderr := run("replay", "--verify", goldenSave(t, "resize", nil))
	if status != 0 || !strings.Contains(stdout, "verified: 2 checkpoints match the recording") {
		t.Fatalf("status %d, stdout %q, stderr %q", status, stdout, stderr)
	}
	tampered := goldenSave(t, "resize", func(d *save.Document) {
		d.Checkpoints[1].State = "sha256:" + strings.Repeat("0", 64)
	})
	status, _, stderr = run("replay", "--verify", tampered)
	if want := "state differs from the recording at the end of 2027-01-05 (tick 172800)\n"; status != 1 || !strings.HasSuffix(stderr, want) {
		t.Errorf("status %d, stderr %q; want 1 and %q", status, stderr, want)
	}
	moved := goldenSave(t, "resize", func(d *save.Document) { d.Actions[0].Tick = 30000 })
	status, _, stderr = run("replay", "--verify", moved)
	if status != 1 || !strings.Contains(stderr, "at the end of 2027-01-04 (tick 86400)") {
		t.Errorf("an action moved: status %d, stderr %q", status, stderr)
	}
	other := goldenSave(t, "resize", func(d *save.Document) {
		d.Engine = "0.0.9"
		d.Checkpoints[0].State = "sha256:" + strings.Repeat("1", 64)
	})
	status, _, stderr = run("replay", "--verify", other)
	if want := "(recorded with archgm 0.0.9, replayed with " + version.EngineVersion + ")"; status != 1 || !strings.Contains(stderr, want) {
		t.Errorf("another engine: status %d, stderr %q", status, stderr)
	}
	// Without --verify the tampered save replays.
	if status, _, stderr := run("replay", tampered); status != 0 {
		t.Errorf("without --verify: status %d, stderr %q", status, stderr)
	}
}

// --rerecord writes the save back with this engine's checkpoints and
// version and prints the new result; the save then passes --verify.
//
// @test-link [[api_replay_command]]
// @test-link [[rule_replay_events_and_rerecord]]
func TestReplayRerecord(t *testing.T) {
	path := goldenSave(t, "alert-lifecycle", func(d *save.Document) {
		d.Engine = "0.0.9"
		for i := range d.Checkpoints {
			d.Checkpoints[i].State = "sha256:" + strings.Repeat("2", 64)
		}
	})
	if status, _, _ := run("replay", "--verify", path); status != 1 {
		t.Fatalf("the altered save verifies: status %d", status)
	}
	status, stdout, stderr := run("replay", "--rerecord", path)
	if status != 0 || !strings.Contains(stdout, "re-recorded with archgm "+version.EngineVersion+": 2 checkpoints written") ||
		!strings.Contains(stdout, "result: won (end)") {
		t.Fatalf("status %d, stdout %q, stderr %q", status, stdout, stderr)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(goldenDir, "alert-lifecycle", "game.save.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Error("the re-recorded save differs from the one this engine recorded")
	}
	if status, stdout, stderr := run("replay", "--verify", path); status != 0 {
		t.Errorf("the re-recorded save: status %d, stdout %q, stderr %q", status, stdout, stderr)
	}
	if status, _, stderr := run("replay", "--rerecord", "--verify", path); status != 2 || !strings.Contains(stderr, "exclude each other") {
		t.Errorf("--rerecord --verify: status %d, stderr %q; want 2", status, stderr)
	}
}

// --events lists each event with its tick and outcome: a crash on a box
// that was not up fired without effect.
//
// @test-link [[api_replay_command]]
// @test-link [[rule_replay_events_and_rerecord]]
func TestReplayEvents(t *testing.T) {
	data, err := os.ReadFile(fewDays)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(data), `params: {recovery: auto, recover_after: "25m"}`, `params: {recovery: manual}`, 1)
	set := registries()
	sc, err := scenario.Load(set, []byte(text), scenario.Input{})
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.New(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(140_000, false); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "game.save.json")
	if err := save.WriteFile(path, s.Save()); err != nil {
		t.Fatal(err)
	}
	status, stdout, stderr := run("replay", "--verify", "--events", path)
	for _, want := range []string{
		"replayed to tick 140000",
		"event night-crash: crash on app at tick 93600 (2027-01-05T02:00:00Z): fired_with_effect\n",
		"event day-crash: crash on app at tick ",
		": fired_without_effect\n",
	} {
		if status != 0 || !strings.Contains(stdout, want) {
			t.Errorf("status %d, stdout %q, stderr %q; want %q", status, stdout, stderr, want)
		}
	}
	status, stdout, _ = run("replay", "--events", "--json", path)
	var events []map[string]any
	if err := json.Unmarshal([]byte(stdout), &events); status != 0 || err != nil || len(events) != 2 ||
		events[1]["id"] != "day-crash" || events[1]["outcome"] != "fired_without_effect" {
		t.Errorf("--events --json: status %d, %v, %s", status, err, stdout)
	}
	// The game has not ended: --json prints a null result.
	if status, stdout, _ := run("replay", "--json", path); status != 0 || stdout != "null\n" {
		t.Errorf("--json before the end: status %d, %q", status, stdout)
	}
}

// Exit statuses: 1 for a save refused, 2 for usage and I/O errors.
//
// @test-link [[api_replay_command]]
// @test-link [[module_cli_commands]]
func TestReplayStatuses(t *testing.T) {
	bad := filepath.Join(t.TempDir(), "bad.save.json")
	if err := os.WriteFile(bad, []byte(`{"format": "archgm/save"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if status, _, stderr := run("replay", bad); status != 1 || !strings.Contains(stderr, "invalid save") {
		t.Errorf("an invalid save: status %d, stderr %q", status, stderr)
	}
	refused := goldenSave(t, "resize", func(d *save.Document) { d.Actions[0].Params["size"] = json.RawMessage(`"vm-9"`) })
	if status, _, stderr := run("replay", refused); status != 1 || !strings.Contains(stderr, "action 0") {
		t.Errorf("an action refused: status %d, stderr %q", status, stderr)
	}
	ok := filepath.Join(goldenDir, "resize", "game.save.json")
	for _, args := range [][]string{
		{"replay"},
		{"replay", ok, ok},
		{"replay", "--nope", ok},
		{"replay", "--view", "god", ok},
		{"replay", filepath.Join(t.TempDir(), "missing.save.json")},
	} {
		if status, _, stderr := run(args...); status != 2 || stderr == "" {
			t.Errorf("%v: status %d, stderr %q; want 2 and a message", args, status, stderr)
		}
	}
}
