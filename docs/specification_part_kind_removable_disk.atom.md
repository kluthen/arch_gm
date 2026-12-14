---
id: specification_part_kind_removable_disk
status: DRAFT
dependents: []
human_name: The removable disk part kind
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
priority: 2
tags: [v0.5
parents:
  - [[rule_removable_media_and_courier]]
---

# The removable disk part kind

## INTENT
A removable disk is a part of its own kind, bought for a site box like other parts, so the catalogue can price it and a later chunk can rotate and carry it.

## THE RULE / LOGIC
- The part kinds registry gains removable_disk: fields capacity_gb and mb_s, installed at a site box (as many as a box holds, set by its entry), taking a price at order and a lead time like a disk.
- A starting model, removable-hdd-2tb, is added with its source.
- This specification covers the kind and its model; naming removable disks as a policy target, rotating them and the courier are the durability chunk's.

## TECHNICAL INTERFACE
internal/content/part_kinds.go (the entry); hardware/removable-hdd-2tb.yaml; internal/hardware check reading the entry; internal/hardware/rates_test.go; generated hardware references.

## EXPECTATION
- archgm hardware check passes with removable-hdd-2tb; a removable_disk model with no mb_s is refused.
- The kinds reference lists removable_disk with its fields.
