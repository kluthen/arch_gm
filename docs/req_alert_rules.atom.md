---
id: req_alert_rules
status: STABLE
type: REQUIREMENT
layer: BUSINESS
priority: 1
tags: [v0.1, alerting]
parents:
  - [[req_live_play]]
version: 0.1
human_name: Player alert rules
dependents:
  - [[entity_alert_change]]
  - [[module_alert_engine]]
  - [[rule_alert_actions_are_player_actions]]
  - [[rule_alert_condition_forms]]
  - [[rule_alert_conditions_on_signals]]
  - [[rule_alert_evaluation_points]]
  - [[rule_alert_levels]]
  - [[rule_alert_lifecycle]]
  - [[rule_alert_on_a_stopped_figure]]
  - [[rule_alert_on_an_average]]
  - [[rule_alerts_listing_fields]]
  - [[rule_firing_alert_drops_speed_to_x1]]
  - [[specification_sim_monitoring_source]]
---

# Player alert rules

## INTENT
Without alerts nobody could play at speed: the player's own alert rules, on what the player can see, wake them in time.

## THE RULE / LOGIC
- An alert rule is a condition the player sets, under an id the player chooses (an identifier); its alert is the state it produces. A malformed rule id is refused with invalid_params, naming rule as the field at fault; every refusal of an alert operation names, as its path, the field it concerns.
- Rules watch the free basic host metrics and the business figures; a game holds at most 32 rules.
- Rules are evaluated by the engine; alert state is game state, in the state hash and the save.
- Basic alert rules have no timed silences and no alert policies.
- The alert actions (set, delete, acknowledge) are player actions, always available.

## TECHNICAL INTERFACE
archgm game alert set|delete|ack|list; the HTTP alerts routes; the alert log; the stream's alert messages.

## EXPECTATION
Tests cover the whole alert lifecycle and the drop to x1, with the live driver's clock injected.
