---
id: specification_hardware_kind_registries
status: REVIEW
tags: [v0.4, architecture, hardware, registries]
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
parents:
  - [[req_hardware_catalogue]]
  - [[req_sites]]
  - [[rule_array_levels_and_states]]
  - [[rule_supplier_kinds]]
dependents: []
priority: 2
human_name: The hardware kind registries
---

# The hardware kind registries

## INTENT
What a kind of part, an array level, a kind of site and a kind of supplier is lives in the engine's registries, like every other name a scenario or the API can use, so the game master's references are generated from them and a later kind is an added entry.

## THE RULE / LOGIC
- Four registries join the registry set: PartKinds (disk, psu, switch, isp_line, ups, support_contract, removable_disk, enclosure), ArrayLevels (single, raid1, raid5), SiteKinds (office, shared) and SupplierKinds (landlord, isp, vendor), registered by the content package like the others, under the registry framework's rules: unique names, registration order, the lookup's refusal listing the known names, the documentation fields and the completeness check.
- A part kind's entry provides its kind's own fields, with their units and ranges, as its parameter specification, which the catalogue check reads to check a model file and from which the game master's reference of kinds is generated; behind its interface, where a part of that kind is installed (a box's array, as many as its level holds; a box; a site; or nowhere, for a support contract a box names) and how many one box or site holds, and which of a model's common fields the kind takes (a price at order or per month, a lead time, a life, a failure curve and its unit, a provider).
- An array level's entry gives the number of disks an array of that level holds, and how many of an array's disks, of that level and that many disks, may be failed with the array not lost (Tolerates(disks): single 0, raid1 all but one, raid5 1); a site kind's whether the site's switches and internet lines are the company's own or the landlord's.
- Every entry's implementation is a static value of its kind's own type, never nil, so the registry framework's completeness check holds for these registries as for the others. An interface starts with the data the scenario's checks read; a supplier kind's is empty until its behaviour is built. The behaviour of a kind in play (what failing does, a level's rebuild, a supplier kind's coverage and clock) is added to its interface by the change that builds that behaviour.

## TECHNICAL INTERFACE
internal/registry/registry.go: Set and NewSet with PartKinds, ArrayLevels, SiteKinds, SupplierKinds; internal/registry/engine.go: their entry interfaces (PartKind: Installed, Terms; ArrayLevel: Disks, Tolerates; SiteKind: OwnsNetwork; SupplierKind) and their value types (Installation, PartPlace, Count, PartTerms, CurveUnit); internal/content/part_kinds.go, array_levels.go, site_kinds.go, supplier_kinds.go; internal/content/register.go.

## EXPECTATION
- Every entry of the four registries passes the completeness check and its registry's documentation test.
- A model file naming a kind the part kinds registry does not know is refused with the list of known kinds.
- The catalogue check's fields and ranges for a kind are the ones its part kind entry declares.
