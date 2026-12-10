---
id: rule_site_box_never_resized
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.4
priority: 2
human_name: A site box cannot be resized
tags: [v0.4, sites, actions, availability]
parents:
  - [[req_sites]]
  - [[rule_resize_action]]
dependents: []
---

# A site box cannot be resized

## INTENT
Owned hardware does not change size at a click.

## THE RULE / LOGIC
resize is never offered for a box on a site; the scenario's availability.sizes may list only the box's own size for it.

## TECHNICAL INTERFACE
availability.sizes; the actions listing.

## EXPECTATION
- The listing offers no resize for a site box, whatever availability.actions says.
- A scenario listing a second size for a site box is refused.
