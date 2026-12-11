---
id: specification_ui_v03_store_slices
status: REVIEW
tags: [v0.3, architecture, ui, stream]
parents:
  - [[entity_ui_game_store]]
  - [[req_player_view]]
  - [[rule_cash_timing_in_view]]
  - [[rule_objective_on_or_during]]
  - [[rule_signals_are_business_observables]]
  - [[rule_ui_holds_no_rule]]
dependents: []
human_name: The game store's v0.3 slices
layer: ARCHITECTURE
type: SPECIFICATION
version: 0.3
priority: 2
---

# The game store's v0.3 slices

## INTENT
Every v0.3 screen reads segments, accounts, offers, cash timing, objectives and the new business figures from one model of the game, holding only what the server sent, so no screen derives a figure of its own.

## THE RULE / LOGIC
- Segments and accounts: the store holds the state's segments as sent, the active ones only, each with its kind (a plain string), UTC offset, figures and customers won by source; a contract segment's accounts are every account the game has had, active or lost. An account named anywhere else (a receivable, an objective, a notice) is labelled by looking it up by segment and account id in its segment's accounts, a lost one included; nothing copies a label.
- Offers: the state's offers as sent, every opened offer in opening order, with its status, its answered instant and each effect's text. The count of open offers (the Offers tab's badge, the initial tab) is the number whose status is open, as sent.
- Cash timing: the state's receivables (total and invoices) and upcoming rows, in the server's order, each with its date, kind, subject, label, signed amount and estimate flag; the costs block's recurring expense lines with their due rule. offers, receivables and upcoming are always present: an empty list means none, never a missing part.
- Objectives: the state's objectives, the scenario's then those accepted offers added, each with its mode as sent (on with its instant, during with from and to, or judged: whole_game or renewal) and its status. The UI never fills in a default.
- Business figures in frames: the store keeps the latest frame whole. A v0.3 business figure (<segment>.mrr, <segment>.tickets, social) is read from the frame's top-level key named by its observable; the names are those hello listed, kept from hello. A segment's MRR reads the state's segment mrr until a frame carries its key (a segment not yet active has none). A signal no frame has carried yet has no value and is shown as not yet known, never as 0.
- hello's observables list is kept as sent; it names an inactive segment's observables too, so a screen that offers names (the alert rule form) offers only those of boxes, segments, parts and sites the state holds.
- The actions listing is kept whole and read by each entry's target_kind: box entries feed the Box tab, offer entries (accept and decline, once per open offer) the Offers tab, any other kind nowhere; more_locked is the Box tab's.
- Histories are not held in the store: each history chart reads GET /v1/games/{id}/history/{observable} for its own observable, the signals and each segment's MRR included, as v0.2's customers and MRR charts do.
- Before a game exists, the briefing reads the scenarios listing's segments (active at start), accounts (present at start) and objectives with their mode, from the home store's listing.

## TECHNICAL INTERFACE
web/src/stores/game.ts: the state's segments (with accounts), offers, receivables, upcoming, objectives with modes and recurring expense lines' due; the latest frame whole, read by observable name for <segment>.mrr, <segment>.tickets and social; hello's observables list; the actions listing split by target_kind; the open offers' count. web/src/stores/home.ts: the scenarios listing's segments, accounts and objectives' modes. web/tests/game-store.test.ts on the regenerated golden streams.

## EXPECTATION
- Fed each golden stream, the store's final state, frame and journals equal the stream's, v0.3 figures included; a frame key for <segment>.mrr, <segment>.tickets or social is read under its observable's name.
- A lost account in a contract segment is still found by its id, so a receivable or objective naming it shows its label.
- Before any frame carries <segment>.mrr, the segment's MRR is the state's; a signal no frame has carried shows no value, not 0.
- Offer entries of the actions listing reach the Offers tab only, box entries the Box tab only.
