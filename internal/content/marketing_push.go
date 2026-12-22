package content

// @spec-link [[req_marketing_pushes]]
// @spec-link [[rule_push_conversion_by_service_quality]]
// @spec-link [[rule_push_visitors_are_not_customers]]

import "github.com/kluthen/arch_gm/internal/registry"

// The marketing push's parameters (MS v0.3 §8.2). The scenario loader keys
// its stage 3 checks, ahead with announce ahead only and min_apdex below
// the target's adequacy, on these names.
const (
	paramProspects   = "prospects"
	paramDuration    = "duration"
	paramVisitLength = "visit_length"
	paramConversion  = "conversion"
	paramMinApdex    = "min_apdex"
	paramAnnounce    = "announce"
	paramAhead       = "ahead"
)

// marketingPush is the event kind `marketing_push` (MS v0.3 §8.2): a burst
// of prospects who try the service and sign up by how it held up.
type marketingPush struct{}

// Target is a segment: who the prospects would become.
// @spec-link [[rule_event_target_and_expect_by_kind]]
func (marketingPush) Target() registry.TargetKind { return registry.TargetSegment }

// Expects is felt: a push is meant to be met, through load and sign-ups.
// @spec-link [[rule_event_target_and_expect_by_kind]]
func (marketingPush) Expects() []string { return []string{expectFelt} }

// Fire starts the push on its segment from the event's tick.
// @spec-link [[specification_marketing_push_state]]
func (m marketingPush) Fire(g registry.Game, segment int, p registry.Block) bool {
	g.StartPush(segment, m.Push(p))
	return true
}

// Push reads the push's parameters; ahead is zero unless announce is ahead.
// @spec-link [[rule_push_announcement]]
func (marketingPush) Push(p registry.Block) registry.Push {
	out := registry.Push{
		Prospects:   value(p, paramProspects, registry.Integer).Int,
		Duration:    value(p, paramDuration, registry.Duration).Duration,
		VisitLength: value(p, paramVisitLength, registry.Duration).Duration,
		Conversion:  value(p, paramConversion, registry.Decimal).Decimal,
		MinApdex:    value(p, paramMinApdex, registry.Decimal).Decimal,
		Announce:    value(p, paramAnnounce, registry.Enum).Text,
	}
	if out.Announce == registry.AnnounceAhead {
		out.Ahead = value(p, paramAhead, registry.Duration).Duration
	}
	return out
}

// @spec-link [[rule_guidance_pushes_are_marketings]]
func marketingPushEntry() registry.Entry[registry.EventKind] {
	return registry.Entry[registry.EventKind]{
		Name: "marketing_push",
		Params: registry.Spec{
			{Name: paramProspects, Type: registry.Integer, Unit: "prospects", Min: "1", Max: "100000", Required: true,
				Doc: "How many prospects come over the push."},
			{Name: paramDuration, Type: registry.Duration, Unit: "s", Min: "10m", Max: "30d", Required: true,
				Doc: "Over how long they arrive, evenly, from the event's tick."},
			{Name: paramVisitLength, Type: registry.Duration, Unit: "s", Min: "1m", Max: "4h", Default: "10m",
				Doc: "How long each trial visit lasts, at full activity whatever the hour, on the segment's journeys at its per-customer rates."},
			{Name: paramConversion, Type: registry.Decimal, Min: "0", Max: "1", Default: "0.1",
				Doc: "The share of prospects who sign up if the service held up during their visit."},
			{Name: paramMinApdex, Type: registry.Decimal, Min: "0", Max: "0.95", Default: "0.5",
				Doc: "The Apdex at or below which nobody signs up; below the target segment's adequacy."},
			{Name: paramAnnounce, Type: registry.Enum, Values: []string{registry.AnnounceNone, registry.AnnounceAtStart, registry.AnnounceAhead},
				Default: registry.AnnounceNone,
				Doc:     "The notice the player gets: none, at_start (marketing_push_started at the start) or ahead (marketing_push_announced ahead before it)."},
			{Name: paramAhead, Type: registry.Duration, Unit: "s", Min: "1h", Max: "30d",
				Doc: "With announce ahead, and only then (required): how long before the start the push is announced; at the game's start if that is earlier."},
		},
		Impl: marketingPush{},
		Doc: registry.Doc{
			Summary: "A burst of prospects tries the segment's service for a while and signs up by the Apdex they met: " +
				"each minute's arrivals convert at conversion × q, q rising from 0 at min_apdex to 1 at the segment's adequacy.",
			Teaches: "A campaign, a talk or a forum post is a flash crowd on servers sized for normal days, " +
				"and a launch is wasted by an outage: prospects judge the service while they try it.",
			WhenToUse: "To bring load from outside the customers and reward a service that holds under it. Target a self_serve " +
				"segment that is active, never a contract one; expect felt. Announce it ahead to let the player prepare, " +
				"none to make it a surprise met through load and sign-ups. The push is marketing's: announce it as theirs, or put " +
				"it as an offer asking whether the platform is ready; never as the player's campaign, and never with a customer " +
				"target reached through it alone (push_prospects_lost_at_most judges the player's part).",
			TypicalValues: "6,000 prospects over a day with 10-minute visits (about 4.2 arrivals and 42 visitors at a time); " +
				"conversion 0.1; min_apdex 0.5; announce ahead 2d.",
			PlayerSees: "The announcement, if any; then the load on the boxes, and the customers_won notices from the marketing push. " +
				"The visitors are not customers: they change no segment's satisfaction, and the prospects not won show only in the result.",
		},
	}
}
