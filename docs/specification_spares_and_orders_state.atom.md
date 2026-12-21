---
id: specification_spares_and_orders_state
status: REVIEW
priority: 2
parents:
  - [[rule_hardware_ledger_entry_kinds]]
  - [[rule_install_part_action]]
  - [[rule_order_part_action]]
  - [[rule_swap_part_action]]
layer: ARCHITECTURE
version: 0.4
human_name: Spares
tags: [v0.4, architecture, hardware, shop, state-encoding]
dependents: []
type: SPECIFICATION
---

# Spares

## INTENT
What sits on a site's shelf, what is on its way, and what a line subscribed in play costs each month are game state, so orders, swaps, installs and the 1st's fees replay exactly.

## THE RULE / LOGIC
- Spares: per site, a count per model (the scenario's hardware models, by index). A swap or an install by any doer takes one spare of the chosen model from the target's site; a delivery adds its count. A spare is held from the action's acceptance: what a new action may use is the shelf less the spares the actions accepted for the tick, or waiting for the player's arrival, will take. A free place likewise: the most the part kind allows at a box or a site, less the parts there, the lines subscribed there and not yet installed, and the installs waiting for the player's arrival.
- Orders in transit: a list in placing order, each its site, its model, its count and its delivery tick (the placing tick plus the model's lead time read from the shop at that tick). The price × count is booked at placing (ledger Purchase) and never read again. A delivery is a hardware instant of the kind deliveries; at its tick the count joins the site's spares and parts_delivered is noticed. order_part's limit, 20, counts per site and model the spares plus the counts in transit; one order takes 1 to 10. Both limits are checked by the content entry and by the simulation.
- Lines subscribed: install_part of a line keeps, in subscribing order, its site, its model, its fee (the shop's price of the model at the subscribing tick) and its installation tick (that tick plus the model's lead time); at that tick, an instant of the kind deliveries, the line is installed through Game.InstallPart and line_installed is noticed. One deliveries instant applies the tick's orders first, in placing order, then its lines, in subscribing order.
- A part installed in play takes the id part-<n>, n the smallest from 1 that no box, segment, part or site has; parts installed in play keep, in the installed parts' sub-list (specification_hardware_state_section), their fee: a line's monthly price fixed when subscribed, 0 for any other part. A line present at the start pays its scenario model's price. A support contract pays its scenario model's price. The 1st's service fees read these, never the shop, so a catalogue_change never reprices a running line or contract.
- A service fee's label: a line's model label and its site's label; a contract's model label and its box's label.
- Encoded inside the hardware section after the player's location (specification_player_location_state): the spares, per site in file order and per model in the block's order, each a count (a fixed shape); the orders in transit, then the lines subscribed, each a length-prefixed list. The installed parts' fee is part of the installed parts' sub-list.

## TECHNICAL INTERFACE
internal/sim/site/orders.go: spares, orders, lines subscribed, deliveries and their part of the hardware section; internal/sim/site/parts.go: the installed parts' fee; internal/sim/tick.go: serviceFees and comingFees read the fees kept (the 1st's entries, and the upcoming rows with the lines subscribed and not yet installed); internal/registry/engine.go: ModelAction, and HardwareView's Spares, Stock, Free and Awaiting; internal/content/order_part.go, swap_part.go, install_part.go: the entries.

## EXPECTATION
- An order of two disks at 110.00 with a 3-day lead time books 220.00 at once and adds two spares 259,200 ticks later, with parts_delivered.
- A line subscribed at 40.00, then repriced to 55.00 by a catalogue_change, pays 40.00 on every 1st; a line subscribed after the change pays 55.00.
- The first part installed in play in a scenario with no id part-1 is part-1.
- A game restored from its encoding with orders in transit delivers them at the same ticks.
