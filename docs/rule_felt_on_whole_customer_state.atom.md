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
The ablation comparison reads each segment's whole customer state, at every minute's end. Unnoticed holds when, at every minute, the customers' whole state is bit-identical in both runs (every segment's satisfaction stock and memories, accumulators, customers, won, lost and not won, active flags, accounts with their term means, delay lines and pushes, and the reputation) and the cash is the same: the ledger is compared through the cash at minute ends. Felt holds when some segment's remembered satisfaction differs by at least 0.01 at some minute, or a customer count, the customers not won (by at least one), an account's outcome or the cash differs; so a marketing push whose prospects all turn away is felt, by what it failed to win. Accounts are compared by outcome: a difference in an account's term means alone, with every outcome the same, is barely felt. In between, the event is refused as ambiguous. For the simplest models the remembered satisfaction is the stock, so their verdicts do not change. An offer is measured this way and never judged: its accept run says what it does.

## TECHNICAL INTERFACE
Validator stage felt or unnoticed; each event's felt measurement in the report. The whole state is read as one hash, Game.CustomerStateHash (internal/sim/result_reads.go), over the segments' figures and the optional sections listed in customerSections (internal/sim/validator_reads.go): a customer-state section added to the state later must join that list, or the comparison stops seeing it.

## EXPECTATION
- first-server's verdicts are unchanged.
- A crash at night for one segment and in office hours for another is felt.
- An event that changes only a delay line's content is not unnoticed.
