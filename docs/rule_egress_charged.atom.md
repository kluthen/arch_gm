---
id: rule_egress_charged
status: STABLE
type: RULE
version: 0.5
priority: 2
tags: [v0.5,durability,economy]
dependents: []
layer: BUSINESS
human_name: Egress is charged
parents:
  - [[req_data_durability]]
  - [[req_economy]]
---

# Egress is charged

## INTENT
Moving data out of the cloud to a site costs money, which a good policy accounts for.

## THE RULE / LOGIC
Data leaving the cloud for a site costs $0.09 per GB after 100 GB free each calendar month, charged as it moves; data into the cloud and within it is free. The ledger kind is egress.

## TECHNICAL INTERFACE
Ledger kind egress.

## EXPECTATION
- The 101st GB of a month leaving the cloud is the first charged.
