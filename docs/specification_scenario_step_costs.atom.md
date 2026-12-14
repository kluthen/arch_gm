---
id: specification_scenario_step_costs
status: REVIEW
layer: ARCHITECTURE
version: 0.5
priority: 2
human_name: The costs a step declares
dependents: []
type: SPECIFICATION
tags: [v0.5,architecture,scenario-format,io,memory]
parents:
  - [[rule_kind_gives_resources_step_gives_costs]]
  - [[rule_step_memory_cost]]
---

# The costs a step declares

## INTENT
A step says what one call costs on each resource its box's kind has, with the defaults that make an old step cost what it did.

## THE RULE / LOGIC
- A step gains optional mem_mb (memory held while in flight; absent, the box's memory per in-flight request), io_ops (disk operations per call, 0), io_kb (size of each operation, 16) and writes_kb (data added per admitted call, 0). cpu_ms stays required at a kind with a processor and is refused at object storage.
- Each field is held with its default filled in and written in the canonical JSON only when it departs from the default.
- Stage 3 refuses a cost on a resource the box's kind lacks, read from the kind's resource profile: cpu_ms or mem_mb at object storage, io_ops or io_kb at a server, writes_kb at a server. io_ops is required at object storage, absent or 0 refused cost_required, as cpu_ms is at a kind with a processor; writes_kb is refused at object storage, whose kind holds no data of its own (cost_not_for_kind), and at a database that declares no data (writes_without_data), each on the step's field. A journey's and a workload's steps are checked alike.

## TECHNICAL INTERFACE
internal/scenario/types.go (step), decode.go, semantics.go (the profile check), canonical.go; the step's parameter specification in internal/registry/params.go; schema regenerated.

## EXPECTATION
- A database step with io_ops 4 and writes_kb 2 loads; the same fields on a server step are refused naming the field and the kind.
- A step with no cost field beyond cpu_ms keeps its canonical JSON.
- A step at object storage without io_ops, or with it at 0, is refused cost_required; writes_kb at object storage is refused cost_not_for_kind, and at a database that declares no data, writes_without_data.
