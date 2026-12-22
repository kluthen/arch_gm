// The golden replays (MS §15.3): an external test package, so that it may
// replay through session and stream without an import cycle.
package save_test

// @test-link [[specification_state_stream]]
// @test-link [[rule_stream_cadence]]

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

// hardwareDir is the game master's catalogue, read when a case's sources are
// built: a scenario names its models by use (MS v0.4 §7.2), and its save
// holds them resolved.
const hardwareDir = "../../hardware"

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
// cut by the same replay, identical to the recorded ones. Each case is also
// resumed from a snapshot taken at its middle daily checkpoint and run to
// its end, and must end as the full replay does (resume). A case written by
// hand is also rebuilt from its sources, and must give the same save. With
// -update-golden it rewrites the files instead: a case with sources rebuilt
// from them, a recorded case re-recorded. The cases run in parallel: they
// share the registries alone, read only once registered, and each reads and
// writes its own folder.
// @test-link [[specification_golden_layout]]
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
			t.Parallel()
			if *updateGolden {
				rewrite(t, set, dir)
				return
			}
			check(t, set, dir)
		})
	}
}

// check replays the case's save with verification, cutting its stream.
// @test-link [[rule_golden_replays]]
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
	resume(t, set, doc, s)
	sweep(t, set, doc)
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

// resume is the snapshot sweep (MS v0.5.1 §4, item 2): the case's save
// replayed to its middle daily checkpoint, its snapshot taken there,
// written and read back, then the whole save loaded from it, the save's
// later ticks replayed with every later checkpoint verified. The resumed
// game must have used the snapshot and end on the same save, checkpoint
// hashes included, the same state in the omniscient view and the same
// result as full, the case's full replay. The full replay never decodes a
// mid-game state; this does, every section the case's scenario has.
// @test-link [[specification_snapshot_validity]]
func resume(t *testing.T, set *registry.Set, doc *save.Document, full *session.Session) {
	t.Helper()
	if len(doc.Checkpoints) == 0 {
		t.Fatal("no daily checkpoint to resume from")
	}
	at := (len(doc.Checkpoints) - 1) / 2
	mid := doc.Checkpoints[at].Tick
	played, err := session.Replay(set, upToCheckpoint(doc, at), session.ReplayOptions{Verify: true})
	if err != nil {
		t.Fatalf("the replay to the middle checkpoint (tick %d): %v", mid, err)
	}
	snap, err := played.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "snapshot")
	if err := save.WriteSnapshot(path, snap); err != nil {
		t.Fatal(err)
	}
	if snap, err = save.ReadSnapshot(path); err != nil {
		t.Fatal(err)
	}
	resumed, err := session.Load(set, doc, session.LoadOptions{Snapshot: snap})
	if err != nil {
		t.Fatalf("resumed from the snapshot at tick %d: %v", mid, err)
	}
	if !resumed.FromSnapshot() {
		t.Fatalf("the snapshot at tick %d was refused: restored, it does not hash to its checkpoint, or it is not valid for the save", mid)
	}
	got, err := save.Encode(resumed.Save())
	if err != nil {
		t.Fatal(err)
	}
	want, err := save.Encode(full.Save())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("resumed from the snapshot at tick %d, the save differs from the full replay's", mid)
	}
	if got, want := stateJSON(t, resumed), stateJSON(t, full); !bytes.Equal(got, want) {
		t.Errorf("resumed from the snapshot at tick %d, the state differs from the full replay's", mid)
	}
	if got, want := result(t, resumed), result(t, full); !bytes.Equal(got, want) {
		t.Errorf("resumed from the snapshot at tick %d, the result differs from the full replay's:\n%s", mid, got)
	}
}

// upToCheckpoint is doc cut at its checkpoint at: in progress at that
// tick, with the actions stamped before it and the checkpoints up to it.
func upToCheckpoint(doc *save.Document, at int) *save.Document {
	tick := doc.Checkpoints[at].Tick
	upTo := *doc
	upTo.Tick, upTo.Status = tick, save.StatusInProgress
	upTo.Actions = slices.Clone(doc.Actions[:actionsBefore(doc.Actions, tick)])
	upTo.Checkpoints = slices.Clone(doc.Checkpoints[:at+1])
	return &upTo
}

