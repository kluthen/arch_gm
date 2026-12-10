---
id: rule_state_encoded_only_when_present
status: DRAFT
tags: [v0.3, v0.4, determinism, replay, compatibility]
type: RULE
version: 0.4
priority: 2
parents:
  - [[req_deterministic_simulation]]
  - [[rule_golden_replays]]
dependents:
  - [[specification_availability_state]]
  - [[specification_background_occurrences]]
  - [[specification_conditional_event_state]]
  - [[specification_contract_account_state]]
  - [[specification_daily_batch_queue_entry]]
  - [[specification_marketing_push_state]]
  - [[specification_offer_state]]
  - [[specification_signal_delay_lines]]
  - [[specification_state_optional_sections]]
layer: BUSINESS
human_name: New state encoded only when present
---

# New state encoded only when present

## INTENT
A save recorded before a later mechanic replays to the same checkpoints, because new state that a game does not have is not part of its hash.

## THE RULE / LOGIC
The state encoding writes each new part of the state only for a scenario that has it; a part absent from a scenario's shape is not encoded at all. The encoded next billing keeps its meaning (the next 1st). The daily batch is a separate queue entry, encoded only when the scenario has day-level cash (an anniversary or contract_invoice segment, a last_working_day expense, or signals with refunds). The availability state is encoded only when the scenario has an unlock effect. The offers, accounts, delay lines, reputation and per-journey state are encoded only when the scenario has them. Every site and hardware state lives in one optional section, present only when the scenario has a hardware block; the box section is unchanged. Should keeping this prove impossible, regenerating the golden replays is a ruling for the owner, never a chunk's choice, and the end states (customers, cash, ledger, result) must then still be shown identical.

## TECHNICAL INTERFACE
The state encoding and its hash; the daily checkpoints.

## EXPECTATION
The golden replays and whole-game saves recorded before these mechanics replay to their committed checkpoints, unchanged.
