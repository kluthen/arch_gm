---
id: rule_third_party_events_lost_when_rejected
status: STABLE
human_name: A third party's rejected events are lost
tags: [v0.5,workloads,third-party]
version: 0.5
parents:
  - [[req_more_boxes]]
dependents:
  - [[specification_scenario_third_parties]]
type: RULE
layer: BUSINESS
priority: 2
---

# A third party's rejected events are lost

## INTENT
A partner's webhooks that the service cannot take are gone, and the partner does not wait.

## THE RULE / LOGIC
Inbound events from a third party that are rejected are lost and counted per third party; the sender does not retry, and the loss has no ledger or customer effect of its own. The count is a minute integral of the third party's arrivals times the share not admitted. Retries, events tied to invoices and a partner's SLA are later releases'.

## TECHNICAL INTERFACE
Omniscient observable third_party.<id>.lost: the last minute's lost events, no data before the first minute ends.

## EXPECTATION
- When the box a webhook enters saturates, third_party.<id>.lost rises and no money or customers move because of it.
