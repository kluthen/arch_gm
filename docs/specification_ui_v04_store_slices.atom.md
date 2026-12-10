---
id: specification_ui_v04_store_slices
status: DRAFT
layer: ARCHITECTURE
version: 0.4
human_name: The game store's v0.4 slices
parents:
  - [[entity_ui_game_store]]
  - [[req_supplier_interface]]
  - [[req_ui_sites_and_hardware]]
  - [[rule_hardware_rev_moves_on_known_change]]
  - [[rule_hardware_status_known_only_where_someone_looks]]
  - [[rule_ui_holds_no_rule]]
  - [[specification_v04_view_documents]]
dependents:
  - [[specification_ui_v04_screen_slots]]
type: SPECIFICATION
priority: 2
tags: [v0.4, architecture, ui, stream, hardware]
---

# The game store's v0.4 slices

## INTENT
Every v0.4 screen reads sites, the player's location, the asset inventory, the shop, suppliers and repair tickets from one model of the game, holding only what the server sent, and reads it again whenever the hardware the player can know has changed.

## THE RULE / LOGIC
- Hardware slices: in a game whose state carries sites, the store holds the state's sites, player, inventory, shop, suppliers and tickets as sent, from the opening read and every state re-read, with the boxes' action of the kinds rebuild, reinstall and boot and their up_at. Nothing is derived: a null status, array state or power stays null and is shown as not known, never as working; an instant (arriving, pending, battery_ends, expected_by, an array's rebuild end) is the server's. A state without sites leaves every hardware slice empty and every screen as in v0.3.
- Read from one place: web/src/hardware.ts holds the selectors the screens read (a site's inventory, a part by id, the parts of a box, a part's open ticket, a supplier by id, the spares of a model, the shop's models for a site). A part, a site and a supplier are named by their labels in the view, looked up by id; nothing copies a label. The inventory's parts are named hardware parts in the store and its selectors, apart from the store's read parts (the parts of the game a connection reads: state, listing, journals).
- Selection: the store selects one thing at a time, a box or a site, or nothing; selecting one deselects the other.
- The actions listing is kept whole and read by each entry's target_kind: box entries feed the Box tab, offer entries the Offers tab, site entries the Site tab, part entries the part's row (in the Site tab, and in its box's Box tab for a part in a box); any other kind nowhere. Each entry's doers (by), with their delay and cost, and its models, with their price and lead time, are shown as sent, in the listing's order, its default first.
- Re-reads, beside the v0.3 ones and coalesced as they are (one read of a part in flight, one more waiting): the state and the listing on every v0.4 hardware notice (arrived_on_site, parts_delivered, part_swapped, part_installed, line_installed, rebuild_started, rebuild_finished, rebuild_failed, reinstall_finished, action_failed, ticket_opened, ticket_updated, ticket_resolved); the state on a go_on_site action message (the trip). The store keeps the hardware_rev of the latest frame it received on the connection, frames its cut-off drops included. The connection's first frame that carries a hardware_rev and passes the opening state read's cut-off calls for one read of the state and of the listing, whatever its value; after that, a frame whose hardware_rev differs from the latest one the connection received calls for one, and a frame carrying the same one calls for none. A frame without hardware_rev (a game without a hardware block) calls for none.
- The ledger's v0.4 kinds (hardware_purchase, travel, remote_hands_fee, contractor_fee, service_fee), the costs block's owned boxes and service fees and the upcoming service_fee rows are kept as sent.
- The alert rule form offers, of hello's observables, those of the boxes, segments, parts and sites the state holds, the hardware ones (<part>.status, <box>.array, <site>.power) only when hello lists them.
- Before a game exists, the briefing reads the scenarios listing's sites, player_at and segments' customers_start from the home store's listing.

## TECHNICAL INTERFACE
web/src/stores/game.ts: the state's sites, player, inventory, shop, suppliers and tickets; the selection (a box or a site); the latest hardware_rev received; the hardware notices' and hardware_rev's re-reads. web/src/hardware.ts: the hardware selectors. web/src/stores/home.ts: the scenarios listing's sites and player_at. web/tests/hardware-store.test.ts and web/tests/game-store.test.ts, on ui-hardware's state.

## EXPECTATION
- The connection's first frame that carries a hardware_rev and passes the opening state read's cut-off calls for one state read and one listing read, whatever its value.
- After that first frame, a frame whose hardware_rev moved from the latest one received calls for one state read and one listing read; a frame whose hardware_rev did not move calls for none.
- Each of the 13 v0.4 hardware notices calls for a state and a listing read.
- A part whose status is null is shown as not known by every selector's caller, never as working.
- A part entry of the listing reaches its part's row only, a site entry the Site tab only.
- A game without a hardware block holds no hardware slice and reads nothing more than in v0.3.
