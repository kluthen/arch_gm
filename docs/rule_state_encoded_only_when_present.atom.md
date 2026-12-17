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
  - [[specification_hardware_state_section]]
  - [[specification_marketing_push_state]]
  - [[specification_offer_state]]
  - [[specification_push_prospects_lost_count]]
  - [[specification_shop_state]]
  - [[specification_signal_delay_lines]]
  - [[specification_sim_durability_save_parts]]
  - [[specification_state_back_edges_section]]
  - [[specification_state_data_section]]
  - [[specification_state_durability_section]]
  - [[specification_state_gates_section]]
  - [[specification_state_io_backlog_section]]
  - [[specification_state_optional_sections]]
  - [[specification_state_workloads_section]]
layer: BUSINESS
human_name: New state encoded only when present
---

# New state encoded only when present

## INTENT
New state that a game does not have is not part of its hash, so a game without a feature is untouched by it.

## THE RULE / LOGIC
The state encoding writes each new part of the state only for a scenario that has it; a part absent from a scenario's shape is not encoded at all. The encoded next billing keeps its meaning (the next 1st). The daily batch is a separate queue entry, encoded only when the scenario has day-level cash (an anniversary or contract_invoice segment, a last_working_day expense, or signals with refunds). The availability state is encoded only when the scenario has an unlock effect. The offers, accounts, delay lines, reputation and per-journey state are encoded only when the scenario has them. Every site and hardware state lives in one optional section, present only when the scenario has a hardware block; the box section is unchanged. This is kept on its merits: a game without a feature carries none of its bytes, and an earlier save that still replays to its checkpoints is a cheap proof the feature did not touch it. It is not owed to earlier saves: until v1.0, a change that finds it costly may re-record or replace them, with its reason logged.

## TECHNICAL INTERFACE
The state encoding and its hash; the daily checkpoints.

## EXPECTATION
A game whose scenario lacks a feature encodes no byte of that feature's state; the golden replays recorded before a mechanic reach their committed checkpoints under it, unless a logged re-recording replaced them.
