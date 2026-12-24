---
id: rule_unwatched_figure_is_not_kept
status: DRAFT
dependents:
  - [[specification_sim_figure_access]]
tags: [v0.6, monitoring]
type: RULE
layer: BUSINESS
version: 0.6
priority: 2
human_name: A figure nothing reads is not kept and reaches no player
parents:
  - [[req_monitoring]]
---

# A figure nothing reads is not kept and reaches no player

## INTENT
What was not bought cannot be read by any route.

## THE RULE / LOGIC
- The player view never holds a figure nothing reads, one that only a scenario event's condition watches included: every client gets figures through the engine, the one place that decides.
- A sold figure that neither an installation nor an event's condition watches is not kept at all: the omniscient view reads it as not monitored too, and an author's run condition on it is refused not_monitored.
- Otherwise the omniscient view sees every figure the engine keeps.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- With nothing bought, no client of the player view receives any sold figure.
