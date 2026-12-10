---
id: module_validate
status: STABLE
human_name: validate: the runs, the measurements and the verdict
tags: [v0.1, architecture, validator]
parents:
  - [[req_validator]]
  - [[rule_event_declares_felt_or_unnoticed]]
  - [[rule_felt_or_unnoticed_by_ablation]]
  - [[rule_validator_report_contents]]
  - [[rule_validator_warnings]]
layer: ARCHITECTURE
version: 0.1
priority: 2
dependents: []
type: MODULE
---

# validate: the runs, the measurements and the verdict

## INTENT
archgm validate runs a scenario the way the game will, with no player, and turns what those runs show into a verdict and a report the game master can act on.

## THE RULE / LOGIC
- Stages 1 to 3 are the scenario loader's, taken as it reports them (entity_scenario_finding). Stage 3 ends with the conditional events' conditions, which only a built game can judge: a game is built with sim.New, and a *sim.ConditionalError is the stage-3 finding unknown_observable at events[i].timing.when.observable or invalid_condition at events[i].timing.when.value; any other error building the game is left to the runs. Stages 4 to 7 run the loaded scenario through sim with no player action, each run built with sim.New and stepped to its end or its loss; what a run is read through is api_game_reads, at every minute's end, and every tick where a measurement needs it.
- Stage 4: the idle run, with every event, and the healthy run, with Options.Without listing every event. An error from Step is the finding engine_error, naming the run, the tick, the layer and the quantity.
- Stage 5, from the idle run's Events(), each finding at the path events[i]: an event not fired when the game ended is event_after_end; one fired without effect is event_without_effect. A background event must draw at least one occurrence before its to and fire at least one before the run ends (else event_after_end), and at least one of its occurrences must have an effect (else event_without_effect). A conditional event that does not fire is no finding: it is the warning conditional_event_not_fired.
- Stage 6: per event, an ablation run (Options.Without holding that event alone, every occurrence of a background event with it) compared with the idle run at every minute's end up to the earlier of their ends, on each segment's satisfaction and customers and on cash. unnoticed: all of them equal, the satisfactions bit for bit; felt: a satisfaction differing by at least 0.01, or a customer count differing, at some minute; otherwise barely felt. A conditional event that did not fire in the idle run is not measured, and the report's events leave it out. Findings at events[i]: felt_event_unnoticed (declared felt, measured unnoticed); unnoticed_event_felt (declared unnoticed, measured felt); event_barely_felt (neither), its message naming the event's instant and telling the game master to move it, or declare it unnoticed and move it out of active hours.
- Stage 7: the idle run, run again, ends on the same state hash, else not_deterministic.
- A finding of stages 4 to 7 has its stage, its code, its path (empty for a run as a whole), its message, and line and column 0.
- Measurements:
  - the lowest balance: the lowest cash at the start, at any minute's end or at the run's last tick, and the first instant it was reached;
  - the runway at zero customers: the starting cash divided by the monthly costs at the start (each box's monthly price at its starting size, plus the recurring expenses), in months; none when those costs are zero or less;
  - an active minute is a minute with traffic; the lowest active Apdex is the lowest journey.apdex over the healthy run's active minutes;
  - the mean response time: the healthy run's journey.response_time at every tick, weighted by that tick's journey.arrivals, in seconds; none without traffic;
  - the journey.* names exist only for one segment with one journey: in any other scenario the healthy run reads none of them, so it has no active minute, no lowest active Apdex and no mean response time, and the report's figures are null;
  - a segment's apdex_t, for the warning: its first journey's;
  - the settle level: per segment, the mean of its satisfaction over the minute ends of the healthy run's last seven days, or of the whole run when shorter; the report's settle level is the first segment's (segment 0), the warning checks every segment's;
  - a run's customers and its bad-service customer-minutes, in the report: summed over every segment;
  - an event's felt measurement: the largest satisfaction difference at any minute's end, and the customers lost to it, the ablation run's customers minus the idle run's at the earlier end;
  - the server's utilisation: the server box's cpu reading, minute by minute.
- Warnings, with their codes: idle_run_won (the idle run is won); objective_met_at_start (an objective is met by the idle run's first tick); resize_pointless (resize is available and the server's cpu never goes above 50 in the idle run); healthy_apdex_below_adequacy (an active minute of the healthy run below the segment's adequacy); healthy_settles_below_churn_threshold (the settle level below the segment's churn threshold); apdex_t_below_five_response_times (apdex_t under five times the mean response time); runway_longer_than_game (the runway, in months of 30.436875 days, longer than the game, or no runway at all); felt_event_after_last_billing (a felt event fires after the game's last billing day, or the game has no billing day); peak_end_with_simplest_models (a segment's satisfaction model is peak_end and its churn and acquisition models are linear_hazard and steady_rate, with no renewal); conditional_event_not_fired (a conditional event does not fire in the idle run).
- An instant in a finding or a warning is written in UTC and in each segment's local time, the segment's id before its time when there are several.
- The command: archgm validate <scenario> [--json] [--write]. Text by default; --json prints the report document (entity_validation_report); --write writes that document, atomically, as validation.json beside the scenario file, which must then be read as its folder's scenario.yaml (any other file is a usage error), whether the scenario is valid or not. Exit statuses: 0 valid, 1 invalid, 2 usage or I/O error.
- validate imports scenario, registry, sim, money and version, never session or anything above it.

## TECHNICAL INTERFACE
internal/validate: validate.go (Validate, the stages), ablation.go (stage 6), report.go (the document), warnings.go; internal/cli/validate.go (archgm validate).

## EXPECTATION
- An unnoticed event leaves satisfaction, customers and cash bit-identical; a felt one differs by 0.01 or a customer; an event in between is refused as event_barely_felt.
- An event fired without effect in the idle run is refused with event_without_effect.
- Each warning has a valid fixture that raises it and still validates.
- Full validation of the first scenario takes at most 60 s on the reference machine.
