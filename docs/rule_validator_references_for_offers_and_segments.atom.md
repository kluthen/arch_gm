---
id: rule_validator_references_for_offers_and_segments
status: DRAFT
parents:
  - [[req_validator]]
  - [[rule_validator_reference_checks]]
dependents: []
version: 0.3
priority: 2
human_name: Validator references for segments, contracts and offers
tags: [v0.3, validator]
type: RULE
layer: BUSINESS
---

# Validator references for segments, contracts and offers

## INTENT
A scenario with several segments, contracts and offers that names things inconsistently never reaches a run.

## THE RULE / LOGIC
The references and semantics stage also checks: the topology with several segments; the account fields; every offer effect's references (segments, boxes, sizes in the catalogue and their for, action kinds; a segment to activate declared inactive and activated by at most one offer; an add_account's segment a contract segment active at the start or activated by an earlier effect of the same offer; no add_account in an offer with a background timing, each of whose occurrences would add the same account; each box's base_mem_mb against the sizes an offer may unlock), and an inline objective validated as a scenario objective; accept_offer and decline_offer both listed in availability.actions when there is an opportunity event; for account_renews in the file, a renewal in [start, end), and no on or during on account_renews; a marketing push's target a self_serve segment; event targets required or refused by kind, and expect allowed by kind; refund_share 0 on a contract segment; at least one segment active at the start; and the input limits.

## TECHNICAL INTERFACE
Validator findings with path, line and code at the references stage.

## EXPECTATION
Each check has an invalid fixture rejected with its expected finding.
