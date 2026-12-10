---
id: rule_supplier_kinds
status: DRAFT
tags: [v0.4, repairs, suppliers, registries]
parents:
  - [[req_supplier_interface]]
  - [[rule_repair_clocks]]
type: RULE
dependents:
  - [[specification_hardware_kind_registries]]
  - [[specification_suppliers_and_tickets_state]]
layer: BUSINESS
version: 0.4
priority: 2
human_name: Supplier kinds
---

# Supplier kinds

## INTENT
Who to call for a broken part follows from where it stands and what the company pays for.

## THE RULE / LOGIC
Supplier kinds are a registry; the set the API names is an open string, so a later kind is not a breaking change. The kinds: landlord, one per shared site, labelled by the site's landlord label, covering the site's switches and internet lines, on the landlord's repair clock; isp, one per internet line model in use, labelled by the model's provider (its label by default), covering the lines of that model, on the model's repair clock; vendor, one per support contract model in use, labelled by the model's provider (its label by default), covering every part of the boxes the contract covers, on the model's response clock.

## TECHNICAL INTERFACE
Supplier kind: an open string, known values landlord, isp, vendor; a part model's optional provider field.

## EXPECTATION
- A scenario with one shared site, two offices using the same line model and one support contract model has exactly three suppliers: a landlord, an isp and a vendor.
- A client meeting an unknown supplier kind does not fail.
