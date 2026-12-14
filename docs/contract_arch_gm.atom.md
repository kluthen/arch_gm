---
id: contract_arch_gm
status: STABLE
version: 0.2.1
priority: 1
human_name: arch_gm Contract
tags: [governance, contract, v0.1]
parents: []
dependents: []
type: CONTRACT
layer: BUSINESS
---

# arch_gm Contract

## INTENT
State once, and versioned, what arch_gm guarantees to anything outside the project: the authors and tools that write scenarios, the players, programs and clients (the browser UI among them) that drive the local server or the command line, and whoever keeps a save or a recorded stream. A change to one of these guarantees is a deliberate, versioned decision, never a silent drift. Most of the project's atoms are internal detail this contract does not track.

## THE RULE / LOGIC
The guaranteed surface, by area, with the atoms that state each guarantee:

1. **The scenario format, `archgm/scenario` version 1.** A scenario valid under format version 1 keeps its meaning. Additions (a new registry entry, a new optional field or block, a wider supported topology) never change the format version; an incompatible change (a field renamed, removed, or given another meaning) is a new format version, and an engine rejects loudly any version, kind, model, field or reference it does not know. Atoms: `req_scenario_contract`, `req_scenario_structure`, `req_scenario_values`, `rule_scenario_yaml_strict_subset`, `rule_scenario_input_bounded`, `rule_scenario_canonical_json`, `rule_scenario_format_version`, `rule_unknown_rejected_with_known_list`, `rule_scenario_schema_generated`, `rule_scenario_folder_layout`, `rule_supported_topology`.
2. **Registry names and their parameters.** A registry entry's name is never reused with another meaning, and an incompatible change is a new entry beside the old one. The entries a scenario can name, with their parameter names, types, units and ranges, hold. Atoms: `rule_registry_entry_contract`, `rule_incompatible_change_means_new_entry`, `rule_segment_traits_are_models`, `req_simplest_catalogue`, `rule_restart_action`, `rule_resize_action`, `rule_crash_event`, `rule_event_timing_fixed_or_windowed`, `rule_event_declares_felt_or_unnoticed`, `rule_host_metrics_basic_sensor`, `rule_objective_survive`, `rule_objective_customer_count`, `rule_objective_keep_cash_above`, `rule_object_storage_kind`, `rule_policy_kinds`, `rule_ransomware_event`, `rule_region_outage_event`, `rule_data_deleted_event`, `rule_disk_gauge_host_metric`.
3. **The validator's verdict.** What makes a scenario valid or invalid, the command, its report document and its exit statuses. Atoms: `req_validator`, `rule_validator_reference_checks`, `rule_felt_or_unnoticed_by_ablation`, `rule_validator_report_contents`.
4. **The save format, `archgm/save` version 1, and replay.** A save is self-contained and replays identically, on x86-64 Linux (the one supported platform), under the engine version that recorded it; until v1.0 no later engine owes it compatibility, and a save replayed by another version reports a differing checkpoint naming both versions. Atoms: `req_deterministic_simulation`, `rule_daily_state_checkpoints`, `rule_action_stamped_with_current_tick`, `rule_one_action_per_box_or_rule_per_tick`, `rule_speed_never_changes_the_game`, `req_save_and_replay`, `rule_save_document_contents`, `rule_save_input_bounded`, `rule_replay_verifies_checkpoints`, `rule_replay_events_and_rerecord`.
5. **The player API: HTTP API version 1, the player commands, and live play.** Every document carries "api": 1. The routes, request and response documents, observable names, alert condition forms, error codes and exit statuses hold, and so do the rules of live play a client relies on. Atoms: `req_engine_api`, `req_session_operations`, `rule_api_errors_have_stable_codes`, `req_http_api`, `rule_server_loopback_by_default`, `rule_host_and_origin_checked`, `rule_scenarios_by_id_only`, `rule_request_inputs_bounded`, `req_player_cli`, `req_live_play`, `rule_new_game_waits_for_its_player`, `rule_one_player_per_game`, `rule_leave_is_the_only_stop`, `rule_no_inactivity_timeout`, `rule_unjoined_game_takes_no_action`, `rule_speed_ladder`, `rule_run_until_bound`, `rule_server_writes_saves`, `rule_server_reloads_unfinished_games`, `req_blocking_wait`, `req_alert_rules`, `rule_alert_condition_forms`, `rule_alert_lifecycle`, `rule_firing_alert_drops_speed_to_x1`, `rule_alert_actions_are_player_actions`, `req_player_view`, `rule_two_views`, `rule_observables_granted_by_sensors`, `rule_unavailable_actions_absent`, `rule_notice_kinds`, `rule_end_of_game_result`, `rule_api_grows_by_addition`, `rule_scenarios_listing`, `rule_games_listing_fields`, `rule_alerts_listing_fields`, `rule_journals_resume_exactly`, `rule_business_observables_history`, `rule_player_view_costs_block`, `rule_segment_utc_offset_visible`, `rule_state_carries_scenario_text`, `rule_join_lease`, `rule_lease_is_not_game_state`, `rule_set_policy_action`, `rule_backup_button`, `rule_restore_button`, `rule_restore_test`, `rule_backup_reports_granted`, `rule_backup_notices`.
6. **The author API: the author commands and the headless tools.** Atoms: `req_author_path`, `rule_stepping_runs_past_alerts`, `rule_run_stop_conditions`, `req_headless_tools`.
7. **The state stream messages.** The message types and their fields, identical over server-sent events and NDJSON. Atoms: `req_state_stream`, `rule_frames_carry_span_aggregates`, `rule_stream_cadence`, `rule_slow_subscriber_dropped`.
8. **Who may do what through these interfaces.** The actors, what each may see and do, and how a denial is answered. Atoms: `req_access_model`, `rule_actor_follows_from_how_started`, `rule_player_only_mode`, `rule_omniscient_view_author_only`, `rule_saves_author_only`, `rule_author_mode_server`, `rule_playtest_mode_server`, `rule_denials_visible_but_blocked`, `rule_watching_is_read_only`, `rule_no_ui_on_playtest_server`.
9. **The published JSON Schemas** (scenario, save, API documents, stream messages, validation report) under schema/ always match the engine that ships them.

