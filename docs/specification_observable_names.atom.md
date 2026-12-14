---
id: specification_observable_names
status: STABLE
human_name: Observable names, units and grants
tags: [v0.1, architecture, visibility, alerting]
dependents: []
type: SPECIFICATION
version: 0.1
parents:
  - [[req_player_view]]
  - [[rule_absent_data_is_data]]
  - [[rule_observables_granted_by_sensors]]
  - [[rule_two_views]]
layer: ARCHITECTURE
priority: 2
---

# Observable names, units and grants

## INTENT
Every quantity a view can show, an alert rule can watch or an author's tool can read has one stable name, one unit and one grant, so the player view, the alert rules and the omniscient tools speak of the same thing.

## THE RULE / LOGIC
- An observable has a name, a unit and a grant. The units: percent (an integer percent), count (an integer), money (an amount, exact in micro-units), number (a float64). The grant is the game for a business observable, the granting sensor's registry name for a technical one, and none for an omniscient-only observable. The player view holds exactly the observables with a grant, but a segment's business observables while that segment is not active; the omniscient view holds them all.
- A value is a reading in the observable's unit, or no data.
- Player observables, each granted:
  - business, granted by the game, always with data: customers (count, every segment; a contract segment's customers are its active accounts); <segment>.customers (count); mrr (money: per segment its customers times its monthly price, a contract segment's its active accounts' yearly values over 12, summed); cash (money, the balance); unbilled (money, the hosting accrued this month and not yet billed).
  - technical, granted by sensors: <box>.<name> for every box and every name its sensors grant; host_metrics_basic grants <box>.cpu and <box>.mem, in percent, and, on a box that holds data, <box>.disk (the disk gauge of rule_disk_gauge_host_metric): a whole percent of the disk in use, at most 100. The value is the sensor's latest minute reading: no data before the first minute ends, and no data for a minute in which the box was up for none of its ticks; in the player view, also no data for a minute that ended while the player could not reach the box (rule_absent_data_is_data), the omniscient reading keeping the value.
  - hardware, granted by a hardware sensor on the sites that name it (rule_hardware_health_sensor): hardware_health grants <part>.status on each part the scenario lists there, <box>.array on each site box there and <site>.power on the site, counts; a part installed in play has none, and a site that does not name the sensor has none in either view. Each reads its target's state at the moment; in the player view, no data while the player cannot reach the target's site.
  - time is reserved too, but it is the view's clock, not a value: no condition watches it.
- Omniscient-only observables, without a grant:
  - per box: backlog (number, the requests queued after the last tick); and from the last tick's flow: calls (the calls per second offered to the box, summed over every call class it carries, a workload's classes included, so a box only a workload calls has them), admitted_calls (those admitted, summed likewise), utilisation (offered over capacity, unclamped), busy (the busy share, 0 to 1), response (the box's response time, seconds: its classes' response times weighted by their offered calls, their plain mean when none is offered, a single class's own), in_flight (the calls held in the box), mem_mb (its memory in use, MB).
  - the journey, only in a scenario of one segment with one journey, from the last tick's flow: journey.arrivals (requests per second offered), journey.admitted_share, journey.response_time (the mean response time, seconds), journey.tick_apdex, journey.tick_error_rate, journey.activity; from the last minute: journey.apdex (the minute's request-weighted Apdex) and journey.error_rate (its request-weighted error rate), no data for a minute without traffic.
  - the names v0.3 adds (specification_added_observable_names): <segment>.mrr, granted by the game; omniscient-only, each journey_mix journey's <segment>.<journey>.apdex, .rate and .error_rate, each segment's remembered, worst and grievances, and reputation; then, granted by the game, each segment's <segment>.tickets and the company's social, counts (specification_signal_observables).
  - v0.5's journeys that require another, from the last minute and omniscient-only: each such journey's <segment>.<journey>.blocked (number, the minute's blocked requests, the sum of the demand its prerequisite turned away), no data before the first minute ends (rule_blocked_demand_is_failed_demand).
  - v0.5's workloads, from the last minute and omniscient-only: each workload's workload.<id>.rate (number, the minute's mean arrivals per second) and workload.<id>.success (number, its successful share of its arrivals, no data when its arrivals were below 1e-9), and each third party's third_party.<id>.lost (number, the minute's lost events); all three read no data before the first minute ends (rule_workloads_beyond_customers, rule_third_party_events_lost_when_rejected).
  - per segment: satisfaction, base_churn_accumulator, dissatisfaction_churn_accumulator, acquisition_accumulator, not_won and bad_service_customer_minutes (numbers); won, lost_unhappy and lost_other (counts).
- Order, fixed for a game's life: customers, each segment's customers in scenario order, mrr, cash, unbilled; then each box in scenario order with its sensor observables (sensors in registry order, names in each sensor's order); then the omniscient-only ones: each box in scenario order (backlog, calls, admitted_calls, utilisation, busy, response, in_flight, mem_mb), the journey's in the order above, each segment in scenario order in the order above; then the names v0.3 adds, in their own order; then the hardware observables, per observable in its sensor's order (status, array, power) and per target in its list's order (the part list, the boxes, the sites); then v0.5's blocked counts, each segment in scenario order and in it each journey that requires another in its order; then v0.5's workload observables, each workload in scenario order (rate, success), then each third party in scenario order (lost); then the disk gauges, each box that has one in scenario order.
- Freshness. Every player observable, a box's backlog and every segment quantity is a function of the encoded state and the scenario, so alert evaluation, which reads only player observables, depends on the state alone. The last tick's and the last minute's flow quantities are outputs, not state: they are not encoded, they read no data until the game has run a tick (a minute's end, for the minute ones) since it was built or restored, and a box no active journey reaches has no data for them.
- Names never collide: boxes, segments, parts and sites share one id namespace, journey and workload are reserved identifiers none may take (as are customers, mrr, cash, social, unbilled and time), and the suffixes of boxes, segments, the journey, the workloads (workload.<id>.rate, .success) and the third parties (third_party.<id>.lost) are disjoint.

## TECHNICAL INTERFACE
The names in alert conditions, views, history, run stop conditions and stream frames; the stream's hello lists every name a view holds or may hold, an inactive segment's included. Read through api_game_reads (internal/sim/observables.go).

## EXPECTATION
- On the first scenario the player observables are exactly customers, bakeries.customers, mrr, cash, unbilled, app.cpu, app.mem, db.cpu and db.mem, then bakeries.mrr, and the stream's hello lists them all.
- A crashed box's cpu and mem read no data from the first full minute it is down.
- Two games in the same encoded state read the same value for every player observable.
- A scenario with a workload has workload.<id>.rate and .success, and one with a third party third_party.<id>.lost, in the omniscient view only, each with no data until the first minute ends.
- A scenario of two segments has no journey.* name; a segment not active has its customers out of the player view.
- A journey that requires another has <segment>.<journey>.blocked in the omniscient view only, no data until the first minute ends.
- A database that declares data, a NAS, and every database when a backup can run have <box>.disk in the player view, a whole percent at most 100.
