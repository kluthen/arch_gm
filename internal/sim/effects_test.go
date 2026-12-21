package sim

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// effectsOffer is an opportunity opening at offerTick with these effects.
func effectsOffer(id, effects string) string {
	return fmt.Sprintf("  - {id: %s, kind: opportunity, timing: {at: \"2027-01-04T01:00:00Z\"}, params: {category: tech, "+
		"title: \"Deal %s\", offer: \"A deal.\", answer_within: \"1d\", effects: [%s]}, expect: offered}\n", id, id, effects)
}

// effectsSpec is a game without resize, the server limited to vm-1, with
// one offer carrying effects.
func effectsSpec(effects string) spec {
	s := defaults()
	s.actions = "restart, accept_offer, decline_offer"
	s.sizes = "{app: [vm-1], db: [db-1]}"
	s.events = effectsOffer("deal", effects)
	return s
}

const allEffects = `{kind: cash, amount: "500.00"}, {kind: unlock_actions, actions: [resize]}, ` +
	`{kind: unlock_sizes, box: app, sizes: [vm-2]}, {kind: add_expense, expense: {id: tool, label: Tool, amount: "10.00"}}, ` +
	`{kind: add_objective, objective: {kind: mrr_at_least, params: {amount: "1.00", on: "+30d"}}}`

// An accepted offer's effects apply at the accepting tick in their order:
// the payment booked at once, resize and vm-2 available, the expense line
// added after the scenario's, the objective after the scenario's, judged
// 30 days after the acceptance. Each effect carries its sentence.
//
// @test-link [[rule_offer_accept_decline_lapse]]
// @test-link [[req_offer_effects]]
// @test-link [[specification_offer_effects_registry]]
// @test-link [[rule_availability_widened_by_offers]]
// @test-link [[rule_objectives_added_by_offers]]
func TestOfferEffectsApplyInOrder(t *testing.T) {
	g := newGame(t, effectsSpec(allEffects), Options{})
	stepTo(t, g, offerTick+1)
	if slices.Contains(g.AvailableActions(), "resize") || len(g.AvailableSizes(0)) != 1 {
		t.Fatalf("before: %v, %v", g.AvailableActions(), g.AvailableSizes(0))
	}
	g.Queue(answer("accept_offer", "deal"))
	at := g.Tick()
	stepTo(t, g, at+1)
	var pay []ledger.Entry
	for _, e := range g.LedgerEntries(at) {
		if e.Kind == ledger.KindOfferPayment {
			pay = append(pay, e)
		}
	}
	if len(pay) != 1 || pay[0].Tick != at || pay[0].Amount != money.Amount(500*money.MicrosPerUnit) {
		t.Fatalf("offer payments %+v", pay)
	}
	if !slices.Equal(g.AvailableActions(), []string{"restart", "accept_offer", "decline_offer", "resize"}) ||
		!slices.Equal(g.AvailableSizes(0), []string{"vm-1", "vm-2"}) {
		t.Fatalf("after: %v, %v", g.AvailableActions(), g.AvailableSizes(0))
	}
	if len(g.books.Expenses()) != 2 || g.books.Expenses()[1].ID != "tool" {
		t.Fatalf("expenses %+v", g.books.Expenses())
	}
	if len(g.objectives.list) != 2 || g.objectives.list[1].kind != "mrr_at_least" || g.objectives.list[1].due != at+30*86400-1 {
		t.Fatalf("objectives %+v", g.objectives.list)
	}
	offers := g.Offers()
	if len(offers[0].Effects) != 5 {
		t.Fatalf("effects %+v", offers[0].Effects)
	}
	for _, e := range offers[0].Effects {
		if e.Text == "" || !strings.HasSuffix(e.Text, ".") {
			t.Errorf("effect %s: sentence %q", e.Kind, e.Text)
		}
	}
	if offers[0].Effects[2].Text != "Lets App server be resized to vm-2." {
		t.Errorf("unlock_sizes says %q", offers[0].Effects[2].Text)
	}
}

