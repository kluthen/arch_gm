---
id: rule_continuous_backup
status: STABLE
type: RULE
layer: BUSINESS
version: 0.5
priority: 2
human_name: Continuous backup and point-in-time recovery
parents:
  - [[req_data_durability]]
tags: [v0.5,durability,pitr]
dependents: []
---

# Continuous backup and point-in-time recovery

## INTENT
Shipping every write shrinks the loss to minutes, at the price of storing every write.

## THE RULE / LOGIC
A continuous policy ships the data's writes to its one target as they happen (a continuous policy with more than one target is refused: not yet built, the first target is shipped to today), closing a log segment every minute by default (an RPO of about 1 to 2 minutes). It needs a full copy before it (a full or incremental policy on the same data). Storage is every write within the retention; the shipped log is kept at the target per UTC day, dropped once the day's end plus the retention has passed. The restorable window runs from the oldest full copy within retention to the end of the last log segment shipped whole; a broken log segment ends a window at it. When the target is unreachable, log segments pile up at the source, on its disk, counted in its disk reading, until they can be shipped, and a long outage can fill the database's disk; the player gets a notice when shipping stops and one when it has caught up. Changing the policy keeps its log, waiting and shipped, under the new retention, unless the change is to what it protects or to its target, which drops the log and starts it again; a re-save unchanged, the fix of a broken backup, keeps the window (not yet built: any change drops the log today).

## TECHNICAL INTERFACE
Policy kind continuous; restorable window in the player view.

## EXPECTATION
- A continuous policy's window advances, stops when its target is unreachable, and the log piles on the source disk.
- A continuous policy with two targets is refused (not yet built).
- Saving a continuous policy again unchanged keeps its window (not yet built).
