// The walk of every way a figure reaches the player (MS v0.6 §16 item 3):
// the listing, the observation, the history, the state, the stream and the
// rules. Each yields only figures something grants, and a value only where
// the gate lets it through. Who grants each kind of figure is written here by
// hand (grants).

package session_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/sim/monitoring"
	"github.com/kluthen/arch_gm/internal/stream"
	"github.com/kluthen/arch_gm/internal/view"
)

// stateTallies are the segment figures the player's state and result carry
// by their specification, though the observables of the same name have no
// grant: since the start, the customers won and lost by cause (MS v0.3
// §11.1 item 2), and, in the result alone, the customers not won (item 8).
var (
	stateTallies  = []string{"won", "lost_unhappy", "lost_other"}
	resultTallies = append([]string{"not_won"}, stateTallies...)
)

// Who grants a figure to the player.
const (
	theGame        = "game"
	hostMetrics    = "host_metrics_basic"
	hardwareHealth = "hardware_health"
	nobody         = ""
)

// grants says who grants each kind of figure, one row a kind, "*" standing
// for an id. It is written by hand from the specification, never read from
// the registration (design v0.6 §3.1): a new kind of figure adds its row
// here, and a figure granted otherwise fails.
//
// @test-link [[rule_observables_granted_by_sensors]]
var grants = map[string]string{
	// The company's, and each segment's.
	"customers": theGame, "mrr": theGame, "cash": theGame, "unbilled": theGame, "social": theGame,
	"*.customers": theGame, "*.mrr": theGame, "*.tickets": theGame,
	// A box's basic metrics.
	"*.cpu": hostMetrics, "*.mem": hostMetrics, "*.disk": hostMetrics,
	// A part's status, a site box's array, a site's power.
	"*.status": hardwareHealth, "*.array": hardwareHealth, "*.power": hardwareHealth,
	// A box's quantities.
	"*.backlog": nobody, "*.calls": nobody, "*.admitted_calls": nobody, "*.utilisation": nobody,
	"*.busy": nobody, "*.response": nobody, "*.in_flight": nobody, "*.mem_mb": nobody,
	// The one journey's of a game that has one, and each journey's.
	"journey.arrivals": nobody, "journey.admitted_share": nobody, "journey.response_time": nobody,
	"journey.tick_apdex": nobody, "journey.tick_error_rate": nobody, "journey.activity": nobody,
	"journey.apdex": nobody, "journey.error_rate": nobody,
	"*.*.apdex": nobody, "*.*.rate": nobody, "*.*.error_rate": nobody, "*.*.blocked": nobody,
	// A segment's hidden state, and the company's reputation.
	"*.satisfaction": nobody, "*.base_churn_accumulator": nobody, "*.dissatisfaction_churn_accumulator": nobody,
	"*.acquisition_accumulator": nobody, "*.not_won": nobody, "*.bad_service_customer_minutes": nobody,
	"*.won": nobody, "*.lost_unhappy": nobody, "*.lost_other": nobody,
	"*.remembered": nobody, "*.worst": nobody, "*.grievances": nobody, "reputation": nobody,
	// The workloads' and the third parties'.
	"workload.*.rate": nobody, "workload.*.success": nobody, "third_party.*.lost": nobody,
}

// kindOf is the row of a figure's name in grants: its ids replaced by "*",
// the reserved words that open a name kept.
func kindOf(name string) string {
	parts := strings.Split(name, ".")
	for i := range parts[:len(parts)-1] {
		if i > 0 || !slices.Contains([]string{"journey", "workload", "third_party"}, parts[i]) {
			parts[i] = "*"
		}
	}
	return strings.Join(parts, ".")
}

// wrongGrant says what is wrong with a figure's grant, by the table; empty
// when it is the table's.
func wrongGrant(name, grant string) string {
	want, known := grants[kindOf(name)]
	switch {
	case !known:
		return name + ": no row says who grants it"
	case grant != want:
		return fmt.Sprintf("%s: granted by %q, want %q", name, grant, want)
	}
	return ""
}

