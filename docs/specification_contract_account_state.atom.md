---
id: specification_contract_account_state
status: REVIEW
parents:
  - [[req_contract_segments]]
  - [[rule_renewal_by_draw]]
  - [[rule_renewal_outcome]]
  - [[rule_state_encoded_only_when_present]]
dependents: []
layer: ARCHITECTURE
version: 0.3
priority: 2
tags: [v0.3, customer-model, contracts, state-encoding]
type: SPECIFICATION
human_name: A contract account's state
---

# A contract account's state

## INTENT
Every contract account that has been in the game is part of the game state from its first tick to the end, with what a renewal and the view need, so an account's renewal, its loss and its replay come from the state alone.

## THE RULE / LOGIC
- A contract segment holds its accounts in a list in the state: the file's accounts in file order, then the accounts offers add, in acceptance order (specification_offer_effects_registry). The list only grows: an account that leaves stays in it, with status lost, to the end.
- An account's fixed fields (id, label, users, contract_value, term_months, invoicing, payment_terms_days) come from the scenario: each account in the state names its origin, its index among the file's accounts of the segment, or the event and effect index of the offer that added it, and the fields are read from there, never copied into the encoding.
- An account's changing fields: its status (active or lost); its current term's start (seconds from the scenario's start, negative for a term started before it); the renewals decided for it, which is also the number of values drawn from its stream renewal:<segment>:<account>; its R_term accumulator, a sum of R and a count of minutes over the current term; the invoices of the current term issued so far (specification_contract_invoices_state); its outlook for the current term (none, on_track or at_risk; none again once lost); and, once lost, the tick it was lost at and its cause (unhappy or other).
- Its renewal instant is derived: the current term's start plus term_months calendar months, the day of the month clamped to the month's last day.
- The account's stream is built from the scenario's seed and its key when the game is built, and nothing but its renewal draws from it. A restored state rebuilds it by drawing as many values as the account's renewals decided.
- The segment's figures follow from its active accounts and are recomputed whenever an account's status changes or an account joins; a contract segment not active holds 0 customers, 0 users and no MRR, and its accounts are not stepped (no notice, renewal or invoice) while it waits: its customers, the count of active accounts; its users, the sum of their users, which takes the place of customers in its journeys' arrivals and in its signals' n; its MRR, the sum of their contract_value divided by 12, rounded down to the micro-unit. A lost account's users make no traffic from the tick it is lost at.
- R_term accumulates at the satisfaction stage of the segment's minute (specification_segment_minute_pipeline), after the satisfaction model has run: when the segment's E_s is at least 1e-9, every active account adds the segment's R to its sum and one to its count. R is S under asymmetric_stock. R_term is the sum over the count, or R itself when the count is 0.
- A renewed account's term starts at its renewal instant: its accumulator and count go back to 0, its issued invoices to 0 and its outlook to none.
- A file account's started must be at or before the scenario's start and its renewal instant strictly after it, so every file account is in its current term at the start and no renewal falls at the start itself; stage 3 refuses any other with account_not_in_term. The customer-minutes of bad service of a contract segment count its accounts, as its customers.
- Encoding: an optional section, present when the scenario has a contract segment, registered after the sections already registered. For each contract segment in scenario order, the length of its account list, then each account: its origin (two integers), its status, its term's start, its renewals decided, its R sum and count, its invoices issued, its outlook, its lost tick (-1 while active) and its cause. Decoding refuses a value out of range (among them an origin other than the file's, a term's start its renewals decided do not give, an issued count other than the schedule's at the tick, an active account whose renewal is past) and rebuilds the streams, the renewals' instants and the segment's figures.

## TECHNICAL INTERFACE
internal/sim/market/accounts.go: the accounts' state; internal/sim/market/accounts_step.go: the segment's figures recomputed from it and the R_term accumulation, called from the satisfaction stage in internal/sim/market/market_front.go; internal/sim/market_sections.go: the accounts' optional section, registered in internal/sim/encode.go's list; internal/customers/contract.go: the contract kind's per-account arithmetic; internal/content/contract.go: the kind's registry entry.

## EXPECTATION
- A game with one contract segment encodes its accounts after the sections registered before them, and restores, directly and through a snapshot, to a state that re-encodes to the same bytes and draws the same next renewal value.
- A minute in which the segment had no traffic leaves every account's R_term count unchanged.
- An account lost at its renewal stays in the state with status lost, its tick and its cause; the segment's customers, users and MRR no longer count it.
- A scenario without a contract segment encodes byte for byte as before.
