package validate

// @spec-link [[rule_validator_warnings]]
// @spec-link [[module_validate]]
// @spec-link [[rule_validator_customer_warnings]]
// @spec-link [[rule_validator_events_fire_by_timing]]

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
)

// warningCodes are every warning code, in the order Warnings gives them.
var warningCodes = []string{
	WarnIdleRunWon, WarnObjectiveMetAtStart, WarnResizePointless, WarnHealthyApdex,
	WarnHealthySettles, WarnApdexT, WarnRunway, WarnFeltAfterBilling, WarnPeakEndSimplest, WarnConditionalNotFired,
	WarnFeltUnheard, WarnAccountNotRenewed, WarnPushConvertsNobody, WarnSegmentNeverActive, WarnOfferAcceptLost,
}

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
// by the monthly costs at the start (each box's monthly price at its
// starting size, plus the recurring expenses), in months; false when those
// costs are not above zero.
func (o *Outcome) RunwayMonths() (float64, bool) {
	s := o.Scenario
	var costs money.Amount
	for _, b := range s.Architecture.Boxes {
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
	return ws
}

// hasDelayedSignals reports whether some segment raises delayed signals.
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