// The table catches a figure granted otherwise and one it does not know.
//
// @test-link [[rule_observables_granted_by_sensors]]
func TestTheTableOfGrantsCatchesAWrongGrant(t *testing.T) {
	for _, c := range []struct {
		name, grant string
		wrong       bool
	}{
		{"app.cpu", hostMetrics, false}, {"cash", theGame, false}, {"journey.apdex", nobody, false},
		{"bakeries.browse.apdex", nobody, false}, {"workload.webhooks.rate", nobody, false},
		{"app.backlog", hostMetrics, true}, {"app.cpu", theGame, true}, {"app.cpu", nobody, true},
		{"bakeries.satisfaction", theGame, true}, {"app.temperature", hostMetrics, true}, {"morale", nobody, true},
	} {
		if got := wrongGrant(c.name, c.grant); (got != "") != c.wrong {
			t.Errorf("%s granted by %q: %q, want wrong %v", c.name, c.grant, got, c.wrong)
		}
	}
}

// figureSets are a game's figures by name, as its omniscient view lists
// them: granted, those something grants to the player; hidden, the others;
// and the short names, after the dot, of the hidden and, with the gate
// closed on every figure but the game's own, of the others granted.
type figureSets struct {
	s       *session.Session
	closed  bool
	all     []session.Observable
	granted map[string]session.Observable
	hidden  map[string]bool
	short   map[string]bool
}

// onSite are the short names the player also learns by being on site, under
// the same key: internal/view/v04_test.go holds them.
var onSite = []string{"status", "array", "power"}

// figuresOf are s's figures, each granted as the table says; closed tells
// whether closeGate closed its gate.
func figuresOf(t *testing.T, s *session.Session, closed bool) figureSets {
	t.Helper()
	f := figureSets{s: s, closed: closed, all: s.Observables(view.Omniscient), granted: map[string]session.Observable{},
		hidden: map[string]bool{}, short: map[string]bool{}}
	for _, o := range f.all {
		if wrong := wrongGrant(o.Name, o.Grant); wrong != "" {
			t.Error(wrong)
		}
		short := o.Name[strings.LastIndexByte(o.Name, '.')+1:]
		if o.Grant == "" {
			f.hidden[o.Name], f.short[short] = true, true
			continue
		}
		f.granted[o.Name] = o
		if closed && o.Grant != session.GrantGame && !slices.Contains(onSite, short) {
			f.short[short] = true
		}
	}
	return f
}

// shut is the access of a figure that never arrives, the answer it gives.
type shut monitoring.Answer

func (a shut) Answer(monitoring.Ref, int64) monitoring.Answer { return monitoring.Answer(a) }

// closeGate closes the gate of s's game on every figure but the game's own,
// each then answering how, and counts them. The product has no switch for it: the test reaches the
// registered figures through the session's private fields, and panics if they
// are no longer where it looks.
func closeGate(s *session.Session, how monitoring.Answer) (closed int) {
	figures := reflect.ValueOf(s).Elem().FieldByName("g").Elem().FieldByName("monitoring").FieldByName("observables")
	for i := range figures.Len() {
		access := figures.Index(i).FieldByName("access")
		grant := figures.Index(i).FieldByName("info").FieldByName("Grant").String()
		if grant == nobody || grant == theGame {
			continue
		}
		reflect.NewAt(access.Type(), unsafe.Pointer(access.UnsafeAddr())).Elem().Set(reflect.ValueOf(shut(how)))
		closed++
	}
	return closed
}

// readable reports whether the player may read name now: granted, not a
// segment's not yet active, and monitored.
func (f figureSets) readable(name string) bool {
	o, ok := f.granted[name]
	return ok && f.s.Active(o)
}

// check fails when a figure named name reaches the player by way of path
// without being readable.
func (f figureSets) check(t *testing.T, path, name string) {
	t.Helper()
	if !f.readable(name) {
		t.Errorf("%s: %s reaches the player, not granted", path, name)
	}
}

// value fails when a value of the figure named name reaches the player by
// way of path without the figure being readable and the gate open on it.
func (f figureSets) value(t *testing.T, path, name string) {
	t.Helper()
	f.check(t, path, name)
	if f.closed && f.granted[name].Grant != session.GrantGame {
		t.Errorf("%s: a value of %s passes the closed gate", path, name)
	}
}

// alert checks the value an alert's change carries, its condition's
// figure's.
func (f figureSets) alert(t *testing.T, path, condition string, data bool) {
	t.Helper()
	c, err := sim.ParseCondition(condition)
	if err != nil {
		t.Fatal(err)
	}
	if data {
		f.value(t, path, c.Name)
	}
}

