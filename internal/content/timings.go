package content

// @spec-link [[rule_event_timing_fixed_or_windowed]]
// @spec-link [[rule_seeded_random_streams]]
// @spec-link [[api_registry_entry_interfaces]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
)

// seconds is the tick of instant t: the whole seconds from start to it.
func seconds(start, t time.Time) int64 {
	return int64(t.Sub(start) / time.Second)
}

// atTiming is the event timing `at` (MS §11.4): a fixed instant.
type atTiming struct{}

// Tick is the instant's tick; it never draws.
func (atTiming) Tick(start, at, _, _ time.Time, _ *rng.Stream) int64 { return seconds(start, at) }

// windowTiming is the event timing `window` (MS §11.4): a tick drawn once,
// at load, uniformly over the window's whole seconds, both ends included,
// from the event's own stream.
type windowTiming struct{}

// Tick draws the event's tick in [from, to] from s.
func (windowTiming) Tick(start, _, from, to time.Time, s *rng.Stream) int64 {
	return s.Between(seconds(start, from), seconds(start, to))
}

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
	}
}
