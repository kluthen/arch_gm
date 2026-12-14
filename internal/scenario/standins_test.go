package scenario

import (
	"testing"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The stand-in registry entries: what the tests load scenarios against
// until chunk 10 registers v0.1's own (MS §11). Their parameters follow MS
// §11 where it gives them; the defaults it leaves to the models are the
// tests' own.

// standIn implements every registry's interface but the segment kinds' and
// the trait models', with no behaviour: the loader calls none of them.
type standIn struct{}

func (standIn) Box(registry.Block) registry.BoxSpec { return registry.BoxSpec{} }
func (standIn) Profile() registry.Profile           { return registry.Profile{} }

// standInComponent is a component with a resource profile, the loader's
// only call on a component.
type standInComponent struct {
	standIn
	profile registry.Profile
}

func (c standInComponent) Profile() registry.Profile         { return c.profile }
func (standIn) Available(bool) bool                          { return false }
func (standIn) Apply(registry.Game, int, registry.Block)     {}
func (standIn) Fire(registry.Game, int, registry.Block) bool { return false }
func (standIn) Target() registry.TargetKind                  { return registry.TargetBox }
func (standIn) Expects() []string                            { return []string{"felt", "unnoticed"} }

// Ticks gives one tick, or for a block with max, max of them: a stand-in
// background timing draws its max.
func (standIn) Ticks(in registry.TimingInput) []int64 {
	if v, ok := in.Params["max"]; ok {
		return make([]int64, v.Int)
	}
	return []int64{0}
}

// standInEvent is an event kind of a given target kind and expect values,
// standing in for the kinds that act on a segment or on nothing.
type standInEvent struct {
	target  registry.TargetKind
	expects []string
}

// standInPush stands in for marketing_push, the kind that starts a push.
type standInPush struct{ standInEvent }

func (standInPush) Target() registry.TargetKind       { return registry.TargetSegment }
func (standInPush) Expects() []string                 { return []string{"felt"} }
func (standInPush) Push(registry.Block) registry.Push { return registry.Push{} }

// standInOffer stands in for opportunity, the kind that opens an offer.
type standInOffer struct{ standInEvent }

func (standInOffer) Target() registry.TargetKind         { return registry.TargetNone }
func (standInOffer) Expects() []string                   { return []string{"offered"} }
func (standInOffer) Offer(registry.Block) registry.Offer { return registry.Offer{} }

// standInEffect stands in for an offer effect, with no behaviour.
type standInEffect struct{}

func (standInEffect) Apply(registry.EffectGame, registry.Block)  {}
func (standInEffect) Text(registry.Block, registry.Names) string { return "" }

// standInAnswer stands in for accept_offer and decline_offer.
type standInAnswer struct{ standIn }

func (standInAnswer) Accepts() bool { return true }

func (standInEvent) Fire(registry.Game, int, registry.Block) bool { return false }
func (k standInEvent) Target() registry.TargetKind                { return k.target }
func (k standInEvent) Expects() []string                          { return k.expects }

// standInObjective is a stand-in objective kind with its modes.
type standInObjective struct{ modes registry.ObjectiveModes }

func (o standInObjective) Modes() registry.ObjectiveModes                    { return o.modes }
func (standInObjective) CashFloor(registry.Block) (money.Amount, bool)       { return 0, false }
func (standInObjective) Holds(registry.ObjectiveInputs, registry.Block) bool { return true }
func (standIn) Observables() []string                                        { return nil }
func (standIn) Sample(registry.BoxMinute) []registry.Reading                 { return nil }

type standInKind struct{ traits []registry.TraitRule }

func (k standInKind) Traits() []registry.TraitRule { return k.traits }

func (standInKind) Segment(registry.Block) registry.SegmentSpec { return registry.SegmentSpec{} }

// standInAccountKind is a kind whose customers are accounts, as contract's.
type standInAccountKind struct{ standInKind }

func (standInAccountKind) Accounts(registry.Block) []registry.Account { return nil }

// standInModel is a model of any trait: it implements every trait's
// interface, with no behaviour.
type standInModel struct{ trait string }

func (m standInModel) Trait() string                            { return m.trait }
func (standInModel) Activity(registry.Block) customers.Activity { return nil }
func (standInModel) Journeys(registry.Block) []registry.Journey { return nil }
func (standInModel) Satisfaction(registry.Block) (customers.Satisfaction, float64) {
	return nil, 0
}
func (standInModel) Churn(registry.Block) customers.Churn             { return nil }
func (standInModel) Acquisition(registry.Block) customers.Acquisition { return nil }
func (standInModel) Billing()                                         {}
func (standInModel) Renewal(registry.Block) customers.Renewal         { return nil }
func (standInModel) Signals()                                         {}

func doc(summary string) registry.Doc {
	return registry.Doc{Summary: summary, Teaches: "A test stand-in.", WhenToUse: "In tests.", TypicalValues: "Those of MS §11.", PlayerSees: "Nothing."}
}

func component(profile registry.Profile, bootTime, memPerInflight, maxQueue string) registry.Entry[registry.Component] {
	return registry.Entry[registry.Component]{
		Params: registry.Spec{
			{Name: "boot_time", Type: registry.Duration, Unit: "s", Min: "5s", Max: "30m", Default: bootTime, Doc: "Time from restart, resize or OOM to up."},
			{Name: "base_mem_mb", Type: registry.Integer, Unit: "MB", Min: "0", Max: "1048576", Default: "512", Doc: "Memory used at idle."},
			{Name: "mem_per_inflight_mb", Type: registry.Integer, Unit: "MB", Min: "0", Max: "4096", Default: memPerInflight, Doc: "Memory per request in flight."},
			{Name: "max_queue", Type: registry.Integer, Min: "1", Max: "100000", Default: maxQueue, Doc: "Backlog beyond which requests are rejected."},
		},
		Impl: standInComponent{profile: profile},
	}
}

func hours() *registry.Param {
	return &registry.Param{Type: registry.Decimal, Min: "0", Max: "1"}
}

// standIns returns a registry set holding every entry the MS §10.4 example
// names.
func standIns(t testing.TB) *registry.Set {
	t.Helper()
	s := registry.NewSet()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	server := component(registry.Profile{CPU: true, Memory: true, Caller: true, Entry: true, IOPS: 3000, MBs: 125}, "60s", "2", "500")
	database := component(registry.Profile{CPU: true, Memory: true, IO: true, Space: true, Data: true, IOPS: 3000, MBs: 125}, "120s", "8", "100")
	server.Name, server.Doc = "server", doc("An application server.")
	database.Name, database.Doc = "database", doc("A database.")
	must(s.Components.Register(server))
	must(s.Components.Register(database))
	must(s.Components.Register(registry.Entry[registry.Component]{
		Name: "object_storage", Doc: doc("Object storage."),
		Params: registry.Spec{
			{Name: "max_queue", Type: registry.Integer, Min: "1", Max: "100000", Default: "1000", Doc: "Backlog."},
			{Name: "latency_ms", Type: registry.Decimal, Unit: "ms", Min: "0", Max: "10000", Default: "20", OmitDefault: true, Doc: "First-byte latency."},
		},
		Impl: standInComponent{profile: registry.Profile{IO: true, Space: true, Entry: true, IOPS: 5500, MBs: 1000}},
	}))

	must(s.SegmentKinds.Register(registry.Entry[registry.SegmentKind]{
		Name: "self_serve",
		Params: registry.Spec{
			{Name: "initial_customers", Type: registry.Integer, Min: "0", Max: "100000", Required: true, Doc: "Customers at the start."},
			{Name: "price_per_month", Type: registry.Money, Min: "0", Max: "100000", Required: true, Doc: "The subscription price."},
			{Name: "utc_offset", Type: registry.UTCOffset, Required: true, Doc: "The segment's local time."},
		},
		Impl: standInKind{traits: []registry.TraitRule{
			{Trait: registry.TraitActivity, Required: true, Models: []string{"weekly_table"}},
			{Trait: registry.TraitJourney, Required: true, Models: []string{"request_response", "journey_mix"}},
			{Trait: registry.TraitSatisfaction, Models: []string{"asymmetric_stock", "peak_end"}, Default: "asymmetric_stock"},
			{Trait: registry.TraitChurn, Models: []string{"linear_hazard"}, Default: "linear_hazard"},
			{Trait: registry.TraitAcquisition, Models: []string{"steady_rate"}, Default: "steady_rate"},
			{Trait: registry.TraitBilling, Models: []string{"monthly_calendar"}, Default: "monthly_calendar"},
			{Trait: registry.TraitSignals, Models: []string{"delayed_signals"}},
		}},
		Doc: doc("Customers who sign up on their own."),
	}))
	must(s.SegmentKinds.Register(registry.Entry[registry.SegmentKind]{
		Name: "contract",
		Params: registry.Spec{
			{Name: "utc_offset", Type: registry.UTCOffset, Required: true, Doc: "The segment's local time."},
			{Name: "accounts", Type: registry.List, MaxItems: 100, Required: true, Doc: "The accounts.", Fields: registry.Spec{
				{Name: "id", Type: registry.Identifier, Required: true, Doc: "The account's id."},
				{Name: "label", Type: registry.Text, Required: true, Doc: "The customer's name."},
				{Name: "users", Type: registry.Integer, Min: "1", Max: "100000", Required: true, Doc: "Its users."},
				{Name: "contract_value", Type: registry.Money, Min: "0", Max: "10000000", Required: true, Doc: "Per year."},
				{Name: "term_months", Type: registry.Integer, Min: "1", Max: "36", Required: true, Doc: "The term."},
				{Name: "started", Type: registry.Instant, Doc: "The term's start; required on an active segment's account, refused on an inactive one's."},
				{Name: "invoicing", Type: registry.Enum, Values: []string{"annual", "quarterly", "monthly"}, Required: true, Doc: "How often."},
				{Name: "payment_terms_days", Type: registry.Integer, Min: "0", Max: "120", Default: "30", Doc: "Days to pay."},
			}},
		},
		Impl: standInAccountKind{standInKind{traits: []registry.TraitRule{
			{Trait: registry.TraitActivity, Required: true, Models: []string{"weekly_table"}},
			{Trait: registry.TraitJourney, Required: true, Models: []string{"request_response", "journey_mix"}},
			{Trait: registry.TraitSatisfaction, Models: []string{"asymmetric_stock", "peak_end"}, Default: "peak_end"},
			{Trait: registry.TraitRenewal, Models: []string{"logistic_renewal"}, Default: "logistic_renewal"},
			{Trait: registry.TraitSignals, Models: []string{"delayed_signals"}, Default: "delayed_signals", ParamDefaults: []registry.ParamDefault{
				{Model: "delayed_signals", Param: "ticket_delay", Default: "10m"},
				{Model: "delayed_signals", Param: "refund_share", Default: "0"},
			}},
		}}},
		Doc: doc("Business customers under contract."),
	}))

	models := []registry.Entry[registry.TraitModel]{
		{Name: "weekly_table", Impl: standInModel{registry.TraitActivity}, Params: registry.Spec{
			{Name: "weekdays", Type: registry.List, MinItems: 24, MaxItems: 24, Elem: hours(), Doc: "Monday to Friday, per local hour."},
			{Name: "weekend", Type: registry.List, MinItems: 24, MaxItems: 24, Elem: hours(), Doc: "Saturday and Sunday, per local hour."},
		}},
		{Name: "request_response", Impl: standInModel{registry.TraitJourney}, Params: registry.Spec{
			{Name: "requests_per_customer_per_second", Type: registry.Decimal, Min: "0", Max: "1000", Required: true, Doc: "Requests per active customer."},
			{Name: "apdex_t", Type: registry.Duration, Unit: "ms", Min: "10ms", Max: "60s", Required: true, Doc: "The Apdex threshold."},
			{Name: "timeout", Type: registry.Duration, Unit: "ms", Max: "300s", Required: true, Doc: "When a request gives up."},
			{Name: "steps", Type: registry.List, MinItems: 1, Doc: "The boxes a request goes through.", Fields: registry.StepFields()},
		}},
		{Name: "journey_mix", Impl: standInModel{registry.TraitJourney}, Params: registry.Spec{
			{Name: "journeys", Type: registry.List, MinItems: 1, Required: true, Doc: "The journeys.", Fields: registry.Spec{
				{Name: "id", Type: registry.Identifier, Required: true, Doc: "The journey's id."},
				{Name: "label", Type: registry.Text, Required: true, Doc: "The journey's name."},
				{Name: "weight", Type: registry.Decimal, Min: "0.1", Max: "100", Default: "1", Doc: "How much it matters."},
				{Name: "requests_per_customer_per_second", Type: registry.Decimal, Min: "0", Max: "1000", Required: true, Doc: "Requests per active customer."},
				{Name: "apdex_t", Type: registry.Duration, Unit: "ms", Min: "10ms", Max: "60s", Required: true, Doc: "The Apdex threshold."},
				{Name: "timeout", Type: registry.Duration, Unit: "ms", Max: "300s", Required: true, Doc: "When a request gives up."},
				{Name: "steps", Type: registry.List, MinItems: 1, Doc: "The boxes a request goes through.", Fields: registry.StepFields()},
				{Name: "requires", Type: registry.Identifier, Doc: "The journey it requires."},
			}},
		}},
		{Name: "asymmetric_stock", Impl: standInModel{registry.TraitSatisfaction}, Params: registry.Spec{
			{Name: "initial", Type: registry.Decimal, Min: "0", Max: "1", Default: "0.8", Doc: "Satisfaction at the start."},
			{Name: "adequacy", Type: registry.Decimal, Min: "0", Max: "1", Default: "0.85", Doc: "The Apdex customers accept."},
			{Name: "fall_time", Type: registry.Duration, Unit: "s", Min: "1m", Max: "30d", Default: "2h", Doc: "How fast satisfaction falls."},
			{Name: "rise_time", Type: registry.Duration, Unit: "s", Min: "1m", Max: "90d", Default: "7d", Doc: "How fast satisfaction rises."},
		}},
		{Name: "peak_end", Impl: standInModel{registry.TraitSatisfaction}, Params: registry.Spec{
			{Name: "initial", Type: registry.Decimal, Min: "0", Max: "1", Default: "0.8", Doc: "Satisfaction at the start."},
			{Name: "worst_weight", Type: registry.Decimal, Min: "0", Max: "0.9", Default: "0.3", Doc: "The worst episode's weight."},
		}},
		{Name: "linear_hazard", Impl: standInModel{registry.TraitChurn}, Params: registry.Spec{
			{Name: "threshold", Type: registry.Decimal, Min: "0", Max: "1", Default: "0.5", Doc: "Satisfaction below which customers leave faster."},
			{Name: "base_per_month", Type: registry.Decimal, Min: "0", Max: "1", Default: "0.02", Doc: "Churn for other reasons."},
			{Name: "dissatisfied_per_active_day", Type: registry.Decimal, Min: "0", Max: "1", Default: "0.01", Doc: "Churn per dissatisfied day."},
		}},
		{Name: "steady_rate", Impl: standInModel{registry.TraitAcquisition}, Params: registry.Spec{
			{Name: "per_month", Type: registry.Decimal, Min: "0", Max: "100000", Default: "0", Doc: "New customers per month."},
			{Name: "threshold", Type: registry.Decimal, Min: "0", Max: "1", Default: "0.7", Doc: "Satisfaction below which word of mouth stops."},
			{Name: "independent_share", Type: registry.Decimal, Min: "0", Max: "1", Default: "0.5", Doc: "The share won whatever the service."},
			{Name: "market_size", Type: registry.Integer, Min: "0", Max: "100000000", Default: "100000", Doc: "Customers there are to win."},
		}},
		{Name: "monthly_calendar", Impl: standInModel{registry.TraitBilling}, Params: registry.NoParams},
		{Name: "delayed_signals", Impl: standInModel{registry.TraitSignals}, Params: registry.Spec{
			{Name: "ticket_delay", Type: registry.Duration, Unit: "s", Min: "1m", Max: "24h", Default: "30m", Doc: "The tickets' delay."},
			{Name: "social_delay", Type: registry.Duration, Unit: "s", Min: "1m", Max: "6h", Default: "5m", Doc: "The mentions' delay."},
			{Name: "tickets_per_hour", Type: registry.Decimal, Min: "0", Max: "10", Default: "0.5", Doc: "Tickets per customer per bad hour."},
			{Name: "mentions_per_hour", Type: registry.Decimal, Min: "0", Max: "10", Default: "0.1", Doc: "Mentions per customer per bad hour."},
			{Name: "baseline_mentions_per_hour", Type: registry.Decimal, Min: "0", Max: "1", Default: "0.002", Doc: "Mentions per customer per hour."},
			{Name: "refund_share", Type: registry.Decimal, Min: "0", Max: "1", Default: "0.5", Doc: "The leavers asking for a refund."},
		}},
		{Name: "logistic_renewal", Impl: standInModel{registry.TraitRenewal}, Params: registry.Spec{
			{Name: "threshold", Type: registry.Decimal, Min: "0.05", Max: "0.95", Default: "0.7", Doc: "The renewal's threshold."},
			{Name: "renew_base", Type: registry.Decimal, Min: "0", Max: "1", Default: "0.95", Doc: "The chance of renewing after perfect service."},
		}},
	}
	for _, m := range models {
		m.Doc = doc("The " + m.Name + " model.")
		must(s.TraitModels.Register(m))
	}

	words := map[string]string{"restart": "Restart", "resize": "Resize", "accept_offer": "Accept offer:", "decline_offer": "Decline offer:"}
	for _, name := range []string{"restart", "resize"} {
		must(s.Actions.Register(registry.Entry[registry.Action]{Name: name, Params: registry.NoParams, Impl: standIn{},
			Words: registry.Words{Default: words[name]}, Doc: doc("The " + name + " action.")}))
	}
	for _, name := range []string{"accept_offer", "decline_offer"} {
		must(s.Actions.Register(registry.Entry[registry.Action]{Name: name, Params: registry.NoParams, Impl: standInAnswer{},
			Words: registry.Words{Default: words[name]}, Doc: doc("The " + name + " action.")}))
	}
	must(s.EventKinds.Register(registry.Entry[registry.EventKind]{
		Name: "opportunity", Impl: standInOffer{}, Doc: doc("An offer."), Params: registry.Spec{
			{Name: "category", Type: registry.Text, Doc: "business or tech."},
			{Name: "title", Type: registry.Text, Required: true, Doc: "The title."},
			{Name: "offer", Type: registry.Text, Doc: "The terms."},
			{Name: "answer_within", Type: registry.Duration, Unit: "s", Min: "1h", Max: "30d", Required: true, Doc: "The time to answer."},
			{Name: "effects", Type: registry.EffectList, MinItems: 1, MaxItems: 16, Required: true, Doc: "What accepting does."},
		},
	}))
	for _, e := range standInEffects() {
		e.Impl, e.Doc = standInEffect{}, doc("The "+e.Name+" effect.")
		must(s.Effects.Register(e))
	}
	must(s.EventKinds.Register(registry.Entry[registry.EventKind]{
		Name: "crash",
		Params: registry.Spec{
			{Name: "recovery", Type: registry.Enum, Values: []string{"auto", "manual"}, Required: true, Doc: "How the box comes back."},
			{Name: "recover_after", Type: registry.Duration, Unit: "s", Min: "1m", Max: "7d", Doc: "With auto: when it comes back."},
		},
		Impl: standIn{},
		Doc:  doc("The box stops."),
	}))
	must(s.EventKinds.Register(registry.Entry[registry.EventKind]{
		Name: "segment_standin", Params: registry.NoParams,
		Impl: standInEvent{target: registry.TargetSegment, expects: []string{"felt"}}, Doc: doc("Acts on a segment."),
	}))
	must(s.EventKinds.Register(registry.Entry[registry.EventKind]{
		Name: "marketing_push", Impl: standInPush{}, Doc: doc("Prospects who try the service."), Params: registry.Spec{
			{Name: "prospects", Type: registry.Integer, Min: "1", Max: "100000", Required: true, Doc: "How many."},
			{Name: "duration", Type: registry.Duration, Unit: "s", Min: "10m", Max: "30d", Required: true, Doc: "Over how long."},
			{Name: "visit_length", Type: registry.Duration, Unit: "s", Min: "1m", Max: "4h", Default: "10m", Doc: "Each visit."},
			{Name: "conversion", Type: registry.Decimal, Min: "0", Max: "1", Default: "0.1", Doc: "The share who sign up."},
			{Name: "min_apdex", Type: registry.Decimal, Min: "0", Max: "0.95", Default: "0.5", Doc: "Nobody signs up at or below it."},
			{Name: "announce", Type: registry.Enum, Values: []string{"none", "at_start", "ahead"}, Default: "none", Doc: "The notice."},
			{Name: "ahead", Type: registry.Duration, Unit: "s", Min: "1h", Max: "30d", Doc: "With ahead: how long before."},
		},
	}))
	must(s.EventKinds.Register(registry.Entry[registry.EventKind]{
		Name: "part_failure", Params: registry.NoParams,
		Impl: standInEvent{target: registry.TargetPart, expects: []string{"felt", "unnoticed"}}, Doc: doc("A part fails."),
	}))
	must(s.EventKinds.Register(registry.Entry[registry.EventKind]{
		Name: "catalogue_change", Params: registry.Spec{
			{Name: "model", Type: registry.Text, Required: true, Doc: "The model."},
			{Name: "price", Type: registry.Money, Min: "0", Doc: "Its price."},
			{Name: "lead_time", Type: registry.Duration, Unit: "s", Min: "0s", Max: "365d", Doc: "Its lead time."},
			{Name: "shop", Type: registry.Enum, Values: []string{"shown", "more", "hidden"}, Doc: "Its mark."},
			{Name: "reason", Type: registry.Text, Doc: "Its reason."},
		},
		Impl: standInEvent{target: registry.TargetNone, expects: []string{"unnoticed"}}, Doc: doc("The shop changes."),
	}))
	must(s.EventKinds.Register(registry.Entry[registry.EventKind]{
		Name: "power_cut", Params: registry.Spec{
			{Name: "duration", Type: registry.DurationOrRange, Unit: "s", Min: "1m", Max: "7d", Required: true, Doc: "How long."},
		},
		Impl: standInEvent{target: registry.TargetSite, expects: []string{"felt", "unnoticed"}}, Doc: doc("A site's power goes out."),
	}))
	must(s.EventKinds.Register(registry.Entry[registry.EventKind]{
		Name: "none_standin", Params: registry.NoParams,
		Impl: standInEvent{target: registry.TargetNone, expects: []string{"offered"}}, Doc: doc("Acts on nothing."),
	}))
	for _, name := range []string{TimingAt, TimingWindow} {
		must(s.EventTimings.Register(registry.Entry[registry.EventTiming]{Name: name, Params: registry.NoParams, Impl: standIn{}, Doc: doc("The " + name + " timing.")}))
	}
	must(s.EventTimings.Register(registry.Entry[registry.EventTiming]{Name: TimingBackground, Impl: standIn{}, Doc: doc("Occurrences at random."), Params: registry.Spec{
		{Name: "mean_interval", Type: registry.Duration, Unit: "s", Min: "1h", Max: "365d", Required: true, Doc: "The mean gap."},
		{Name: "from", Type: registry.Instant, Doc: "After."},
		{Name: "to", Type: registry.Instant, Doc: "Before."},
		{Name: "max", Type: registry.Integer, Min: "1", Max: "1000", Default: "100", Doc: "The most."},
	}}))
	must(s.EventTimings.Register(registry.Entry[registry.EventTiming]{Name: TimingWhen, Impl: standIn{}, Doc: doc("Once a condition holds."), Params: registry.Spec{
		{Name: "observable", Type: registry.Text, Required: true, Doc: "The observable."},
		{Name: "op", Type: registry.Enum, Values: []string{"<", "<=", ">", ">="}, Required: true, Doc: "The comparison."},
		{Name: "value", Type: registry.Decimal, Required: true, Doc: "The value."},
		{Name: "for", Type: registry.Duration, Unit: "s", Min: "1m", Max: "30d", Default: "1m", Doc: "How long."},
	}}))
	must(s.Objectives.Register(registry.Entry[registry.Objective]{Name: "survive", Params: registry.NoParams,
		Impl: standInObjective{registry.ObjectiveModes{Default: registry.ModeWholeGame}}, Doc: doc("Do not go bankrupt.")}))
	must(s.Objectives.Register(registry.Entry[registry.Objective]{Name: "customer_count",
		Impl: standInObjective{registry.ObjectiveModes{OnOrDuring: true, Default: registry.ModeOn}}, Doc: doc("Keep enough customers."), Params: registry.Spec{
			{Name: "at_least", Type: registry.Integer, Min: "0", Max: "100000000", Required: true, Doc: "The customers to have."},
			{Name: "segment", Type: registry.Identifier, Doc: "The segment; all by default."},
		}}))
	must(s.Objectives.Register(registry.Entry[registry.Objective]{Name: "account_renews",
		Impl: standInObjective{registry.ObjectiveModes{Default: registry.ModeRenewal}}, Doc: doc("Keep an account."), Params: registry.Spec{
			{Name: "segment", Type: registry.Identifier, Required: true, Doc: "The contract segment."},
			{Name: "account", Type: registry.Identifier, Required: true, Doc: "The account."},
		}}))
	must(s.Objectives.Register(registry.Entry[registry.Objective]{Name: "push_prospects_lost_at_most",
		Impl: standInObjective{registry.ObjectiveModes{Default: registry.ModePush}}, Doc: doc("Lose few of a push's prospects."), Params: registry.Spec{
			{Name: "push", Type: registry.Identifier, Required: true, Doc: "The marketing push."},
			{Name: "at_most", Type: registry.Integer, Min: "0", Max: "1000000", Required: true, Doc: "The most prospects not won."},
		}}))
	must(s.Objectives.Register(registry.Entry[registry.Objective]{Name: "keep_cash_above",
		Impl: standInObjective{registry.ObjectiveModes{OnOrDuring: true, Default: registry.ModeDuring}}, Doc: doc("Never let cash fall below an amount."), Params: registry.Spec{
			{Name: "amount", Type: registry.Money, Min: "-1000000000", Max: "1000000000", Required: true, Doc: "The floor."},
		}}))
	must(s.Sensors.Register(registry.Entry[registry.Sensor]{Name: "host_metrics_basic", Params: registry.NoParams, Impl: standIn{}, Doc: doc("Basic host metrics.")}))
	// The hardware kinds are data, with no behaviour to stand in for: the
	// content's own, so that the catalogue under hardware/ checks; the
	// hardware sensors too, which a site's sensors are checked against.
	real := registry.NewSet()
	must(content.Register(real))
	for _, e := range real.PartKinds.Entries() {
		must(s.PartKinds.Register(e))
	}
	for _, e := range real.SiteKinds.Entries() {
		must(s.SiteKinds.Register(e))
	}
	for _, e := range real.ArrayLevels.Entries() {
		must(s.ArrayLevels.Register(e))
	}
	// The workload drivers are read by the checks for their parameters.
	for _, e := range real.WorkloadDrivers.Entries() {
		must(s.WorkloadDrivers.Register(e))
	}
	for _, e := range real.Sensors.Entries() {
		if _, ok := e.Impl.(registry.HardwareSensor); ok {
			must(s.Sensors.Register(e))
		}
	}
	if err := s.CheckComplete(); err != nil {
		t.Fatalf("the stand-ins are incomplete: %v", err)
	}
	return s
}

// standInEffects are the offer effects' stand-ins, their parameters those
// of MS v0.3 §8.1 the stage 3 checks read.
func standInEffects() []registry.Entry[registry.Effect] {
	segment := registry.Param{Name: "segment", Type: registry.Identifier, Required: true, Doc: "The segment."}
	identifiers := func(name, doc string) registry.Param {
		return registry.Param{Name: name, Type: registry.List, MinItems: 1, MaxItems: 16, Elem: &registry.Param{Type: registry.Identifier}, Required: true, Doc: doc}
	}
	return []registry.Entry[registry.Effect]{
		{Name: "cash", Params: registry.Spec{
			{Name: "amount", Type: registry.Money, Min: "-1000000000.00", Max: "1000000000.00", Required: true, Doc: "Received or paid."},
		}},
		{Name: "add_expense", Params: registry.Spec{
			{Name: "expense", Type: registry.Record, Required: true, Doc: "The expense line.", Fields: registry.Spec{
				{Name: "id", Type: registry.Identifier, Required: true, Doc: "The line's id."},
				{Name: "label", Type: registry.Text, Required: true, Doc: "The line's label."},
				{Name: "amount", Type: registry.Money, Min: "-1000000000", Max: "1000000000", Required: true, Doc: "Monthly."},
				{Name: "due", Type: registry.Enum, Values: []string{"first_of_month", "last_working_day"}, Default: "first_of_month", Doc: "When."},
			}},
		}},
		{Name: "activate_segment", Params: registry.Spec{segment}},
		{Name: "add_account", Params: registry.Spec{
			segment,
			{Name: "account", Type: registry.Record, Required: true, Doc: "The account, without started.", Fields: registry.Spec{
				{Name: "id", Type: registry.Identifier, Required: true, Doc: "The account's id."},
				{Name: "label", Type: registry.Text, Required: true, Doc: "The customer's name."},
				{Name: "users", Type: registry.Integer, Min: "1", Max: "100000", Required: true, Doc: "Its users."},
				{Name: "contract_value", Type: registry.Money, Min: "0", Max: "10000000", Required: true, Doc: "Per year."},
				{Name: "term_months", Type: registry.Integer, Min: "1", Max: "36", Required: true, Doc: "The term."},
				{Name: "invoicing", Type: registry.Enum, Values: []string{"annual", "quarterly", "monthly"}, Required: true, Doc: "How often."},
				{Name: "payment_terms_days", Type: registry.Integer, Min: "0", Max: "120", Default: "30", Doc: "Days to pay."},
			}},
		}},
		{Name: "add_objective", Params: registry.Spec{
			{Name: "objective", Type: registry.ObjectiveDef, Required: true, Doc: "The objective."},
		}},
		{Name: "unlock_actions", Params: registry.Spec{identifiers("actions", "The action kinds.")}},
		{Name: "unlock_sizes", Params: registry.Spec{
			{Name: "box", Type: registry.Identifier, Required: true, Doc: "The box."},
			identifiers("sizes", "The sizes."),
		}},
		{Name: "unlock_models", Params: registry.Spec{
			{Name: "models", Type: registry.List, MinItems: 1, MaxItems: 16, Elem: &registry.Param{Type: registry.Text}, Required: true, Doc: "The models."},
		}},
		{Name: "start_push", Params: registry.Spec{
			segment,
			{Name: "delay", Type: registry.Duration, Unit: "s", Min: "0s", Max: "30d", Default: "0s", Doc: "From the acceptance."},
			{Name: "prospects", Type: registry.Integer, Min: "1", Max: "100000", Required: true, Doc: "How many."},
			{Name: "duration", Type: registry.Duration, Unit: "s", Min: "10m", Max: "30d", Required: true, Doc: "Over how long."},
			{Name: "visit_length", Type: registry.Duration, Unit: "s", Min: "1m", Max: "4h", Default: "10m", Doc: "Each visit."},
			{Name: "conversion", Type: registry.Decimal, Min: "0", Max: "1", Default: "0.1", Doc: "The share who sign up."},
			{Name: "min_apdex", Type: registry.Decimal, Min: "0", Max: "0.95", Default: "0.5", Doc: "Nobody signs up at or below it."},
		}},
	}
}
