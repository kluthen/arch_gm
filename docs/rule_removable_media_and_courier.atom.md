---
id: rule_removable_media_and_courier
status: STABLE
version: 0.5
dependents:
  - [[specification_part_kind_removable_disk]]
layer: BUSINESS
priority: 2
human_name: Removable disks and the courier
tags: [v0.5,durability,removable]
parents:
  - [[req_data_durability]]
  - [[req_sites_and_hardware]]
type: RULE
---

# Removable disks and the courier

## INTENT
An off-site, offline disk survives what takes everything that is connected.

## THE RULE / LOGIC
A site box may hold removable disks (a part kind with a rate and a capacity, at most 8 in a box, bought for the box as other parts are, or declared in the scenario's hardware); a policy names them as a target, removable.<box>, one copy per disk. A run writes a disk in the box large enough for the copy, a blank one first, else the one holding the oldest copy (that copy overwritten); with no disk in the box the run fails "unreachable", with none large enough "target full". With carry_to (a site), each written disk is carried to that site by a courier, at the site's travel time and cost with no contractor needed, and is then offline: it survives ransomware and the first site's loss. The courier leaves when the run ends, not when its disk is written, so a later target still reads the copy from the disk in its box (not yet built: it leaves when the disk is written today). When a carried disk lands and its box has no disk left, in it or on the way back, the courier brings back the disk holding the oldest copy among the others resting at that site; with a single disk and carry_to, later runs fail "unreachable" until another is bought, so rotation needs two disks at least. A disk with no carry_to stays in its box and is online: ransomware takes its copy as any other's. To restore from a carried disk, the courier first brings it back to its box's site; it is then read at its own rate in the box.

## TECHNICAL INTERFACE
Part kind removable disk; policy carry_to; ledger kind courier.

## EXPECTATION
- A carried disk's copy survives ransomware; an uncarried disk's does not.
- With a single disk and carry_to, a later run fails unreachable.
