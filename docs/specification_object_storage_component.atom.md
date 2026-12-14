---
id: specification_object_storage_component
status: REVIEW
parents:
  - [[rule_object_storage_kind]]
dependents: []
human_name: The object storage component entry
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
priority: 2
tags: [v0.5,architecture,registries,object-storage]
---

# The object storage component entry

## INTENT
Object storage is one more registry entry beside server and database, with its own profile and sizes, so the engine plays it without naming it.

## THE RULE / LOGIC
- The component registry gains object_storage, in its own file in internal/content, its profile input/output and space only (no processor, no memory).
- Its offer in the cloud is a size for object_storage carrying iops (5,500), mb_s (1,000) and price_gb_month (0.023); it has no vCPUs, memory, disk or monthly price, and its capacity is unbounded. A site's NAS names a size as every site box does, but takes nothing from it: its capacity, iops and mb_s come from the array's disks, and its price_gb_month is never charged (the validator warns when it is not 0).
- latency_ms is a parameter of the box, not of the size: 20 by default in the cloud, 1 on a site: the entry's SiteDefaults give a box on a site 1 when it leaves the field out, and the canonical JSON leaves it out at 1 on a site and at 20 in the cloud. It is the fixed first-byte latency per call and uses no capacity; the flow reads it as the call's extra response time.
- It is a leaf in a call tree and may start a customer journey; it makes no calls.
- The defaults are left out of the canonical JSON. Object storage holds only copies in v0.5, so no step adds data to it; a NAS's enclosure and array are the hardware chunks' (specification_part_kind_enclosure), and cloud storage is billed per GB-month (rule_cloud_storage_billing).

## TECHNICAL INTERFACE
internal/content/object_storage.go (the entry, its size and box parameter specifications); internal/content/register.go (registration); the generated catalogue regenerated.

## EXPECTATION
- A scenario with an object storage box serving a static-file journey loads; a step at it with cpu_ms is refused.
- A cloud size for object_storage with iops, mb_s and price_gb_month loads; one with vCPUs, memory or a monthly price is refused.
- The box's latency_ms defaults to 20 in the cloud and 1 on a site, and is written in the canonical JSON only when it departs from its default there; a site box without it adds 1 ms per call, a cloud one 20 ms.
- Its catalogue entry lists the size's iops, mb_s and price_gb_month and the box's latency_ms with their defaults.
