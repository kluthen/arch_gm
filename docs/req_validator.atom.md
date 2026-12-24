---
id: req_validator
status: STABLE
type: REQUIREMENT
layer: BUSINESS
priority: 1
tags: [v0.1, validator]
parents:
  - [[req_scenario_contract]]
dependents:
  - [[api_game_reads]]
  - [[entity_scenario_finding]]
  - [[entity_validation_report]]
  - [[module_validate]]
  - [[rule_circular_dependencies]]
  - [[rule_felt_on_whole_customer_state]]
  - [[rule_felt_or_unnoticed_by_ablation]]
  - [[rule_heavy_hitter_warning]]
  - [[rule_validator_accept_run]]
  - [[rule_validator_customer_warnings]]
  - [[rule_validator_durability_warnings]]
  - [[rule_validator_events_fire_by_timing]]
  - [[rule_validator_hardware_checks]]
  - [[rule_validator_hardware_warnings]]
  - [[rule_validator_monitoring_checks]]
  - [[rule_validator_more_boxes_warnings]]
  - [[rule_validator_reference_checks]]
  - [[rule_validator_references_for_offers_and_segments]]
  - [[rule_validator_report_contents]]
  - [[rule_validator_report_per_segment]]
  - [[rule_validator_runs_in_parallel]]
  - [[rule_validator_runs_with_hardware]]
  - [[rule_validator_warnings]]
version: 0.4
human_name: The validator
---

# The validator

## INTENT
Every scenario passes a deterministic gate before anyone plays it: well-formed, it runs, every event fires, and each event is felt or goes unnoticed as the game master declared. Whether it can be won is the playtest's job, not the validator's.

## THE RULE / LOGIC
Stages, each run only if the previous one passed; all findings of a stage are reported together, each with its path and, for the file stages, its line:
1. Parse: the YAML subset; format and version known.
2. Schema: every field known and typed; required fields present; values in range; every kind and model in the engine's registries.
3. References and semantics.
4. Runs: full deterministic runs with no player action, each to the end or to a loss, without an engine error (NaN, infinity, invariant breach): the idle run, with every event and the background hardware failures; the healthy run, where nothing goes wrong: no event at all, no hardware failure, no power cut and no network outage; and for each opportunity an accept run, the idle run with its offer accepted when it opens.
5. Events fire: in the idle run, every event with a fixed or windowed timing fires before the game ended, with effect; a background event fires at least once; an opportunity's offer opens. A conditional event that does not fire is a warning, not a finding.
6. Felt or unnoticed: for each event (a crash, a part_failure, a power_cut, a network_outage among them), an ablation run (the idle run without that event) compared with the idle run against the event's expect; an opportunity's ablation is measured, never judged; a catalogue_change is declared unnoticed and judged only on firing.
7. Determinism: the idle run, repeated, ends on the same state hash.
The runs are independent and may run in parallel, each giving the result it gives when run alone.

## TECHNICAL INTERFACE
archgm validate <scenario.yaml> [--json] [--write]; exit status 0 valid, 1 invalid, 2 usage or I/O error.

## EXPECTATION
Every validator rule has an invalid fixture with its expected finding (path, line where applicable, code); full validation of the simplest scenario takes at most 60 s on the reference machine.
