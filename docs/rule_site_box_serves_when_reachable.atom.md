---
id: rule_site_box_serves_when_reachable
status: DRAFT
type: RULE
priority: 2
human_name: A site box serves only when its callers reach it
tags: [v0.4, sites, network, flow-model]
layer: BUSINESS
version: 0.4
parents:
  - [[req_flow_model]]
  - [[req_sites]]
dependents:
  - [[specification_site_reachability]]
---

# A site box serves only when its callers reach it

## INTENT
Every box behind one switch or one line shares its fate: a running server nobody can reach serves nobody.

## THE RULE / LOGIC
internal(S) holds when site S is powered and has a working switch, or has no switch at all. online(S) holds when internal(S) holds, S has a working internet line, and no network outage strikes S. A site box serves when it is up, its site is powered, and its callers reach it: segments need online(S); a box on the same site needs internal(S); a box on another site, or in the cloud, needs every site on the way online. A cloud box reaches and is reached as before; a site box calling it needs its own site online. A box that does not serve fails every request through it, as a down box does; the flow model itself is unchanged.

## TECHNICAL INTERFACE
Flow model input: which boxes serve.

## EXPECTATION
- With the office's only internet line failed, every segment's requests to a server there fail, while the database beside it on the same site still serves the server.
- Every combination of power, switch, line, outage and site is covered by a test.
