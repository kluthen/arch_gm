package session

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"testing"

	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/view"
)

// snapGame is few-days played to tick 150000 with actions before, at and
// after its first checkpoint, the day crash restarted by hand; its save,
// and the snapshot taken at that checkpoint, tick 86400.
func snapGame(t *testing.T) (*Session, *save.Document, *save.Snapshot) {
	t.Helper()
	s := newSession(t, fewDays)
	if _, err := s.AlertSet("app-down", "app.cpu=nodata"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AlertSet("poor", "customers<5"); err != nil {
		t.Fatal(err)
	}
	step(t, s, 3600)
	if _, err := s.Act("resize", "app", size("vm-2")); err != nil {
		t.Fatal(err)
	}
	step(t, s, 86400-s.Tick())
	snap, err := s.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AlertDelete("poor"); err != nil { // stamped at the snapshot's tick
		t.Fatal(err)
	}
	step(t, s, 140400-s.Tick())
	if _, err := s.Act("restart", "app", map[string]json.RawMessage{}); err != nil {
		t.Fatal(err)
	}
	step(t, s, 150000-s.Tick())
	if len(s.Notices(0)) < 3 || len(s.AlertLog(0)) == 0 {
		t.Fatal("the fixture's journals are too thin to compare")
	}
	return s, s.Save(), snap
}

// docJSON is v as JSON, to compare documents.
func docJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// part is one thing a client reads of a session, by name.
type part struct{ name, value string }

// readAll is everything a client reads of a session: the tick, the state
// and its outputs, both views' state documents, listings and alerts, the
// journals, every history and the save.
func readAll(t *testing.T, s *Session) []part {
	t.Helper()
	parts := []part{
		{"tick", docJSON(t, s.Tick())},
		{"state", string(s.g.Encode())},
		{"outputs", string(s.g.EncodeOutputs())},
	}
	for _, v := range []view.View{view.Player, view.Omniscient} {
		parts = append(parts,
			part{"state document " + v.String(), docJSON(t, s.State(v))},
			part{"listing " + v.String(), docJSON(t, s.Actions(v))},
			part{"alerts " + v.String(), docJSON(t, s.Alerts(v))})
	}
	parts = append(parts,
		part{"notices", docJSON(t, s.Notices(0))},
		part{"alert log", docJSON(t, s.AlertLog(0))},
		part{"ledger", docJSON(t, s.Ledger(0))},
		part{"save", string(encode(t, s.Save()))})
	for _, o := range s.hist.obs {
		h, err := s.History(view.Player, o.Name, s.sc.Start, s.sc.End)
		if err != nil {
			t.Fatal(err)
		}
		parts = append(parts, part{"history of " + o.Name, docJSON(t, h)})
	}
	return parts
}

// sameReads fails where got differs from want.
func sameReads(t *testing.T, got, want []part) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%d parts read, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("the %s differs", want[i].name)
		}
	}
}

// sameSession fails when two sessions differ in anything a client reads.
func sameSession(t *testing.T, got, want *Session) {
	t.Helper()
	sameReads(t, readAll(t, got), readAll(t, want))
}

