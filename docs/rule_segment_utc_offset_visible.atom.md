---
id: rule_segment_utc_offset_visible
status: STABLE
parents:
  - [[req_player_view]]
dependents:
  - [[entity_state_document]]
type: RULE
layer: BUSINESS
version: 0.2
priority: 2
human_name: A segment's UTC offset is visible
tags: [v0.2, api, visibility, calendar]
---

# A segment's UTC offset is visible

## INTENT
The player can read the customers' business hours, because where its customers are is something the business knows.

## THE RULE / LOGIC
Each segment in the player view carries its UTC offset (for example +01:00). The segment's activity tables and journey parameters stay hidden.

## TECHNICAL INTERFACE
The segments' utc_offset field in the player view.

## EXPECTATION
Every segment in the player view has its UTC offset, and no activity table or journey parameter appears.