// A game whose offer unlocked an action and a size and added an objective
// restores to the same bytes and steps on the same; an availability
// section disagreeing with the accepted offers is refused. A declined
// offer applies nothing.
//
// @test-link [[specification_availability_state]]
// @test-link [[specification_offer_state]]
func TestOfferEffectsRestore(t *testing.T) {
	g := newGame(t, effectsSpec(allEffects), Options{})
	if g.optional[len(g.optional)-1] != availabilitySection {
		t.Fatal("no availability section")
	}
	before := g.Encode()
	stepTo(t, g, offerTick+1)
	g.Queue(answer("accept_offer", "deal"))
	stepTo(t, g, offerTick+100)
	state := g.Encode()
	r, err := Restore(g.sc, g.set, state, g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(r.Encode(), state) || !slices.Equal(r.AvailableSizes(0), g.AvailableSizes(0)) || len(r.objectives.list) != 2 {
		t.Fatal("the restored game differs")
	}
	stepTo(t, g, offerTick+5000)
	stepTo(t, r, offerTick+5000)
	if g.Hash() != r.Hash() {
		t.Fatal("diverged")
	}
	// The availability section ends the state: per box the sizes' count
	// and indexes; the app's last size index, vm-2 (1), made vm-1 (0).
	bad := bytes.Clone(state)
	i := bytes.LastIndex(bad[:len(bad)-16], []byte{0, 0, 0, 0, 0, 0, 0, 1})
	if i < 0 {
		t.Fatal("no size index found")
	}
	bad[i+7] = 0
	if _, err := Restore(g.sc, g.set, bad, g.EncodeOutputs()); err == nil {
		t.Error("an availability narrower than the accepted offers': restored")
	}
	// Declined: nothing applies.
	d := newGame(t, effectsSpec(allEffects), Options{})
	if _, err := Restore(d.sc, d.set, before, d.EncodeOutputs()); err != nil {
		t.Fatal(err)
	}
	stepTo(t, d, offerTick+1)
	d.Queue(answer("decline_offer", "deal"))
	stepTo(t, d, offerTick+10)
	if len(d.AvailableSizes(0)) != 1 || len(d.objectives.list) != 1 || len(d.books.Expenses()) != 1 {
		t.Fatal("a declined offer applied its effects")
	}
}

// A cash effect taking the balance below the overdraft ends the game at
// the accepting tick.
//
// @test-link [[specification_offer_effects_registry]]
func TestOfferCashBankrupts(t *testing.T) {
	g := newGame(t, effectsSpec(`{kind: cash, amount: "-5000.00"}`), Options{})
	stepTo(t, g, offerTick+1)
	g.Queue(answer("accept_offer", "deal"))
	at := g.Tick()
	if _, err := g.Step(10, false); err != nil {
		t.Fatal(err)
	}
	if !g.Ended() || g.Tick() != at+1 {
		t.Fatalf("ended %t at tick %d, accepted at %d", g.Ended(), g.Tick(), at)
	}
}

// A start_push effect with a delay starts the push at the acceptance plus
// the delay, announced at its start, its origin the offer; a game with it
// running restores to the same bytes. customers_won carries its source in
// such a scenario, which has no marketing_push event (spec D242).
//
// @test-link [[specification_offer_effects_registry]]
// @test-link [[specification_marketing_push_state]]
func TestOfferDelayedPush(t *testing.T) {
	g := newGame(t, effectsSpec(`{kind: start_push, segment: bakeries, prospects: 100, duration: "1h", delay: "1h"}`), Options{})
	if !market.SeamOf(&g.market).PushNotices() {
		t.Fatal("no source on customers_won")
	}
	stepTo(t, g, offerTick+1)
	g.Queue(answer("accept_offer", "deal"))
	at := g.Tick()
	stepTo(t, g, at+3600)
	if market.SeamOf(&g.market).PushCount() != 0 {
		t.Fatalf("%d pushes before its delay", market.SeamOf(&g.market).PushCount())
	}
	g.TakeNotices()
	stepTo(t, g, at+3601)
	if kind, index, sub := market.SeamOf(&g.market).Push(0).Origin(); market.SeamOf(&g.market).PushCount() != 1 || kind != originOffer || index != 0 || sub != 0 || market.SeamOf(&g.market).Push(0).Start() != at+3600 {
		t.Fatalf("%d pushes", market.SeamOf(&g.market).PushCount())
	}
	if !slices.ContainsFunc(g.TakeNotices(), func(n Notice) bool { return n.Kind == NoticeMarketingPushStarted }) {
		t.Fatal("no marketing_push_started")
	}
	stepTo(t, g, at+4000)
	state := g.Encode()
	r, err := Restore(g.sc, g.set, state, g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(r.Encode(), state) {
		t.Fatal("the restored game differs")
	}
	stepTo(t, g, at+9000)
	stepTo(t, r, at+9000)
	if g.Hash() != r.Hash() {
		t.Fatal("diverged")
	}
}

// standinAction is an action no scenario names, registered to move every
// later name's index among the registry's sorted names.
type standinAction struct{}

func (standinAction) Available(bool) bool                      { return true }
func (standinAction) Apply(registry.Game, int, registry.Block) {}

// The availability section names each action, so a registry with one more
// action, sorted before every other, encodes a game the same bytes and
// restores it; a name the registry lacks is refused.
//
// @test-link [[specification_availability_state]]
func TestAvailabilityEncodesActionsByName(t *testing.T) {
	g := newGame(t, effectsSpec(allEffects), Options{})
	stepTo(t, g, offerTick+1)
	g.Queue(answer("accept_offer", "deal"))
	stepTo(t, g, offerTick+100)
	state := g.Encode()

	sc, set := load(t, effectsSpec(allEffects))
	if err := set.Actions.Register(registry.Entry[registry.Action]{Name: "aaa_standin", Impl: standinAction{}}); err != nil {
		t.Fatal(err)
	}
	r, err := Restore(sc, set, state, g.EncodeOutputs())
	if err != nil {
		t.Fatalf("restored against the registry with a stand-in action: %v", err)
	}
	if !bytes.Equal(r.Encode(), state) {
		t.Fatal("the registry with a stand-in action encodes other bytes")
	}

	// The section's first action, restart, renamed to a name of its length
	// that no registry has.
	bad := bytes.Clone(state)
	i := bytes.LastIndex(bad, []byte("restart"))
	if i < 0 {
		t.Fatal("no action name in the state")
	}
	copy(bad[i:], "rexxart")
	if _, err := Restore(g.sc, g.set, bad, g.EncodeOutputs()); err == nil || !strings.Contains(err.Error(), "rexxart") {
		t.Errorf("an action the registry lacks: %v", err)
	}
}

// Of scenario, sim and durability, only scenario declares the effect kind
// unlock_actions, exported; the registry names it too.
//
// @test-link [[specification_sim_registry_ports]]
func TestUnlockActionsDeclaredOnceInScenario(t *testing.T) {
	g := newGame(t, effectsSpec(allEffects), Options{})
	if _, err := g.set.Effects.Lookup(scenario.EffectUnlockActions); err != nil {
		t.Fatalf("the registry has no effect named %q: %v", scenario.EffectUnlockActions, err)
	}
	for _, dir := range []string{".", "durability"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no files in %s: %v", dir, err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(src, []byte(`"`+scenario.EffectUnlockActions+`"`)) {
				t.Errorf("%s declares the effect kind %q: it names scenario.EffectUnlockActions", f, scenario.EffectUnlockActions)
			}
		}
	}
}

// The adapters hand an entry what the subsystems answer, and refuse what
// is outside its place: a site box action's reason only from the player's
// own action, an unlock on a box the game lacks.
//
// @test-link [[specification_sim_registry_ports]]
func TestAdaptersRefuseOutsideTheirPlace(t *testing.T) {
	g := newGame(t, effectsSpec(allEffects), Options{})
	e := &entryGame{g: g}
	if got, want := e.BoxSize(0), g.BoxSize(0); got == "" || got != want {
		t.Errorf("BoxSize = %q, the game's %q", got, want)
	}
	for name, f := range map[string]func(){
		"a site box action by an event": func() { e.ActionFailed(0, registry.ReasonUnreachable) },
		"unlock_sizes on no box":        func() { g.availability.unlockSizes("nobox", []string{"vm-2"}) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s did not panic", name)
				}
			}()
			f()
		}()
	}
}
