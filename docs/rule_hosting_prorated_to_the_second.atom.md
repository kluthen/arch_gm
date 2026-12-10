---
id: rule_hosting_prorated_to_the_second
status: STABLE
type: RULE
priority: 2
parents:
  - [[req_economy]]
layer: BUSINESS
version: 0.4
human_name: Hosting is pro-rated to the second
tags: [v0.1, economy, billing]
dependents:
  - [[module_ledger]]
  - [[module_money]]
---

# Hosting is pro-rated to the second

## INTENT
A box costs exactly what it was used for, and a resize is paid from the second it applies.

## THE RULE / LOGIC
Every tick, each box with no site adds one second to the usage meter of the size it is billed at in that tick (its current size; during a resize, the new size), so a resize applied at tick n bills the new size from tick n. At billing, the charge for the month just ended is, per size used: price_per_month × seconds used / seconds in that calendar month, computed in integers, divided once and rounded down to the micro-unit. A full month costs exactly the size's monthly price, whatever the month's length. The meters start at tick 0: hosting before the start is outside the game. A box on a site meters nothing.

## TECHNICAL INTERFACE
hosting_charge ledger entries, one per box with no site.

## EXPECTATION
A box kept at one size for a whole month is charged exactly its monthly price in a 28- and in a 31-day month; a mid-month resize is charged per second at each size.