// @test-link [[specification_snapshot_validity]]
// @test-link [[rule_snapshot_is_a_load_cache]]
// @test-link [[req_save_and_replay]]
func TestLoadFromSnapshotEqualsAFullReplay(t *testing.T) {
	s, d, snap := snapGame(t)
	path := filepath.Join(t.TempDir(), "game.json")
	if err := save.WriteSnapshot(save.SnapshotPath(path), snap); err != nil {
		t.Fatal(err)
	}
	read, err := save.ReadSnapshot(save.SnapshotPath(path))
	if err != nil {
		t.Fatal(err)
	}
	fast, err := Load(s.set, reread(t, d), LoadOptions{Snapshot: read})
	if err != nil {
		t.Fatal(err)
	}
	full, err := Load(s.set, reread(t, d), LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !fast.FromSnapshot() || full.FromSnapshot() || s.FromSnapshot() {
		t.Fatal("FromSnapshot does not say how each session was loaded")
	}
	sameSession(t, fast, full)
	sameSession(t, fast, s)

	// The next days of play, to the game's end, are the same.
	for !full.Ended() {
		step(t, full, 40_000)
		step(t, fast, 40_000)
		sameSession(t, fast, full)
	}
	r1, _ := fast.Result(view.Omniscient)
	r2, _ := full.Result(view.Omniscient)
	if docJSON(t, r1) != docJSON(t, r2) {
		t.Error("the results differ")
	}
}

// @test-link [[specification_snapshot_validity]]
func TestSnapshotOnlyAtTheLastCheckpoint(t *testing.T) {
	s := newSession(t, fewDays)
	if _, err := s.Snapshot(); err == nil {
		t.Error("a snapshot at tick 0, before any checkpoint")
	}
	step(t, s, 86400)
	if _, err := s.Snapshot(); err != nil {
		t.Errorf("at the first checkpoint: %v", err)
	}
	step(t, s, 1)
	if _, err := s.Snapshot(); err == nil {
		t.Error("a snapshot a tick after the checkpoint")
	}
}

// @test-link [[specification_snapshot_validity]]
// @test-link [[rule_snapshot_is_a_load_cache]]
func TestMismatchedSnapshotIsIgnored(t *testing.T) {
	s, d, snap := snapGame(t)
	full, err := Load(s.set, reread(t, d), LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := readAll(t, full)
	edit := func(f func(*save.Snapshot)) *save.Snapshot {
		c := *snap
		c.Payload = bytes.Clone(snap.Payload)
		f(&c)
		return &c
	}
	// section is the payload's i-th section, in place.
	section := func(p []byte, i int) []byte {
		for ; i > 0; i-- {
			p = p[8+binary.LittleEndian.Uint64(p):]
		}
		return p[8 : 8+binary.LittleEndian.Uint64(p)]
	}
	cases := map[string]*save.Snapshot{
		"another engine":     edit(func(c *save.Snapshot) { c.Engine = "0.0.1" }),
		"another scenario":   edit(func(c *save.Snapshot) { c.Scenario = "sha256:" + c.Scenario }),
		"no checkpoint tick": edit(func(c *save.Snapshot) { c.Tick = 86400 + 60 }),
		"another checkpoint": edit(func(c *save.Snapshot) { c.Tick = 0 }),
		"one action fewer":   edit(func(c *save.Snapshot) { c.Actions-- }),
		"other actions":      edit(func(c *save.Snapshot) { c.ActionsHash = save.ActionsHash(nil) }),
		"no payload":         edit(func(c *save.Snapshot) { c.Payload = nil }),
		"a payload cut":      edit(func(c *save.Snapshot) { c.Payload = c.Payload[:len(c.Payload)-1] }),
		"a payload extended": edit(func(c *save.Snapshot) { c.Payload = append(c.Payload, 0) }),
		"a state changed":    edit(func(c *save.Snapshot) { section(c.Payload, 0)[40] ^= 1 }),
		"outputs changed":    edit(func(c *save.Snapshot) { section(c.Payload, 1)[0] ^= 1 }),
		"the session's part": edit(func(c *save.Snapshot) { section(c.Payload, 2)[0] ^= 1 }),
		"another session's histories": edit(func(c *save.Snapshot) {
			p := section(c.Payload, 2)
			i := bytes.Index(p, []byte("customers"))
			p[i] = 'K'
		}),
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := Load(s.set, reread(t, d), LoadOptions{Snapshot: c})
			if err != nil {
				t.Fatal(err)
			}
			if got.FromSnapshot() {
				t.Error("the snapshot was used")
			}
			sameReads(t, readAll(t, got), want)
		})
	}

	// A save recorded by another engine is always replayed in full.
	other := reread(t, d)
	other.Engine = "0.0.1"
	if got, err := Load(s.set, other, LoadOptions{Snapshot: snap}); err != nil || got.FromSnapshot() {
		t.Errorf("a save of another engine: from the snapshot %v, %v", got != nil && got.FromSnapshot(), err)
	}

	// A corrupted file is refused when read, and the save replays in full.
	path := filepath.Join(t.TempDir(), "game.json.snap")
	if err := save.WriteSnapshot(path, snap); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	data[len(data)/2] ^= 1
	os.WriteFile(path, data, 0o644)
	if _, err := save.ReadSnapshot(path); !errors.Is(err, save.ErrInvalid) {
		t.Errorf("a corrupted file: err = %v, want ErrInvalid", err)
	}
}

// @test-link [[specification_snapshot_validity]]
// @test-link [[rule_replay_verifies_checkpoints]]
func TestLoadFromSnapshotVerifiesLaterCheckpoints(t *testing.T) {
	s, d, snap := snapGame(t)
	step(t, s, 200_000-s.Tick())
	d = s.Save()
	if len(d.Checkpoints) != 2 {
		t.Fatalf("%d checkpoints, want 2", len(d.Checkpoints))
	}
	d.Checkpoints[1].State = d.Checkpoints[0].State
	_, err := Load(s.set, d, LoadOptions{Snapshot: snap})
	var div *DivergenceError
	if !errors.As(err, &div) || div.Tick != 172800 {
		t.Fatalf("err = %v, want the divergence at tick 172800", err)
	}
}
