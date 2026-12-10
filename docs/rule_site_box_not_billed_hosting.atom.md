---
id: rule_site_box_not_billed_hosting
status: DRAFT
dependents: []
type: RULE
tags: [v0.4, sites, economy, billing]
layer: BUSINESS
version: 0.4
priority: 2
human_name: A site box is owned, not billed hosting
parents:
  - [[req_economy]]
  - [[req_sites]]
---

# A site box is owned, not billed hosting

## INTENT
A server in the office is the company's own: it costs what was paid for it, not a monthly rent.

## THE RULE / LOGIC
A box with no site is the rented box it always was: billed by its size, in every state. A box on a site is owned hardware: it is not billed hosting, and its capacity still comes from its size. The engine core assumes no box is a cloud machine. The game master may still set rent or electricity as recurring expenses.

## TECHNICAL INTERFACE
Hosting meters and hosting_charge entries, for boxes with no site only.

## EXPECTATION
- A scenario whose only boxes stand on sites books no hosting_charge and shows no unbilled hosting.
- A cloud box beside a site box is billed exactly as before.
