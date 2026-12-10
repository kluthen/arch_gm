package sim_test

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/sim"
)

const fewDays = "../../testdata/scenarios/valid/few-days/scenario.yaml"

// playFewDays is few-days played to its first checkpoint with an alert
// rule set, its snapshot there, then played a day more; and its save.
func playFewDays(t *testing.T) (*registry.Set, *session.Session, *save.Snapshot, *save.Document) {
	t.Helper()
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	sc, err := scenario.LoadFile(set, nil, fewDays)
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.New(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AlertSet("poor", "customers<5"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(86400, false); err != nil {
		t.Fatal(err)
	}
	snap, err := s.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(86400, false); err != nil {
		t.Fatal(err)
	}
	return set, s, snap, reread(t, s.Save())
}

// saved is a session's save, encoded.
func saved(t *testing.T, s *session.Session) []byte {
	t.Helper()
	b, err := save.Encode(s.Save())
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// reread is the save written and read back, as a file would give it.
func reread(t *testing.T, d *save.Document) *save.Document {
	t.Helper()
	b, err := save.Encode(d)
	if err != nil {
		t.Fatal(err)
	}
	out, err := save.Read(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// @test-link [[specification_state_optional_sections]]
// @test-link [[specification_snapshot_validity]]
func TestSnapshotWithAnOptionalSectionRoundTrips(t *testing.T) {
	sim.UseTickSection(t, func(*scenario.Scenario) bool { return true })
	set, s, snap, doc := playFewDays(t)
	fast, err := session.Load(set, doc, session.LoadOptions{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	if !fast.FromSnapshot() {
		t.Fatal("the snapshot with an optional section was not used")
	}
	full, err := session.Load(set, doc, session.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	// Loading verifies every checkpoint after the snapshot's, so the restored
	// game played its next day with the section to the saved hash.
	want := saved(t, s)
	if fast.Tick() != s.Tick() || !bytes.Equal(saved(t, fast), want) || !bytes.Equal(saved(t, full), want) {
		t.Fatal("the session loaded from the snapshot is not the one saved")
	}
}

// @test-link [[specification_state_optional_sections]]
// @test-link [[specification_snapshot_validity]]
func TestSnapshotWithoutTheScenarioSectionIsIgnored(t *testing.T) {
	// A snapshot taken by a game without the section, loaded where the
	// scenario has it, does not decode: it is ignored, the save replayed.
	_, _, snap, _ := playFewDays(t)
	sim.UseTickSection(t, func(*scenario.Scenario) bool { return true })
	set, s, _, doc := playFewDays(t)
	got, err := session.Load(set, doc, session.LoadOptions{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	if got.FromSnapshot() || !bytes.Equal(saved(t, got), saved(t, s)) {
		t.Fatal("a snapshot without the section was used, or the replay differs")
	}
}

// A game with hardware, a scripted part failure behind it, saves and loads
// through its snapshot and through a full replay to the same session: the
// save replays without the catalogue.
//
// @test-link [[specification_hardware_state_section]]
// @test-link [[specification_snapshot_validity]]
func TestSnapshotWithHardwareRoundTrips(t *testing.T) {
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	cat, _, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../testdata/scenarios/valid/first-server-hardware/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(data), "events:\n", "events:\n  - {id: disk-dies, kind: part_failure, target: d1, "+
		"timing: {at: \"2027-01-04T06:00:00Z\"}, expect: unnoticed}\n", 1)
	sc, err := scenario.Load(set, []byte(text), scenario.Input{Hardware: cat})
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.New(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(86400, false); err != nil {
		t.Fatal(err)
	}
	snap, err := s.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(86400, false); err != nil {
		t.Fatal(err)
	}
	doc := reread(t, s.Save())
	fast, err := session.Load(set, doc, session.LoadOptions{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	if !fast.FromSnapshot() {
		t.Fatal("the snapshot with hardware was not used")
	}
	full, err := session.Load(set, doc, session.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := saved(t, s)
	if fast.Tick() != s.Tick() || !bytes.Equal(saved(t, fast), want) || !bytes.Equal(saved(t, full), want) {
		t.Fatal("the session loaded from the snapshot is not the one saved")
	}
}
