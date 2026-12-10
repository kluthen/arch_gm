---
id: rule_resize_action
status: STABLE
type: RULE
layer: BUSINESS
human_name: Action: resize a box
parents:
  - [[req_simplest_catalogue]]
dependents:
  - [[module_availability]]
  - [[rule_site_box_never_resized]]
version: 0.1
priority: 2
tags: [v0.1, catalogue, actions]
---

# Action: resize a box

## INTENT
Vertical scaling, with its real cost: downtime and a new price.

## THE RULE / LOGIC
resize targets a box with one parameter, size: a size the scenario allows for this box, other than its current one. The box goes resizing for its boot_time, billed at the new size from the tick the action applies, then comes up at the new size. Like a stop-and-start resize of a cloud machine, it costs downtime, so resizing in business hours is felt. It costs no money directly; the new size's price does.

## TECHNICAL INTERFACE
Action kind resize, target a box id, params {size: <size id>}; the actions listing enumerates the allowed sizes with their specs and prices.

## EXPECTATION
A resized box is down for its boot_time, billed at the new size from the applied tick, and up afterwards with the new size's vCPUs and RAM.
