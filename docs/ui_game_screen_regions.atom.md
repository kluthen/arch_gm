---
id: ui_game_screen_regions
status: STABLE
parents:
  - [[req_ui_game_screen]]
dependents:
  - [[specification_ui_v04_screen_slots]]
type: UI
layer: ARCHITECTURE
version: 0.3
priority: 2
human_name: The game screen's regions
tags: [v0.2, v0.3, architecture, ui, game-screen]
---

# The game screen's regions

## INTENT
Every part of the game screen has one fixed place and one component, so each part can be built on its own and dropped into the screen without reworking it.

## THE RULE / LOGIC
- web/src/views/GameView.vue is the game screen at /games/{id}. It lays out the regions and mounts one component in each; owns which rail tab is shown and which drawer is open; provides every component the game store, the screen's mode and whether the connection is live; runs the leave guard, which sends leave before any move inside the app away from a game this tab plays; runs the not-current timer, which marks the figures not current once the connection has been down for a set time; and shows the game-not-found and load-failed states in the map region, in place of the map, in the bare frame (data-frame="bare"): with no game to show there are no banners, alert strip, notices strip or rail, the top bar holds the product mark only, and the message's first line is the page's only h1. Each region carries its name as a data-region attribute.
- topbar: web/src/components/TopBar.vue, holding the title button, web/src/components/Clock.vue, web/src/components/SpeedControl.vue, Suppliers (only while the view gives at least one supplier), Terms, Projection (the View menu while the bar is folded, with its Suppliers item under the same condition) and Leave game.
- banners: web/src/components/GameBanners.vue, showing the screen's banners, zero to two at a time, each built on the UI's shared banner, web/src/components/Banner.vue (AppBanner).
- alert-strip: web/src/components/AlertStrip.vue, absent when no alert row is shown.
- stage: map, web/src/components/map/MapView.vue, over notices-strip, web/src/components/NoticesStrip.vue.
- rail: web/src/components/Rail.vue, holding rail-summary (the four fixed figures), rail-objectives (web/src/components/Objectives.vue) and rail-tabs, whose five tabs, Box, Costs, Customers, Offers and Alerts, in that order and in every game, show the panels web/src/components/rail/BoxTab.vue, CostsTab.vue, CustomersTab.vue, OffersTab.vue and AlertsTab.vue. The first tab is labelled "Site" and shows web/src/components/rail/SiteTab.vue on the selected site while a site is selected, and "Box" otherwise: the same tab with the same stored value. The tab list is web/src/gameScreen.ts's TABS.
- The drawers, briefing, glossary and, in a game with a supplier, suppliers (web/src/components/SuppliersDrawer.vue), open over the stage, one at a time, never over the top bar or the alert strip.
- Every component mounted in a region reads the game from the game store and the screen's mode itself; the screen passes a tab only what opened it (the selected box for Box; the selected site for Site; the segment for Customers, with whether a click or the map's keys activated it, since a click moves focus to the segment and the keys leave it on the map; the rule, the firing rules or the new-rule request for Alerts; the offer's id for Offers, from a notice's Read the offer link). A component never switches the shown tab itself: it asks the screen.
- The work that builds the screen's frame creates every region's component as a stub with this interface (the Offers panel's stub comes with the tab list's change); the work that builds a region replaces its stub in place, without changing GameView.vue's layout.

## TECHNICAL INTERFACE
web/src/views/GameView.vue (the regions topbar, banners, alert-strip, stage with map and notices-strip, rail with rail-summary, rail-objectives and rail-tabs, as data-region attributes; the shown tab, kept in sessionStorage under archgm.tab.<game id>; the open drawer, briefing, glossary or suppliers; the store, mode and liveness provided to every component; the leave guard; the not-current timer; the not-found and load-failed states in the map region). Components: TopBar.vue, Clock.vue, SpeedControl.vue, GameBanners.vue (on the shared Banner.vue, AppBanner), AlertStrip.vue, map/MapView.vue, NoticesStrip.vue, Rail.vue, Objectives.vue, rail/BoxTab.vue, rail/CostsTab.vue, rail/CustomersTab.vue, rail/OffersTab.vue, rail/AlertsTab.vue, rail/SiteTab.vue, SuppliersDrawer.vue, under web/src/components/; web/src/gameScreen.ts (TABS, the tab requests).

## EXPECTATION
- With a game shown, the game screen's DOM has exactly the regions topbar, banners, alert-strip (when a row is shown), stage, map, notices-strip, rail, rail-summary, rail-objectives and rail-tabs, each with its component.
- Replacing a region's stub with its built component changes neither GameView.vue's layout nor another region's component.
- The rail shows exactly the tabs Box (labelled Site while a site is selected), Costs, Customers, Offers and Alerts in every game, with or without an offer.
- Selecting a site labels the first tab "Site" and shows the Site tab on that site; selecting a box shows the Box tab; a notice's Read the offer link shows the Offers tab on that offer; activating a segment shows the Customers tab at that segment; a firing alert never switches the tab.
- A game whose view gives no supplier has no Suppliers button and no suppliers drawer.
- On Game not found and on the opening read's error, the screen shows the bare frame: the top bar with the product mark only and the message in the map region, with no banners, alert strip, notices strip or rail.
