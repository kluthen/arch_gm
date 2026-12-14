---
id: rule_dump_or_image_method
status: STABLE
layer: BUSINESS
version: 0.5
priority: 2
human_name: A dump is cheap to take and slow to restore
parents:
  - [[req_data_durability]]
type: RULE
tags: [v0.5,durability,policy]
dependents:
  - [[specification_scenario_policies]]
---

# A dump is cheap to take and slow to restore

## INTENT
The method is a trade: logical dumps are cheap to take and slow to restore.

## THE RULE / LOGIC
For a database's data, a policy's method is dump (logical: read at 100 GB/h, restored at 15 GB/h, a single stream) or image (physical: at the disk's and line's rates both ways); the default is image. A dump asks the lower of the throttle and 100 GB/h.

## TECHNICAL INTERFACE
Policy method.

## EXPECTATION
- A dump of 50 GB restores in about three hours twenty at nominal pace.
