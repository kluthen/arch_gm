---
id: rule_down_box_fails_every_request
status: STABLE
version: 0.4
priority: 2
parents:
  - [[req_flow_model]]
dependents:
  - [[api_flow_step]]
  - [[rule_failure_follows_call_tree]]
human_name: A box that does not serve fails every request through it
tags: [v0.1, flow-model]
type: RULE
layer: BUSINESS
---

# A box that does not serve fails every request through it

## INTENT
A box that does not serve is felt by every customer whose requests pass through it.

## THE RULE / LOGIC
A box that does not serve (not up: down, restarting or resizing; or, on a site, unpowered or unreachable from its caller) serves nothing: every request through it fails and it holds no backlog. When no request gets through (every box on the path down, for instance) the tick's Apdex is 0 and its error rate 1, without evaluating the exponentials. A tick with no arrivals has no exposure: its Apdex and error rate are not used.

## TECHNICAL INTERFACE
Flow model output per tick.

## EXPECTATION
With the server down, or on a site whose only switch has failed, the tick's Apdex is 0 and its error rate 1; a tick with no arrivals leaves the minute's Apdex integral unchanged.
