---
id: api_flow_step
status: STABLE
type: API
layer: ARCHITECTURE
human_name: The flow step
dependents: []
version: 0.1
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
The flow model is one function of a tick: given a path of steps over boxes, each box's condition and parameters, and the arrivals, it gives the tick's quantities and adds them to the minute's integrals, knowing nothing of box states, customers or money.

## THE RULE / LOGIC
- Inputs, per tick: the tick number (for error reports); the arrivals at the first step λ_1 in requests per second, which the caller computes as customers × requests per customer per second × activity; the tick's activity A(t), used only for the minute integrals; the journey's Apdex threshold T and client timeout in seconds; the path, a list of steps, each naming a box, its CPU seconds per call D_i and its calls per request (1 for the first step).
- Inputs, per box on the path: whether it serves (up) or not (down, restarting or resizing, all alike to the flow); its vCPUs, its RAM in MB, its memory at idle and per in-flight request in MB, its maximum queue; and its backlog carried from the previous tick. Each box appears once on the path.
- The step computes, along the path, the flow model's per-tick equations: each box's service rate, backlog, rejections and response time, with the Erlang C wait computed through the Erlang B recursion (no factorial formed) at utilisation clamped to 0.99; then the admitted share, the mean response time, the Apdex and the error rate; then each box's holding time, in-flight requests by Little's law, and memory. exp is detmath.Exp.
- Outputs, per tick: λ_1, p_admit, R_tot, the Apdex X, the error rate, and whether the tick had exposure (λ_1 > 0); without exposure X and the error rate are undefined and not used. When nothing gets through, X is 0 and the error rate 1, and no exponential is evaluated.
- Outputs, per box, in the order of the path's steps: the calls offered to it λ_i and admitted λadm_i, its new backlog, utilisation ρ (unclamped), response time R_i, busy share, holding time hold_i (its own response time plus the time of the calls it makes downstream), in-flight requests, memory in MB, and an out-of-memory signal when it serves and its memory exceeds its RAM at the end of the tick's flow. A box that does not serve gets backlog 0, busy 0 and nothing admitted, and never raises the signal.
- The step changes no box state: the caller keeps each box's backlog between ticks and acts on the out-of-memory signal (the restart, the dropped backlog) itself.
- Every output is checked for NaN and infinity; a non-finite value is an error naming the tick, the flow layer and the quantity.
- Invariants: each backlog stays within [0, maximum queue]; the admitted share and the Apdex stay within [0, 1].

## TECHNICAL INTERFACE
internal/flow: flow.go (flow.Run, the step, with its Input, Step, Box, Output and BoxOutput types; Step is one step of the journey's path, and Output.Boxes is indexed by the step's position on the path), erlang.go (the Erlang C wait), integrals.go (entity_flow_minute_integrals). flow imports detmath and the standard library only; the simulation calls it and maps box states and scenario values onto its inputs.

## EXPECTATION
- The M/M/1 response time at utilisation 0.5, 0.8, 0.9, 0.95 and 0.99, and the Erlang C wait for c = 1, 4, 16 at 0.8 and 0.9, match their exact closed forms to a relative 1e-9.
- With every box on the path not serving, X is 0 and the error rate 1.
- A box driven past capacity grows its backlog by λ − μ a second, rejects once its backlog reaches its maximum queue, and a memory past its RAM raises the out-of-memory signal.
- The invariants hold over seeded inputs.
