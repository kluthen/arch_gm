package stream

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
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
	return restartGameBooting(t, set, "20s")
}

// restartGameBooting is restartGame with the app server booting in boot.
func restartGameBooting(t *testing.T, set *registry.Set, boot string) *save.Document {
	t.Helper()
	data, err := os.ReadFile(fewDays)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	text = text[:strings.Index(text, "\nevents:\n")] + "\nevents: []\n"
	for _, e := range [][2]string{
		{`end:   "2027-01-07T00:00:00Z"`, `end:   "2027-01-04T12:00:00Z"`},
		{`size: vm-1}`, `size: vm-1, params: {boot_time: "` + boot + `"}}`},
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

// An outage of 3 whole minutes inside a 1-hour frame (a restart at
// 09:30:15 booting in 3m45s: the box down through the minutes 09:31 to
// 09:34, which have no data) shows in that frame's nodata_minutes, its
// samples and last sample as they were; every other frame has none. At a
// 10-second cadence a frame that takes no sample has 0.
//
// @test-link [[rule_frames_carry_span_aggregates]]
// @test-link [[specification_state_stream]]
// @test-link [[req_state_stream]]
func TestOutageCountsItsMinutesWithoutData(t *testing.T) {
	set := registries(t)
	doc := restartGameBooting(t, set, "3m45s")
	msgs, _, _ := cut(t, set, doc, view.Player, time.Hour)
	for _, f := range frames(msgs) {
		for _, name := range []string{"app.cpu", "app.mem"} {
			r := f.Observables[name]
			want := int64(0)
			if f.FromTick <= restartTick && restartTick < f.ToTick {
				want = 3
			}
			if r.NodataMinutes != want {
				t.Errorf("frame %d to %d: %s nodata_minutes %d, want %d", f.FromTick, f.ToTick, name, r.NodataMinutes, want)
			}
			if want > 0 && (r.Samples != 60 || r.Last == nil) {
				t.Errorf("frame %d to %d: %s %+v, want 60 samples and the last with data", f.FromTick, f.ToTick, name, r.Aggregate)
			}
		}
	}
	msgs, _, _ = cut(t, set, doc, view.Player, 10*time.Second)
	for _, f := range frames(msgs) {
		if r := f.Observables["app.cpu"]; r.Samples == 0 && r.NodataMinutes != 0 {
			t.Fatalf("frame %d to %d took no sample: nodata_minutes %d", f.FromTick, f.ToTick, r.NodataMinutes)
		}
	}
}

// A frame gives the customers per segment and each objective's status at
// its end, as the state does then.
//
// @test-link [[specification_state_stream]]
// @test-link [[req_state_stream]]
func TestFrameCarriesSegmentsAndObjectives(t *testing.T) {
	set := registries(t)
	msgs, _, s := cut(t, set, restartGame(t, set), view.Player, time.Hour)
	fs := frames(msgs)
	last := fs[len(fs)-1]
	d := s.State(view.Player)
	if len(last.Segments) != len(d.Segments) || len(last.Objectives) != len(d.Objectives) || len(d.Objectives) == 0 {
		t.Fatalf("the last frame's segments %v and objectives %v", last.Segments, last.Objectives)
	}
	var sum int64
	for _, sg := range d.Segments {
		if last.Segments[sg.ID] != sg.Customers {
			t.Errorf("segment %s: %d in the frame, %d in the state", sg.ID, last.Segments[sg.ID], sg.Customers)
		}
		sum += sg.Customers
	}
	if sum != last.Customers {
		t.Errorf("the segments' customers %d, the frame's %d", sum, last.Customers)
	}
	for i, o := range d.Objectives {
		if last.Objectives[i] != (ObjectiveStatus{Index: o.Index, Status: o.Status}) {
			t.Errorf("objective %d: %+v in the frame, %s in the state", i, last.Objectives[i], o.Status)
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

// The NDJSON and server-sent-event encodings carry the same messages: each
// event's name is the message's type, its id its seq, its data the NDJSON
// line.
//
// @test-link [[specification_state_stream]]
// @test-link [[req_state_stream]]
func TestSSEAndNDJSONCarryTheSameMessages(t *testing.T) {
	set := registries(t)
	msgs, nd, _ := cut(t, set, restartGame(t, set), view.Omniscient, 10*time.Minute)
	var sse bytes.Buffer
	for _, m := range msgs {
		if err := WriteSSE(&sse, m); err != nil {
			t.Fatal(err)
		}
	}
	lines := strings.Split(strings.TrimSuffix(string(nd), "\n"), "\n")
	events := strings.Split(strings.TrimSuffix(sse.String(), "\n\n"), "\n\n")
	if len(lines) != len(msgs) || len(events) != len(msgs) {
		t.Fatalf("%d messages, %d lines, %d events", len(msgs), len(lines), len(events))
	}
	for i, ev := range events {
		var name, id, data string
		for _, field := range strings.Split(ev, "\n") {
			k, v, ok := strings.Cut(field, ": ")
			switch {
			case !ok:
				t.Fatalf("event %d: line %q", i, field)
			case k == "event":
				name = v
			case k == "id":
				id = v
			case k == "data":
				data = v
			default:
				t.Fatalf("event %d: field %q", i, k)
			}
		}
		h := Head(msgs[i])
		if name != h.Type || id != strconv.FormatInt(h.Seq, 10) || data != lines[i] {
			t.Fatalf("event %d: %q %q %q, want %q %d and the NDJSON line %q", i, name, id, data, h.Type, h.Seq, lines[i])
		}
	}
}

// Every message validates against the committed schema: the golden
// streams', a player stream's, and a live stream's speed messages and
// frame speeds, which no headless stream carries.
//
// @test-link [[specification_state_stream]]
// @test-link [[req_state_stream]]
func TestMessagesValidateAgainstTheSchema(t *testing.T) {
	raw, err := os.ReadFile("../../schema/stream-v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if generated, err := Schema(registries(t)); err != nil || !bytes.Equal(generated, raw) {
		t.Fatalf("schema/stream-v1.schema.json is not Schema()'s output (%v): run make generate", err)
	}
	var sch map[string]any
	if err := json.Unmarshal(raw, &sch); err != nil {
		t.Fatal(err)
	}
	var lines []string
	golden, err := filepath.Glob("../../testdata/golden/*/stream.ndjson")
	if err != nil || len(golden) == 0 {
		t.Fatalf("no golden stream: %v", err)
	}
	for _, p := range golden {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")...)
	}
	set := registries(t)
	msgs, _, _ := cut(t, set, restartGame(t, set), view.Player, 10*time.Second)
	f := *frames(msgs)[0]
	f.Speed = &FrameSpeed{Target: "max", Achieved: 81234.5}
	game := "few-days-1"
	h := *msgs[0].(*Hello)
	h.Game = &game
	until := "2027-01-04T09:00:00Z"
	msgs = append(msgs, &f, &h,
		&Speed{Header: Header{Type: TypeSpeed, Seq: 9, Tick: 4}, Status: "running", Target: "1", HeldBy: []string{}, Reason: "join"},
		&Speed{Header: Header{Type: TypeSpeed, Seq: 10, Tick: 5}, Status: "running", Target: "max", Until: &until, HeldBy: []string{}, Reason: "player"},
		&Speed{Header: Header{Type: TypeSpeed, Seq: 11, Tick: 6}, Status: "running", Target: "1", HeldBy: []string{"hot"}, Reason: "alert"})
	for _, m := range msgs {
		data, err := Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, string(data))
	}
	seen := map[string]bool{}
	for _, line := range lines {
		v := decode(t, line)
		seen[v.(map[string]any)["type"].(string)] = true
		if errs := check(sch, sch, v, ""); errs != nil {
			t.Fatalf("%.200s: %v", line, errs)
		}
	}
	for _, typ := range []string{TypeHello, TypeFrame, TypeNotice, TypeAction, TypeAlert, TypeLedger, TypeSpeed, TypeEnd} {
		if !seen[typ] {
			t.Errorf("no %s message checked", typ)
		}
	}
	// What it refuses.
	for _, line := range []string{
		`{"type":"notice","seq":0,"tick":1,"kind":"k","severity":"info","text":"t","fields":[]}`,
		`{"type":"notice","seq":1,"tick":1,"kind":"k","severity":"loud","text":"t","fields":[]}`,
		`{"type":"notice","seq":1,"tick":1,"kind":"k","severity":"info","text":"t"}`,
		`{"type":"notice","seq":1,"tick":1,"kind":"chat","severity":"info","text":"t","fields":[]}`,
		`{"type":"notice","seq":1,"tick":1,"kind":"customers_won","severity":"info","text":"t","fields":[{"name":"count","value":"1"},{"name":"segment","value":"s"}]}`,
		`{"type":"notice","seq":1,"tick":1,"kind":"customers_won","severity":"info","text":"t","fields":[{"name":"segment","value":"s"}]}`,
		`{"type":"notice","seq":1,"tick":1,"kind":"action_completed","severity":"info","text":"t","fields":[{"name":"kind","value":"restart"},{"name":"target","value":"app"},{"name":"up_at","value":"2027-01-04T00:00:00Z"}]}`,
		`{"type":"speed","seq":1,"tick":1,"status":"running","target":"1","until":null,"held_by":[],"reason":"bored"}`,
		`{"type":"speed","seq":1,"tick":1,"status":"running","target":"1","until":null,"reason":"join"}`,
		`{"type":"ledger","seq":1,"tick":1,"kind":"k","subject":"s","description":"d","amount":"1.5","balance_after":"1.50"}`,
		`{"type":"frame","seq":1,"tick":1,"from_tick":0,"to_tick":1,"time":"2027-01-04T00:00:01Z","status":"running",` +
			`"observables":{"app.cpu":{"min":null,"max":null,"mean":null,"last":null}},"customers":1,"mrr":"1.00","cash":"1.00","unbilled":"0.00"}`,
		`{"type":"chat","seq":1,"tick":1}`,
	} {
		if errs := check(sch, sch, decode(t, line), ""); len(errs) == 0 {
			t.Errorf("%s: admitted", line)
		}
	}
}

func decode(t *testing.T, s string) any {
	t.Helper()
	var v any
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("%.200s: %v", s, err)
	}
	return v
}

// check checks v against schema s, the keywords the stream schema uses:
// $ref into root's $defs, oneOf and anyOf (beside the other keywords),
// type (a name or a list), const, enum, pattern, minimum, prefixItems,
// items (after the prefix; false for none), minItems, maxItems,
// properties, patternProperties, required, additionalProperties.
func check(root, s map[string]any, v any, path string) (errs []string) {
	fail := func(format string, args ...any) { errs = append(errs, path+": "+fmt.Sprintf(format, args...)) }
	if ref, ok := s["$ref"].(string); ok {
		def := root["$defs"].(map[string]any)[strings.TrimPrefix(ref, "#/$defs/")].(map[string]any)
		return check(root, def, v, path)
	}
	if alts, ok := s["oneOf"].([]any); ok {
		n := 0
		for _, a := range alts {
			if check(root, a.(map[string]any), v, path) == nil {
				n++
			}
		}
		if n != 1 {
			fail("matches %d of oneOf", n)
			return errs
		}
	}
	if alts, ok := s["anyOf"].([]any); ok && !slices.ContainsFunc(alts, func(a any) bool {
		return check(root, a.(map[string]any), v, path) == nil
	}) {
		fail("matches none of anyOf")
		return errs
	}
	if typ, ok := s["type"]; ok {
		names := []any{typ}
		if list, ok := typ.([]any); ok {
			names = list
		}
		if !slices.ContainsFunc(names, func(n any) bool { return isType(n.(string), v) }) {
			fail("%v is not of type %v", v, typ)
			return errs
		}
	}
	if c, ok := s["const"]; ok && fmt.Sprint(c) != fmt.Sprint(v) {
		fail("%v is not %v", v, c)
	}
	if e, ok := s["enum"].([]any); ok && !slices.ContainsFunc(e, func(x any) bool { return fmt.Sprint(x) == fmt.Sprint(v) }) {
		fail("%v not in %v", v, e)
	}
	if str, ok := v.(string); ok {
		if p, ok := s["pattern"].(string); ok && !regexp.MustCompile(p).MatchString(str) {
			fail("%q does not match %s", str, p)
		}
	}
	if n, ok := v.(json.Number); ok {
		if lo, ok := s["minimum"].(float64); ok {
			if f, _ := n.Float64(); f < lo {
				fail("%v below %v", n, lo)
			}
		}
	}
	if list, ok := v.([]any); ok {
		prefix, _ := s["prefixItems"].([]any)
		for i, x := range list {
			at := fmt.Sprintf("%s[%d]", path, i)
			if i < len(prefix) {
				errs = append(errs, check(root, prefix[i].(map[string]any), x, at)...)
			} else if items, ok := s["items"].(map[string]any); ok {
				errs = append(errs, check(root, items, x, at)...)
			} else if items, ok := s["items"].(bool); ok && !items {
				errs = append(errs, at+": not allowed")
			}
		}
		if lo, ok := s["minItems"].(float64); ok && float64(len(list)) < lo {
			fail("%d items, fewer than %v", len(list), lo)
		}
		if hi, ok := s["maxItems"].(float64); ok && float64(len(list)) > hi {
			fail("%d items, more than %v", len(list), hi)
		}
	}
	if m, ok := v.(map[string]any); ok {
		props, _ := s["properties"].(map[string]any)
		patterns, _ := s["patternProperties"].(map[string]any)
		for _, k := range slices.Sorted(maps.Keys(m)) {
			p := path + "." + k
			matched := false
			for pat, ps := range patterns { // checking each: the order is irrelevant
				if regexp.MustCompile(pat).MatchString(k) {
					matched = true
					errs = append(errs, check(root, ps.(map[string]any), m[k], p)...)
				}
			}
			if ps, ok := props[k].(map[string]any); ok {
				errs = append(errs, check(root, ps, m[k], p)...)
			} else if matched {
				continue
			} else if ap, ok := s["additionalProperties"].(map[string]any); ok {
				errs = append(errs, check(root, ap, m[k], p)...)
			} else if ap, ok := s["additionalProperties"].(bool); ok && !ap {
				errs = append(errs, p+": not allowed")
			}
		}
		required, _ := s["required"].([]any)
		for _, r := range required {
			if _, ok := m[r.(string)]; !ok {
				fail("missing %s", r)
			}
		}
	}
	return errs
}

func isType(name string, v any) bool {
	switch name {
	case "string":
		_, ok := v.(string)
		return ok
	case "integer":
		n, ok := v.(json.Number)
		if !ok {
			return false
		}
		_, err := n.Int64()
		return err == nil
	case "number":
		_, ok := v.(json.Number)
		return ok
	case "boolean":
		_, ok := v.(bool)
		return ok
	case "null":
		return v == nil
	case "object":
		_, ok := v.(map[string]any)
		return ok
	case "array":
		_, ok := v.([]any)
		return ok
	}
	return false
}

// A subscriber that stops reading is dropped once its buffer is full,
// the producer never waiting; its reader reads what was buffered, then
// learns it fell behind. Closing and sending race safely.
//
// @test-link [[rule_slow_subscriber_dropped]]
// @test-link [[specification_state_stream]]
func TestSlowSubscriberDropped(t *testing.T) {
	sub := NewSubscriber(4)
	for i := range 4 {
		if !sub.Send(&Notice{Header: Header{Seq: int64(i + 1)}}) {
			t.Fatalf("message %d refused", i+1)
		}
	}
	done := make(chan bool)
	go func() { done <- sub.Send(&Notice{Header: Header{Seq: 5}}) }()
	select {
	case ok := <-done:
		if ok {
			t.Fatal("a full buffer took a fifth message")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the producer waited on a full buffer")
	}
	if sub.Send(&Notice{}) || sub.Err() != ErrFellBehind {
		t.Fatalf("after the drop: err %v", sub.Err())
	}
	var got []int64
	for m := range sub.Messages() {
		got = append(got, Head(m).Seq)
	}
	if !slices.Equal(got, []int64{1, 2, 3, 4}) {
		t.Fatalf("read %v", got)
	}

	closed := NewSubscriber(1)
	closed.Close()
	closed.Close()
	if closed.Send(&Notice{}) || closed.Err() != nil {
		t.Fatalf("a closed subscriber: err %v", closed.Err())
	}

	racing := NewSubscriber(64)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for range 1000 {
			racing.Send(&Notice{})
		}
	}()
	go func() {
		defer wg.Done()
		for range racing.Messages() {
		}
	}()
	racing.Close()
	wg.Wait()
}

// A box's state is a string whose known values the description lists, not
// an enum.
//
// @test-link [[rule_open_box_state_and_upcoming_kind]]
func TestBoxStateIsAnOpenString(t *testing.T) {
	generated, err := Schema(registries(t))
	if err != nil {
		t.Fatal(err)
	}
	var sch any
	if err := json.Unmarshal(generated, &sch); err != nil {
		t.Fatal(err)
	}
	var found []map[string]any
	var walk func(node any)
	walk = func(node any) {
		switch n := node.(type) {
		case map[string]any:
			if props, ok := n["properties"].(map[string]any); ok && props["billed_size"] != nil {
				if p, ok := props["state"].(map[string]any); ok {
					found = append(found, p)
				}
			}
			for _, v := range n {
				walk(v)
			}
		case []any:
			for _, v := range n {
				walk(v)
			}
		}
	}
	walk(sch)
	if len(found) == 0 {
		t.Fatal("no box state in the schema")
	}
	for _, p := range found {
		if p["type"] != "string" || p["enum"] != nil {
			t.Errorf("box state: type %v, enum %v; want a string without an enum", p["type"], p["enum"])
		}
		desc, _ := p["description"].(string)
		for _, v := range []string{"up", "down", "restarting", "resizing"} {
			if !strings.Contains(desc, v) {
				t.Errorf("box state: the description %q does not list %s", desc, v)
			}
		}
	}
}

// A frame's restore carries its test mark and expected end, read from the
// state's.
//
// @test-link [[specification_restore_expected_end]]
func TestFrameRestoreCarriesTestAndExpectedEnd(t *testing.T) {
	d := frameDurability(&view.Durability{Restores: []view.Restore{
		{Box: "db", What: "data.ledger", Phase: "copy", Test: true, ExpectedEnd: "2027-01-04T08:00:00Z"}}})
	if r := d.Restores; len(r) != 1 || !r[0].Test || r[0].ExpectedEnd != "2027-01-04T08:00:00Z" {
		t.Errorf("frame restores %+v; want the test mark and the expected end", r)
	}
}

// A restore whose end is not known leaves expected_end out of its frame.
//
// @test-link [[specification_restore_expected_end]]
func TestFrameRestoreLeavesOutAnUnknownEnd(t *testing.T) {
	d := frameDurability(&view.Durability{Restores: []view.Restore{{Box: "db", What: "data.ledger", Phase: "copy"}}})
	b, err := json.Marshal(d.Restores[0])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "expected_end") {
		t.Errorf("frame restore %s; want no expected_end", b)
	}
}
