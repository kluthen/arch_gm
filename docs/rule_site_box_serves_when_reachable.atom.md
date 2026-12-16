---
id: rule_site_box_serves_when_reachable
status: STABLE
type: RULE
priority: 2
human_name: A site box serves only when its callers reach it
tags: [v0.4, sites, network, flow-model]
layer: BUSINESS
version: 0.5
parents:
  - [[req_flow_model]]
  - [[req_sites]]
dependents:
  - [[specification_sim_flow_marks]]
  - [[specification_site_reachability]]
---

# A site box serves only when its callers reach it

## INTENT
Every box behind one switch or one line shares its fate: a running server nobody can reach serves nobody.

## THE RULE / LOGIC
internal(S) holds when site S is powered and has a working switch, or has no switch at all. online(S) holds when internal(S) holds, S has a working internet line, and no network outage strikes S. A site box serves when it is up, its site is powered, and every one of its callers reaches it: a box on the same site needs internal(S); any other caller (a segment, a cloud box, a box on another site) needs online(S). Reach is decided per call, from the caller's place and the callee's site: a call that cannot reach its box fails and the box's other calls are served. A cloud box serves whenever it is up, as before: a caller on a site cut off never takes it down. A box that does not serve fails every request through it, as a down box does; the flow model itself is unchanged.

## TECHNICAL INTERFACE
Flow model input: which boxes serve.

## EXPECTATION
- With the office's only internet line failed, every segment's requests to a server there fail, while the database beside it on the same site still serves the server.
- Every combination of power, switch, line, outage and site is covered by a test.
