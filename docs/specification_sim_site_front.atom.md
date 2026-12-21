---
id: specification_sim_site_front
status: DRAFT
layer: ARCHITECTURE
version: 0.5
parents:
  - [[req_parts_and_failures]]
  - [[req_sites_and_hardware]]
  - [[rule_hardware_instants_order_in_a_tick]]
type: SPECIFICATION
priority: 2
human_name: site front: inner types
tags: [v0.5.2]
dependents: []
---

# site front: inner types

## INTENT
The site's equipment is a set of types that each hold their own state and logic, behind one front that records the facts and ranks the instants, so a change to the shop, the power or an order never reaches the others.

## THE RULE / LOGIC
- Inside the site package the hardware state is split among inner types: the shop, the parts, the power, the reach, the work, the orders, the tickets, the player's place, the known state and the view of it. Each holds its fields (the hardware's 27 fields shared out among them) and its logic, its reads, its commands and its force methods on its own receivers; none declares logic on another's receiver or the front's, and none reaches across another's state.
- The site front owns the inner types and nothing the types own. It holds the facts, in the order they happened, in the one reused slice, and the table of instants (due, apply, next, in rank order, one row per kind of instant); an instant's apply calls the inner type that owns it. A command is a call on an inner type, the front taking the facts it records; after the facts are handed on the front replans: the reach flags, then the next instant. The facts' vocabulary, the order the arrival's fact comes last, and what a quiet tick allocates are unchanged.
- The front is the type the coordinator holds as the site; Hardware is the front or is gone, the choice made in the code and reported.
- The save of the hardware section keeps its sections and order; each inner type writes and reads its own part.
- An inner type that holds state is in the ownership table under its owner, and the front's type under the front's owner.

## TECHNICAL INTERFACE
internal/sim/site/front.go (the front: the facts, the table of instants, Replan, the commands' entry), the inner types' files (hardware.go, power.go, reach.go, tickets.go, orders.go, location.go, shop.go, known.go, rebuild.go and the others of the package), hardware_codec.go; tools/quality/ownership table.

## EXPECTATION
- The hardware section keeps its bytes and the golden replays pass unchanged.
- The instants rank and apply in the order they had; the facts come in the order they had, the arrival's last.
- No site type is over the size limits, none holds logic of another, and the ownership check passes with the site's types marked split, then done.
