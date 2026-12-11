---
id: req_ui_sites_and_hardware
status: DRAFT
type: REQUIREMENT
version: 0.4
human_name: The UI for sites and hardware
layer: BUSINESS
priority: 2
tags: [v0.4, ui, sites, hardware]
parents:
  - [[req_browser_ui]]
  - [[req_sites_and_hardware]]
dependents:
  - [[specification_ui_v04_screen_slots]]
  - [[specification_ui_v04_store_slices]]
---

# The UI for sites and hardware

## INTENT
The learner sees and repairs hardware in the browser, with every date, delay, cost and status from the server.

## THE RULE / LOGIC
The UI holds no rule. It shows:
1. sites on the map: boxes grouped by site (and the cloud), each site's network gear (switches, lines, a UPS) shown as part of the site, not as boxes; the site's kind, local time, and power when known;
2. the player's location: where the player is, a trip in progress and its arrival; going on site;
3. the asset inventory per site: parts with model, kind and status, not known shown distinct from working; install date and expected retirement behind a more-info control, not on display by default; the failure curve when the game master discloses it; spares, orders in transit;
4. repairs (swap, rebuild, ticket, install), each offering the doers with the server's delay and cost, the default first; their outcome notices;
5. the shop: what can be bought now, and a more control revealing the rest with each one's reason; ordering with a count; price changes from a shortage;
6. arrays: degraded, rebuilding (progress and end), lost; the hardware sensor's observables in the alert rule form;
7. unreachable and down both as no data, the design never hinting at which;
8. the new ledger kinds and the service fees in the upcoming 30 days;
9. the briefing and the result naming sites, the result's ledger totals for hardware, travel and interventions;
10. the supplier interface: the company's suppliers (the landlord, the internet service providers, the vendor), what each covers and its repair clock in the server's words; opening a repair ticket on a part with an optional about; every ticket with its status (open, resolved, no fault found, known incident), opened, expected by and closed; simple options, with room left for a cloud provider's support cases; worded as repair tickets to suppliers, never as customers' support tickets;
11. every new notice worded from its fields and every new term in the on-screen glossary, from the lexicon.
These are designed, with component specimens the owner reviews, before any build implements them. The end-to-end parity tests extend to the new actions and their doers.

## TECHNICAL INTERFACE
The browser UI's game screen.

## EXPECTATION
- A part whose status is not known never appears as working.
- An unreachable box and a down box render identically to the player.
