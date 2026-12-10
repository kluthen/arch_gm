---
id: rule_box_billed_in_every_state
status: STABLE
tags: [v0.1, economy, billing, box-states]
type: RULE
version: 0.4
parents:
  - [[req_economy]]
dependents: []
layer: BUSINESS
priority: 2
human_name: A rented box is billed in every state
---

# A rented box is billed in every state

## INTENT
A crashed machine still costs money: the provider still runs it. Hardware the company owns is paid for differently, when it is bought.

## THE RULE / LOGIC
A box with no site, rented from a provider, is billed in every state, up, down, restarting or resizing; while resizing it is billed at its new size. A box on a site is owned hardware and is never billed hosting.

## TECHNICAL INTERFACE
Usage meters and hosting_charge entries.

## EXPECTATION
A box with no site down for a whole month is charged its full monthly price. A site box books no hosting_charge.
