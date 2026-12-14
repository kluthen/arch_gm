---
id: specification_component_resource_profile
status: REVIEW
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
priority: 2
human_name: A component kind declares its resource profile
tags: [v0.5,architecture,registries,io,memory]
parents:
  - [[rule_disk_io_is_a_queue]]
  - [[rule_kind_gives_resources_step_gives_costs]]
---

# A component kind declares its resource profile

## INTENT
What a kind of box has to spend (processor, memory, disk input/output, disk space) lives in its registry entry, so the validator and the flow read it and a later kind is an added entry.

## THE RULE / LOGIC
- Each component entry exposes a resource profile: whether it has a processor queue, a memory model, a disk input/output queue and disk space. server: processor and memory; database: processor, memory, input/output and space; object_storage: input/output and space only.
- A size of a server or database gains iops (default 3,000) and mb_s (default 125), the cloud volume's baseline; a size's other fields are unchanged. Both are written in the canonical JSON only when they depart from the default.
- The profile also says whether a box of the kind on a site stands in a housing part (Housed: object_storage's NAS, in an enclosure), and the kind's SiteDefaults, the defaults of some of its parameters for a box on a site in place of the entry's (object_storage's latency_ms: 1 on a site, 20 in the cloud).
- The validator's refusal of a cost on a resource a kind lacks, and the flow's choice of which queues a box has, read the profile and never a kind's name.

## TECHNICAL INTERFACE
internal/registry/engine.go (Component.Profile() and the Profile type, BoxSpec.LatencyMs), internal/content/component.go and object_storage.go (the entries' profiles), server.go and database.go (the sizes' parameters), internal/registry/params.go (the size's parameter specification); Entry — internal/registry/registry.go; the generated catalogue regenerated.

## EXPECTATION
- A step cost at object_storage that its profile lacks is refused by reading the profile.
- A cloud size without iops or mb_s plays with 3,000 and 125 and keeps its canonical JSON.
