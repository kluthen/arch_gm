---
id: rule_rebuild_window
status: DRAFT
priority: 2
parents:
  - [[rule_array_levels_and_states]]
dependents:
  - [[rule_rebuild_array_action]]
layer: BUSINESS
version: 0.4
human_name: A rebuild is a window of risk
tags: [v0.4, hardware, raid, failures]
type: RULE
---

# A rebuild is a window of risk

## INTENT
Making an array whole again takes hours and reads every other disk, and on big disks an unreadable sector can lose the array.

## THE RULE / LOGIC
A rebuild lasts the replacement disk's capacity divided by its model's rebuild rate (4,000 GB at 150 MB/s is about 7.4 hours). At a rebuild's start, one draw on the stream rebuild:<box>:<n> decides whether an unrecoverable read error hits, with probability p = 1 − exp(−bits · 10^−k): bits is the number of bits read (8 × 10^9 per GB, over the disks the level reads: one disk for raid1, n − 1 disks for raid5), and k the lowest URE class among them. A hit loses the array at the rebuild's end. A further member failing during the rebuild beyond the tolerance, from the members' own draws, loses it at once and halts the rebuild on that tick: rebuild_failed (member_failed) is sent then, after any data_lost, wherever the site. The failure, within the tolerance, of a disk the rebuild copies onto (replaced, not yet in sync) halts it too: rebuild_failed (replacement_failed) is sent on that tick, wherever the site, with no data_lost; the array stays degraded, the box serves on and rebuild_array is listed again. Another member, one in sync, failing within the tolerance leaves the rebuild running. (4 TB at class 14 read once gives p ≈ 27%; a four-disk raid5 of them, p ≈ 62%.)

## TECHNICAL INTERFACE
Random stream rebuild:<box>:<n>; array state rebuilding with its progress and end.

## EXPECTATION
- A rebuild of a 4,000 GB disk at 150 MB/s ends about 7.4 hours after it starts.
- A URE hit drawn at the start loses the array at the rebuild's end, not before.
- On an unattended, unsensed site, a member failing mid-rebuild beyond the tolerance loses the array, halts the rebuild and sends rebuild_failed on that tick.
- On a two-disk raid1, the replacement failing mid-rebuild halts the rebuild and sends rebuild_failed (replacement_failed) on that tick; the array stays degraded.
