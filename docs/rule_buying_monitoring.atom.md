---
id: rule_buying_monitoring
status: DRAFT
layer: BUSINESS
version: 0.6
priority: 2
tags: [v0.6, monitoring]
dependents: []
type: RULE
human_name: Buying monitoring
parents:
  - [[req_monitoring]]
---

# Buying monitoring

## INTENT
The player sees what a purchase costs and watches before paying.

## THE RULE / LOGIC
- Bought monitoring: the player picks the host, a server or a database. Before confirming they see the price, the setup time, the boxes it would watch and the CPU and memory it would use there. One installation per host; a second one on another box is allowed, which is how one watches the watcher.
- A service: the player lists the boxes. Watching more boxes later is another purchase; a box already watched by the same product is refused.
- At most 16 installations at once.
- Too little cash never refuses a purchase: it goes through and is booked, as a hardware order is, and the usual cash checks follow, bankruptcy below the overdraft included.
- Too little memory on the host is the player's risk: the purchase shows the figure and does not refuse it.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- A purchase with too little cash succeeds and is booked.
- A second installation on the same host is refused.