Outside the surface (internal; changing them never touches this contract):
- `req_tech_debt_backlog`, an internal governance anchor for work not yet traced to a requirement, not a guarantee.
- The simulated world and its balance: the flow model, box states, the customer model, the economy, the rules of winning and losing beyond the objective kinds' names and parameters, and every default value. Determinism is promised within one engine version; a balance change legitimately changes a game. These are `req_run_an_online_service` and the atoms below it that the list above does not name.
- The browser UI's own behaviour: `req_browser_ui` and the atoms below it (what the game screen shows and how, its words, accessibility, browsers and screens, its performance targets, how it holds and leaves a game), and the user stories of the learner and the teacher. The UI is a client of the player API above; what it relies on is guaranteed there, never through its own atoms.
- The game image (`req_game_image`): built locally, never published; the player API it serves is guaranteed above.
- How the project checks itself: `req_quality` and its atoms, the performance budget, the validator's warnings, the game master, the playtester, the playtest launcher and the generated agent references (`req_scenario_authoring` and the atoms below it).
- Every DOMAIN atom.
- The engine's internal structure, recorded as ARCHITECTURE atoms: the package layout and its dependency rules (`module_internal_packages`, `specification_package_dependencies`), the command table (`module_cli_commands`), deterministic arithmetic, randomness and money (`module_detmath`, `specification_determinism_rules_test`, `module_rng`, `module_money`), the registry and its parameter specifications (`module_registry`, `entity_parameter_specification`) and the strict YAML reader (`api_strict_yaml_reader`). What they serve that is guaranteed is guaranteed through the BUSINESS atoms listed above, never through them.

## TECHNICAL INTERFACE
- **Governance role.** Read whenever a change would remove, alter or add an atom listed in the surface above, or change a format version or the API version. Never listed in any atom's parents or dependents; exactly one CONTRACT atom exists in the project.
- **Versioning.** Before 1.0 the scheme follows semantic versioning's 0.x convention: an additive change (an atom newly added to the surface, a guarantee widened) takes a PATCH bump, and so does a closed set of values (an enum) opened into a string whose known values stay; a breaking change (a surface atom removed, or altered so that a guarantee above no longer holds) takes a MINOR bump and needs the owner's explicit confirmation. 0.1.x is the contract product v0.1 set, kept by v0.2 and v0.3, which only added to it; 0.2.x is the contract product v0.4 set, widened by v0.5's additions. The bump lands in the same change as the atom it concerns.
- **Status of the listed atoms.** A listed atom binds once it is STABLE. Promoting an atom already listed here to STABLE does not bump the version: it is already part of this enumeration.
- **Formats this contract pins:** scenario format archgm/scenario version 1; save format archgm/save version 1; API documents "api": 1 and HTTP routes under /v1.

## EXPECTATION
- atd lint reports exactly one CONTRACT atom, and every atom named in the surface exists.
- No atom lists this contract in its parents or dependents.
- A change that removes or alters the guarantee of a STABLE listed atom carries a version bump of this contract in the same change.
- A scenario of format version 1 written by any engine under this contract's MINOR number loads in every later one; the committed schemas regenerate unchanged.
- A save of format version 1 replays identically under the engine version that recorded it; until v1.0 no later engine owes it compatibility, and a save replayed by another version reports a differing checkpoint naming both versions.