// sweepEvery is the stride, in ticks, of the ticks the sweep decodes
// between two checkpoints, and sweepOffset the first one's distance from
// the checkpoint: half a minute in, where the minute's integrals (a
// journey's compensation term) are under way, every ten minutes, so that
// the hours a box's backlog or a disk's I/O backlog builds up are crossed.
const (
	sweepEvery  = 600
	sweepOffset = 30
)

// sweep is the snapshot sweep's reach (MS v0.5.1 §4, item 2, spec D571):
// at every daily checkpoint of the case, the snapshot the session takes
// there decodes to a game whose state encodes to the same bytes and hashes
// to the checkpoint, and the save loaded from that snapshot reaches the
// next checkpoint (each load verified against the save's checkpoints);
// between two checkpoints, the decoded game is stepped on until the first
// action stamped after the checkpoint, and at every sweepEvery ticks its
// state, decoded again, encodes to the same bytes, its outputs too. A
// stretch with no action that reaches the next checkpoint must hash to
// it: the stepped game is the replayed one. A section decoded wrongly
// fails here at the first swept tick where it holds a value its decoder
// loses; a value no golden case holds at a swept tick is swept by the
// restore tests of internal/sim (docs/quality.md).
// @test-link [[rule_daily_state_checkpoints]]
// @test-link [[specification_snapshot_validity]]
func sweep(t *testing.T, set *registry.Set, doc *save.Document) {
	t.Helper()
	sc, err := scenario.Load(set, doc.Scenario.Document, scenario.Input{JSON: true})
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.Replay(set, upToCheckpoint(doc, 0), session.ReplayOptions{Verify: true})
	if err != nil {
		t.Fatalf("the replay to the first checkpoint: %v", err)
	}
	for k, c := range doc.Checkpoints {
		snap, err := s.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		state, outputs := payloadSim(t, snap.Payload)
		g, err := sim.Restore(sc, set, state, outputs)
		if err != nil {
			t.Fatalf("the snapshot at the checkpoint of tick %d does not decode: %v", c.Tick, err)
		}
		if !bytes.Equal(g.Encode(), state) || g.Hash() != c.State {
			t.Fatalf("the snapshot at the checkpoint of tick %d decodes to another state", c.Tick)
		}
		end, next := doc.Tick, ""
		if k+1 < len(doc.Checkpoints) {
			end, next = doc.Checkpoints[k+1].Tick, doc.Checkpoints[k+1].State
		}
		if n := actionsBefore(doc.Actions, c.Tick); n < len(doc.Actions) && doc.Actions[n].Tick < end {
			end, next = doc.Actions[n].Tick, ""
		}
		between(t, sc, set, g, end, next)
		if k+1 == len(doc.Checkpoints) {
			break
		}
		upTo := doc
		if doc.Checkpoints[k+1].Tick < doc.Tick {
			upTo = upToCheckpoint(doc, k+1)
		}
		if s, err = session.Load(set, upTo, session.LoadOptions{Snapshot: snap}); err != nil {
			t.Fatalf("loaded from the snapshot at tick %d: %v", c.Tick, err)
		}
		if !s.FromSnapshot() {
			t.Fatalf("the snapshot at tick %d was refused", c.Tick)
		}
	}
}

// between steps g, decoded from a checkpoint's snapshot, to tick end,
// checking at every swept tick that its state and outputs, decoded again,
// encode to the same bytes; a non-empty next is the hash the game must
// have at end, the next checkpoint's.
func between(t *testing.T, sc *scenario.Scenario, set *registry.Set, g *sim.Game, end int64, next string) {
	t.Helper()
	for at := g.Tick() + sweepOffset; at < end && !g.Ended(); at += sweepEvery {
		if _, err := g.Step(at-g.Tick(), false); err != nil {
			t.Fatal(err)
		}
		if g.Ended() {
			return
		}
		state, outputs := g.Encode(), g.EncodeOutputs()
		r, err := sim.Restore(sc, set, state, outputs)
		if err != nil {
			t.Fatalf("the state at tick %d does not decode: %v", at, err)
		}
		if !bytes.Equal(r.Encode(), state) || !bytes.Equal(r.EncodeOutputs(), outputs) {
			t.Fatalf("the state at tick %d, decoded, does not encode to the same bytes", at)
		}
	}
	if next == "" || g.Ended() {
		return
	}
	if _, err := g.Step(end-g.Tick(), false); err != nil {
		t.Fatal(err)
	}
	if g.Hash() != next {
		t.Fatalf("stepped from its checkpoint's snapshot to tick %d, the game does not hash to the checkpoint there", end)
	}
}

