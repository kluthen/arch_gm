---
id: specification_part_kind_removable_disk
status: REVIEW
dependents: []
human_name: The removable disk part kind
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
priority: 2
tags: [v0.5, hardware, removable-disk]
parents:
  - [[rule_removable_media_and_courier]]
---

# The removable disk part kind

## INTENT
A removable disk is a part of its own kind, bought for a site box like other parts, so the catalogue can price it and a later chunk can rotate and carry it.

## THE RULE / LOGIC
- The part kinds registry gains removable_disk: fields capacity_gb and mb_s, both required; installed at a site box, at most 8 in one box; it takes a price at order and a lead time like a disk; it has no life and no failure curve (it is a carried medium, not a running part).
- A starting model, removable-hdd-2tb (120 MB/s, a stated assumption; lead time 3 days), is added, each other value with its source or a stated assumption.
- This specification covers the kind and its model; naming removable disks as a policy target, rotating them and the courier are the durability chunk's.

## TECHNICAL INTERFACE
internal/content/part_kinds.go (the entry); hardware/removable-hdd-2tb.yaml; internal/hardware check reading the entry; internal/hardware/rates_test.go; generated hardware references.

## EXPECTATION
- archgm hardware check passes with removable-hdd-2tb; a removable_disk model with no mb_s or no capacity, or with a life or failure curve, is refused.
- The kinds reference lists removable_disk with its fields and its limit of 8 per site box.
