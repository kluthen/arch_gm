---
id: api_flow_step
status: STABLE
type: API
layer: ARCHITECTURE
human_name: The flow step
dependents: []
version: 0.4
priority: 2
tags: [v0.1, architecture, flow-model]
parents:
  - [[req_flow_model]]
  - [[rule_down_box_fails_every_request]]
  - [[rule_out_of_memory_kill]]
  - [[rule_request_holds_upstream_box]]
---

# The flow step

## INTENT
The flow model is one function of a tick: given the journeys' paths of call classes over boxes, each box's condition and parameters, and each journey's arrivals, it gives the tick's quantities and adds them to the minute's integrals, knowing nothing of box states, customers or money.

## THE RULE / LOGIC
- Inputs, per tick: the tick number (for error reports); the tick's activity A(t), used only for the minute integrals; the boxes; the journeys. A journey gives its arrivals at the first step λ_1 in requests per second, which the caller computes as customers × requests per customer per second × activity; its Apdex threshold T and client timeout in seconds; and its path, a list of call classes, one per step, each naming its box by its index in the boxes, its CPU seconds per call D_c and its calls per request (1 for the first step). Along a path the boxes' indices increase, so a box appears at most once on a path and is computed after the boxes that feed it.
- Inputs, per box: whether it serves (up and, for a box on a site, reached by its callers, specification_site_reachability) or not (down, restarting, resizing, or a site box up and unreached, all alike to the flow); its vCPUs, its RAM in MB, its memory at idle and per in-flight request in MB, its maximum queue; and its backlog carried from the previous tick. Each box is one first-in, first-out queue carrying at least one class.
- The step computes, box by box in index order: each class's offered calls (the journey's arrivals at the first step, the previous step's admitted calls times the step's calls after it); the box's one queue on the classes' totals, its arrival rate Λ_b their sum and its CPU per call D̄_b their arrival-weighted mean, the unweighted mean when nothing arrives, and a single class's own D_c taken, not divided; the box's service rate, backlog, rejections and queueing wait W_b, the same for every class, with the Erlang C wait computed through the Erlang B recursion (no factorial formed) at utilisation clamped to 0.99; and each class's response time R_c = W_b + D_c and admitted calls, its offered calls times the box's admitted share. Then, backward along each path, each class's holding time; then, per box, its in-flight requests by Little's law over its classes, and its memory; then, per journey, the admitted share, the mean response time, the Apdex and the error rate. exp is detmath.Exp. A box carrying one class computes every expression as the single-class equations do, bit for bit.
- Outputs, per journey, per tick: λ_1, p_admit, R_tot, the Apdex X, the error rate, and whether the tick had exposure (λ_1 > 0); without exposure X and the error rate are undefined and not used. When nothing gets through, X is 0 and the error rate 1, and no exponential is evaluated.
- Outputs, per step of a journey's path, in path order: its class's own offered calls λ_c, admitted calls λadm_c, response time R_c and holding time hold_c (its own response time plus the time of the calls it makes downstream); and its box's, the same for every class the box carries: whether it serves, its new backlog, utilisation ρ = Λ_b / μ (unclamped), busy share, in-flight requests, memory in MB, and an out-of-memory signal when it serves and its memory exceeds its RAM at the end of the tick's flow. A box that does not serve gets backlog 0, busy 0 and nothing admitted, fails every journey crossing it, and never raises the signal.
- The step changes no box state: the caller keeps each box's backlog between ticks and acts on the out-of-memory signal (the restart, the dropped backlog) itself.
- An input out of its ranges is an error. Every output is checked for NaN and infinity; a non-finite value is an error naming the tick, the flow layer and the quantity, and the journey when the tick has several.
- Invariants: each backlog stays within [0, maximum queue]; the admitted share and the Apdex stay within [0, 1].

## TECHNICAL INTERFACE
internal/flow: flow.go (flow.Run(in *Input, out []Output) error, the step; Input{Tick, Activity, Boxes []Box, Journeys []Journey}; Journey{Arrivals, ApdexT, Timeout, Path []Class}; Class{Box, CPU, Calls}, Box the box's index in Input.Boxes; Box; one Output per journey, whose Boxes, of BoxOutput, is indexed by the step's position on that journey's path), erlang.go (the Erlang C wait), integrals.go (entity_flow_minute_integrals). flow imports detmath and the standard library only; the simulation calls it and maps box states and scenario values onto its inputs.

## EXPECTATION
- The M/M/1 response time at utilisation 0.5, 0.8, 0.9, 0.95 and 0.99, and the Erlang C wait for c = 1, 4, 16 at 0.8 and 0.9, match their exact closed forms to a relative 1e-9.
- With every box on the path not serving, X is 0 and the error rate 1.
- A box driven past capacity grows its backlog by λ − μ a second, rejects once its backlog reaches its maximum queue, and a memory past its RAM raises the out-of-memory signal.
- The invariants hold over seeded inputs.
- A box carrying one class gives bit-identical outputs to the single-class expressions, at saturation, with a box down and with no arrivals; a heavy class at a box raises a cheap class's response time there.
