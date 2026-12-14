---
id: rule_object_storage_kind
status: STABLE
type: RULE
layer: BUSINESS
version: 0.5
tags: [v0.5,object-storage,boxes]
parents:
  - [[req_data_durability]]
  - [[req_more_boxes]]
dependents:
  - [[specification_flow_object_storage_response]]
  - [[specification_object_storage_component]]
  - [[specification_part_kind_enclosure]]
priority: 2
human_name: Object storage is a box kind of its own
---

# Object storage is a box kind of its own

## INTENT
Backups and static files live in object storage; the game needs it as a box with its own price and limits.

## THE RULE / LOGIC
Object storage is a box kind: hosted, or a NAS on a site. It has disk input/output and disk space, no processor queue and no memory model; a call meets only the I/O queue plus a fixed first-byte latency that uses no capacity. In the cloud its defaults are 5,500 operations per second, 1,000 MB/s and 20 ms, its capacity is unbounded and it is billed per GB-month. On a site a NAS is owned hardware like a site box, its disks parts in an array, its capacity and rates from the array and its latency 1 ms by default; when full, its writes fail; it has no image and, lost with its array, is reinstalled as site boxes are. It is a leaf in a call tree and a customer journey may start at it. In v0.5 it stores only copies: no step adds data to it. A NAS names a size as every site box does and takes nothing from it, its rates and price never used. It has its own box id; what it holds is named by each data's id, never by the box.

## TECHNICAL INTERFACE
Component kind object_storage; fields iops, mb_s, latency_ms, object_lock.

## EXPECTATION
- A static-file journey that starts at object storage is served with first-byte latency plus I/O wait.
- A full NAS fails writes.
