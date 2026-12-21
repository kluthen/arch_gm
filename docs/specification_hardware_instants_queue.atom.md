---
id: specification_hardware_instants_queue
status: REVIEW
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.4
tags: [v0.4, architecture, hardware, determinism, clock]
dependents: []
human_name: The hardware instants in the queue
priority: 2
parents:
  - [[req_performance_budget_sites_and_hardware]]
  - [[rule_hardware_instants_order_in_a_tick]]
  - [[rule_part_failure_drawn_once_at_install]]
---

# The hardware instants in the queue

## INTENT
Hardware instants apply in one fixed order within a tick, and a tick with none due costs a single comparison.

## THE RULE / LOGIC
- The game keeps its earliest pending hardware instant: the least tick among every pending hardware instant (a part's failure; and, as their chunks add them, a battery running out, power returning, an outage ending, a ticket's resolution, a delivery, an arrival, a rebuild's or reinstall's end), none when there is none. Each tick compares the clock with it once; only on equality are the due hardware entries gathered. It is derived state: recomputed whenever a pending instant changes and at restore, never encoded.
- Hardware instants are queue entries of the completion class, after the boxes' own completions (a restart or resize finished, an auto-recovery, an out-of-memory restart finished), whose sequence is unchanged. Among themselves they apply by kind, in this order: power returning, a battery running out and outages ending; ticket resolutions; deliveries; arrivals, with a repair applied on arrival; rebuild and reinstall ends; failures. Within a kind, in the scenario's listing order of what they concern: sites in file order, then boxes in scenario order, then parts in the part list's order (specification_hardware_state_section).
- Each kind has a queue entry kind ranked within the completion class in that order (internal/sim/queue.go's entryKinds); the kinds table in internal/sim/site/front.go keeps its rows in that rank order, keyed by entry kind; a new kind adds its entry kind and its row at its rank, never reordering the others.
- An entry whose instant was cancelled or moved before its tick is dropped unapplied: a part's pending failure belongs to its generation, so a part repaired before its drawn failure never fails on the old draw.
- A power cut, a network outage and a scripted part_failure are scenario events, in the event class, after every completion; a player's action comes last.

## TECHNICAL INTERFACE
internal/sim/site/front.go: the kinds table, the earliest pending instant and the gathering of due entries, each row calling the inner type that owns the kind; internal/sim/queue.go: the entry kinds and their ranks, the completion class's hardware entries after the boxes' own; internal/sim/bench_test.go: M4, a quiet tick with hardware against the same scenario without its hardware block.

## EXPECTATION
- A delivery and a failure due on one tick apply the delivery first; two failures on one tick apply in the part list's order.
- A box's restart finishing and one of its parts failing on one tick apply the restart's completion first.
- A tick with no hardware instant due costs one comparison more than the same tick without hardware (M4).
