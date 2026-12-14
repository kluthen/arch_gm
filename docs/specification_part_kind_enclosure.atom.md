---
id: specification_part_kind_enclosure
status: REVIEW
dependents: []
layer: ARCHITECTURE
version: 0.5
tags: [v0.5
parents:
  - [[rule_object_storage_kind]]
  - [[rule_site_storage_prices]]
type: SPECIFICATION
priority: 2
human_name: The enclosure part kind for a NAS
---

# The enclosure part kind for a NAS

## INTENT
A NAS's housing is a part of its own kind with a number of bays, so a site's object storage has a priced, lead-timed box that its disks sit in.

## THE RULE / LOGIC
- The part kinds registry gains enclosure: field bays (1 to 24); installed only in a site object-storage box, one per box; the box's array holds at most bays disks.
- It takes a price at order and a lead time; it has no life and no failure curve in v0.5 (its disks and power supplies fail).
- Starting models nas-2bay (2 bays, 300 dollars) and nas-4bay (4 bays, 600 dollars) are added without disks, each value with its source or a stated assumption (lead time 5 days).
- This specification covers the kind and its models; a scenario box's enclosure and the array's limit in play are the simulation chunk's.

## TECHNICAL INTERFACE
internal/content/part_kinds.go (the entry); hardware/nas-2bay.yaml and nas-4bay.yaml; internal/hardware check; generated hardware references.

## EXPECTATION
- archgm hardware check passes with nas-2bay and nas-4bay; an enclosure with 25 bays, or with a life or failure curve, is refused.
- An enclosure is refused in any box that is not a site object-storage box, and a second one in a box is refused.
- The kinds reference lists enclosure with its bays range.
