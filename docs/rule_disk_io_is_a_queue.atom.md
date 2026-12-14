---
id: rule_disk_io_is_a_queue
status: STABLE
priority: 2
tags: [v0.5,resources,io]
type: RULE
layer: BUSINESS
human_name: Disk input/output is its own queue
parents:
  - [[req_more_boxes]]
dependents:
  - [[specification_component_resource_profile]]
  - [[specification_flow_io_queue]]
  - [[specification_hardware_rate_fields]]
  - [[specification_state_io_backlog_section]]
version: 0.5
---

# Disk input/output is its own queue

## INTENT
A slow service with a calm processor is often a disk, and a backup at peak makes every query slow.

## THE RULE / LOGIC
A call with io_ops at a box whose kind has disk input/output waits, after the processor queue, in an I/O queue: one device, with its own backlog, its own maximum and its own rejections. Each operation costs whichever limit binds, the device's operations per second or its throughput for the operation's size. When the I/O queue saturates, I/O wait climbs and then I/O calls are rejected while the processor may look idle. A box with no I/O call has no I/O queue. A cloud size has operations per second (default 3,000) and throughput (default 125 MB/s); a site box's array has its disk model's rates times the disks that serve reads, the parity write penalty ignored. A rebuilding array lends half its operations and throughput to the rebuild, whose duration is unchanged.

## TECHNICAL INTERFACE
Size fields iops, mb_s; disk model fields iops, mb_s; omniscient per-box I/O busy share and backlog.

## EXPECTATION
- Reading 50 GB at 125 MB/s holds the disk for about seven minutes and every query's I/O waits behind it.
- A database with I/O calls and an idle processor still rejects calls when its disk saturates.
