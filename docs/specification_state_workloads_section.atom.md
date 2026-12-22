---
id: specification_state_workloads_section
status: REVIEW
version: 0.5
human_name: The workloads section of the state
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
tags: [v0.5
parents:
  - [[rule_state_encoded_only_when_present]]
  - [[rule_workloads_beyond_customers]]
dependents: []
---

# The workloads section of the state

## INTENT
A save keeps the minute's traffic counts of workloads and third parties, so their success shares and lost events replay across a save mid-minute.

## THE RULE / LOGIC
- An optional section named workloads, registered right after the back-edges section and before the I/O backlog section. Present when the scenario has a workload or a third party; decided from the scenario alone.
- It holds, as float64s (finite, at least 0): per workload in scenario order, its arrivals of the current minute and its successful arrivals of the current minute; then per third party in scenario order, its lost events of the current minute.
- The counts are fixed by the scenario, so nothing is prefixed. Decoding refuses a value negative or not finite.

## TECHNICAL INTERFACE
internal/sim/workloads_game.go (the section and its presence condition) and internal/sim/workloads/codec.go (its encoder and decoder); internal/sim/encode.go and decode.go (its place in optionalSections).

## EXPECTATION
- A scenario with no workload and no third party has no workloads section and the bytes it had.
- A save taken mid-minute restores each workload's arrivals and successes and each third party's lost events, and the minute ends as in the uninterrupted game.