// document walks a document of the player view as it is served: no key and
// no name in it is a hidden figure's, and it holds no omniscient block.
// tallies are the short names its specification shows all the same. Every
// hidden figure is a number, so text under a short name is a term of the
// same name (a support contract's response). A key whose value is null shows
// no figure.
func (f figureSets) document(t *testing.T, path string, doc any, tallies []string) {
	t.Helper()
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var tree any
	if err := json.Unmarshal(data, &tree); err != nil {
		t.Fatal(err)
	}
	var walk func(any)
	walk = func(v any) {
		switch v := v.(type) {
		case []any:
			for _, e := range v {
				walk(e)
			}
		case map[string]any:
			for k, e := range v { // checking each: the order is irrelevant
				if e == nil {
					continue
				}
				_, text := e.(string)
				if k == "omniscient" || f.hidden[k] || f.short[k] && !text && !slices.Contains(tallies, k) {
					t.Errorf("%s: the key %q reaches the player, not granted", path, k)
				}
				if name, ok := e.(string); ok && f.hidden[name] && (k == "name" || k == "observable") {
					t.Errorf("%s: the figure %s reaches the player, not granted", path, name)
				}
				walk(e)
			}
		}
	}
	walk(tree)
}

// listing checks the names the player is listed, and the actions' listing.
func (f figureSets) listing(t *testing.T) {
	t.Helper()
	for _, o := range f.s.Observables(view.Player) {
		f.check(t, "listing", o.Name)
	}
	for _, o := range f.s.Streamed(view.Player) {
		if _, ok := f.granted[o.Name]; !ok {
			t.Errorf("listing: the stream names %s, not granted", o.Name)
		}
	}
	actions := f.s.Actions(view.Player)
	f.document(t, "listing", actions, nil)
	for _, a := range actions.Actions {
		if d := a.DiskInUse; d != nil && (d.Percent != nil || d.UsedGB != nil) {
			f.value(t, "listing", a.Target+"."+sim.DiskMetric)
		}
	}
}

// observation checks what the player reads now.
func (f figureSets) observation(t *testing.T) {
	t.Helper()
	for _, o := range f.s.Observables(view.Player) {
		if _, data := f.s.Read(o); data {
			f.value(t, "observation", o.Name)
		}
	}
}

// history checks that every figure's series is served to the player, in
// either view asked, exactly when the player may read it.
func (f figureSets) history(t *testing.T, from time.Time) {
	t.Helper()
	for _, o := range f.all {
		for _, v := range []view.View{view.Player, view.Omniscient} {
			series, err := f.s.History(v, o.Name, from, from.AddDate(1, 0, 0))
			if err == nil {
				f.check(t, "history", o.Name)
				if len(series.Samples) == 0 {
					t.Errorf("history: %s has no sample: nothing walked", o.Name)
				}
				if slices.ContainsFunc(series.Samples, func(p session.Sample) bool { return p.Value.Data }) {
					f.value(t, "history", o.Name)
				}
			} else if f.readable(o.Name) {
				t.Errorf("history: %s is refused: %v", o.Name, err)
			}
		}
	}
}

// state checks the player's state document, its boxes' figures by name.
func (f figureSets) state(t *testing.T) {
	t.Helper()
	d := f.s.State(view.Player)
	tallies := stateTallies
	if d.Result != nil {
		tallies = resultTallies
	}
	f.document(t, "state", d, tallies)
	for _, b := range d.Boxes {
		for metric, v := range b.Metrics { // checking each: the order is irrelevant
			if v != nil {
				f.value(t, "state", b.ID+"."+metric)
			}
		}
	}
}

// rules checks that a rule of the player's can watch exactly what the
// player may read.
func (f figureSets) rules(t *testing.T) {
	t.Helper()
	for _, o := range f.all {
		condition := o.Name + ">0"
		_, err := f.s.CheckCondition(view.Player, condition)
		if err == nil {
			f.check(t, "rules", o.Name)
			continue
		}
		// A hidden name of two dots is not even a condition's syntax.
		var refusal *session.Error
		if f.readable(o.Name) || !errors.As(err, &refusal) {
			t.Errorf("rules: %s: %v", condition, err)
		}
		if _, err := f.s.AlertSet("walk", condition); err == nil {
			t.Errorf("rules: a rule is set on %s, not granted", o.Name)
		}
	}
}

