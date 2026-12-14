---
id: specification_hardware_rate_fields
status: DRAFT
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
A disk's speed and a line's rate are fields of its catalogue model, checked and sourced like its other numbers, so the flow reads them from the model and a scenario never restates them.

## THE RULE / LOGIC
- A disk model gains iops (operations per second) and mb_s (MB per second); an internet line model and a switch model gain mbps (Mbit/s). Each has a unit and a range in its part kind's parameter specification, and each needs a source or an assumption like any number.
- The starting catalogue's disk, internet line and switch models are given these values, each with its source; hdd-4tb-nas, hdd-4tb-pro, ssd-1tb, isp-consumer, isp-pro, isp-enterprise and switch-8p are changed.
- A model defined inline in a scenario is checked by the same function; the catalogue's resolution into canonical JSON carries the new fields only where a scenario names a model that has them and leaves them out at their defaults, so no v0.4 scenario's canonical JSON changes.
- This specification covers the fields and their values; their use in the simulation is the flow's and the transfers'.

## TECHNICAL INTERFACE
internal/hardware/model.go and check.go (the fields and their check), internal/content/part_kinds.go (the parameter specifications), hardware/<id>.yaml, internal/scenario/hardware.go (resolution); internal/hardware/rates_test.go; the generated hardware references regenerated.

## EXPECTATION
- archgm hardware check passes with the new fields; a disk model without iops, or a line with an out-of-range mbps, is refused with its own message.
- Every v0.4 scenario's canonical JSON is unchanged.
