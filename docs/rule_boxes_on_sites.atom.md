---
id: rule_boxes_on_sites
status: DRAFT
type: RULE
version: 0.4
priority: 2
parents:
  - [[req_parts_and_failures]]
  - [[req_sites]]
dependents: []
layer: BUSINESS
human_name: A box on a site is made of parts
tags: [v0.4, sites, hardware, scenario-format]
---

# A box on a site is made of parts

## INTENT
A box on a site is real hardware: its disks and power supplies are parts that can fail.

## THE RULE / LOGIC
A box gains an optional site. A box with a site has a hardware block: array ({level, disks}, level single with 1 disk, raid1 with 2 to 4, raid5 with 3 to 8; required), psus (1 to 2 parts; required), support (a support_contract model, or absent; default absent) and reinstall_time (10 minutes to 7 days, the time to reinstall after a lost array; default 4 h). A part is {id, model, installed}: installed is an instant at or before the start, by default the start (a new part). Part ids are unique across the scenario, beside box and segment ids. The supported topology is unchanged (one server, one database); the two may stand on different sites, or one in the cloud.

## TECHNICAL INTERFACE
Scenario box fields site and hardware {array {level, disks[]}, psus[], support, reinstall_time}; part {id, model, installed}.

## EXPECTATION
- A box with a site but no array or no power supply, a raid5 of two disks, or a part installed after the start, is refused.
- A part id equal to a box id is refused.
