---
id: specification_hardware_kind_registries
status: DRAFT
tags: [v0.4, architecture, hardware, registries]
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.4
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
- Four registries join the registry set: PartKinds (disk, psu, switch, isp_line, ups, support_contract), ArrayLevels (single, raid1, raid5), SiteKinds (office, shared) and SupplierKinds (landlord, isp, vendor), registered by the content package like the others, under the registry framework's rules: unique names, registration order, the lookup's refusal listing the known names, the documentation fields and the completeness check.
- A part kind's entry provides its kind's own fields, with their units and ranges, which the catalogue check reads to check a model file and from which the game master's reference of kinds is generated, and where a part of that kind is installed (a box's array, a box, or a site).
- An entry first carries its name, its documentation and that data; the behaviour of a kind in play (what failing does, a level's tolerance and rebuild, a site kind's network ownership, a supplier kind's coverage and clock) is added to its entry, behind the registry's interface, by the change that builds that behaviour.

## TECHNICAL INTERFACE
internal/registry/registry.go: Set and NewSet with PartKinds, ArrayLevels, SiteKinds, SupplierKinds; internal/registry/engine.go: their entry interfaces; internal/content/part_kinds.go, array_levels.go, site_kinds.go, supplier_kinds.go; internal/content/register.go.

## EXPECTATION
- Every entry of the four registries passes the completeness check and its registry's documentation test.
- A model file naming a kind the part kinds registry does not know is refused with the list of known kinds.
- The catalogue check's fields and ranges for a kind are the ones its part kind entry declares.
