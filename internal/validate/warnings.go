package validate

// @spec-link [[module_validate]]
// @spec-link [[rule_validator_events_fire_by_timing]]
// @spec-link [[rule_objective_push_prospects_lost_at_most]]
// @spec-link [[rule_validator_hardware_warnings]]
// @spec-link [[rule_validator_more_boxes_warnings]]
// @spec-link [[rule_validator_durability_warnings]]

import (
	"fmt"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// The warning codes (MS §12.3). Warnings do not fail validation: the game
// master decides.
const (
	WarnIdleRunWon          = "idle_run_won"
	WarnObjectiveMetAtStart = "objective_met_at_start"
	WarnResizePointless     = "resize_pointless"
	WarnHealthyApdex        = "healthy_apdex_below_adequacy"
	WarnHealthySettles      = "healthy_settles_below_churn_threshold"
	WarnApdexT              = "apdex_t_below_five_response_times"
	WarnRunway              = "runway_longer_than_game"
	WarnFeltAfterBilling    = "felt_event_after_last_billing"
	// v0.3's (MS v0.3 §7.1, §12).
	WarnPeakEndSimplest     = "peak_end_with_simplest_models"
	WarnConditionalNotFired = "conditional_event_not_fired"
	WarnFeltUnheard         = "felt_event_unheard"
	WarnAccountNotRenewed   = "account_not_renewed_in_healthy_run"
	WarnPushConvertsNobody  = "push_converts_nobody"
	WarnSegmentNeverActive  = "segment_never_active"
	WarnOfferAcceptLost     = "offer_accept_run_lost"
	// v0.4's (MS §15.1, the player character's audit row A7).
	WarnCustomerCountAboveStart = "customer_count_above_start"
	WarnPushObjectiveIdleMet    = "push_objective_met_in_idle_run"
	// v0.4's hardware warnings (MS v0.4 §14), hardware.go's checks.
	WarnUnrepairable   = "hw_unrepairable"    // a part fails in the idle run and no route replaces it
	WarnPricedSize     = "hw_priced_size"     // a site box's size has a price, never charged
	WarnPastRetirement = "hw_past_retirement" // a part past its expected retirement at the start
	WarnHiddenModel    = "hw_hidden_model"    // a hidden model nothing unlocks
	WarnCutsWithoutUPS = "hw_cuts_no_ups"     // background power cuts on a site with no UPS
)

// warningCodes are every warning code, in the order Warnings gives them.
var warningCodes = []string{
	WarnIdleRunWon, WarnObjectiveMetAtStart, WarnResizePointless, WarnHealthyApdex,
	WarnHealthySettles, WarnApdexT, WarnRunway, WarnFeltAfterBilling, WarnPeakEndSimplest, WarnConditionalNotFired,
	WarnFeltUnheard, WarnAccountNotRenewed, WarnPushConvertsNobody, WarnSegmentNeverActive, WarnOfferAcceptLost,
	WarnCustomerCountAboveStart, WarnPushObjectiveIdleMet,
	WarnUnrepairable, WarnPricedSize, WarnPastRetirement, WarnHiddenModel, WarnCutsWithoutUPS,
	WarnCircular, WarnUnusedBox, WarnUnusedLine, WarnHeavyHitter,
	WarnNoPolicy, WarnTierUnmet, WarnEstimateOverFree, WarnCarryToNotSite,
}

// The objective kind and the offer effects the customer-count warning reads.
const (
	kindCustomerCount     = "customer_count"
	paramAtLeast          = "at_least"
	paramSegment          = "segment"
	effectActivateSegment = "activate_segment"
	effectAddAccount      = "add_account"
	effectStartPush       = "start_push"
)

const (
	// daysPerMonth is the mean Gregorian month, the runway's month.
	daysPerMonth = 30.436875
	// resizeCPU is the server cpu, in percent, a resize is worth above.
	resizeCPU    = 50
	actionResize = "resize"
)

// Warning is something a valid scenario does that is probably a mistake.
type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// RunwayMonths is the runway at zero customers: the starting cash divided
// by what the start charges each month, the costs block's monthly total
// (each cloud box's hosting at its starting size, the recurring expenses
// and the service fees; a site box's size price is never charged), in
// months; false when that is not above zero.
// @spec-link [[rule_validator_report_contents]]
func (o *Outcome) RunwayMonths() (float64, bool) {
	s := o.Scenario
	var costs money.Amount
	if o.Idle != nil {
		costs = o.Idle.StartFees
	}
	for _, b := range s.Architecture.Boxes {
		if b.Site != "" {
			continue
		}
		for _, z := range s.Catalogue.Sizes {
			if z.ID == b.Size {
				costs += z.PricePerMonth
				break
			}
		}
	}
	for _, e := range s.Economy.RecurringExpenses {
		costs += e.Amount
	}
	if costs <= 0 {
		return 0, false
	}
	return float64(s.Economy.StartingCash) / float64(costs), true
}

// Warnings are a valid outcome's warnings, in the order of MS §12.3; none
// for an invalid one.
// @spec-link [[rule_validator_warnings]]
func (o *Outcome) Warnings() []Warning {
	ws := []Warning{}
	if !o.Valid() {
		return ws
	}
	s, idle, healthy := o.Scenario, o.Idle, o.Healthy
	add := func(code, format string, args ...any) {
		ws = append(ws, Warning{Code: code, Message: fmt.Sprintf(format, args...)})
	}
	if idle.Result.Outcome == sim.OutcomeWon {
		add(WarnIdleRunWon, "the idle run is won: the scenario may need no player action")
	}
	if idle.ObjectiveMetAtStart {
		add(WarnObjectiveMetAtStart, "an objective is met at the first tick of the idle run: it asks nothing of the player")
	}
	if slices.Contains(s.Availability.Actions, actionResize) && idle.ServerCPUMax <= resizeCPU {
		if idle.ServerCPUMax < 0 {
			add(WarnResizePointless, "resize is available, and the server's cpu reads no data in the idle run")
		} else {
			add(WarnResizePointless, "resize is available, and the server's cpu never goes above %d%% in the idle run (at most %d%%): resize is pointless", resizeCPU, idle.ServerCPUMax)
		}
	}
	for k, f := range o.Facts {
		sg := healthy.Segments[k]
		if sg.ActiveMinutes > 0 && sg.LowestActiveApdex < f.Adequacy {
			add(WarnHealthyApdex, "the healthy run has an active minute whose Apdex, %s, is below %s's adequacy, %s: customers suffer with no incident at all",
				measure(sg.LowestActiveApdex, fractionOfOne), f.ID, measure(f.Adequacy, fractionOfOne))
		}
		// The settle level of the remembered satisfaction, which is the
		// stock for v0.1's models (MS v0.3 §12).
		switch settle := healthy.RememberedSettleLevel(k); {
		case !f.Active:
		case settle < f.ChurnThreshold:
			add(WarnHealthySettles, "%s's satisfaction settles at %s in the healthy run, below its churn threshold, %s: customers leave with no incident at all",
				f.ID, measure(settle, fractionOfOne), measure(f.ChurnThreshold, fractionOfOne))
		case settle < f.RenewalThreshold:
			add(WarnHealthySettles, "%s's remembered satisfaction settles at %s in the healthy run, below its renewal threshold, %s: accounts leave unhappy with no incident at all",
				f.ID, measure(settle, fractionOfOne), measure(f.RenewalThreshold, fractionOfOne))
		}
		if sg.Traffic && f.ApdexT.Seconds() < 5*sg.MeanResponseTime {
			add(WarnApdexT, "%s's apdex_t, %s, is less than five times the healthy run's mean response time, %s s: a healthy service already loses score",
				f.ID, f.ApdexT, measure(sg.MeanResponseTime, inSeconds))
		}
	}
	game := s.End.Sub(s.Start).Hours() / 24 / daysPerMonth
	if runway, ok := o.RunwayMonths(); !ok {
		add(WarnRunway, "nothing costs money at the start: bankruptcy cannot happen")
	} else if runway > game {
		add(WarnRunway, "the runway at zero customers, %s months, is longer than the game, %s months: bankruptcy cannot happen",
			measure(runway, inMonths), measure(game, inMonths))
	}
	last := lastBilling(s.Start, s.End)
	for i, e := range s.Events {
		r := o.Events[i]
		tick := idle.Events[i].Tick
		if r.Measured != Felt || (last > 0 && tick < last) {
			continue
		}
		if last > 0 {
			add(WarnFeltAfterBilling, "the felt %s %s fires at %s, after the game's last billing day, %s: the customers it costs cost no cash within the game",
				e.Kind, e.ID, When(s, o.Facts, tick), When(s, o.Facts, last))
		} else {
			add(WarnFeltAfterBilling, "the felt %s %s fires at %s, and the game has no billing day: the customers it costs cost no cash within the game",
				e.Kind, e.ID, When(s, o.Facts, tick))
		}
	}
	for _, g := range s.Customers.Segments {
		if peakEndWithSimplest(g) {
			add(WarnPeakEndSimplest, "%s's satisfaction model is peak_end, and its churn and acquisition models are linear_hazard and steady_rate, which read the satisfaction stock: its memories change nothing but its signals",
				g.ID)
		}
	}
	for i, e := range s.Events {
		if e.Timing.Kind == scenario.TimingWhen && idle.Events[i].Outcome == sim.EventNotFired {
			add(WarnConditionalNotFired, "the conditional %s %s does not fire in the idle run: check it on the author path, in the line of play it is meant for",
				e.Kind, e.ID)
		}
	}
	if hasDelayedSignals(s) {
		for i, e := range s.Events {
			if r := o.Events[i]; r.Measured == Felt && !r.Heard && e.Expect != expectOffered {
				add(WarnFeltUnheard, "the felt %s %s raises no support ticket and no social mention in the idle run: the player hears nothing of it",
					e.Kind, e.ID)
			}
		}
	}
	warned := map[string]bool{}
	for _, d := range healthy.Renewals {
		if key := d.Segment + "/" + d.Account; !d.Renewed && !warned[key] {
			warned[key] = true
			add(WarnAccountNotRenewed, "the account %s of %s does not renew at %s in the healthy run, with no incident at all (drawn %s against a probability of %s)",
				d.Account, d.Segment, When(s, o.Facts, d.Tick), measure(d.Drawn, fractionOfOne), measure(d.Probability, fractionOfOne))
		}
	}
	for i, e := range s.Events {
		if o.pushes[i] && idle.Events[i].Outcome != sim.EventNotFired && idle.PushWon[i] == 0 {
			add(WarnPushConvertsNobody, "the marketing push %s converts nobody in the idle run: every prospect turns away", e.ID)
		}
	}
	for k, f := range o.Facts {
		if f.Active || slices.ContainsFunc(o.Events, func(r EventResult) bool { return r.Accept != nil && r.Accept.ActiveEver[k] }) {
			continue
		}
		add(WarnSegmentNeverActive, "the segment %s is declared active: false, and no offer's accept run activates it: it is never active during the game", f.ID)
	}
	for i, e := range s.Events {
		if a := o.Events[i].Accept; a != nil && a.Result.Outcome == sim.OutcomeLost && idle.Result.Outcome != sim.OutcomeLost {
			add(WarnOfferAcceptLost, "accepting the offer %s loses the game (%s at %s), and the idle run does not: the offer is a trap",
				e.ID, a.Result.Reason, When(s, o.Facts, a.End))
		}
	}
	countAboveStart(s, func(where string, n, start int64) {
		add(WarnCustomerCountAboveStart, "%s asks at least %d customers, above the %d at the start, and no offer in the scenario adds customers there: growth the player has no lever for",
			where, n, start)
	})
	for _, r := range idle.Result.Objectives {
		if r.Index < len(s.Objectives) && s.Objectives[r.Index].Mode.Mode == registry.ModePush && r.Status == sim.ObjectiveMet {
			add(WarnPushObjectiveIdleMet, "the objective %d, over the marketing push %s, is met in the idle run: it asks nothing of the player",
				r.Index, s.Objectives[r.Index].Params["push"].Text)
		}
	}
	o.hardwareWarnings(add)
	topologyWarnings(s, add)
	heavyHitterWarnings(o.loads(), healthy.Loads, s, add)
	durabilityWarnings(s, o.policies, add)
	return ws
}

// countAboveStart calls f for each customer_count, the scenario's and those
// its offers add, whose at_least is above its segment's customers at the
// start (every segment's, without a segment) when no offer in the scenario
// can add customers to that segment: f gets where the objective is, its
// at_least and the start.
// @spec-link [[rule_validator_warns_customer_count_above_start]]
func countAboveStart(s *scenario.Scenario, f func(where string, n, start int64)) {
	check := func(where string, params registry.Block) {
		seg := params[paramSegment].Text
		n, start := params[paramAtLeast].Int, s.StartingCustomers(seg)
		if n > start && !offerAddsCustomers(s, seg) {
			if seg != "" {
				where += " in " + seg
			}
			f(where, n, start)
		}
	}
	for i, ob := range s.Objectives {
		if ob.Kind == kindCustomerCount {
			check(fmt.Sprintf("the customer_count objective %d", i), ob.Params)
		}
	}
	s.OfferEffects(func(i, _ int, ev registry.EffectValue) {
		if v, ok := ev.Params["objective"]; ok && v.Objective != nil && v.Objective.Kind == kindCustomerCount {
			check(fmt.Sprintf("the customer_count the offer %s adds", s.Events[i].ID), v.Objective.Params)
		}
	})
}

// offerAddsCustomers reports whether an offer in the scenario can add
// customers to the segment (to any segment, for an empty id): it activates
// it, adds an account to it or starts a push on it.
// @spec-link [[rule_validator_warns_customer_count_above_start]]
func offerAddsCustomers(s *scenario.Scenario, segment string) bool {
	adds := false
	s.OfferEffects(func(_, _ int, ev registry.EffectValue) {
		switch ev.Kind {
		case effectActivateSegment, effectAddAccount, effectStartPush:
			if segment == "" || ev.Params[paramSegment].Text == segment {
				adds = true
			}
		}
	})
	return adds
}

// hasDelayedSignals reports whether some segment raises delayed signals.
// @spec-link [[rule_validator_customer_warnings]]
func hasDelayedSignals(s *scenario.Scenario) bool {
	for _, g := range s.Customers.Segments {
		for _, t := range g.Traits {
			if t.Trait == registry.TraitSignals && t.Model == customers.ModelDelayedSignals {
				return true
			}
		}
	}
	return false
}

// peakEndWithSimplest reports whether a segment's satisfaction model is
// peak_end and its churn and acquisition models are only v0.1's, which read
// the stock S, not the remembered satisfaction R (MS v0.3 §7.1).
// @spec-link [[rule_validator_customer_warnings]]
func peakEndWithSimplest(g scenario.Segment) bool {
	peakEnd, simplest := false, true
	for _, t := range g.Traits {
		switch t.Trait {
		case registry.TraitSatisfaction:
			peakEnd = t.Model == customers.ModelPeakEnd
		case registry.TraitChurn:
			simplest = simplest && t.Model == customers.ModelLinearHazard
		case registry.TraitAcquisition:
			simplest = simplest && t.Model == customers.ModelSteadyRate
		case registry.TraitRenewal:
			simplest = false // a renewal reads R
		}
	}
	return peakEnd && simplest
}

// lastBilling is the tick of the game's last billing, on the last 1st of a
// month, 00:00 UTC, after the start and before the end; 0 when there is
// none (a game starting on a 1st is not billed at its first tick).
func lastBilling(start, end time.Time) int64 {
	y, m, _ := end.Add(-time.Second).Date()
	first := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
	if !first.After(start) {
		return 0
	}
	return int64(first.Sub(start) / time.Second)
}
