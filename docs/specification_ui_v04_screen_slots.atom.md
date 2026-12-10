---
id: specification_ui_v04_screen_slots
status: DRAFT
version: 0.4
parents:
  - [[req_supplier_interface]]
  - [[req_ui_sites_and_hardware]]
  - [[rule_part_shows_its_model_facts]]
  - [[rule_pending_swap_shown]]
  - [[rule_ui_offers_exactly_the_listing]]
  - [[rule_who_acts_on_a_repair]]
  - [[specification_ui_v04_store_slices]]
  - [[ui_game_screen_regions]]
dependents: []
priority: 2
human_name: The game screen's v0.4 slots
tags: [v0.4, architecture, ui, hardware]
type: SPECIFICATION
layer: ARCHITECTURE
---

# The game screen's v0.4 slots

## INTENT
The Site tab, the Box tab and the Suppliers drawer each have a fixed slot in the game screen, and the Site tab and the Box tab show a part and its repair with the same two components, so v0.4's screens are built apart and never disagree about a part.

## THE RULE / LOGIC
- Rail: the tab list keeps its five tabs in their places (web/src/gameScreen.ts's TABS). The first tab's label and panel follow the map's selection: "Site", showing web/src/components/rail/SiteTab.vue on the selected site, while a site is selected; "Box", showing rail/BoxTab.vue, while a box or nothing is selected. It stays one tab with one stored value, so the tab bar's keys and the tab kept in sessionStorage are unchanged. The screen passes the Site tab only the selected site.
- Drawers: web/src/views/GameView.vue owns the open drawer, one of briefing, glossary and suppliers (web/src/components/SuppliersDrawer.vue), one at a time over the stage. The suppliers drawer is opened by a request naming its target: its top; a ticket (from a repair ticket row or a ticket notice's Open in Suppliers), shown and scrolled into view; or a new repair ticket on a supplier with a part chosen (from a part row's Open repair ticket), its form open. A request while the drawer is open moves it to its target; only the Suppliers button closes it. A component asks the screen for the drawer; it never opens one itself.
- Top bar: web/src/components/TopBar.vue holds the Suppliers button, present while the view gives at least one supplier, absent otherwise, in every mode (it only reads); while the bar is folded it is the View menu's Suppliers item, before Terms and Projection.
- Stubs: chunk 17 creates SiteTab.vue and SuppliersDrawer.vue with this interface; chunks 19 and 21 fill them in place without changing GameView.vue's layout.
- Part Row, web/src/components/rail/PartRow.vue, one per hardware part or free place, placed by the Site tab and the Box tab alike. Props: a hardware part (or a free place: its site or box and its install_part entry), the listing's entries targeting it, the screen's mode. It shows the part's name, its model facts, its status (null as not known), its open repair ticket's line, its pending swap's line, its actions (only the listing's, absent in watching, ended and game left), More info (installed, expected retirement, a line's repair clock, the disclosed data) and the row's refusal. Its events: open the Repair Form for a swap or an install (inline, as the row's last part); ask the screen for the suppliers drawer on a new repair ticket with the entry's supplier and this part (sending nothing).
- Repair Form, web/src/components/rail/RepairForm.vue, inline under its part row for a swap_part or install_part entry. Props: the entry, the part or free place, the player's site. It offers the entry's models and doers in the listing's order, the default first, each doer with the server's delay and cost, and the spares from the view; restates the choice in a summary; sends the action once on confirm through web/src/actions.ts; shows a refusal under its confirm, never retrying. On a listing re-read it redraws its options, keeping the choice while still offered, and closes when the action is no longer offered. Installing an internet line has no doers: the line's monthly fee and lead time, and a subscribe confirm. Its events: sent, cancelled. It computes no delay, cost or price.

## TECHNICAL INTERFACE
web/src/gameScreen.ts (TABS, the first tab's Box or Site); web/src/views/GameView.vue (the open drawer: briefing, glossary or suppliers; the suppliers drawer's opening requests); web/src/components/TopBar.vue (the Suppliers button and View menu item); web/src/components/Rail.vue; web/src/components/rail/SiteTab.vue and web/src/components/SuppliersDrawer.vue (stubs, then their screens); web/src/components/rail/PartRow.vue and RepairForm.vue (props and events above); web/tests/part-row.test.ts on ui-hardware's state.

## EXPECTATION
- Selecting a site labels the first tab "Site" and shows the Site tab; selecting a box or nothing labels it "Box"; the stored tab is the same value either way.
- A game whose view gives no supplier has no Suppliers button and no View menu item for it.
- A part row's Open repair ticket opens the suppliers drawer on that supplier's new ticket form with the part chosen, and sends nothing.
- The Repair Form lists exactly the entry's doers in the listing's order with the server's delay and cost, the default first and checked; ui-hardware's office offers self, remote hands and contractor, the colo self and its contractor.
- A part whose status is null shows not known on its row, never working.
