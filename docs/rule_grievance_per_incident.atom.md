---
id: rule_grievance_per_incident
status: STABLE
type: RULE
layer: BUSINESS
human_name: Each incident leaves a grievance
tags: [v0.3, customer-model, satisfaction]
parents:
  - [[req_full_customer_model]]
dependents: []
version: 0.5
priority: 2
---

# Each incident leaves a grievance

## INTENT
Customers remember repeated incidents: the fifth short outage this month costs more than the first.

## THE RULE / LOGIC
Under peak_end, an incident, for a segment, is a run of minutes in which the segment used the service and felt an Apdex below its adequacy; minutes in which nobody used the service neither extend nor end it. Each segment keeps a grievance count G (a real number, at least 0, starting at 0) and whether an incident is in progress. When an incident ends (a minute with use at or above adequacy after one below), G grows by 1. Every minute of calendar time G fades: it is multiplied by exp(-ln2 x 60 / grievance_half_life). grievance_half_life defaults to 30 days, range 1 day to 365 days. A settled data loss adds one grievance.

## TECHNICAL INTERFACE
peak_end parameter grievance_half_life; omniscient observable <segment>.grievances.

## EXPECTATION
- Three short outages in active hours on three days add three grievances, less what has faded.
- An outage that spans the night, with nobody using the service, is one incident, not two.
