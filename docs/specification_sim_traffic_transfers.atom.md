---
id: specification_sim_traffic_transfers
status: DRAFT
layer: ARCHITECTURE
version: 0.5
priority: 2
human_name: Transfers as trees of the flow; the boxes' input and returns in traffic
type: SPECIFICATION
tags: [v0.5.2]
parents:
  - [[req_flow_model]]
  - [[rule_one_queue_per_box]]
  - [[rule_transfers_progress_tick_by_tick]]
dependents: []
---

# Transfers as trees of the flow; the boxes' input and returns in traffic

## INTENT
A transfer loads the lines and boxes it crosses as any other source of load does, through the plan's handles, so the flow knows no transfer and the boxes' input and what comes back from the run each have one owner.

## THE RULE / LOGIC
- Durability describes each transfer once as a call tree, when the transfer enters its visiting order and when a save is decoded, and gets a handle (the plan's Add, in the transfers' group). No transfer's description changes in flight.
- Each tick durability asks the plan for the transfer's share (Ask) and reads what was admitted (Result); it takes the transfer out when it ends (Remove, once).
- The transfers' trees sit in the plan in durability's visiting order (start tick, policy id, target order, sequence number), never the order they were added in; durability lists them again in that order when it changes them, or traffic takes the order from it at layout. A loaded save resumes to the same sums as the run that went on.
- traffic fills each box's input itself, in place in its own input, at the start of its run, for each box a class reaches; it reads the boxes, their life and their disks through concrete pointers handed at build, never through an interface (a per-box path of the tick). disks sets its own figures (I/O rates and backlog, a full disk, object storage's latency) in the entry traffic hands it for that one call and keeps no pointer to it. The flow phase writes none of the input, nothing outside traffic keeps a pointer to a box's input, and a reader that needs a box's input reads a value.
- After the run traffic hands back, per box, the queue, its disk's queue and its writes; disks receives each box's written KB by a command, in today's order, called by traffic per writing class, concretely. The list of the flow's writing classes and the index of each into the input belong to traffic, not to disks.
- traffic names no transfer. A transfer's copy sets a box's own fields only as before: from the first segment, workload or transfer crossing the box, never a push's.
- A box killed for running out of memory is killed by the coordinator after the loop over the boxes, with the same state as before.

## TECHNICAL INTERFACE
internal/sim/durability/transfers.go and internal/sim/durability/continuous.go (the transfers' trees and their asks), internal/sim/traffic/traffic.go (the boxes' input, the returns per box), internal/sim/tick.go (the loop over the boxes, the memory kills after it), internal/sim/disks (receives the written KB; holds no index into the input), internal/sim/durability/durability_view.go and internal/sim/result_reads.go (readers through the handles and by value). The place methods AppendPath, AskAt, Output and ClaimBox, and BoxIn and FlowBox, are gone.

## EXPECTATION
- Several policies starting on one tick, a later leg starting ahead of a running transfer, and a save taken after it and resumed, give state hash for state hash the run kept going; the same test fails on the order the transfers were added in.
- No tree is removed twice.
- traffic names no transfer; durability writes nothing of the flow's input; disks holds no index into it.
- The golden replays and reports move only by the golden procedure, each difference with its cause, no outcome, loss or charge changed.
- first-server's and api-gateway's tick cost stay within 5 % of M0, the release's measure.
