// The walk of every way a figure reaches the player (MS v0.6 §16 item 3):
// the listing, the observation, the history, the state, the stream and the
// rules. Each yields only figures something grants.

package session_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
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

// figureSets are a game's figures by name, as its omniscient view lists
// them: granted, those something grants to the player; hidden, the others,
// and their short names, after the dot.
type figureSets struct {
	s       *session.Session
	all     []session.Observable
	granted map[string]session.Observable
	hidden  map[string]bool
	short   map[string]bool
}

func figuresOf(s *session.Session) figureSets {
	f := figureSets{s: s, all: s.Observables(view.Omniscient), granted: map[string]session.Observable{},
		hidden: map[string]bool{}, short: map[string]bool{}}
	for _, o := range f.all {
		if o.Grant != "" {
			f.granted[o.Name] = o
			continue
		}
		f.hidden[o.Name] = true
		f.short[o.Name[strings.LastIndexByte(o.Name, '.')+1:]] = true
	}
	return f
}

// readable reports whether the player may read name now: granted, and not a
// segment's not yet active.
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

// document walks a document of the player view as it is served: no key and
// no name in it is a hidden figure's, and it holds no omniscient block.
// tallies are the short names its specification shows all the same. Every
// hidden figure is a number, so text under a short name is a term of the
// same name (a support contract's response).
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
	f.document(t, "listing", f.s.Actions(view.Player), nil)
}

// observation checks what the player reads now.
func (f figureSets) observation(t *testing.T) {
	t.Helper()
	for _, o := range f.s.Observables(view.Player) {
		if _, data := f.s.Read(o); data {
			f.check(t, "observation", o.Name)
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
				f.check(t, "state", b.ID+"."+metric)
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
		for name := range m.Observables { // checking each: the order is irrelevant
			f.check(t, "stream", name)
		}
		for _, b := range m.Business {
			f.check(t, "stream", b.Name)
		}
	case *stream.End:
		tallies = resultTallies
	}
	f.document(t, "stream", m, tallies)
}

// walk plays ticks of s under a player stream, then walks every way a
// figure reaches the player, and returns the messages the stream sent.
func walk(t *testing.T, s *session.Session, ticks int) int {
	t.Helper()
	f := figuresOf(s)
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
			if n := walk(t, openScenario(t, set, path), 2*3600); n < 120 {
				t.Errorf("the stream sent %d messages: nothing walked", n)
			}
		})
	}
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
	walk(t, s, 40*24*3600)
	if !s.Ended() {
		t.Fatal("the game did not end")
	}
}

func openScenario(t *testing.T, set *registry.Set, path string) *session.Session {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	catalogue, err := hardware.Load("../../hardware", set.PartKinds, scenario.ReadRaw)
	if err != nil {
		t.Fatal(err)
	}
	sc, err := scenario.Load(set, data, scenario.Input{Hardware: catalogue})
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.New(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
