---
id: rule_felt_on_whole_customer_state
status: DRAFT
layer: BUSINESS
version: 0.3
priority: 2
human_name: Felt or unnoticed on the whole customer state
parents:
  - [[req_validator]]
  - [[rule_felt_or_unnoticed_by_ablation]]
type: RULE
tags: [v0.3, validator, events, customer-model]
dependents: []
---

# Felt or unnoticed on the whole customer state

## INTENT
Whether customers felt an event is judged on everything they remember and do, in every segment.

## THE RULE / LOGIC
The ablation comparison reads each segment's whole customer state. Unnoticed holds when, at every minute, every segment's state is bit-identical in both runs (satisfaction stock and memories, accumulators, customers, accounts and their term means, delay lines), the reputation too, and the ledger is the same. Felt holds when some segment's remembered satisfaction differs by at least 0.01 at some minute, or a customer count, the customers not won (by at least one), an account or a ledger entry differs; so a marketing push whose prospects all turn away is felt, by what it failed to win. In between, the event is refused as ambiguous. For the simplest models the remembered satisfaction is the stock, so their verdicts do not change.

## TECHNICAL INTERFACE
Validator stage felt or unnoticed; each event's felt measurement in the report.

## EXPECTATION
- first-server's verdicts are unchanged.
- A crash at night for one segment and in office hours for another is felt.
- An event that changes only a delay line's content is not unnoticed.
