---
id: req_monitoring
status: DRAFT
dependents:
  - [[domain_monitoring_lessons]]
  - [[req_monitoring_scenario]]
  - [[req_observability_window]]
  - [[req_performance_budget_monitoring]]
  - [[rule_bought_monitoring_watches_connected_boxes]]
  - [[rule_box_request_figures]]
  - [[rule_buying_monitoring]]
  - [[rule_event_condition_on_sold_figure]]
  - [[rule_figure_states]]
  - [[rule_figures_named_and_described]]
  - [[rule_figures_read_once_a_minute]]
  - [[rule_hardware_sensor_for_sale]]
  - [[rule_journey_figures]]
  - [[rule_logged_errors_and_warnings]]
  - [[rule_monitoring_changes_nothing_for_old_games]]
  - [[rule_monitoring_money]]
  - [[rule_monitoring_readable_where_reachable]]
  - [[rule_monitoring_running]]
  - [[rule_monitoring_sold_by_scenario]]
  - [[rule_monitoring_sources]]
  - [[rule_outside_check]]
  - [[rule_provider_outage]]
  - [[rule_stopped_figure_gives_no_cause]]
  - [[rule_unwatched_figure_is_not_kept]]
  - [[rule_validator_monitoring_checks]]
type: REQUIREMENT
version: 0.6
priority: 2
human_name: Monitoring bought during a game
parents:
  - [[req_run_an_online_service]]
layer: BUSINESS
tags: [v0.6, monitoring]
---

# Monitoring bought during a game

## INTENT
Seeing costs money, and what to watch is a choice: the player buys the means to see, chooses where they run, and sets alerts that match how serious a thing is.

## THE RULE / LOGIC
- What the player gets free stays free: CPU, memory and disk usage, business figures, signals, alert rules of both levels and on averages, and the reports of the backup tool.
- Request figures, disk activity, counts of logged errors and warnings and the outside check are sold: a player sees them only while something they bought, or were granted, reads them.
- Everything about figures and monitoring is reachable from the command line as from the screen: figures with their state, products, installations, buying and stopping.
- Monitoring adds no kind of user: the player buys, stops and sets alerts, and someone watching a game reads what the player view holds and changes nothing.
- Out: editing the map, alerts that act by themselves, the text, types and causes of logs and traces, timed silences, forecasts, percentiles, readings finer than a minute and prices per gigabyte of logs.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- A game in which nothing is bought shows no sold figure to the player.
- Every figure, product and installation the screen offers can also be reached by command.
