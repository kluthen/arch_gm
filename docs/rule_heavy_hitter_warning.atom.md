---
id: rule_heavy_hitter_warning
status: STABLE
parents:
  - [[req_more_boxes]]
  - [[req_validator]]
type: RULE
version: 0.5
priority: 2
tags: [v0.5,validator,resources]
dependents: []
layer: BUSINESS
human_name: Heavy hitters are warned of
---

# Heavy hitters are warned of

## INTENT
A small journey can be the load that matters; the author must be able to see it before students do.

## THE RULE / LOGIC
A heavy hitter is a journey or workload that is a small share of a box's calls and a large share of its load. The validator reports each source's share of each resource beside its share of calls, and warns when a source is under a tenth of a box's calls but over half of one resource's use at its peak, or when its own peak alone exceeds the box's capacity or memory. It is judged on the healthy run: a source's share of calls over the whole run, its share of each resource at the box's own peak of that resource, and only at a box two or more sources call, with at most one warning per source and box. It is a warning, never a refusal.

## TECHNICAL INTERFACE
Validator warning; the report's loads block (each source's shares at each box two or more sources call).

## EXPECTATION
- A nightly batch with a tenth of the calls and most of the disk is warned of.