// message checks one message of a player stream.
func (f figureSets) message(t *testing.T, m stream.Message) {
	t.Helper()
	tallies := stateTallies
	switch m := m.(type) {
	case *stream.Hello:
		for _, o := range m.Observables {
			if _, ok := f.granted[o.Name]; !ok {
				t.Errorf("stream: the hello names %s, not granted", o.Name)
			}
		}
	case *stream.Frame:
		for name, r := range m.Observables { // checking each: the order is irrelevant
			if r.Min != nil || r.Max != nil || r.Mean != nil || r.Last != nil {
				f.value(t, "stream", name)
			}
		}
		for _, b := range m.Business {
			f.check(t, "stream", b.Name)
		}
	case *stream.Alert:
		f.alert(t, "stream", m.Condition, m.Value != nil)
	case *stream.End:
		tallies = resultTallies
	}
	f.document(t, "stream", m, tallies)
}

// walk plays ticks of s under a player stream, then walks every way a
// figure reaches the player, and returns the messages the stream sent;
// closed tells whether closeGate closed its gate.
func walk(t *testing.T, s *session.Session, ticks int, closed bool) int {
	t.Helper()
	f := figuresOf(t, s, closed)
	if len(f.hidden) == 0 || len(f.granted) == 0 {
		t.Fatalf("%d figures granted, %d hidden: nothing walked", len(f.granted), len(f.hidden))
	}
	start, err := time.Parse(time.RFC3339, s.State(view.Player).Time)
	if err != nil {
		t.Fatal(err)
	}
	var messages []stream.Message
	c := stream.NewCutter(view.Player, time.Minute, func(m stream.Message) { messages = append(messages, m) })
	c.Start(s)
	// A rule that fires, so the stream and the log carry alerts.
	if _, err := s.AlertSet("cash", "cash>0"); err != nil {
		t.Fatal(err)
	}
	checked := 0
	for i := range ticks {
		if s.Ended() {
			break
		}
		if _, err := s.Step(1, false); err != nil {
			t.Fatal(err)
		}
		c.Feed(s)
		// Each message against what is readable when it is sent.
		for ; checked < len(messages); checked++ {
			f.message(t, messages[checked])
		}
		if i%3600 == 3599 {
			f.observation(t)
			f.state(t)
		}
		if t.Failed() {
			return checked
		}
	}
	f.listing(t)
	f.observation(t)
	f.history(t, start)
	f.state(t)
	f.rules(t)
	return checked
}

// Every figure that reaches the player, whatever the way, is one something
// grants, on every scenario shipped and every valid test scenario, each
// played two game hours.
//
// @test-link [[rule_observables_granted_by_sensors]]
// @test-link [[rule_two_views]]
func TestEveryPlayerFigureIsGranted(t *testing.T) {
	eachScenario(t, func(t *testing.T, s *session.Session) {
		if n := walk(t, s, 2*3600, false); n < 120 {
			t.Errorf("the stream sent %d messages: nothing walked", n)
		}
	})
}

// With the gate closed on every figure but the game's own, no way a figure
// reaches the player gives a value of one, on every scenario, whether the
// figures are not monitored (out of the view) or stopped (in it, without a
// value). A rule set before keeps its alert once its figure is not monitored
// and resolves once it stopped, and its changes carry no value.
//
// @test-link [[specification_sim_figure_access]]
// @test-link [[rule_observables_granted_by_sensors]]
// @test-link [[rule_unwatched_figure_is_not_kept]]
func TestAClosedGateLetsNoFigureThrough(t *testing.T) {
	for _, how := range []monitoring.Answer{monitoring.NotMonitored, monitoring.Stopped} {
		t.Run(how.String(), func(t *testing.T) { closedWalks(t, how) })
	}
}

