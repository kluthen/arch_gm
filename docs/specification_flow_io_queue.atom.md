---
id: specification_flow_io_queue
status: REVIEW
layer: ARCHITECTURE
priority: 2
tags: [v0.5,architecture,flow-model,io]
version: 0.5
human_name: The flow input/output queue
parents:
  - [[rule_disk_io_is_a_queue]]
  - [[rule_one_queue_per_box]]
dependents: []
type: SPECIFICATION
---

# The flow input/output queue

## INTENT
A call that reads or writes disk waits in a queue of its own after the processor queue, so a calm processor can sit beside a saturated disk.

## THE RULE / LOGIC
- A box whose kind has input/output and which carries at least one class with io_ops gets one I/O queue after its processor queue: a single device (M/M/1) shared by its I/O classes, with its own backlog carried between ticks, its own maximum (the box's max_queue) and its own rejections. A box with no I/O class has none, and computes as before.
- A class's service time per call is io_ops times the larger of 1 over the device's operations per second and io_kb over the device's throughput (io_kb / (1024 times MB/s) seconds); the device's rates are the box's input/output capacity for the tick, given by the caller: a cloud size's iops and mb_s (defaults 3,000 and 125); a site array's, its disk model's iops and mb_s times the disks that serve reads (those neither failed nor out of sync, all of them when none is), the parity write penalty ignored, halved while the array rebuilds. A site array's disk space is its disks less those its level tolerates losing, times its smallest disk.
- The I/O queue's wait is the same for every class at the box, as the processor's is; below saturation it is the M/M/1 wait, above it the backlog adds its own, and beyond the maximum its calls are rejected, per class.
- Outputs per box gain the I/O backlog, I/O utilisation and I/O wait; an I/O class's response time adds its I/O wait and its own I/O service time.

## TECHNICAL INTERFACE
internal/flow/io.go (the queue), flow.go (Run's per-box pass); the box's input fields gain the I/O capacity and the I/O backlog carried in.

## EXPECTATION
- A database step with io_ops waits and is rejected by its own queue while its processor shows idle.
- A site array's I/O capacity follows the disks that serve reads and halves while it rebuilds.
- A box with no io_ops class has the outputs of today.
