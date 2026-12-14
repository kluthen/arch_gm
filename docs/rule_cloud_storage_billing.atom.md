---
id: rule_cloud_storage_billing
status: STABLE
human_name: Cloud object storage is billed by the month's mean size
tags: [v0.5,durability,economy]
type: RULE
layer: BUSINESS
version: 0.5
priority: 2
parents:
  - [[req_data_durability]]
  - [[req_economy]]
dependents:
  - [[specification_state_data_section]]
  - [[specification_v05_view_documents]]
---

# Cloud object storage is billed by the month's mean size

## INTENT
Storage has a price that grows with what is kept.

## THE RULE / LOGIC
Cloud object storage is billed per GB-month on the month's mean stored size, averaged from the stored GB-days summed at 00:00 UTC each day, over the month's days (a month begun mid-way so pays its share), and rounded down to the micro-unit, and charged with the hosting on the 1st: $0.023 by default; a game master may offer a specialist tier at $0.008 or an infrequent-access tier at $0.0125. There are no request fees, no minimum-retention penalties and no retrieval fees. The ledger kind is storage, one line per storage box. Before the 1st the costs block shows the charge so far as a month-to-date estimate (the month's stored GB-days so far, over the month's days, times the price), marked as an estimate, beside the price per GB-month; it shows from the first 00:00 counted in the month.

## TECHNICAL INTERFACE
Ledger kind storage; costs block.

## EXPECTATION
- The bill's storage line equals the month's mean stored GB times the price.
