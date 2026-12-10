---
id: specification_v03_view_documents
status: DRAFT
human_name: The state
layer: ARCHITECTURE
version: 0.3
tags: [v0.3
type: SPECIFICATION
priority: 2
parents:
  - [[req_player_view]]
  - [[rule_cash_timing_in_view]]
  - [[rule_end_of_game_result]]
  - [[rule_objective_on_or_during]]
  - [[rule_scenarios_listing]]
  - [[rule_two_views]]
dependents: []
---

# The state

## INTENT
Every v0.3 figure reaches the API documents under the JSON names the spec fixes, built by the view from the game's reads, so the UI and the command line read and never derive, and a v0.1-shaped game's documents differ from before only by added fields.

## THE RULE / LOGIC
- The view (internal/view) builds every added part from the game's reads and the scenario alone, as before; api stays 1; every addition is a new key or a new array element, never a renamed or retyped one.
- Scenarios listing: per scenario, segments (each active at start: id, label, kind, utc_offset) and accounts (each present at start: segment, id, label), from the scenario.
- State, per segment active now, in scenario order: id, label, kind, utc_offset, active, customers, mrr, price_per_month, billing_period (month or year, absent for monthly_calendar and contract), annual_price (with year), won, won_acquisition, won_push, won_offer, lost_unhappy, lost_other; no not_won. Per contract segment accounts, every account in the segment's list (lost ones kept, spec D233; one an offer added included from its acceptance): id, label, users, contract_value, term_months, term_start, invoicing, payment_terms_days, status; while active, renewal and outlook (absent before a renewal_upcoming of the current term); once lost, lost_at and cause. Delegated: an added account whose term has not started is listed active with its future term_start and its renewal.
- offers: Game.Offers() in opening order: id, category, title, offer, requirements (absent when not given), opened, deadline, status, answered (absent while open), effects each with kind, its fields as the scenario gives them (offsets of add_objective resolved once accepted) and text from the effect's registry entry.
- receivables: total (money) and invoices from Game.Receivables(), each segment, account, amount, issued, due, in the list's order; upcoming: Game.Upcoming()'s rows in date order, each date, kind, subject, label, amount (signed), estimate. Delegated: offers, receivables and upcoming are always present, empty when there is nothing ([] and a total of 0), so a client never tests for their absence. costs.recurring_expenses lines gain due, the lines offers added after the scenario's.
- Objectives (spec D243): each objective, the scenario's then those offers added in index order, carries its mode with the defaults filled in: on (an instant) or during (from, to), or judged (whole_game for survive, renewal for account_renews), exactly one. Delegated: the mode is shown as written, a customers_lost_at_most written with on stays on, not the during the engine holds it as.
- The actions listing gains target_kind on every entry and the offer entries (specification_offer_answer_actions).
- Result (Game.Result plus Game.AccountOutcomes()): per segment ever active, in scenario order, v0.1's keys kept then id, kind, won_acquisition, won_push, won_offer; per contract segment accounts (id, label, outcome renewed, lost, pending or in_term, cause with lost) and the counts renewed, lost_accounts, pending; objectives indexed with those offers added. A segment never activated is not listed. The omniscient result adds each segment's final remembered satisfaction and the reputation.
- Omniscient state, delegated (spec lists only what the player view hides): adds per segment its remembered satisfaction, worst episode, grievances and customers not won, and the reputation; the player view never holds them.
- The command line prints offers, receivables and upcoming in text from these documents, and its --json gives them as they are.

## TECHNICAL INTERFACE
internal/view/view.go, scenario.go, notices.go: the documents' added parts; internal/httpapi/scenarios.go, documents.go, schema.go: the listing and the API schema (schema/api-v1.schema.json regenerated); internal/sim: Offers(), Receivables(), Upcoming(), AccountOutcomes(), the objectives' resolved modes; internal/cli/game.go, author_state.go, author_result.go: their text.

## EXPECTATION
- The JSON Schema describes every field MS v0.3 11.1 names, and validates a v0.3 game's documents.
- A v0.1-shaped game's state and result differ from main's only by added keys.
- A survive objective carries judged whole_game; a customer_count without on or during carries on at the end instant.
- A lost account stays in its segment's accounts with status lost, lost_at and cause, and no renewal or outlook.
