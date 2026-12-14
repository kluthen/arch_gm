---
id: req_segments_and_journeys
status: STABLE
type: REQUIREMENT
priority: 1
tags: [v0.3, customer-model, flow]
dependents:
  - [[rule_inactive_segment]]
  - [[rule_journey_call_tree]]
  - [[rule_journey_mix_model]]
  - [[rule_journey_requires_another]]
  - [[rule_one_queue_per_box]]
  - [[rule_segment_feels_weighted_journeys]]
  - [[rule_topology_several_segments]]
layer: BUSINESS
version: 0.5
human_name: Several segments and journeys
parents:
  - [[req_run_an_online_service]]
---

# Several segments and journeys

## INTENT
Customers differ: a company serves several kinds of customer, who use the service at different hours, through different operations of different costs, and tolerate and pay differently. The player learns that an outage at night for one segment is the middle of the day for another, and that a rare, heavy operation can be most of a box's load and makes cheap requests wait behind it.

## THE RULE / LOGIC
- A scenario has 1 to 16 customer segments (a cap measured against the performance budget), each with its own UTC offset and active hours, journeys, Apdex thresholds, price and patience.
- A segment has 1 to 12 journeys. A journey is one endpoint of the service: one operation with its own request rate per customer, its own cost at each box, its own Apdex threshold and timeout, and a weight saying how much it matters to the customer.
- The traffic of all segments and journeys meets in the boxes they share, so the traffic mix decides how loaded each box is.
- The read/write ratio is written as journeys: a write journey is a journey that costs more at the database. There is no write-specific mechanic.
- What a segment feels is its journeys' service, weighted by how much each journey matters to it, not by how many requests each makes.

## TECHNICAL INTERFACE
Scenario customers.segments[] (1 to 16); the journey trait's model journey_mix with journeys[] (1 to 12).

## EXPECTATION
- A scenario with two segments in different time zones loads them both, each generating traffic in its own local active hours, through the same server and database.
- A heavy journey with few requests raises the response time of every journey at the box it loads.
