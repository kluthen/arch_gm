---
id: rule_hardware_ledger_entry_kinds
status: DRAFT
tags: [v0.4, economy, ledger, hardware]
parents:
  - [[req_economy]]
  - [[req_sites_and_hardware]]
dependents:
  - [[specification_spares_and_orders_state]]
type: RULE
layer: BUSINESS
priority: 2
human_name: Ledger entry kinds for hardware
version: 0.4
---

# Ledger entry kinds for hardware

## INTENT
Owning hardware costs at its own moments: a purchase, a trip, a technician, a monthly fee.

## THE RULE / LOGIC
The ledger gains: hardware_purchase, when an order is placed, price × count, in full (no depreciation); travel, when a trip starts; remote_hands_fee and contractor_fee, at an intervention; service_fee, for internet lines and support contracts, monthly on the 1st for the month starting, with the recurring expenses. Service fees follow the recurring expenses' rule: what fell due at the start was settled before the game, so the start's month is not charged; a line subscribed during play pays from the first 1st after the internet service provider installs it. The upcoming 30 days list the service fees.
A fee is the price when subscribed: the scenario's for a line or a contract there at the start, the shop's on the day for a line installed in play; a catalogue_change never reprices a running one. A line's fee is labelled with its model's label and its site's, a contract's with its model's and its box's.

## TECHNICAL INTERFACE
Ledger kinds hardware_purchase, travel, remote_hands_fee, contractor_fee, service_fee; upcoming kind service_fee.

## EXPECTATION
- The balance still equals the starting cash plus the sum of every ledger entry, the new kinds included.
- A support contract at 25.00 a month books a service_fee of 25.00 on each 1st after the start, none for the start's month.
- A line subscribed on the 10th books its first service_fee on the first 1st after its installation, none before.
- A line installed after a catalogue_change of its price pays the new price; one installed before keeps the old.