func closedWalks(t *testing.T, how monitoring.Answer) {
	eachScenario(t, func(t *testing.T, s *session.Session) {
		kept := ""
		for _, o := range s.Observables(view.Player) {
			if o.Grant != session.GrantGame {
				kept = o.Name
				break
			}
		}
		if kept != "" {
			if _, err := s.AlertSet("kept", kept+">=0"); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := s.Step(60, false); err != nil {
			t.Fatal(err)
		}
		before := s.Alerts(view.Player)
		if closed := closeGate(s, how); (closed > 0) != (kept != "") {
			t.Fatalf("the gate closed on %d figures, a sensor's figure %q", closed, kept)
		}
		if n := walk(t, s, 3600, true); n < 60 {
			t.Errorf("the stream sent %d messages: nothing walked", n)
		}
		if kept == "" || s.Ended() {
			return
		}
		want := before[0]
		if want.State != "firing" {
			t.Fatalf("the rule on %s before the gate closes: %+v", kept, want)
		}
		if how == monitoring.Stopped {
			want.State = "resolved"
		}
		if after := s.Alerts(view.Player); after[0] != want {
			t.Errorf("the rule on %s, %v: %+v, want %+v", kept, how, after[0], want)
		}
		if _, err := s.CheckCondition(view.Player, kept+"=nodata"); (err == nil) != (how == monitoring.Stopped) {
			t.Errorf("a rule on %s, %v: %v", kept, how, err)
		}
		for _, o := range s.Observables(view.Player) {
			if how == monitoring.NotMonitored && o.Grant != session.GrantGame {
				t.Errorf("%s is in the player's view, not monitored", o.Name)
			}
		}
		since := s.Tick()
		if _, err := s.AlertDelete("kept"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Step(1, false); err != nil {
			t.Fatal(err)
		}
		f := figuresOf(t, s, true)
		log := s.AlertLog(since)
		if len(log) == 0 {
			t.Error("the rule's deletion is not in the alert log")
		}
		for _, c := range log {
			f.alert(t, "alert log", c.Condition, c.Value.Data)
		}
	})
}

// diskEdits give first-server's database data and other sizes to take, so
// that its resize offer shows its disk in use: no scenario of eachScenario's
// folders has one that does.
var diskEdits = []string{
	`disk_gb: 20, price_per_month: "25.00"}`, `disk_gb: 20, price_per_month: "25.00"}
    - {id: db-2, for: database, vcpu: 2, ram_mb: 4096, disk_gb: 40, price_per_month: "50.00"}`,
	`size: db-1}`, `size: db-1, data: {id: main, gb: 12}}`,
	`db: [db-1]`, `db: [db-1, db-2]`,
}

// eachScenario runs play on a game of every scenario shipped and every valid
// test scenario, and on first-server with diskEdits.
func eachScenario(t *testing.T, play func(*testing.T, *session.Session)) {
	t.Helper()
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, pattern := range []string{"../../scenarios/*/scenario.yaml", "../../testdata/scenarios/valid/*/scenario.yaml"} {
		found, err := filepath.Glob(pattern)
		if err != nil || len(found) == 0 {
			t.Fatalf("%s: %d scenarios, %v", pattern, len(found), err)
		}
		paths = append(paths, found...)
	}
	for _, path := range paths {
		t.Run(filepath.Base(filepath.Dir(path)), func(t *testing.T) {
			play(t, openScenario(t, set, path))
		})
	}
	t.Run("a resize showing its disk", func(t *testing.T) {
		s := openScenario(t, set, "../../testdata/scenarios/valid/first-server/scenario.yaml", diskEdits...)
		if a, ok := s.Actions(view.Player).Find("resize", "db"); !ok || a.DiskInUse == nil {
			t.Fatalf("db's resize %+v: no disk in use to walk", a)
		}
		play(t, s)
	})
}

// A game played to its end shows the player no figure nothing grants, its
// result included.
//
// @test-link [[rule_observables_granted_by_sensors]]
// @test-link [[rule_two_views]]
func TestEndedGameShowsOnlyGrantedFigures(t *testing.T) {
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	s := openScenario(t, set, "../../testdata/scenarios/valid/few-days/scenario.yaml")
	walk(t, s, 40*24*3600, false)
	if !s.Ended() {
		t.Fatal("the game did not end")
	}
}

// openScenario opens a game of the scenario at path, each pair of edits
// replacing its first text, once, by its second.
func openScenario(t *testing.T, set *registry.Set, path string, edits ...string) *session.Session {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for i := 0; i < len(edits); i += 2 {
		if n := strings.Count(text, edits[i]); n != 1 {
			t.Fatalf("edit %q: found %d times", edits[i], n)
		}
		text = strings.Replace(text, edits[i], edits[i+1], 1)
	}
	catalogue, err := hardware.Load("../../hardware", set.PartKinds, scenario.ReadRaw)
	if err != nil {
		t.Fatal(err)
	}
	sc, err := scenario.Load(set, []byte(text), scenario.Input{Hardware: catalogue})
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.New(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
