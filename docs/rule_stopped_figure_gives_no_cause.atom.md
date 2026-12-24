---
id: rule_stopped_figure_gives_no_cause
status: DRAFT
dependents: []
priority: 2
tags: [v0.6, monitoring]
type: RULE
layer: BUSINESS
version: 0.6
human_name: The game never says why a figure stopped
parents:
  - [[req_monitoring]]
---

# The game never says why a figure stopped

## INTENT
Finding out why something went dark is the player's work.

## THE RULE / LOGIC
A crashed box, a site cut off, a dead monitoring host and a provider's outage read the same: stopped, with no cause given. Where the monitoring runs is named where it is bought and managed, and nowhere when things go dark.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- No view or message states why a figure stopped.
