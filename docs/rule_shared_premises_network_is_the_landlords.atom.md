---
id: rule_shared_premises_network_is_the_landlords
status: DRAFT
dependents: []
layer: BUSINESS
version: 0.4
priority: 2
tags: [v0.4, sites, repairs]
parents:
  - [[req_sites]]
type: RULE
human_name: On shared premises the network is the landlord's
---

# On shared premises the network is the landlord's

## INTENT
On shared premises the landlord's network is not the player's: when it fails, the player opens a ticket and waits.

## THE RULE / LOGIC
On a shared site every switch and internet line listed on the site is the landlord's: not in the player's asset inventory as owned, and the player cannot swap, order or install network gear there. They are repaired by the landlord, on a repair ticket only, the landlord being the site's supplier, on the landlord's repair clock. A UPS on shared premises is the player's own, for the player's boxes.

## TECHNICAL INTERFACE
Site kind shared; open_ticket on a landlord's part.

## EXPECTATION
- On a shared site the landlord's switch offers open_ticket and never swap_part.
- A scenario placing the player's own network gear on a shared site is refused.
