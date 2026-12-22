---
id: api_hardware_listing_options
status: REVIEW
type: API
priority: 2
parents:
  - [[req_hardware_repairs]]
  - [[rule_listing_target_kind]]
  - [[rule_who_acts_on_a_repair]]
dependents: []
layer: ARCHITECTURE
version: 0.4
human_name: The listing's hardware entries and their options
tags: [v0.4, architecture, hardware, actions, listing, api]
---

# The listing's hardware entries and their options

## INTENT
The listing gives every hardware choice with the server's figures beside it, so a client shows the doers, the spares and the models with their delay, cost, price and lead time and computes none.

## THE RULE / LOGIC
- Entries in this order: the box entries (each box, scenario order, its kinds in the availability's order; rebuild_array and install_part of a power supply among them); then the site entries (each site in file order, its kinds in the availability's order: go_on_site, order_part, install_part of a switch, a UPS or a line); then the part entries (each part in the part list's order, its kinds in the availability's order: swap_part, open_ticket); then the offers' answers as before. A scenario without a hardware block lists exactly as before.
- target_kind is box, site, part or offer (rule_listing_target_kind); an install_part entry is box or site by its target. An entry's label is the action's words, from its registry entry and for its target's kind, then its target's label: a box's or a site's label, a part's label (its kind's noun and id, then its site or box, as a notice's part_label): "Go to The office", "Order a part for The office", "Install a part at The office", "Swap Disk d1 of App server", "Open a repair ticket on Internet line line1 at The office". No label holds an underscore.
- An enum parameter lists its values as objects, each with its id first; an enum with nothing more to say lists each value as {id} (about's down, slow, other). An optional parameter is marked optional. A size keeps its v0.3 object. by: one value per doer the site offers now, in the owner's order, the default first: the player on the site; the site's remote hands; the player from afar, travelling there, never while on the way to another site; the site's contractor; each {id (self, remote_hands, contractor), delay (whole seconds until the action applies: 0 at once, the travel time for self from afar), cost (a money string: the doer's cost, the travel cost for self from afar, 0.00 for self on site or already on the way there, whose delay is what is left of the trip)}. An action needing hands is listed only with a doer available; a modelled action lists, of its models, those needing no hands and, with a doer available, those needing hands, is listed only with one model, and takes by only when one of its models needs hands (an install_part entry listing only line models has no by). model: one value per model the action may use at its target, in the hardware block's order, each {id, label, price, lead_time (whole seconds)}: for swap_part and install_part of a part, the spares on the site; for order_part, the models marked shown the site can hold, each also with max_count, the most it may take now (10, or fewer under the 20 limit), a model already at the limit not listed; for install_part of a line, the line models shown. count: an integer from 1 to 10, checked at submission against the chosen model's max_count (invalid_params).
- open_ticket's entry adds, after its params: supplier {id, kind, label}; expected_by, the instant (RFC 3339) from the supplier's clock and the tick the game is at; cost "0.00" and cost_note "included". about is an optional enum (down, slow, other). Every other entry leaves those fields out.
- The listing's document types stay in internal/avail/avail.go, from which the API schema is generated.

## TECHNICAL INTERFACE
internal/avail/avail.go: ListedAction's site and part entries and its supplier, expected_by, cost and cost_note, TargetSite and TargetPart, ParamChoice's values as Option objects (a size, a doer, a model, a bare id) and its optional flag; internal/sim/player_reads.go (the doers from internal/sim/site/location.go): Game.Doers, in the owner's order; internal/session/act.go: the parameters checked against the listed entry; schema/api-v1.schema.json regenerated.

## EXPECTATION
- On a site with remote hands at 60.00 and the player elsewhere, swap_part's by lists remote_hands first {delay 0, cost 60.00}, then self {delay the travel time, cost the travel cost}.
- order_part on a site already holding 18 spares of a model lists that model with max_count 2, and a count of 3 for it is refused with invalid_params.
- The first scenario's listing is byte for byte as before.
