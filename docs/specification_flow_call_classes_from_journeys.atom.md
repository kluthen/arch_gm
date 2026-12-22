---
id: specification_flow_call_classes_from_journeys
status: DRAFT
human_name: The flow's call-class input built from every active segment's journeys
layer: ARCHITECTURE
tags: [v0.3, flow, segments]
type: SPECIFICATION
version: 0.5
priority: 2
parents:
  - [[rule_flow_reduces_to_single_class]]
  - [[rule_inactive_segment]]
  - [[rule_journey_mix_model]]
  - [[rule_one_queue_per_box]]
dependents: []
---

# The flow's call-class input built from every active segment's journeys

## INTENT
Every active segment's journeys load the same server and database through one call to the flow each tick, so the traffic mix decides each box's load, and a game of one segment with one journey calls the flow exactly as before.

## THE RULE / LOGIC
- Each tick the flow phase builds one flow.Input. Its Journeys hold, for every active segment in scenario order, each of the segment's journeys in file order (a request_response segment has one); then, for each marketing push running, one journey per journey of its target segment carrying the push's visitors; then one journey per workload of the scenario, in file order, carrying the workload's arrivals. A segment that is not active contributes no journey, so none of its classes is at any box.
- A segment's journey: Arrivals is the segment's customers (or, for a contract segment, its users) times the journey's requests per customer per second times the segment's activity for its local hour; ApdexT and Timeout are the journey's; Path holds one Class per step, in step order: Box the index of the step's box in Input.Boxes, CPU the step's CPU seconds per call, Calls the step's calls per request (1 at the first step), and the fields below, set from the step's call tree.
- The input's layout (its journeys, their paths and its boxes) is fixed when the game is built and laid out again whenever a segment becomes active and whenever a marketing push starts or ends (specification_marketing_push_state); each tick sets only the arrivals and the boxes' fields.
- Input.Boxes holds the boxes some journey of the input reaches, in the layout's order of boxes (specification_sim_box_order), so the flow computes a box after the boxes that feed it; a box may appear more than once on a path. A Class also carries its caller (its index on the path plus one, 0 for the class just before), its disk costs (operations per call, KB per operation), the memory it holds per call in flight, whether it cannot be reached (its call's reach, specification_site_reachability) and whether it writes to its data, and whether it is a back edge (Back) with the previous tick's admitted calls of its caller (Prev). All are set from the scenario's call trees by the layout. Input.ByBox is each box's class index (specification_sim_class_index), laid out with the input; the flow scans the journeys for it when nil. Each box's fields (whether it serves, its size, its memory parameters, its backlog) are set as for a single journey.
- The flow returns one flow.Output per journey, in the input's order, each shaped as a single journey's output. In a journey's Output.Boxes[k], Arrivals, Admitted, Response and Hold are the call class's at step k; Serves, Backlog, Utilisation, Busy, InFlight, Mem, RAM and OOM are the box's, the same in every output whose path crosses that box.
- The simulation reads the box's fields once per box (its backlog carried to the next tick, an out-of-memory signal acted on once, its sensor sums) and the class's fields per journey (the journey's Apdex, error rate and arrivals for the minute integrals, specification_segment_minute_integrals). Every box is metered at its billed size whatever the flow carries.
- One active segment with one journey gives exactly the single journey's input and outputs, bit for bit.

## TECHNICAL INTERFACE
internal/sim/tick.go: the flow phase's call to internal/flow (flow.Input with Journeys []Journey{Arrivals, ApdexT, Timeout, Path []Class{Box, CPU, Calls, Caller, IOOps, IOKB, MemMB, Unreached, Writes, Back, Prev}}; Input.ByBox []ClassRef; one flow.Output per journey); internal/sim/market/segments.go, internal/sim/market/push.go and internal/sim/workloads/workloads.go describe the call trees, and internal/sim/traffic/traffic.go lays the input out.

## EXPECTATION
- Every committed game of one segment with one journey replays to its checkpoints, results and streams.
- Two segments whose journeys share the server give one input with both segments' journeys, and the heavy journey's class raises the response time of the other's at that box.
- A workload adds its journey after every segment's and every push's, and its arrivals load its boxes.
- An inactive segment adds no journey to the input until it is activated.
