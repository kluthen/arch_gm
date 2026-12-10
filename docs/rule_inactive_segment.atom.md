---
id: rule_inactive_segment
status: DRAFT
version: 0.3
parents:
  - [[req_segments_and_journeys]]
dependents:
  - [[specification_added_observable_names]]
  - [[specification_flow_call_classes_from_journeys]]
  - [[specification_segment_activation]]
  - [[specification_segment_minute_pipeline]]
type: RULE
priority: 2
human_name: An inactive segment waits for an offer
tags: [v0.3, customer-model, offers]
layer: BUSINESS
---

# An inactive segment waits for an offer

## INTENT
A game master can prepare a segment that joins only when the player wins it, for example through an accepted offer.

## THE RULE / LOGIC
A segment may be declared active: false. Until it is activated it generates no traffic, pays nothing, counts no customers, and is absent from the player view; its calls are not among any box's call classes. It becomes active only through an offer's activate_segment effect. At least one segment is active at the scenario's start.

## TECHNICAL INTERFACE
Segment field active (true by default); the offer effect activate_segment; notice segment_activated {segment}.

## EXPECTATION
- An inactive segment generates no request, books no revenue and does not appear in the player view until activated.
- A scenario whose segments are all inactive at the start is refused.
