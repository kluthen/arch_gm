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
- Its offer in the cloud is a size carrying iops (default 5,500), mb_s (default 1,000) and latency_ms (default 20); capacity is unbounded in the cloud. On a site its rates come from the array's disks and its latency_ms defaults to 1.
- latency_ms is the fixed first-byte latency per call and uses no capacity; the flow reads it as the call's extra response time.
- It is a leaf in a call tree and may start a customer journey; it makes no calls.
- The defaults are left out of the canonical JSON. Billing per GB-month and the site's array are the durability and hardware chunks'.

## TECHNICAL INTERFACE
internal/content/object_storage.go (the entry and its parameter specification); internal/content/register.go (registration); the generated catalogue regenerated.

## EXPECTATION
- A scenario with an object storage box serving a static-file journey loads; a step at it with cpu_ms is refused.
- Its catalogue entry lists iops, mb_s and latency_ms with their defaults.
