---
id: specification_object_storage_component
status: DRAFT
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
- Its offer in the cloud is a size for object_storage carrying iops (5,500), mb_s (1,000) and price_gb_month (0.023); it has no vCPUs, memory, disk or monthly price, and its capacity is unbounded. A site's NAS has no size: its rates come from the array's disks.
- latency_ms is a parameter of the box, not of the size: 20 by default, 1 on a site (the site's 1 is not yet applied: it defaults to 20 wherever the box stands). It is the fixed first-byte latency per call and uses no capacity; the flow reads it as the call's extra response time.
- It is a leaf in a call tree and may start a customer journey; it makes no calls.
- The defaults are left out of the canonical JSON. Billing per GB-month and the site's array are the durability and hardware chunks'.

## TECHNICAL INTERFACE
internal/content/object_storage.go (the entry, its size and box parameter specifications); internal/content/register.go (registration); the generated catalogue regenerated.

## EXPECTATION
- A scenario with an object storage box serving a static-file journey loads; a step at it with cpu_ms is refused.
- A cloud size for object_storage with iops, mb_s and price_gb_month loads; one with vCPUs, memory or a monthly price is refused.
- The box's latency_ms defaults to 20 and is written in the canonical JSON only when it departs from that.
- Its catalogue entry lists the size's iops, mb_s and price_gb_month and the box's latency_ms with their defaults.
