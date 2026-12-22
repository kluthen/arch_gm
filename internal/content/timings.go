package content

// @spec-link [[specification_conditional_event_state]]

import (
	"math"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// seconds is the tick of instant t: the whole seconds from start to it.
func seconds(start, t time.Time) int64 {
	return int64(t.Sub(start) / time.Second)
}

// atTiming is the event timing `at` (MS §11.4): a fixed instant.
type atTiming struct{}

// Ticks is the instant's tick; it never draws.
// @spec-link [[rule_event_timing_fixed_or_windowed]]
// @spec-link [[api_registry_entry_interfaces]]
func (atTiming) Ticks(in registry.TimingInput) []int64 { return []int64{seconds(in.Start, in.At)} }

// windowTiming is the event timing `window` (MS §11.4): a tick drawn once,
// at load, uniformly over the window's whole seconds, both ends included,
// from the event's own stream.
type windowTiming struct{}

// Ticks draws the event's tick in [from, to] from its stream event:<id>.
// @spec-link [[rule_event_timing_fixed_or_windowed]]
// @spec-link [[rule_seeded_random_streams]]
// @spec-link [[api_registry_entry_interfaces]]
func (windowTiming) Ticks(in registry.TimingInput) []int64 {
	s := in.NewStream("event:" + in.ID)
	return []int64{s.Between(seconds(in.Start, in.From), seconds(in.Start, in.To))}
}

// The background timing's parameters (MS v0.3 §8.3).
const (
	paramMeanInterval = "mean_interval"
	paramFrom         = "from"
	paramTo           = "to"
	paramMax          = "max"
)

// backgroundTiming is the event timing `background` (MS v0.3 §8.3): a
// Poisson process drawn at load from the event's stream background:<id>
// (specification_background_occurrences).
type backgroundTiming struct{}

// Ticks draws the occurrences: from from (the game's start by default),
// each gap floor(-mean_interval · ln(1 - u)) seconds and at least 1, u
// uniform in [0, 1); drawing stops at the first instant at or after to (the
// game's end by default), which is not an occurrence, or at max
// occurrences.
// @spec-link [[rule_seeded_random_streams]]
// @spec-link [[api_registry_entry_interfaces]]
// @spec-link [[rule_background_timing]]
// @spec-link [[specification_background_occurrences]]
func (backgroundTiming) Ticks(in registry.TimingInput) []int64 {
	mean := float64(value(in.Params, paramMeanInterval, registry.Duration).Duration / time.Second)
	limit := value(in.Params, paramMax, registry.Integer).Int
	from, to := int64(0), seconds(in.Start, in.End)
	if v, ok := in.Params[paramFrom]; ok {
		from = seconds(in.Start, v.Instant)
	}
	if v, ok := in.Params[paramTo]; ok {
		to = seconds(in.Start, v.Instant)
	}
	s := in.NewStream("background:" + in.ID)
	var ticks []int64
	for t := from; int64(len(ticks)) < limit; {
		gap := int64(math.Floor(-mean * math.Log(1-s.Float64())))
		t += max(gap, 1)
		if t >= to {
			break
		}
		ticks = append(ticks, t)
	}
	return ticks
}

// whenTiming is the event timing `when` (MS v0.3 §8.3): the event fires
// once a condition on an omniscient observable has held, which the game
// decides minute by minute, so nothing is fixed at load
// (specification_conditional_event_state).
type whenTiming struct{}

// Ticks is empty: a conditional event's tick is set during the game.
// @spec-link [[api_registry_entry_interfaces]]
// @spec-link [[rule_conditional_timing]]
func (whenTiming) Ticks(registry.TimingInput) []int64 { return nil }

// The conditional timing's parameters (MS v0.3 §8.3).
const (
	paramObservable = "observable"
	paramOp         = "op"
	paramValue      = "value"
	paramFor        = "for"
)

func timingEntries() []registry.Entry[registry.EventTiming] {
	return []registry.Entry[registry.EventTiming]{
		{
			Name: "at", Params: registry.NoParams, Impl: atTiming{},
			Doc: registry.Doc{
				Summary:       "The event happens at a fixed instant: timing: {at: <instant>}.",
				Teaches:       "When a failure happens decides whether it is felt: the same crash at 3 a.m. and at 10 a.m. teaches two lessons.",
				WhenToUse:     "When the lesson needs the event at a precise moment, such as at night when nobody uses the service.",
				TypicalValues: "An instant inside the game, in UTC to the second, such as \"2027-01-12T02:00:00Z\".",
				PlayerSees:    "Nothing of the timing: only the event's consequences.",
			},
		},
		{
			Name: "window", Params: registry.NoParams, Impl: windowTiming{},
			Doc: registry.Doc{
				Summary: "The event happens somewhere in a window: timing: {window: {from: <instant>, to: <instant>}}, its tick drawn once from the seed.",
				Teaches: "Failures do not come on schedule: the player prepares for a kind of event, not for its minute.",
				WhenToUse: "When the lesson holds anywhere in a span, such as business hours, so that the seed decides the moment " +
					"and a replayed game draws the same one.",
				TypicalValues: "A few hours of one day, such as from \"2027-01-20T09:00:00Z\" to \"2027-01-20T14:00:00Z\"; both ends included.",
				PlayerSees:    "Nothing of the timing: only the event's consequences.",
			},
		},
		{
			Name: "background",
			Params: registry.Spec{
				{Name: paramMeanInterval, Type: registry.Duration, Unit: "s", Min: "1h", Max: "365d", Required: true,
					Doc: "The mean time between two occurrences."},
				{Name: paramFrom, Type: registry.Instant,
					Doc: "The instant the occurrences start after (none falls on it); the game's start when absent."},
				{Name: paramTo, Type: registry.Instant,
					Doc: "The instant before which every occurrence falls; the game's end when absent."},
				{Name: paramMax, Type: registry.Integer, Min: "1", Max: "1000", Default: "100",
					Doc: "The most occurrences drawn; a scenario draws at most 1,000 in all."},
			},
			Impl: backgroundTiming{},
			Doc: registry.Doc{
				Summary: "The event recurs at random, a mean interval apart: timing: {background: {mean_interval, from, to, max}}. " +
					"Its occurrences are drawn once, at load, from the seed; occurrence n of event e is e:n.",
				Teaches: "Some things happen every so often rather than on a date: the player prepares for a rate, " +
					"not for a moment, and a replayed game draws the same occurrences.",
				WhenToUse: "For a recurring source of trouble or opportunity, such as a crash every few weeks or an offer every month. " +
					"Each occurrence fires the event's kind with the same target and parameters.",
				TypicalValues: "mean_interval 14d over a three-month game gives about six occurrences; " +
					"the validator requires at least one in the idle run.",
				PlayerSees: "Nothing of the timing: only each occurrence's consequences.",
			},
		},
		{
			Name: "when",
			Params: registry.Spec{
				{Name: paramObservable, Type: registry.Text, Required: true,
					Doc: "Any omniscient observable's name, hidden ones included, such as app.cpu, bakeries.customers, cash or bakeries.remembered."},
				{Name: paramOp, Type: registry.Enum, Values: []string{"<", "<=", ">", ">="}, Required: true,
					Doc: "How the observable compares with value."},
				{Name: paramValue, Type: registry.Decimal, Required: true,
					Doc: "The value compared with: money for a money observable (cash, mrr, unbilled, a segment's mrr), " +
						"compared exactly; a count or a percent as a whole number."},
				{Name: paramFor, Type: registry.Duration, Unit: "s", Min: "1m", Max: "30d", Default: "1m",
					Doc: "How long the condition holds, minute end after minute end, before the event is triggered."},
			},
			Impl: whenTiming{},
			Doc: registry.Doc{
				Summary: "The event happens once, when a condition has held: timing: {when: {observable, op, value, for}, delay}. " +
					"It is judged at each minute's end, after the customer model, and fires delay (0 to 30 days, 0 by default) " +
					"after the minute's end at which it has held for for.",
				Teaches: "Consequences follow from the player's own play: a deal comes once the service has kept its customers, " +
					"a crisis once cash runs low.",
				WhenToUse: "When the event should answer a state of the game rather than a date. It fires at most once; " +
					"if its condition never holds in the idle run the validator warns, and the author path checks it.",
				TypicalValues: "bakeries.customers > 120 for 1h; cash < 5000.00 for 1d with delay 2h.",
				PlayerSees:    "Nothing of the condition, which may read hidden state: only the event's consequences.",
			},
		},
	}
}
