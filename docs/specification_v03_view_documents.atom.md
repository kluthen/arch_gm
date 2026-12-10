---
id: specification_v03_view_documents
status: REVIEW
human_name: The state
layer: ARCHITECTURE
version: 0.3
tags: [v0.3, visibility, api]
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
- Scenarios listing: per scenario, segments (each active at start: id, label, kind, utc_offset) and accounts (each present at start: segment, id, label), from the scenario; its objectives carry their mode as the state shows it.
- State, per segment active now, in scenario order: id, label, kind (a plain string), utc_offset, active, customers, mrr, price_per_month, billing_period (month or year, absent for monthly_calendar and contract), annual_price (with year), won, won_acquisition, won_push, won_offer, lost_unhappy, lost_other; no not_won. Per contract segment accounts, every account in the segment's list (lost ones kept; one an offer added included from its acceptance): id, label, users, contract_value, term_months, term_start, invoicing, payment_terms_days, status; while active, renewal and outlook (absent before a renewal_upcoming of the current term); once lost, lost_at and cause. An added or activated account whose term has not started is listed active with its future term_start and its renewal.
- offers: Game.Offers() in opening order: id, category, title, offer, requirements (absent when not given), opened, deadline, status, answered (absent while open), effects. Each effect is one object: kind, then its fields inline as the scenario gives them, in byte order of their names (offsets of add_objective resolved once accepted), then text, the sentence from the effect's registry entry.
- receivables: total (money) and invoices from Game.Receivables(), each segment, account, amount, issued, due, in the list's order; upcoming: Game.Upcoming()'s rows in date order, each date (the batch's 00:00 UTC instant), kind, subject, label, amount (signed), estimate. offers, receivables and upcoming are always present, empty when there is nothing ([] and a total of 0), so a client never tests for their absence. costs.recurring_expenses lines gain due, the lines offers added after the scenario's.
- Objectives: each objective, the scenario's then those offers added in index order, carries its mode with the defaults filled in: on (an instant) or during (from, to), or judged (whole_game for survive, renewal for account_renews), exactly one. A mode written in the file is shown as written: a customers_lost_at_most written with on stays on, not the during the engine holds it as.
- The actions listing gains target_kind on every entry and the offer entries (specification_offer_answer_actions).
- Notices carry their fields beside the text (rule_notice_kinds); the billing notice keeps v0.1's fields, with invoice_payments after revenue when present.
- Result (Game.Result plus Game.AccountOutcomes()): per segment ever active, in scenario order, v0.1's keys kept then id, kind, won_acquisition, won_push, won_offer; per contract segment accounts (id, label, outcome renewed, lost, pending or in_term, cause with lost) and the counts renewed, lost_accounts, pending; objectives indexed with those offers added. A segment never activated is not listed. The omniscient result adds each segment's final remembered satisfaction and the reputation.
- Omniscient state: omniscient.segments, per segment its remembered satisfaction, worst episode, grievances and customers not won, and omniscient.reputation; the player view never holds them.
- Catalogue: in the player view, a size an offer's unlock_sizes adds is left out while no box has it as its size or in its resize list (Scenario.OfferSizes, read against each box's size and available sizes); sizes no box may use otherwise stay listed. The omniscient view lists the whole catalogue.
- The command line prints offers, receivables and upcoming in text from these documents, an offer's multi-line text indented under it, and its --json gives them as they are. In text, game state and author state print only what the state document carries, game state in its one request: each segment's line gives its MRR, and a contract segment's line names its active accounts and MRR, not a price per month; the signals (tickets, social) are read with history, not printed by state.

## TECHNICAL INTERFACE
internal/view/view.go, scenario.go, notices.go: the documents' added parts; internal/httpapi/scenarios.go, documents.go, schema.go: the listing and the API schema (schema/api-v1.schema.json regenerated); internal/sim: Offers(), Receivables(), Upcoming(), AccountOutcomes(), the objectives' resolved modes; internal/cli/game.go, author_state.go, author_result.go: their text.

## EXPECTATION
- The JSON Schema describes every field MS v0.3 11.1 names, and validates a v0.3 game's documents.
- A v0.1-shaped game's state and result differ from main's only by added keys.
- A survive objective carries judged whole_game; a customer_count without on or during carries on at the end instant.
- A lost account stays in its segment's accounts with status lost, lost_at and cause, and no renewal or outlook.
