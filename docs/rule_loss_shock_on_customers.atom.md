---
id: rule_loss_shock_on_customers
status: STABLE
tags: [v0.5,durability,customers,customer-model]
version: 0.5
priority: 2
parents:
  - [[req_data_durability]]
  - [[req_full_customer_model]]
dependents:
  - [[specification_sim_losses]]
type: RULE
layer: BUSINESS
human_name: What customers feel of a data loss
---

# What customers feel of a data loss

## INTENT
Lost work is felt, in proportion to how much and how old, as when five hours of data were lost in a real incident.

## THE RULE / LOGIC
While restoring, the box serves nothing (downtime, as any box down). A lost share fails that share of the calls at the data's box. When a loss settles, customers feel a shock of size b = min(1, hours lost / 24 times the share), hours lost and share being the achieved RPO's; a loss settled without a restore has b equal to the share. Every segment with a journey whose call tree has a step at the data's box feels it. It enters the customer model as the minute's loss, read whether or not the minute has traffic and applied after the minute's fades and stock move: under asymmetric_stock the stock is multiplied by (1 - b/2); under peak_end the same, the worst episode rises to at least b (not scaled by who was there: everyone's data) and one grievance is added. Tickets rise in proportion to b. Several losses settled in one minute apply in loss order.

## TECHNICAL INTERFACE
Minute input of the customer model.

## EXPECTATION
- A deletion restored from a nightly copy settles with its RPO's shock and customers feel it.
