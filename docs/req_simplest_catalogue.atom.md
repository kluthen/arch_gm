---
id: req_simplest_catalogue
status: STABLE
dependents:
  - [[api_registry_entry_interfaces]]
  - [[module_content]]
  - [[rule_background_timing]]
  - [[rule_conditional_timing]]
  - [[rule_crash_event]]
  - [[rule_event_declares_felt_or_unnoticed]]
  - [[rule_event_target_and_expect_by_kind]]
  - [[rule_event_timing_fixed_or_windowed]]
  - [[rule_host_metrics_basic_sensor]]
  - [[rule_resize_action]]
  - [[rule_restart_action]]
layer: BUSINESS
version: 0.4
human_name: The current catalogue of registry entries
type: REQUIREMENT
priority: 1
tags: [v0.1, catalogue]
parents:
  - [[req_run_an_online_service]]
---

# The current catalogue of registry entries

## INTENT
What a scenario can name in the current engine: the smallest catalogue that proves the whole chain, and beside it the richer entries for customers in depth, cash timing, offers, and sites and hardware, the simplest entries keeping their meaning.

## THE RULE / LOGIC
- Components: server and database. Both are boxes in the flow model; they differ by their defaults and by the role the supported topology gives them.
| Parameter | server default | database default | Range | Meaning |
|---|---|---|---|---|
| boot_time | 60s | 120s | 5s–30m | time from restart, resize or out of memory to up |
| base_mem_mb | 512 | 512 | 0–RAM | memory used at idle |
| mem_per_inflight_mb | 2 | 8 | 0–4096 | memory per request (server) or active query (database) in flight |
| max_queue | 500 | 100 | 1–100,000 | backlog beyond which requests are rejected |
- Sizes, from the scenario's catalogue: id, for (server or database), vcpu 1–64, ram_mb 256–1,048,576, disk_gb 1–65,536 (shown and priced only, no mechanic), price_per_month (money), and an optional shop mark (shown, more, hidden) with its reason. A box's size must be one whose for matches its kind. Prices are labelled game prices.
- Segment kind self_serve: requires initial_customers (0–100,000), price_per_month (money), utc_offset (±HH:MM) and the traits activity and journey; satisfaction, churn, acquisition, billing and signals default to asymmetric_stock, linear_hazard, steady_rate, monthly_calendar and none, with default parameters, when omitted. Segment kind contract: accounts, utc_offset and the traits activity and journey; satisfaction, renewal, billing and signals default to peak_end, logistic_renewal, contract_invoice and delayed_signals; it takes no churn and no acquisition trait.
- Trait models: activity weekly_table (weekdays[24] for Monday to Friday and weekend[24], one value in [0, 1] per local hour, held for the whole hour); journey request_response (requests_per_customer_per_second 0–1,000; apdex_t 10ms–60s; timeout at least 4 × apdex_t and at most 300s; steps[] of {box, cpu_ms 0.01–60,000, calls 0–1,000, default 1}) or journey_mix (1 to 6 weighted journeys, each with request_response's parameters); satisfaction asymmetric_stock or peak_end; churn linear_hazard or remembered_hazard; acquisition steady_rate or bass; billing monthly_calendar, anniversary or contract_invoice; renewal logistic_renewal; signals none or delayed_signals.
- Sites and hardware: site kinds office and shared; part kinds disk, psu, switch, isp_line, ups and support_contract; array levels single, raid1 and raid5; failure-rate presets modern and harsh; supplier kinds landlord, isp and vendor. Part models come from the hardware catalogue, which is data, not registry entries.
- Actions: restart, resize, accept_offer, decline_offer, go_on_site, order_part, swap_part, install_part, rebuild_array, open_ticket. Event kinds: crash, marketing_push, opportunity, part_failure, power_cut, network_outage, catalogue_change; timings at, window, background and when. Objectives: survive, customer_count, keep_cash_above, mrr_at_least, customers_lost_at_most, account_renews. Offer effects: cash, add_expense, activate_segment, add_account, add_objective, unlock_actions, unlock_sizes, unlock_models, start_push. Sensors: host_metrics_basic, hardware_health. Notice kinds and ledger entry kinds as their own atoms state; each richer entry's parameters as its own atom states.
- The alert actions are not registry entries: they belong to the engine and are always available.

## TECHNICAL INTERFACE
Named in scenarios by box kind, segment kind, trait model, site kind, part kind, array level, failure-rate preset, availability.actions, event kind, timing key, objective kind, offer effect kind and sensor; documented in the generated game master catalogue and player reference.

## EXPECTATION
Every entry above exists in the engine's registries with its parameter specification and documentation; a scenario naming anything else is rejected with the list of known entries.
