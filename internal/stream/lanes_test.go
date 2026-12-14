package stream

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// uiMoreBoxes is the UI chunks' fixture for more boxes.
const uiMoreBoxes = "../../testdata/scenarios/ui/ui-more-boxes/scenario.yaml"

// moreBoxesSession is a session of uiMoreBoxes at its start.
func moreBoxesSession(t *testing.T, set *registry.Set) *session.Session {
	t.Helper()
	cat, faults, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil || faults != nil {
		t.Fatalf("the catalogue: %v %v", err, faults)
	}
	data, err := os.ReadFile(uiMoreBoxes)
	if err != nil {
		t.Fatal(err)
	}
	sc, err := scenario.Load(set, data, scenario.Input{Hardware: cat})
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.New(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// liveFrames cuts session s in view v, a frame a minute, over ticks ticks
// fed one at a time, with a frame closed by real time after the first
// 30 ticks; it gives the messages sent.
func liveFrames(t *testing.T, s *session.Session, v view.View, ticks int64) []Message {
	t.Helper()
	var msgs []Message
	c := NewCutter(v, time.Minute, func(m Message) { msgs = append(msgs, m) })
	c.Start(s)
	for n := int64(1); n <= ticks; n++ {
		if _, err := s.Step(1, false); err != nil {
			t.Fatal(err)
		}
		c.Feed(s)
		if n == 30 {
			c.Close(s)
		}
	}
	return msgs
}

// The omniscient stream of ui-more-boxes carries the lanes block in every
// frame: an entry per call, its figures null before the first minute ends,
// then the last minute's calls offered and admitted, never more admitted
// than offered; some call is offered traffic. The player stream carries
// none, and no hello names a lane.
//
// @test-link [[specification_omniscient_lanes_block]]
// @test-link [[rule_omniscient_view_author_only]]
// @test-link [[req_state_stream]]
func TestOmniscientStreamCarriesLanes(t *testing.T) {
	set := registries(t)
	s := moreBoxesSession(t, set)
	calls := len(s.LaneCalls())
	msgs := liveFrames(t, s, view.Omniscient, 180)
	fs := frames(msgs)
	if len(fs) != 4 {
		t.Fatalf("%d frames; want 4", len(fs))
	}
	if l := fs[0].Omniscient.Lanes; len(l) != calls || l[0].Offered != nil || l[0].Admitted != nil {
		t.Fatalf("the lanes before the first minute ends: %d entries, first %+v; want %d, null", len(l), l[0], calls)
	}
	offered := false
	for _, f := range fs[1:] {
		if len(f.Omniscient.Lanes) != calls {
			t.Fatalf("frame at %d: %d lanes entries; want %d", f.ToTick, len(f.Omniscient.Lanes), calls)
		}
		for _, l := range f.Omniscient.Lanes {
			if l.Offered == nil || l.Admitted == nil || *l.Admitted < 0 || *l.Admitted > *l.Offered+1e-9 {
				t.Fatalf("frame at %d: %+v", f.ToTick, l)
			}
			offered = offered || *l.Offered > 0
		}
	}
	if !offered {
		t.Error("no call is offered traffic")
	}
	first := fs[1].Omniscient.Lanes[0]
	if first.SourceKind != "segment" || first.Source != "bakeries" || first.Journey != "login" ||
		first.From != "bakeries" || first.To != "api-gateway-1" {
		t.Errorf("the first entry %+v", first)
	}
	named := map[string]bool{}
	for _, o := range msgs[0].(*Hello).Observables {
		named[o.Name] = true
		if strings.Contains(o.Name, "lane") {
			t.Errorf("hello names %s", o.Name)
		}
	}
	omniscientOnly := []string{"bakeries.checkout.blocked", "workload.webhooks.rate", "workload.webhooks.success",
		"third_party.payment-provider.lost"}
	for _, name := range append([]string{"db-main-1.disk", "nas-1.disk"}, omniscientOnly...) {
		if !named[name] {
			t.Errorf("the omniscient hello does not name %s", name)
		}
	}
	if _, ok := fs[len(fs)-1].Omniscient.Observables["third_party.payment-provider.lost"]; !ok {
		t.Error("the omniscient frame lacks third_party.payment-provider.lost")
	}

	player := moreBoxesSession(t, set)
	pmsgs := liveFrames(t, player, view.Player, 120)
	for _, o := range pmsgs[0].(*Hello).Observables {
		for _, name := range omniscientOnly {
			if o.Name == name {
				t.Errorf("the player hello names %s", name)
			}
		}
	}
	for _, m := range pmsgs {
		b, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), `"lanes"`) || strings.Contains(string(b), `"offered"`) {
			t.Fatalf("the player stream carries lanes: %.300s", b)
		}
	}
}

// The player stream of ui-more-boxes names the disk gauges and its frames
// read them; the omniscient one's lanes block validates against the stream
// schema.
//
// @test-link [[rule_disk_gauge_host_metric]]
// @test-link [[specification_v05_view_documents]]
func TestMoreBoxesFramesValidate(t *testing.T) {
	raw, err := os.ReadFile("../../schema/stream-v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var sch map[string]any
	if err := json.Unmarshal(raw, &sch); err != nil {
		t.Fatal(err)
	}
	set := registries(t)
	for _, v := range []view.View{view.Player, view.Omniscient} {
		msgs := liveFrames(t, moreBoxesSession(t, set), v, 120)
		for _, m := range msgs {
			data, err := Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			if errs := check(sch, sch, decode(t, string(data)), ""); errs != nil {
				t.Fatalf("%s: %.300s: %v", v, data, errs)
			}
		}
		fs := frames(msgs)
		r, ok := fs[len(fs)-1].Observables["db-main-1.disk"]
		if !ok || r.Last == nil || *r.Last != 50 {
			t.Errorf("%s: db-main-1.disk in the last frame %+v; want 50", v, r)
		}
	}
}
