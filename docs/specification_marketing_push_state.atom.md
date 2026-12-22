---
id: specification_marketing_push_state
status: REVIEW
layer: ARCHITECTURE
version: 0.3
human_name: A marketing push's visitors
tags: [v0.3, customer-model, pushes, flow, state-encoding]
type: SPECIFICATION
priority: 2
parents:
  - [[req_marketing_pushes]]
  - [[rule_push_announcement]]
  - [[rule_push_conversion_by_service_quality]]
  - [[rule_push_visitors_are_not_customers]]
  - [[rule_state_encoded_only_when_present]]
dependents: []
---

# A marketing push's visitors

## INTENT
A marketing push lives in the state as a stream of trial visitors that load the boxes on the segment's journeys and convert by the service they met, kept apart from the customers so nothing the customers feel is touched by them.

## THE RULE / LOGIC
- A push starts when a marketing_push event or one of its occurrences fires, at that tick in the event class, on its target segment; an accepted offer's start_push enters by the same entry point, at the accepting tick or, with a delay, at an event-class queue entry after the tick's events (specification_offer_effects_registry). The running pushes are a list in the state, in start order, ties by event index then occurrence: each holds its origin (an origin kind, event or offer, then the event's index and the occurrence, or the offer's index in the offer list and the effect's index), its parameters read from there (an offer's through its effect's registry.PushEffect), its target segment, its start tick, its conversion accumulator (starting at one half) and its minute integrals E_p and XE_p.
- Visitors arrive evenly over [s, s + duration) at a = prospects / duration per second, each staying visit_length (V). At tick t the visitors present are a times the length of (t - V, t] within [s, s + duration): they ramp up over the first V, hold at a x V (the arrivals per minute times the visit length in minutes) and ramp down after the last arrival. A push leaves the list at the first tick when no visitor is left, once s + duration + V is reached.
- Traffic: for each running push, one flow journey per journey of its target segment, after every active segment's journeys (specification_flow_call_classes_from_journeys), the journey's arrivals being the visitors present times its requests per customer per second, at full activity whatever the hour. The flow's input is laid out again when a push starts and when one leaves the list.
- Minute integrals: over the minute's ticks at which a push journey had exposure, E_p sums each such journey's weight times its arrivals, XE_p the same times that journey's own Apdex. They count in no segment's E_s or XE_s, nor in its incidents, bad-service minutes, satisfaction, signals or renewals; boxes' sensors see the visitors' load. The segment's per-journey observables are its customers' alone.
- Conversion, at the conversion stage of the target segment's minute, for each of its running pushes in list order: the minute's arrivals are a times the minute's overlap with [s, s + duration); none, nothing happens. Otherwise X_p = XE_p / E_p (q = 0 when E_p is below 1e-9), q = clamp((X_p - min_apdex) / (adequacy - min_apdex), 0, 1) with the segment's adequacy; arrivals x conversion x q add to the push's accumulator, whose whole part joins the segment at that minute's end as sign-ups (paying at the next daily batch under anniversary billing), counted in the segment's customers won and, as their part, its customers won from pushes, with notice customers_won from the marketing push, one per push and minute that won any; arrivals x conversion x (1 - q) add to the segment's customers not won, which under bass also leave its remaining market. customers_won carries the field source (acquisition or push) only in a scenario that can start a push; in any other its fields are segment and count alone.
- Announcements: with ahead, marketing_push_announced (segment, starts) at the tick of start minus ahead, at tick 0 when that is not after the start, as an event-class queue entry derived from the event's known tick, one per occurrence not yet fired, applied before the push's own start when both fall on one tick, never for an event left out; with at_start, marketing_push_started (segment, ends) at the start; with none, nothing. A push started by an offer is announced at its start.
- Stage 3 refuses: a target of another kind than self_serve (push_target_not_self_serve); a target declared active: false (push_target_inactive); ahead missing with announce ahead, or given without it (ahead_with_announce_ahead_only); announce ahead with a when timing, whose tick is decided during the game (announce_ahead_with_when); a min_apdex at or above the target segment's adequacy (min_apdex_not_below_adequacy).
- Encoding: an optional section, present when the scenario has a marketing_push event or a start_push effect, registered after the sections before it: per segment in scenario order its customers won from pushes, then the length of the running list and each push's origin, segment, start tick, accumulator, E_p and XE_p. The segment's customers not won keep their place.

## TECHNICAL INTERFACE
internal/sim/market/push.go: the running pushes, their visitors, integrals, conversion and the offer origin kind; internal/sim/market_calls.go: the entry point an offer's start_push also calls; internal/sim/effects.go, internal/sim/market/offers.go and internal/sim/queue.go: the delayed push's queue entry; internal/content/marketing_push.go: the event kind's entry and parameters; internal/sim/flow_layout.go and internal/sim/market/push.go: the push journeys in the flow input and layout; internal/sim/market/market_front.go: the conversion stage's hook; internal/sim/market/push.go, internal/sim/market/segments_minute.go, internal/sim/notices.go and internal/content/notice_kinds.go: the announcement notices and customers_won's source.

## EXPECTATION
- The same push on a server sized for normal days converts fewer customers than on a bigger size.
- A push leaves every segment's satisfaction, signals and E_s unchanged; only box load and the push's own conversion see it.
- A push announced none emits no announcement notice, and its sign-ups still come with customers_won.
- A scenario without a marketing_push encodes byte for byte as before.
