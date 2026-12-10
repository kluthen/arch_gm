---
id: rule_part_failure_drawn_once_at_install
status: DRAFT
version: 0.4
priority: 2
parents:
  - [[req_deterministic_simulation]]
  - [[req_parts_and_failures]]
dependents:
  - [[specification_hardware_instants_queue]]
  - [[specification_hardware_state_section]]
  - [[specification_part_failure_draw]]
  - [[specification_run_without_drawn_failures]]
layer: BUSINESS
human_name: A part draws its failure once per generation
tags: [v0.4, hardware, failures, determinism]
type: RULE
---

# A part draws its failure once per generation

## INTENT
Failures stay reproducible and independent, every repair gives the part a fresh draw, and a tick costs nothing more when nothing fails.

## THE RULE / LOGIC
Each part draws its failure instant once per generation, on its own random stream part:<id>:<generation>, the generation counting that slot's repairs, so a repair never shifts another part's draw. The first generation draws at the start for the parts present then. Every repair starts a new generation with a new draw: a swap, an install, and every resolved ticket that fixes something (the internet service provider restoring a line, the landlord their gear, the vendor replacing a part). A replaced part is installed at that instant (age 0); a restored line or landlord's device keeps its install date, its draw starting from its current age. One uniform u gives E = −ln(1 − u); the engine walks the model's curve for the preset from the part's age, each band's hazard being h = −ln(1 − afr/100) per year (for a line, h = per_year), until the accumulated hazard reaches E; that instant is the failure, or none if it falls past the game's end. The arithmetic follows the engine's determinism rules. No hazard changes during play, so there is no other redraw. Each tick compares the clock with the earliest pending hardware instant (failures, deliveries, arrivals, rebuild ends, ticket resolutions, power returning, outages ending).

## TECHNICAL INTERFACE
Random stream part:<id>:<generation>; the omniscient view's next failure instants.

## EXPECTATION
- The same seed gives the same failure instants; swapping one part leaves every other part's failure instant unchanged.
- A curve walk checked against hand-worked instants gives those instants.
- A line restored by its ticket draws its next failure from its current age, not from zero.
