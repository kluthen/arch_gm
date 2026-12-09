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
version: 0.1
human_name: The current catalogue of registry entries
type: REQUIREMENT
priority: 1
tags: [v0.1, catalogue]
parents:
  - [[req_run_an_online_service]]
---

# The current catalogue of registry entries

## INTENT
The smallest catalogue that proves the whole chain: what a scenario can name in the current engine.

## THE RULE / LOGIC
- Components: server and database. Both are boxes in the flow model; they differ by their defaults and by the role the supported topology gives them.

| Parameter | server default | database default | Range | Meaning |
|---|---|---|---|---|
| boot_time | 60s | 120s | 5s–30m | time from restart, resize or out of memory to up |
| base_mem_mb | 512 | 512 | 0–RAM | memory used at idle |
| mem_per_inflight_mb | 2 | 8 | 0–4096 | memory per request (server) or active query (database) in flight |
| max_queue | 500 | 100 | 1–100,000 | backlog beyond which requests are rejected |

- Sizes, from the scenario's catalogue: id, for (server or database), vcpu 1–64, ram_mb 256–1,048,576, disk_gb 1–65,536 (shown and priced only, no mechanic), price_per_month (money). A box's size must be one whose for matches its kind. Prices are labelled game prices.
- Segment kind self_serve: requires initial_customers (0–100,000), price_per_month (money), utc_offset (±HH:MM) and the traits activity and journey; satisfaction, churn, acquisition and billing default to their current models with default parameters when omitted.
- Trait models: activity weekly_table (weekdays[24] for Monday to Friday and weekend[24], one value in [0, 1] per local hour, held for the whole hour); journey request_response (requests_per_customer_per_second 0–1,000; apdex_t 10ms–60s; timeout at least 4 × apdex_t and at most 300s; steps[] of {box, cpu_ms 0.01–60,000, calls 0–1,000, default 1}); satisfaction asymmetric_stock; churn linear_hazard; acquisition steady_rate; billing monthly_calendar.
- Actions: restart, resize. Event kind: crash, with timings at and window. Objectives: survive, customer_count, keep_cash_above. Sensor: host_metrics_basic. Notice kinds and ledger entry kinds as their own atoms state.
- The alert actions are not registry entries: they belong to the engine and are always available.

## TECHNICAL INTERFACE
Named in scenarios by box kind, segment kind, trait model, availability.actions, event kind, timing key and objective kind; documented in the generated game master catalogue and player reference.

## EXPECTATION
Every entry above exists in the engine's registries with its parameter specification and documentation; a scenario naming anything else is rejected with the list of known entries.
