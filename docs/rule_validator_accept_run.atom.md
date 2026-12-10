---
id: rule_validator_accept_run
status: DRAFT
version: 0.3
priority: 2
human_name: The accept run of an offer
layer: BUSINESS
tags: [v0.3, validator, offers]
parents:
  - [[req_offers]]
  - [[req_validator]]
dependents:
  - [[specification_accept_run_entry_point]]
type: RULE
---

# The accept run of an offer

## INTENT
The game master sees what accepting an offer does before a player does.

## THE RULE / LOGIC
An opportunity declares expect: offered. It holds when the offer opens in the idle run and an accept run (the idle run with the offer accepted at the tick it opens; for a background offer, every occurrence accepted) runs to its end or to a loss without an engine error. The offer's ablation is measured and reported, never judged against felt or unnoticed. The report gives the accept run's outcome, reason, end and customers beside the idle run's, and an accept run that ends lost while the idle run does not is warned.

## TECHNICAL INTERFACE
Validator accept run per offer; the report's accept run summaries.

## EXPECTATION
An offer whose accept run raises an engine error is a finding; one that never opens in the idle run is a finding.
