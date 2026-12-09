---
id: rule_box_billed_in_every_state
status: REVIEW
tags: [v0.1, economy, billing, box-states]
type: RULE
version: 0.1
parents:
  - [[req_economy]]
dependents: []
layer: BUSINESS
priority: 2
human_name: A box is billed in every state
---

# A box is billed in every state

## INTENT
A crashed machine still costs money: the provider still runs it.

## THE RULE / LOGIC
A box is billed in every state, up, down, restarting or resizing; while resizing it is billed at its new size.

## TECHNICAL INTERFACE
Usage meters and hosting_charge entries.

## EXPECTATION
A box down for a whole month is charged its full monthly price.
