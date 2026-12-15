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
version: 0.4
priority: 2
dependents: []
type: MODULE
---

# validate: the runs, the measurements and the verdict

## INTENT
archgm validate runs a scenario the way the game will, with no player, and turns what those runs show into a verdict and a report the game master can act on.

## THE RULE / LOGIC
- Stages 1 to 3 are the scenario loader's, taken as it reports them (entity_scenario_finding). Stage 3 ends with the conditional events' conditions, which only a built game can judge: a game is built with sim.New, and a *sim.ConditionalError is the stage-3 finding unknown_observable at events[i].timing.when.observable or invalid_condition at events[i].timing.when.value; any other error building the game is left to the runs. Stages 4 to 7 run the loaded scenario through sim with no player action, each run built with sim.New and stepped to its end or its loss; what a run is read through is api_game_reads, at every minute's end, and every tick where a measurement needs it.
- Stage 4: the idle run, with every event and the parts' drawn failures, and the healthy run, with Options.Without listing every event and Options.WithoutFailureDraws set, so it has no drawn failure, cut or outage (specification_run_without_drawn_failures). The idle run records each part failure it drew (Game.DrawnFailures: its instant, its part, its effect: array_degraded, array_lost, box_down, site_unreachable, site_offline, ups_down or none), which the report lists. An error from Step, or a panic in a run, is the finding engine_error, naming the run, the tick, the layer and the quantity.
- Stage 5, from the idle run's Events(), each finding at the path events[i]: an event not fired when the game ended is event_after_end; one fired without effect is event_without_effect. A background event must draw at least one occurrence before its to and fire at least one before the run ends (else event_after_end), and at least one of its occurrences must have an effect (else event_without_effect). A conditional event that does not fire is no finding: it is the warning conditional_event_not_fired.
- Stage 6: per event, an ablation run (Options.Without holding that event alone, every occurrence of a background event with it; part_failure, power_cut and network_outage among them; a catalogue_change, which changes the shop and never what customers feel, has none and is measured unnoticed, judged only on firing) compared with the idle run at every minute's end up to the earlier of their ends (rule_felt_on_whole_customer_state), reading at each: every segment's remembered satisfaction, customers and customers not won; the hash of the customers' whole state (Game.CustomerStateHash: each segment's figures, then the customer sections the game has, as the state encoding writes them: active flags, memories, reputation, signals' delay lines, contract accounts with their term means, pushes); the contract accounts' outcomes (with contract segments); and the cash, through which the ledger is compared. felt: a remembered satisfaction differing by at least 0.01, a customer count differing, the customers not won differing by at least one, an account's outcome differing, or the cash differing, at some minute; unnoticed: otherwise, when the customer-state hashes are equal at every minute; barely felt: otherwise (so a difference in an account's term means alone is barely felt). A conditional event that did not fire in the idle run is not measured, and the report's events leave it out. An event declared expect: offered is measured and never judged; for each such event that fired in the idle run, an accept run (specification_accept_run_entry_point), recorded as the idle run is, an engine error there being a finding at events[i]. Findings at events[i]: felt_event_unnoticed (declared felt, measured unnoticed); unnoticed_event_felt (declared unnoticed, measured felt); event_barely_felt (neither), its message naming the event's instant and telling the game master to move it, or declare it unnoticed and move it out of active hours.
- Parallel runs: the ablations and accept runs of stage 6 run in parallel, at most GOMAXPROCS at once, each from its own Options and sharing nothing; a tick still runs on one goroutine, so every run's result is the one it has alone, and the findings and the report are assembled in event order.
- Stage 7: the idle run, run again, ends on the same state hash, else not_deterministic.
- A finding of stages 4 to 7 has its stage, its code, its path (empty for a run as a whole), its message, and line and column 0.
- Measurements:
  - the lowest balance: the lowest cash at the start, at any minute's end or at the run's last tick, and the first instant it was reached;
  - the runway at zero customers: the starting cash divided by what the start charges each month, the costs block's monthly total: each cloud box's monthly price at its starting size, the recurring expenses and the service fees (each internet line's and support contract's monthly fee as the idle run's game gives them at the start, none for a line on a shared site); a site box's size price is never counted, as it is never charged; in months; none when those costs are zero or less;
  - an active minute is a minute with traffic; the lowest active Apdex is the lowest journey.apdex over the healthy run's active minutes;
  - the mean response time: the healthy run's journey.response_time at every tick, weighted by that tick's journey.arrivals, in seconds; none without traffic;
  - the journey.* names exist only for one segment with one journey: in any other scenario the healthy run reads none of them, so it has no active minute, no lowest active Apdex and no mean response time, and the report's top-level figures are null;
  - per segment, for every shape: its active minutes and lowest active Apdex from its own minute Apdex (Game.SegmentMinuteApdex), and its mean response time from its journeys' responses weighted by their arrivals (Game.SegmentTickResponse);
  - a segment's apdex_t, for the warning: its first journey's;
  - the settle level: per segment, the mean of its satisfaction over the minute ends of the healthy run's last seven days, or of the whole run when shorter; the report's top-level settle level is the first segment's (segment 0); a segment's own settle level, in the per-segment report and for the warning, is that of its remembered satisfaction, the stock itself for v0.1's models;
  - the renewals decided in the healthy and the idle runs, with their draws (Game.RenewalDraws), each marketing push event's customers won (Game.PushWon), and whether each segment was ever active;
  - a run's customers and its bad-service customer-minutes, in the report: summed over every segment;
  - an event's felt measurement: the largest satisfaction difference at any minute's end, and the customers lost to it, the ablation run's customers minus the idle run's at the earlier end;
  - the server's utilisation: the server box's cpu reading, minute by minute.
- Warnings, with their codes, in this order: idle_run_won (the idle run is won); objective_met_at_start (an objective is met by the idle run's first tick); resize_pointless (resize is available and the server's cpu never goes above 50 in the idle run); healthy_apdex_below_adequacy (an active minute of a segment in the healthy run below its adequacy); healthy_settles_below_churn_threshold (a segment active at the start whose remembered settle level is below its churn threshold, or below its renewal threshold); apdex_t_below_five_response_times (a segment's apdex_t under five times its mean response time); runway_longer_than_game (the runway, in months of 30.436875 days, longer than the game, or no runway at all); felt_event_after_last_billing (a felt event fires after the game's last billing day, or the game has no billing day); peak_end_with_simplest_models (a segment's satisfaction model is peak_end and its churn and acquisition models are linear_hazard and steady_rate, with no renewal); conditional_event_not_fired (a conditional event does not fire in the idle run); felt_event_unheard (with a delayed_signals segment, an event measured felt, not declared offered, that changes no segment's tickets and not the mentions at any minute); account_not_renewed_in_healthy_run (an account that does not renew at some renewal of the healthy run, once per account); push_converts_nobody (a marketing push event that fired in the idle run and won no customer there); segment_never_active (a segment declared active: false that no offer's accept run activates); offer_accept_run_lost (an offer whose accept run ends lost while the idle run does not); customer_count_above_start (a customer_count objective's at_least above its segment's customers at the start, every segment's without a segment, and no offer in the scenario adds customers there); push_objective_met_in_idle_run (an objective judged over a marketing push met in the idle run); then, with a hardware block: hw_unrepairable (a part that fails in the idle run, drawn or by a part_failure event fired with effect, with no route to replace or repair it: no spare of its kind on its site, no model of its kind the shop sells at the start or once an offer or a catalogue_change shows it, no supplier covering it; whether an action is available is not checked); hw_priced_size (a site box whose size has a price, which is never charged); hw_past_retirement (a part whose expected retirement falls strictly before the start); hw_hidden_model (a model marked hidden that no offer's unlock_models nor any catalogue_change shows); hw_cuts_no_ups (a site with background power cuts and no UPS).
- An instant in a finding or a warning is written in UTC and in each segment's local time, the segment's id before its time when there are several.
- The command: archgm validate <scenario> [--json] [--write]. Text by default; --json prints the report document (entity_validation_report); --write writes that document, atomically, as validation.json beside the scenario file, which must then be read as its folder's scenario.yaml (any other file is a usage error), whether the scenario is valid or not. Exit statuses: 0 valid, 1 invalid, 2 usage or I/O error.
- validate imports scenario, registry, sim, customers, money and version, never session or anything above it.

## TECHNICAL INTERFACE
internal/validate: validate.go (Validate, the stages), ablation.go (stage 6), report.go (the document), warnings.go, hardware.go (the hardware report block and warnings); internal/cli/validate.go (archgm validate).

## EXPECTATION
- An unnoticed event leaves satisfaction, customers and cash bit-identical; a felt one differs by 0.01 or a customer; an event in between is refused as event_barely_felt.
- An event fired without effect in the idle run is refused with event_without_effect.
- Each warning has a valid fixture that raises it and still validates.
- Full validation of the first scenario takes at most 60 s on the reference machine.
