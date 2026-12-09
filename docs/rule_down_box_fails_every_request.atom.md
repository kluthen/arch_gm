---
id: rule_down_box_fails_every_request
status: STABLE
version: 0.1
priority: 2
parents:
  - [[req_flow_model]]
dependents:
  - [[api_flow_step]]
human_name: A box that is not up fails every request through it
tags: [v0.1, flow-model]
type: RULE
layer: BUSINESS
---

# A box that is not up fails every request through it

## INTENT
A down box is felt by every customer whose requests pass through it.

## THE RULE / LOGIC
A box that is not up (down, restarting or resizing) serves nothing: every request through it fails and it holds no backlog. When no request gets through (every box on the path down, for instance) the tick's Apdex is 0 and its error rate 1, without evaluating the exponentials. A tick with no arrivals has no exposure: its Apdex and error rate are not used.

## TECHNICAL INTERFACE
Flow model output per tick.

## EXPECTATION
With the server down, the tick's Apdex is 0 and its error rate 1; a tick with no arrivals leaves the minute's Apdex integral unchanged.
