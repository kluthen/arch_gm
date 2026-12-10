---
id: req_player_view
status: STABLE
type: REQUIREMENT
version: 0.3
priority: 1
tags: [v0.1, v0.3, visibility]
parents:
  - [[req_visibility_and_availability]]
dependents:
  - [[entity_state_document]]
  - [[module_view]]
  - [[rule_cash_timing_in_view]]
  - [[rule_player_view_costs_block]]
  - [[rule_segment_utc_offset_visible]]
  - [[rule_signals_are_business_observables]]
  - [[rule_state_carries_scenario_text]]
  - [[specification_observable_names]]
  - [[specification_ui_v03_store_slices]]
  - [[specification_v03_view_documents]]
layer: BUSINESS
human_name: What the player view shows and hides
---

# What the player view shows and hides

## INTENT
The player runs the service on what its owner could really know: business figures and basic host metrics, not the simulation's internals.

## THE RULE / LOGIC
Visible:
- the calendar time and tick, the game status, the speed (target and achieved), the run-until bound in force, and what holds the speed at x1 (the ids of the alert rules holding it);
- the scenario's title, start, end, currency and briefing (which names the company), its objectives (kind and parameters, and each one's mode stated explicitly, defaults filled in) and their status;
- the architecture: boxes (id, kind, label, size and its specs), lines, segments; a segment declared inactive is absent until an offer activates it;
- per segment: id, label, kind, UTC offset, whether it is active, customers, MRR, price per month, and for an anniversary-billed segment its billing period (month or year) with the annual price for a yearly one; since the start, customers won (the total, and those won by acquisition, from marketing pushes and through offers), customers lost by cause (unhappy with the service, other reasons); customers not won are not shown during play (the result alone reports them);
- per contract segment, every account that has been in the game, kept to the end: id, label, users, contract value, term, term start, invoicing, payment terms, and its status, active or lost; an active account also shows its renewal date and outlook (from the account's latest renewal_upcoming notice of the current term; absent before one); a lost account shows the instant it was lost and its cause (unhappy with the service, other reasons), has no renewal date or outlook, and counts in neither the segment's customers nor its MRR;
- the catalogue entries the scenario makes available now, with prices: a size an offer's unlock_sizes adds appears once the offer is accepted, not before; sizes the scenario lists but no box may use stay listed;
- each box's sensor metrics: cpu and mem per minute, or no data, with 14 days of history;
- what the player started: an action in progress on a box, with its kind, the instant the box is due up, the ticks it started and completes, and the new size for a resize ("app restarting, up at 10:42:30"), and the action log;
- customers (per segment and in total; a contract segment's customers are its active accounts), monthly recurring revenue (in total and per segment, with history; count × price for a self-serve segment; a contract segment's active accounts' yearly values over 12), cash balance, the ledger, the unbilled hosting of the current month;
- the signals, as business observables with history: each segment's tickets and the company's social mentions;
- every offer that has opened, open or answered, with its status and each effect described in words by the server; the answers also in the action log;
- the receivables and the cash movements upcoming in the next 30 days;
- what the scenario fixes of the company's economy: the recurring expense lines (id, label, monthly amount, due schedule) and the overdraft. They are scenario constants, not observables: no alert rule watches them;
- notices; the player's alert rules, their alerts' states and the alert log;
- the available actions; at the end, the player result.

Hidden: whether a box is up or down unless the player's own action is in progress on it; request rates, latency, errors, Apdex, backlogs, memory beyond the sensor's percentage; satisfaction, its worst episode and grievances, the remembered satisfaction, the reputation and the customer accumulators; the renewal probabilities (only an account's outlook hints at them); the signals' delay lines; prospects not yet converted; the activity tables and journey parameters (the briefing may describe them in words); the events, their timing (background schedules and conditional triggers included), the game master's notes and the seed.

## TECHNICAL INTERFACE
The state, history, notices, ledger, alerts and result operations in the player view; the player stream. State segments[] {id, label, kind, utc_offset, active, customers, mrr, price_per_month, billing_period (month | year; absent for calendar and contract billing), annual_price (with year), won, won_acquisition, won_push, won_offer, lost_unhappy, lost_other, accounts[] (contract) {id, label, users, contract_value, term_months, term_start, invoicing, payment_terms_days, status (active | lost), renewal and outlook (on_track | at_risk | absent) while active, lost_at and cause (unhappy | other) once lost}}; no not_won in the state; offers[] {id, category (business | tech), title, offer, requirements (when given), opened, deadline, status (open | accepted | declined | lapsed), answered (once answered), effects[] {kind, its fields, text}}; receivables {total, invoices[] {segment, account, amount, issued, due}}; upcoming[] {date, kind, subject, label, amount (signed), estimate}; offers, receivables and upcoming always present, empty when there is nothing; objectives[] each with exactly one of on, during {from, to} or judged (whole_game | renewal); the actions listing's target_kind (box | offer); the observables <segment>.mrr, <segment>.tickets and social.

## EXPECTATION
- The player view shows exactly the observables listed as visible; no hidden quantity appears in any player document.
- A segment's counts since the start use the same names as the result's per-segment figures; customers not won appear in the result only, never in the state during play.
- A contract account lost at renewal stays in its segment's accounts to the end, with status lost, the instant and its cause, and its segment's customers and MRR no longer count it.
