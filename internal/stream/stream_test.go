package stream

import (
	"bytes"
	"encoding/json"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

const fewDays = "../../testdata/scenarios/valid/few-days/scenario.yaml"

func registries(t testing.TB) *registry.Set {
	t.Helper()
	s := registry.NewSet()
	if err := content.Register(s); err != nil {
		t.Fatal(err)
	}
	return s
}

// restartGame is few-days without events, ended on its first day at
// 12:00 UTC, its app server booting in 20 seconds and restarted by the
// player at 09:30:15 UTC, in its customers' working hours: a 20-second
// outage inside the hour from 09:00 to 10:00. It is played to its end
// and given as its save.
func restartGame(t *testing.T, set *registry.Set) *save.Document {
	t.Helper()
	data, err := os.ReadFile(fewDays)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	text = text[:strings.Index(text, "\nevents:\n")] + "\nevents: []\n"
	for _, e := range [][2]string{
		{`end:   "2027-01-07T00:00:00Z"`, `end:   "2027-01-04T12:00:00Z"`},
		{`size: vm-1}`, `size: vm-1, params: {boot_time: "20s"}}`},
	} {
		if strings.Count(text, e[0]) != 1 {
			t.Fatalf("edit %q", e[0])
		}
		text = strings.Replace(text, e[0], e[1], 1)
	}
	sc, err := scenario.Load(set, []byte(text), scenario.Input{})
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.New(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(restartTick, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Act("restart", "app", map[string]json.RawMessage{}); err != nil {
		t.Fatal(err)
	}
	for !s.Ended() {
		if _, err := s.Step(86400, false); err != nil {
			t.Fatal(err)
		}
	}
	return s.Save()
}

// restartTick is 09:30:15 UTC on the first day.
const restartTick = 9*3600 + 30*60 + 15

// cut is doc's headless stream in view v at cadence, as its messages and
// as NDJSON, and the session the replay ended with.
func cut(t *testing.T, set *registry.Set, doc *save.Document, v view.View, cadence time.Duration) ([]Message, []byte, *session.Session) {
	t.Helper()
	var msgs []Message
	var b bytes.Buffer
	s, err := Headless(set, doc, session.ReplayOptions{Verify: true}, v, cadence, func(m Message) error {
		msgs = append(msgs, m)
		return WriteNDJSON(&b, m)
	})
	if err != nil {
		t.Fatal(err)
	}
	return msgs, b.Bytes(), s
}

func frames(msgs []Message) []*Frame {
	var out []*Frame
	for _, m := range msgs {
		if f, ok := m.(*Frame); ok {
			out = append(out, f)
		}
	}
	return out
}

// At a 10-second cadence, a frame whose span closes no minute has samples
// 0 and repeats the latest minute sample: a value for a box that is up,
// never null; a frame whose span closes a minute has that one sample.
//
// @test-link [[specification_state_stream]]
// @test-link [[req_state_stream]]
func TestEmptySpanRepeatsTheLatestSample(t *testing.T) {
	set := registries(t)
	msgs, _, _ := cut(t, set, restartGame(t, set), view.Player, 10*time.Second)
	fs := frames(msgs)
	if len(fs) != 12*360 {
		t.Fatalf("%d frames, want %d", len(fs), 12*360)
	}
	var latest *float64
	repeated := 0
	for _, f := range fs {
		if f.ToTick-f.FromTick != 10 || f.ToTick%10 != 0 {
			t.Fatalf("frame span %d to %d", f.FromTick, f.ToTick)
		}
		a, ok := f.Observables["app.cpu"]
		if !ok {
			t.Fatalf("frame at %d has no app.cpu: %v", f.ToTick, f.Observables)
		}
		if f.ToTick%60 == 0 {
			if a.Samples != 1 {
				t.Fatalf("frame at %d closes a minute with %d samples", f.ToTick, a.Samples)
			}
			latest = a.Last
			continue
		}
		if a.Samples != 0 {
			t.Fatalf("frame at %d closes no minute with %d samples", f.ToTick, a.Samples)
		}
		if latest == nil {
			if f.ToTick > 60 && f.ToTick < restartTick {
				t.Fatalf("frame at %d: null for an app server that is up", f.ToTick)
			}
			if a.Min != nil || a.Max != nil || a.Mean != nil || a.Last != nil {
				t.Fatalf("frame at %d before any sample: %+v", f.ToTick, a)
			}
			continue
		}
		for _, v := range []*float64{a.Min, a.Max, a.Mean, a.Last} {
			if v == nil || *v != *latest {
				t.Fatalf("frame at %d: %+v, want each value %v", f.ToTick, a, *latest)
			}
		}
		repeated++
	}
	if repeated == 0 {
		t.Fatal("no frame repeated a sample")
	}
}

// A 20-second outage inside an hour shows in that hour's frame: the
// admitted calls' minimum is 0 while the frames on either side end with
// the app server up and serving.
//
// @test-link [[rule_frames_carry_span_aggregates]]
// @test-link [[specification_state_stream]]
func TestShortOutageShowsInTheMinimum(t *testing.T) {
	set := registries(t)
	msgs, _, _ := cut(t, set, restartGame(t, set), view.Omniscient, time.Hour)
	fs := frames(msgs)
	if len(fs) != 12 {
		t.Fatalf("%d frames, want 12", len(fs))
	}
	for _, f := range fs[8:11] { // 08:00–09:00, 09:00–10:00, 10:00–11:00
		a := f.Omniscient.Observables["app.admitted_calls"]
		if a.Last == nil || *a.Last <= 0 || a.Samples != 3600 {
			t.Fatalf("frame at %d: %+v, want the app server serving at its end", f.ToTick, a)
		}
		outage := f.FromTick <= restartTick && restartTick < f.ToTick
		if got := *a.Min == 0; got != outage {
			t.Errorf("frame %d to %d: admitted calls min %v, mean %v (outage inside: %v)", f.FromTick, f.ToTick, *a.Min, *a.Mean, outage)
		}
	}
	for _, b := range fs[9].Omniscient.Boxes {
		if b.State != "up" {
			t.Errorf("box %s is %s at the frame's end", b.ID, b.State)
		}
	}
}

// A headless stream is a pure function of the save, the view and the
// cadence: cut twice, it is the same bytes; a frame is cut at every
// cadence boundary from tick 0; the cutter does not change the game.
//
// @test-link [[rule_stream_cadence]]
// @test-link [[specification_state_stream]]
// @test-link [[specification_session_replay]]
func TestHeadlessStreamIsAPureFunction(t *testing.T) {
	set := registries(t)
	doc := restartGame(t, set)
	for _, v := range []view.View{view.Player, view.Omniscient} {
		_, a, s := cut(t, set, doc, v, 25*time.Minute)
		_, b, _ := cut(t, set, doc, v, 25*time.Minute)
		if !bytes.Equal(a, b) {
			t.Fatalf("%s: two cuts differ", v)
		}
		saved, err := save.Encode(s.Save())
		if err != nil {
			t.Fatal(err)
		}
		want, err := save.Encode(doc)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(saved, want) {
			t.Fatalf("%s: the replay that cut the stream gives another save", v)
		}
	}
	msgs, _, _ := cut(t, set, doc, view.Player, 25*time.Minute)
	fs := frames(msgs)
	// 12 hours: 28 whole spans of 25 minutes, then the last 20 minutes.
	if len(fs) != 29 || fs[0].FromTick != 0 || fs[0].ToTick != 1500 || fs[28].FromTick != 42000 || fs[28].ToTick != 43200 {
		t.Fatalf("%d frames, the first %d–%d, the last %d–%d", len(fs), fs[0].FromTick, fs[0].ToTick, fs[len(fs)-1].FromTick, fs[len(fs)-1].ToTick)
	}
	for _, f := range fs {
		if f.Omniscient != nil || f.Speed != nil {
			t.Fatalf("a player headless frame carries %+v, %+v", f.Omniscient, f.Speed)
		}
	}
}

// The messages: hello first and end last, seq from 1 without a gap, every
// journal entry once as its message, in tick order.
//
// @test-link [[req_state_stream]]
// @test-link [[specification_state_stream]]
func TestMessagesCarryTheJournals(t *testing.T) {
	set := registries(t)
	doc := restartGame(t, set)
	msgs, _, s := cut(t, set, doc, view.Player, time.Hour)
	hello, ok := msgs[0].(*Hello)
	if !ok {
		t.Fatalf("the first message is %T", msgs[0])
	}
	if hello.Tick != 0 || hello.Start != "2027-01-04T00:00:00Z" || hello.End != "2027-01-04T12:00:00Z" ||
		hello.View != "player" || hello.Game != nil || hello.Scenario.ID != "few-days" || hello.API != 1 {
		t.Fatalf("hello: %+v", hello)
	}
	names := map[string]bool{}
	for _, o := range hello.Observables {
		names[o.Name] = true
	}
	if !names["app.cpu"] || !names["cash"] || names["app.backlog"] {
		t.Fatalf("the player view's observables: %+v", hello.Observables)
	}
	end, ok := msgs[len(msgs)-1].(*End)
	if !ok || end.Tick != 43200 || end.Result.Outcome == "" || end.Result.Omniscient != nil {
		t.Fatalf("the last message: %+v", msgs[len(msgs)-1])
	}
	counts := map[string]int{}
	var tick int64
	for i, m := range msgs {
		h := Head(m)
		if h.Seq != int64(i+1) || h.Type != typeOf(m) {
			t.Fatalf("message %d: %+v", i, h)
		}
		if h.Tick < tick {
			t.Fatalf("message %d at tick %d after tick %d", i, h.Tick, tick)
		}
		tick = h.Tick
		counts[h.Type]++
	}
	if counts[TypeAction] != len(doc.Actions) || counts[TypeNotice] != len(s.Notices(0)) ||
		counts[TypeLedger] != len(s.Ledger(0)) || counts[TypeAlert] != len(s.AlertLog(0)) || counts[TypeEnd] != 1 {
		t.Fatalf("message counts %v", counts)
	}
	for _, m := range msgs {
		if a, ok := m.(*Action); ok && (a.Tick != restartTick || a.Kind != "restart" || a.Target != "app") {
			t.Fatalf("action: %+v", a)
		}
	}
}

// A cutter started on a session between ticks opens at that tick, and
// Close cuts the span the game is in, even an empty one.
//
// @test-link [[specification_state_stream]]
func TestStartAndClose(t *testing.T) {
	set := registries(t)
	doc := restartGame(t, set)
	doc.Tick, doc.Status, doc.Checkpoints = 600, save.StatusInProgress, nil
	doc.Actions = nil
	s, err := session.Replay(set, doc, session.ReplayOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var msgs []Message
	c := NewCutter(view.Player, 0, func(m Message) { msgs = append(msgs, m) })
	c.Start(s)
	c.Close(s)
	if _, err := s.Step(30, false); err != nil {
		t.Fatal(err)
	}
	c.Feed(s) // fed late: it samples what the session holds now
	c.Close(s)
	if len(msgs) != 3 {
		t.Fatalf("messages %d", len(msgs))
	}
	if h := msgs[0].(*Hello); h.Tick != 600 || h.Start != "2027-01-04T00:00:00Z" {
		t.Fatalf("hello %+v", h)
	}
	empty, next := msgs[1].(*Frame), msgs[2].(*Frame)
	if empty.FromTick != 600 || empty.ToTick != 600 || next.FromTick != 600 || next.ToTick != 630 {
		t.Fatalf("spans %d–%d, %d–%d", empty.FromTick, empty.ToTick, next.FromTick, next.ToTick)
	}
	if a := empty.Observables["app.cpu"]; a.Samples != 0 || a.Last == nil {
		t.Fatalf("the empty span: %+v, want the latest sample repeated", a)
	}
}

// The stream is a transport above session: none of its files imports the
// simulation.
//
// @test-link [[specification_package_dependencies]]
// @test-link [[specification_state_stream]]
func TestStreamNeverImportsSim(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == "github.com/kluthen/arch_gm/internal/sim" {
				t.Errorf("%s imports %s", name, p)
			}
		}
	}
}
