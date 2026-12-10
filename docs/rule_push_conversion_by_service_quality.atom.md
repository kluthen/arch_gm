---
id: rule_push_conversion_by_service_quality
status: DRAFT
version: 0.3
parents:
  - [[req_marketing_pushes]]
dependents:
  - [[specification_marketing_push_state]]
  - [[specification_push_prospects_lost_count]]
type: RULE
layer: BUSINESS
priority: 2
human_name: Push conversion by service quality
tags: [v0.3, pushes, customer-model, acquisition]
---

# Push conversion by service quality

## INTENT
Prospects sign up by the service they met while trying it.

## THE RULE / LOGIC
In each minute, the minute's arrivals convert by the Apdex the visitors met that minute (their weighted Apdex; with no arrivals nothing converts): q = clamp((Apdex - min_apdex) / (adequacy - min_apdex), 0, 1), adequacy being the segment's. Arrivals x conversion x q add to a conversion accumulator (starting at one half), and whole customers join the segment at the minute's end, with the notice customers_won and the reason from the marketing push. Arrivals x conversion x (1 - q) add to the segment's customers not won. Under anniversary billing, converts pay at the next daily batch.

## TECHNICAL INTERFACE
Notice customers_won with reason from the marketing push; the result's customers won from pushes and customers not won.

## EXPECTATION
- With the visitors' Apdex at or above adequacy, conversion x arrivals sign up; at or below min_apdex, none do, and they all count as not won.
- A push whose prospects all arrive during an outage converts nobody.