// payloadSim is the simulation's two sections of a snapshot's payload,
// its state and its outputs: the payload is its sections each as an int64
// byte length, little-endian, then its bytes, the state first, then the
// outputs, then the session's own (specification_snapshot_validity).
func payloadSim(t *testing.T, p []byte) (state, outputs []byte) {
	t.Helper()
	var sections [2][]byte
	for i := range sections {
		if len(p) < 8 {
			t.Fatal("the snapshot's payload is cut short")
		}
		n := binary.LittleEndian.Uint64(p)
		p = p[8:]
		if n > uint64(len(p)) {
			t.Fatal("the snapshot's payload is cut short")
		}
		sections[i], p = p[:n], p[n:]
	}
	return sections[0], sections[1]
}

// actionsBefore is the number of actions, in tick order, stamped before
// tick t.
func actionsBefore(actions []save.Action, t int64) int {
	n := 0
	for n < len(actions) && actions[n].Tick < t {
		n++
	}
	return n
}

// stateJSON is the game's state document in the omniscient view, as JSON.
func stateJSON(t *testing.T, s *session.Session) []byte {
	t.Helper()
	b, err := json.Marshal(s.State(view.Omniscient))
	if err != nil {
		t.Fatal(err)
	}
	return b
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

// build plays a hand-written case: its scenario, loaded against the
// catalogue, from tick 0, each action of its log submitted at its tick
// through the session's checks, the game stepped to its end.
// @test-link [[specification_golden_layout]]
func build(t *testing.T, set *registry.Set, dir string) *session.Session {
	t.Helper()
	cat, faults, err := scenario.ReadCatalogue(set, hardwareDir)
	if err != nil || faults != nil {
		t.Fatalf("the catalogue: %v %v", err, faults)
	}
	sc, err := scenario.LoadFile(set, cat, filepath.Join(dir, scenarioFile))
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

// addedFields are the fields added to what clients are shown since the
// golden files were last recorded by a model change (spec D105,
// rule_golden_replays): for result.json, paths from its root; for
// stream.ndjson, by message type, paths from the message's root. A path
// step "*" is any key of an object; an array's elements take the path
// of the array.
var addedFields = struct {
	result []string
	stream map[string][]string
}{
	result: append([]string{"mrr"}, v03Result...),
	stream: map[string][]string{
		"frame":  {"observables.*.nodata_minutes", "segments", "objectives"},
		"action": {"size", "up_at", "started_tick", "done_tick"},
		"end":    append([]string{"result.mrr"}, prefixed("result.", v03Result)...),
	},
}

// v03Result are the result's fields v0.3 adds that a v0.1-shaped game's
// result has (MS v0.3 §11.1 item 8): each segment's kind and what brought
// its customers won; the omniscient part's remembered satisfaction and
// reputation.
var v03Result = []string{
	"segments.kind", "segments.won_acquisition", "segments.won_push", "segments.won_offer",
	"omniscient.segments.remembered", "omniscient.reputation",
}

func prefixed(prefix string, paths []string) []string {
	out := make([]string, len(paths))
	for i, p := range paths {
		out[i] = prefix + p
	}
	return out
}

// beforeAdded are the SHA-256 of each short case's result.json and
// stream.ndjson as v0.1 released them (tag v0.1), the files that the
// re-recorded ones equal once addedFields are removed.
var beforeAdded = map[string][2]string{
	"alert-lifecycle": {"bc577219b6157b77b09e2fab093a0e1927b7d33b1b553914ac38fd2c15bf1fb1", "7e7f27be175fae7009e4dfc1ea744f32d2d7bf66a7a9c7c92cc06613da8dc30a"},
	"arbitrary-ticks": {"4ae9c80d30eda50d369f0154a4e0ba99901c3a844743d600b97d8d353227fdb8", "0c9c989d2ee982cfee06544e764e4e504672fe9e86b87ae99db71e9aba9a20c4"},
	"bankruptcy":      {"acb353bfcf143b04c53c547661029ef97e411e4b0ea65aed094618cb17b7226e", "30c4227ea4fa6259dcd6757e8def573f443c669041416eb9445404e7fe172b6e"},
	"out-of-memory":   {"e3ba9443a87a48833aa3abbbc632e4d370dcec631b8215047290c9d42b0ccf58", "f9505dc04206cb590b7d2d5636ab704d1a50d584ce477e3e29beb758cfac83f5"},
	"resize":          {"500db650b9efde58dc498914b212983cbd6dbe042f31e9d0fde7dc6561e1d38b", "01ee2dd692242a5085f390c869e402533a9a314a09df43e8fb309595fdd28d0a"},
	"saturation":      {"d620aa031318ea922a27f0ef2969ef2e6189e1aa7cc989538ea46f3b6a4676c2", "555f6af91fae7f2776863f08684559238d961c1f1f451e52fb38ecc6f3965659"},
}

// TestGoldenFilesGainOnlyTheAddedFields: every short case's result.json
// and stream.ndjson, with the added fields removed, are byte for byte the
// files v0.1 released; and each added field is in some case's files.
//
// @test-link [[rule_golden_replays]]
// @test-link [[rule_api_grows_by_addition]]
// @test-link [[specification_v03_stream_additions]]
func TestGoldenFilesGainOnlyTheAddedFields(t *testing.T) {
	seen := map[string]bool{}
	for name, want := range beforeAdded {
		gainsOnlyTheAddedFields(t, filepath.Join(goldenDir, name), want, seen)
	}
	for _, p := range addedFields.result {
		if !seen["result:"+p] {
			t.Errorf("no case's %s has %s", resultFile, p)
		}
	}
	for typ, paths := range addedFields.stream {
		for _, p := range paths {
			if !seen[typ+":"+p] {
				t.Errorf("no case's %s has %s in a %s message", streamFile, p, typ)
			}
		}
	}
	for _, s := range []string{"hello:observables[]", "frame:<business>", "frame:omniscient.observables.<added>"} {
		if !seen[s] {
			t.Errorf("no case's %s has an added observable as %s", streamFile, s)
		}
	}
}

// addedObservable reports whether name is an observable v0.3 added to the
// stream (spec D229): each segment's MRR, tickets and memories, a mixed
// segment's journeys' figures, the social mentions and the reputation.
// Its added-fields check removes such a name from hello's observables,
// from a frame's members and from its omniscient observables.
func addedObservable(name string) bool {
	if name == "social" || name == "reputation" {
		return true
	}
	parts := strings.Split(name, ".")
	switch {
	case len(parts) == 2:
		return slices.Contains([]string{"mrr", "tickets", "remembered", "worst", "grievances"}, parts[1])
	case len(parts) == 3:
		return slices.Contains([]string{"apdex", "rate", "error_rate"}, parts[2])
	}
	return false
}

// observablesAt reports whether the members (or, for hello, the elements)
// at path at of a what message may be added observables.
func observablesAt(what string, at []string) bool {
	switch what {
	case "hello":
		return len(at) == 0 || slices.Equal(at, []string{"observables"})
	case "frame":
		return len(at) == 0 || slices.Equal(at, []string{"omniscient"}) || slices.Equal(at, []string{"omniscient", "observables"})
	}
	return false
}

// gainsOnlyTheAddedFields checks one case's result.json and stream.ndjson,
// with addedFields removed, against want, the SHA-256 of the files v0.1
// released; each member removed is recorded in seen.
func gainsOnlyTheAddedFields(t *testing.T, dir string, want [2]string, seen map[string]bool) {
	t.Helper()
	name := filepath.Base(dir)
	res, err := os.ReadFile(filepath.Join(dir, resultFile))
	if err != nil {
		t.Fatal(err)
	}
	stripped, err := stripFields(res, split(addedFields.result), seen, "result")
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	var indented bytes.Buffer
	if err := json.Indent(&indented, stripped, "", "  "); err != nil {
		t.Fatal(err)
	}
	indented.WriteByte('\n')
	if got := sha256Hex(indented.Bytes()); got != want[0] {
		t.Errorf("%s: %s without the added fields differs from v0.1's:\n%s", name, resultFile, indented.Bytes())
	}
	data, err := os.ReadFile(filepath.Join(dir, streamFile))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	for line := range strings.Lines(string(data)) {
		var head struct{ Type string }
		if err := json.Unmarshal([]byte(line), &head); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		stripped, err := stripFields([]byte(line), split(addedFields.stream[head.Type]), seen, head.Type)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		out.Write(stripped)
		out.WriteByte('\n')
	}
	if got := sha256Hex(out.Bytes()); got != want[1] {
		t.Errorf("%s: %s without the added fields differs from v0.1's", name, streamFile)
	}
}

func split(paths []string) [][]string {
	out := make([][]string, 0, len(paths))
	for _, p := range paths {
		out = append(out, strings.Split(p, "."))
	}
	return out
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// stripFields is JSON value data, compacted, without the members at
// paths, its other members in their order and its scalars as written. A
// member removed is recorded in seen as what:path.
func stripFields(data []byte, paths [][]string, seen map[string]bool, what string) ([]byte, error) {
	var b bytes.Buffer
	if err := strip(&b, bytes.TrimSpace(data), paths, nil, seen, what); err != nil {
		return nil, err
	}
	var c bytes.Buffer
	if err := json.Compact(&c, b.Bytes()); err != nil {
		return nil, err
	}
	return c.Bytes(), nil
}

func strip(b *bytes.Buffer, data []byte, paths [][]string, at []string, seen map[string]bool, what string) error {
	if (len(paths) == 0 && !observablesAt(what, at)) || (data[0] != '{' && data[0] != '[') {
		b.Write(data)
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	open, err := dec.Token()
	if err != nil {
		return err
	}
	if open == json.Delim('[') {
		b.WriteByte('[')
		for i := 0; dec.More(); {
			var v json.RawMessage
			if err := dec.Decode(&v); err != nil {
				return err
			}
			if what == "hello" && slices.Equal(at, []string{"observables"}) {
				var entry struct{ Name string }
				if err := json.Unmarshal(v, &entry); err != nil {
					return err
				}
				if addedObservable(entry.Name) {
					seen["hello:observables[]"] = true
					continue
				}
			}
			if i > 0 {
				b.WriteByte(',')
			}
			i++
			if err := strip(b, v, paths, at, seen, what); err != nil {
				return err
			}
		}
		b.WriteByte(']')
		return nil
	}
	b.WriteByte('{')
	first := true
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			return err
		}
		key := k.(string)
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return err
		}
		var sub [][]string
		drop, step := false, key
		for _, p := range paths {
			if p[0] != "*" && p[0] != key {
				continue
			}
			if len(p) == 1 {
				drop = true
				seen[what+":"+strings.Join(append(at, p[0]), ".")] = true
				continue
			}
			sub = append(sub, p[1:])
			if p[0] == "*" {
				step = "*"
			}
		}
		if observablesAt(what, at) && what == "frame" && addedObservable(key) {
			if len(at) == 0 {
				seen["frame:<business>"] = true
			} else {
				seen["frame:omniscient.observables.<added>"] = true
			}
			drop = true
		}
		if drop {
			continue
		}
		if !first {
			b.WriteByte(',')
		}
		first = false
		kb, err := json.Marshal(key)
		if err != nil {
			return err
		}
		b.Write(kb)
		b.WriteByte(':')
		if err := strip(b, v, sub, append(at, step), seen, what); err != nil {
			return err
		}
	}
	b.WriteByte('}')
	return nil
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
