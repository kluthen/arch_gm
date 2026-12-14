---
id: rule_line_rate_for_bulk_transfers
status: STABLE
type: RULE
priority: 2
tags: [v0.5,network,bulk]
parents:
  - [[req_more_boxes]]
dependents:
  - [[specification_hardware_rate_fields]]
  - [[specification_sim_transfers]]
layer: BUSINESS
version: 0.5
human_name: Lines have a rate for bulk transfers
---

# Lines have a rate for bulk transfers

## INTENT
A backup over a slow line takes hours; requests are small enough not to care.

## THE RULE / LOGIC
A line has a rate in Mbit/s used only by bulk transfers (backups, restores and tests): a line leaving a site takes its internet line model's rate, a line between two boxes of one site its switch model's rate (default 1,000), and a cloud line 1,000. Requests use no bandwidth. A saturated line slows transfers and leaves requests unaffected.

## TECHNICAL INTERFACE
Internet line and switch model field mbps.

## EXPECTATION
- Two transfers on one line each get half its rate.
- A saturated line never rejects a customer request.
