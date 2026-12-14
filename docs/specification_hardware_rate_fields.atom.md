---
id: specification_hardware_rate_fields
status: REVIEW
type: SPECIFICATION
version: 0.5
priority: 2
dependents: []
layer: ARCHITECTURE
human_name: Hardware models carry disk and line rates
tags: [v0.5
parents:
  - [[rule_disk_io_is_a_queue]]
  - [[rule_line_rate_for_bulk_transfers]]
---

# Hardware models carry disk and line rates

## INTENT
A disk's speed and a line's rate are fields of its catalogue model, checked and sourced like its other numbers, and a scenario that names a model carries them in full, so the flow reads them from the model and a scenario never restates them.

## THE RULE / LOGIC
- A disk model carries iops (operations per second) and mb_s (MB per second); an internet line model carries mbps (Mbit/s, the upload rate); a switch model carries mbps, default 1,000. iops and mb_s are required in the disk kind's parameter specification and mbps in the internet line kind's, each with a unit and a range; archgm hardware check refuses a disk or internet line model without them.
- Each value is sourced or a stated assumption, like any number: the starting catalogue's disk, internet line and switch models are given values, each with its source (a datasheet or an offer's published figure) or, where no datasheet gives it, a stated assumption (the hard disks' iops, from rotation speed and seek time). hdd-4tb-nas, hdd-4tb-pro, ssd-1tb, isp-consumer, isp-pro, isp-enterprise and switch-8p are changed.
- A model defined inline in a scenario is checked by the same function. A model a scenario names is resolved in full, rates included, in the scenario's value and in its canonical JSON, whether or not the scenario's boxes use them. A v0.1 to v0.4 scenario naming a disk, internet line or switch model therefore changes its canonical JSON and hash, and its golden replays and saves are re-recorded once, with only the rates and the hashes derived from them moving; a scenario naming none keeps its canonical JSON and hash.
- The engine uses the rates only for I/O classes and bulk transfers; this specification covers the fields, their values and their resolution, and the use of them in the simulation is the flow's and the transfers'.

## TECHNICAL INTERFACE
internal/hardware/model.go and check.go (the fields and their check), internal/content/part_kinds.go (the parameter specifications), hardware/<id>.yaml, internal/scenario/hardware.go (resolution); internal/hardware/rates_test.go; the generated hardware references regenerated.

## EXPECTATION
- archgm hardware check passes with the new fields; a disk model without iops or mb_s, an internet line model without mbps, or a line with an out-of-range mbps, is refused with its own message; a switch model without mbps reads as 1,000.
- A scenario naming a rated model carries its rates in its canonical JSON; a v0.4 scenario naming none has the canonical JSON and hash it had.
- Re-recording the v0.4 replays and saves that name a rated model moves only the rates and the hashes derived from them.
