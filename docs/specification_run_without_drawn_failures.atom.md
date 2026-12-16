---
id: specification_run_without_drawn_failures
status: REVIEW
version: 0.4
tags: [v0.4, architecture, hardware, validator]
priority: 2
parents:
  - [[rule_part_failure_drawn_once_at_install]]
  - [[rule_validator_runs_with_hardware]]
dependents: []
human_name: A run without drawn failures
type: SPECIFICATION
layer: ARCHITECTURE
---

# A run without drawn failures

## INTENT
The validator's healthy run can play a game with hardware in which nothing goes wrong.

## THE RULE / LOGIC
- sim.Options gains WithoutFailureDraws, false by default. With it, no drawn failure is ever pending: every part's pending failure is none, at the start and after every repair. Scripted part_failure events, power cuts and network outages are events, left out by Options.Without as any event.
- Every other draw is unchanged: each stream is keyed on its own, so the events' ticks, the renewals and later the rebuilds draw as in any run.
- Only the validator sets it (its healthy run, with Without listing every event); a session, a save and a replay never do, and it is not part of the state.

## TECHNICAL INTERFACE
internal/sim: Options.WithoutFailureDraws, read where a generation's draw is made (internal/sim/site/hardware.go, handed it by sim's state.go); internal/validate/validate.go sets it for the healthy run; Game.DrawnFailures (internal/sim/validator_reads.go) gives the idle run's drawn failures.

## EXPECTATION
- With the switch, a game with hardware and no events has no part failing over its whole span.
- With it, every event's tick is the same as without it.
- The validator's healthy run of a scenario whose disks almost surely fail draws no failure, while its idle run draws them.
