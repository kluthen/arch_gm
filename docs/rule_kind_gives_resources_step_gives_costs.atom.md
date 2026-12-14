---
id: rule_kind_gives_resources_step_gives_costs
status: STABLE
layer: BUSINESS
version: 0.5
human_name: The kind gives the resources, the step gives the costs
parents:
  - [[req_hardware_catalogue]]
  - [[req_more_boxes]]
dependents:
  - [[specification_component_resource_profile]]
  - [[specification_scenario_step_costs]]
type: RULE
priority: 2
tags: [v0.5,resources]
---

# The kind gives the resources, the step gives the costs

## INTENT
A call costs what the box has to spend: a database spends disk, a server does not.

## THE RULE / LOGIC
Each component kind declares its resources: a server has processor and memory, with no queued disk input/output (its image moves at its system disk's rate); a database has processor, memory, disk input/output and disk space; object storage has disk input/output and disk space only. A step declares its costs per call: cpu_ms (required at a kind with a processor, refused at object storage), mem_mb (default the box's memory per in-flight request), io_ops (default 0), io_kb (size of each operation, default 16) and writes_kb (data added per admitted call, default 0). Not yet enforced: io_ops is required at object storage, whose call meets only the I/O queue, and writes_kb is refused at object storage and at a database that declares no data, object storage holding only copies in v0.5. A cost on a resource the kind lacks is refused by the validator.

## TECHNICAL INTERFACE
Registry resource profile per kind; step fields.

## EXPECTATION
- A step with io_ops at a server, or cpu_ms at object storage, is refused.
- A step with no new field costs what it did.
