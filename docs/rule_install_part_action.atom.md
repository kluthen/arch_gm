---
id: rule_install_part_action
status: DRAFT
version: 0.4
type: RULE
human_name: Action: install a part
tags: [v0.4, actions, repairs, hardware]
layer: BUSINESS
priority: 2
parents:
  - [[req_hardware_repairs]]
dependents:
  - [[specification_spares_and_orders_state]]
---

# Action: install a part

## INTENT
Protection can be bought during play: a second power supply, a UPS, a second switch or internet line.

## THE RULE / LOGIC
install_part targets a box, to add a power supply into a free bay, or a site, to add a switch, a UPS or an internet line, with parameters model and by (no by for a line). It is available when there is a free place for the part (a box's second power supply bay, a site's second switch or line, a site's one UPS) and, for a part, a spare of that model at the site, or, for a line, the line's model shown in the shop. A part is installed by its doer as a swap is, and starts its own generation with a new failure draw. A line is a subscription: it is installed by the internet service provider after the model's lead time, and its service_fee, the shop's price on the day it is subscribed, is booked from the first 1st after the ISP installs it. A part it adds takes the id part-<n>, n the smallest from 1 that no box, segment, part or site has. An array's RAID level is fixed by the game master and never changes during play; install_part adds no disk.

## TECHNICAL INTERFACE
Action kind install_part, target a box id or a site id, params {model, by} (a line: {model}); notices part_installed and line_installed.

## EXPECTATION
- Installing a spare power supply into a box with one leaves the box serving when either later fails alone.
- A line installed during play arrives after its lead time and pays its first service_fee on the first 1st after its installation.
- install_part is not offered on a shared site's network gear, nor for a disk.
