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
  - [[rule_resize_offer_shows_disk_usage]]
  - [[rule_site_box_never_resized]]
version: 0.5
priority: 2
tags: [v0.1, catalogue, actions]
---

# Action: resize a box

## INTENT
Vertical scaling, with its real cost: downtime and a new price.

## THE RULE / LOGIC
resize targets a box with no site, with one parameter, size: a size in this box's resize list, other than its current one: one the scenario allows for this box, so never one the catalogue marks more, nor one marked hidden that no accepted offer has unlocked for this box. The box goes resizing for its boot_time, billed at the new size from the tick the action applies, then comes up at the new size. Like a stop-and-start resize of a cloud machine, it costs downtime, so resizing in business hours is felt. It costs no money directly; the new size's price does. A box on a site is never offered resize, nor is an encrypted or restoring box (a resize queued when the box became so fails with action_failed, reason encrypted or restoring). The offer shows the box's disk in use against each size's disk and marks the sizes whose disk cannot hold it; a resize to a disk smaller than the data is refused with code disk_too_small on path params.size.

## TECHNICAL INTERFACE
Action kind resize, target a box id, params {size: <size id>}, a refusal naming the path params.size; the actions listing enumerates the allowed sizes with their specs and prices.

## EXPECTATION
A resized box is down for its boot_time, billed at the new size from the applied tick, and up afterwards with the new size's vCPUs and RAM. A site box's listing has no resize entry.
