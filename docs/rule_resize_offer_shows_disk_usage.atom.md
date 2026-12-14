---
id: rule_resize_offer_shows_disk_usage
status: STABLE
type: RULE
layer: BUSINESS
version: 0.5
priority: 2
tags: [v0.5,view,actions,disk]
human_name: The resize offer shows disk usage
parents:
  - [[req_more_boxes]]
  - [[rule_resize_action]]
dependents:
  - [[specification_ui_v05_store_slices]]
  - [[specification_v05_view_documents]]
---

# The resize offer shows disk usage

## INTENT
Choosing a size without knowing the data would be a trap; the player sees what the data needs, from what they already see.

## THE RULE / LOGIC
Beside each size the player may resize to, the offer shows the box's disk in use (copies kept on the box included) against that size's disk, from the disk reading the player already sees (its last minute), never from a hidden figure, and marks the sizes whose disk cannot hold it. Processor and memory are not annotated. A marked size is refused, and the server's refusal stays the backstop: code disk_too_small, path size, the message naming the box, the size and its disk. When the disk reading shows "no data" nothing is marked and the server still refuses a disk too small.

## TECHNICAL INTERFACE
Resize listing options; refusal code disk_too_small on size.

## EXPECTATION
- A size whose disk is smaller than the used disk is marked in the offer and refused when sent.
- A box that is down marks nothing, and a too-small disk is still refused.
