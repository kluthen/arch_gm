---
id: req_more_boxes
status: STABLE
version: 0.5
dependents:
  - [[rule_blocked_demand_is_failed_demand]]
  - [[rule_box_used_twice_counts_twice]]
  - [[rule_call_children_sequential_and_hard]]
  - [[rule_call_tree_start_points]]
  - [[rule_circular_dependencies]]
  - [[rule_data_growth_guidance]]
  - [[rule_data_named_apart_from_box]]
  - [[rule_disk_full_rejects_writes]]
  - [[rule_disk_gauge_host_metric]]
  - [[rule_disk_io_is_a_queue]]
  - [[rule_failure_follows_call_tree]]
  - [[rule_heavy_hitter_warning]]
  - [[rule_journey_call_tree]]
  - [[rule_journey_requires_another]]
  - [[rule_kind_gives_resources_step_gives_costs]]
  - [[rule_lanes_exist_without_monitoring]]
  - [[rule_line_rate_for_bulk_transfers]]
  - [[rule_map_nodes_and_lines]]
  - [[rule_more_boxes_changes_nothing_for_old_games]]
  - [[rule_object_storage_kind]]
  - [[rule_reach_per_call]]
  - [[rule_resize_offer_shows_disk_usage]]
  - [[rule_step_memory_cost]]
  - [[rule_third_party_events_lost_when_rejected]]
  - [[rule_topology_caps_are_performance_limits]]
  - [[rule_validator_more_boxes_warnings]]
  - [[rule_workload_drivers]]
  - [[rule_workloads_beyond_customers]]
  - [[specification_ui_v05_store_slices]]
  - [[specification_v05_view_documents]]
type: REQUIREMENT
priority: 1
human_name: More boxes
tags: [v0.5,topology,boxes]
parents:
  - [[req_run_an_online_service]]
layer: BUSINESS
---

# More boxes

## INTENT
A real service is never one server and one database. The player runs a service of several boxes, sees a failure follow the call tree it hits, and learns what a map of many boxes teaches: a gateway at the entry is a single point of failure, a quiet box can be the one everything depends on, someone else's traffic shares the capacity, and a slow service with a calm processor is often a disk. A teacher-author gets maps, call trees, gates, workloads, third parties, data sizes and line rates as levers.

## THE RULE / LOGIC
- A scenario may describe any map of boxes and lines, up to measured performance caps: servers, databases and object storage, with the customer segments and third parties outside the service.
- A customer journey is a call tree through the boxes, not a chain; a journey may require another journey to succeed first (logging in).
- Traffic is not only customers: a batch job, a partner's inbound events and, in play, backups load the boxes too.
- Each kind of box has its own resources (processor, memory, disk input/output, disk space), and each call costs some of them.
- A failure follows the tree: a box that is down fails the journeys that reach it, and only those.
- What the player sees of all this without monitoring is the lanes that exist, never their numbers; the numbers wait for the monitoring release.
- Not here: load balancers, instances, replicas, modules and placement, soft dependencies, parallel fan-out, retries and connection pools, start-up order.
- Scenario format 1, API 1 and save format 1 stay; by default a scenario that uses none of this version's mechanics plays as before and hashes as before; a logged engine change may change its hash, saves and replays. Earlier test scenarios and committed scenarios are not frozen: when a mechanic of this version makes one play differently or no longer fit, the scenario is upgraded (file changed, re-validated, its replays re-recorded), with the reason said and logged, rather than the engine bent to keep it.

## TECHNICAL INTERFACE
Scenario blocks: segments' journeys with call trees, architecture.third_parties, architecture.workloads, a box's data, the object_storage kind; the atoms below state each rule.

## EXPECTATION
- A scenario of six boxes with a gateway, a gated login, a nightly workload and a payment provider's events loads and plays.
- Every scenario written for an earlier version that uses none of this version's mechanics validates, plays as before, and hashes as before unless a logged engine change needs otherwise; one that this version's mechanics make play differently or no longer fit is upgraded, with its reason logged.
