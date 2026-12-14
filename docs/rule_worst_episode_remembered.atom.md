---
id: rule_worst_episode_remembered
status: STABLE
type: RULE
layer: BUSINESS
human_name: The worst episode is remembered
tags: [v0.3, customer-model, satisfaction]
parents:
  - [[req_full_customer_model]]
dependents: []
version: 0.5
priority: 2
---

# The worst episode is remembered

## INTENT
Customers judge an experience mostly by its worst moment (the peak-end rule): one bad hour costs more than an average says.

## THE RULE / LOGIC
Under the satisfaction model peak_end, each segment keeps a worst episode P in [0, 1], starting at 0. Every minute of calendar time it fades: P is multiplied by exp(-ln2 x 60 / worst_half_life). In a minute in which the segment used the service, the minute's badness b is max(0, adequacy - Apdex) / adequacy, using the Apdex the segment felt, and P becomes max(P, b x the minute's active share), so a bad minute counts as much as the customers who were there to feel it. worst_half_life defaults to 7 days, range 1 hour to 90 days. A settled data loss of size b raises P to at least b, not scaled by who was there.

## TECHNICAL INTERFACE
peak_end parameter worst_half_life; omniscient observable <segment>.worst.

## EXPECTATION
- An hour of outage in active hours raises the worst episode, which then halves every worst_half_life.
- A minute with nobody using the service does not raise the worst episode, and it keeps fading.
