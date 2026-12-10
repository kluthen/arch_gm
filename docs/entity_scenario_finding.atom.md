---
id: entity_scenario_finding
status: STABLE
type: ENTITY
tags: [v0.1, architecture, scenario-format, validator]
parents:
  - [[req_validator]]
  - [[rule_scenario_yaml_strict_subset]]
dependents: []
layer: ARCHITECTURE
version: 0.1
priority: 2
human_name: A finding of the file stages
---

# A finding of the file stages

## INTENT
Every reason a scenario file is refused before any run (parse, schema, references and semantics) has one shape, with a stable code a test or a program can match and the place in the file a person can go to.

## THE RULE / LOGIC
- A finding carries: its stage (1 parse, 2 schema, 3 references and semantics); a code, a stable snake_case word naming the rule broken; the path of the offending node (events[1].timing.window.to), empty for the document as a whole; its line and column from 1, 0 when the finding is about the whole file or when no line is known; and a message for people, which for an unknown name lists every name the engine knows.
- Stage 1 codes. The strict YAML reader's refusals, codes unchanged: too_large, too_deep, yaml_syntax, yaml_empty, yaml_multiple_documents, yaml_anchor, yaml_alias, yaml_merge_key, yaml_explicit_tag, yaml_duplicate_key, yaml_too_many_refusals. A scenario given as JSON: json_syntax, json_trailing_data, json_duplicate_key. The format and its version: unknown_format (the file does not name archgm/scenario), unsupported_version (a version this engine does not read, or none).
- Stage 2 codes: unknown_field, missing_field, wrong_type (a value of the wrong kind, such as a number for a duration), bad_value (a value outside its syntax), out_of_range (a value outside its range, or a list of the wrong length), unknown_value (a word outside its field's list), unknown_kind (a kind, or a size's for, not in the registry), unknown_model (a trait model the segment kind does not accept), unknown_timing, unknown_action, not_whole_minute (start or end not on a whole minute, which their type requires).
- Stage 3 codes: reserved_id, duplicate_id, unknown_reference, size_for_mismatch, end_not_after_start, span_too_long, instant_outside_game, window_reversed (also an objective's during whose from is not before its to), timeout_too_short, rise_time_below_fall_time, currency_not_two_decimals, size_not_available, no_objective, base_mem_above_ram, recover_after_with_auto_only, market_size_below_initial_customers, topology_not_supported, no_active_segment (every segment declared active: false), limit_exceeded (more events or objectives than a scenario may have), target_required (no target on an event whose kind acts on a box or a segment), target_refused (a target on an event whose kind acts on nothing), expect_not_for_kind (an expect value the event's kind does not accept), not_whole_minute (a whole-minute duration a kind's default or a cross-field rule requires, such as a signal's ticket_delay or social_delay, not a whole number of minutes), account_not_in_term (a file account whose term started after start, or renews at or before it), refund_on_contract (refund_share above 0 on a contract segment), push_target_not_self_serve (a marketing push on a segment of another kind than self_serve), push_target_inactive (a marketing push on a segment declared active: false), ahead_with_announce_ahead_only (ahead missing with announce ahead, or given without it), announce_ahead_with_when (a push announced ahead whose timing is when), min_apdex_not_below_adequacy (a push's min_apdex at or above its target's adequacy), on_with_during (an objective with both on and during), mode_not_for_kind (on or during on an objective kind taking neither), renewal_outside_game (an account_renews in the file whose account does not renew in [start, end)), offer_answers_not_available (an opportunity event while availability.actions lacks accept_offer or decline_offer), started_on_inactive_segment (started on an account of a segment declared active: false), activate_segment_not_inactive (activate_segment on a segment active at the start), segment_activated_twice (a segment more than one offer activates), add_account_segment_not_active (add_account on a segment neither a contract segment active at the start nor activated by an earlier effect of its offer), add_account_in_background_offer and add_expense_in_background_offer (those effects in an offer with a background timing, each of whose occurrences would add the same account or line), and id_not_folder_name: a file read as a folder's scenario.yaml whose id is not the folder's name, found at the path id; the same content read under any other file name is not checked against a folder.
- not_whole_minute is one rule, a time in whole minutes, applied at two stages: at stage 2 where the field's type sets it (start, end), and at stage 3 where a kind's default or a cross-field rule does (a signal's ticket_delay, social_delay). It is one code, never two rules. missing_field likewise reaches stage 3 where a cross-field rule requires a field: started on an account of a segment active at the start. duplicate_id at stage 3 also covers an offer's add_account id already in its segment and an add_expense id already used by a scenario line or another offer; unknown_reference an added account_renews naming no file account nor one added earlier in the same offer.
- A code, once given, is never reused for another rule; a new rule gets a new code.
- All findings of a stage are reported together, in document order (by line, then column, a finding without a line first), and a stage runs only if the one before it gave none. Within stage 3, the topology rule is checked only when the reference and semantic checks before it found nothing, since a broken reference says more than the topology it breaks.
- A plain << in value position is not a merge key: the YAML library tags it !!merge, and the decoder reads it as the text << where text is expected (and as a type error elsewhere), never as a refusal.
- Each rule has at least one invalid fixture under testdata/scenarios/invalid/, whose expected findings are their stage, path, line and code. A fixture is named for the rule it breaks (no-objective.yaml); a rule met in several places has one fixture per variant, named for the rule and the variant (unknown-reference-box-size.yaml, topology-not-supported-journey.yaml); a JSON input's fixture is a .json file; the folder-name rule's fixture is a folder, id-not-folder-name/scenario.yaml. The file over the size limit is made by the test rather than committed.

## TECHNICAL INTERFACE
internal/scenario: finding.go (the Finding and Findings types, the stages, the codes of stages 1 and 2), reader.go (the reader's codes), semantics.go (the codes of stage 3). Load and LoadFile return the findings of the first stage that has any, as Findings.

## EXPECTATION
- Every rule of stages 1 to 3 has a fixture refused with its expected stage, path, line and code, and every code is met by some fixture.
- The reader's fixtures keep their codes.
- A folder's scenario.yaml whose id is not the folder's name is refused at stage 3 at the path id; the same content in a file of another name loads.
