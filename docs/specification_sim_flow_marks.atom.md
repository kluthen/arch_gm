---
id: specification_sim_flow_marks
status: DRAFT
human_name: The flow's marks: computed once
tags: [v0.5.2]
parents:
  - [[req_flow_model]]
  - [[rule_lost_data_leaves_box_serving]]
  - [[rule_restoring_box_state]]
  - [[rule_site_box_serves_when_reachable]]
version: 0.5
priority: 2
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
---

# The flow's marks: computed once

## INTENT
Which calls cannot reach their box and which classes read lost data is worked out once per tick, in one place, only when something it depends on changed, and no other code writes a call class, so the flow reads one consistent answer and a subsystem's change costs nothing when nothing moved.

## THE RULE / LOGIC
- traffic computes four marks once, just before the flow's run, and only when an input of them changed: each call's reach (whether its caller can reach its box), each class's share of lost data, each class's restoring flag and each workload's reach. No function outside traffic writes a class traffic hands out.
- The site's hardware and the box life each keep a revision number, which moves on every change of what the marks read (the site: a part, power, a network cut or an outage; the box life: a box's state, its recovery records and the cloud region's outage). traffic remembers the revisions it last marked at and marks again when either moved, or when a tree was added, removed or switched on or off.
- Durability tells traffic the share of each box's data that is lost, as a value it keeps current when a loss starts, grows or is settled; traffic marks again when that value moved, and never asks durability during the run.
- Marking leaves each class's flags as the nine recomputations left them at the run: the same reach, the same lost share and the same restoring flag, so no outcome, loss or charge changes.
- The tick's one layout step ends the run phase, after the pushes no visitor is left of have ended (endPushes); the next tick's run marks the classes that layout made, so a class laid out in a tick is marked before it is first run. The layout also runs once when the game is built and once when a save is loaded or restored, outside any tick.
- A reader that wants a mark after an event reads it from the next tick's run, not between the event and the tick.

## TECHNICAL INTERFACE
internal/sim/traffic/marks.go (the marks and the revisions it remembers), internal/sim/site (the hardware's revision), internal/sim/boxlife (the box life's revision), internal/sim/durability/reads.go and losses.go (the lost share told to traffic), internal/sim/tick.go (the run phase's end: endPushes, then layoutStep), internal/sim/market_calls.go (endPushes) and internal/sim/flow_layout.go (layoutStep); the mark step runs before the flow's run. Called by the flow phase of the tick.

## EXPECTATION
- A game's determinism holds and a save resumes to the same run; the golden replays and reports move only by the golden procedure, each difference with its cause, no outcome, loss or charge changed.
- A change of the site, of a box's state, of a region's outage or of a loss is seen by the next run, and a run with none of them marks nothing again.
- No function outside traffic writes the classes it returns.
- The marks are computed in one place, not at each subsystem that changes their inputs.
