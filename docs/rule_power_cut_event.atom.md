---
id: rule_power_cut_event
status: DRAFT
human_name: Event: a power cut
type: RULE
version: 0.4
priority: 2
tags: [v0.4, sites, power, events]
parents:
  - [[req_sites]]
  - [[rule_event_declares_felt_or_unnoticed]]
dependents:
  - [[api_hardware_game_surface]]
  - [[rule_site_power_and_ups]]
  - [[specification_site_power_state]]
layer: BUSINESS
---

# Event: a power cut

## INTENT
The power goes out, for minutes or hours, and the game master sets when and how often.

## THE RULE / LOGIC
Event kind power_cut targets a site. Its duration is fixed (1 minute to 7 days) or {from, to}, drawn uniformly per occurrence on the stream power:<event id>:<n>. A background timing gives a rate of cuts. It declares felt or unnoticed, judged by ablation like a crash.

## TECHNICAL INTERFACE
Scenario event {kind: power_cut, target: <site id>, timing, params {duration}, expect: felt | unnoticed}; random stream power:<event id>:<n>.

## EXPECTATION
- A power cut with duration {from: 10m, to: 2h} draws each occurrence's duration in that range, the same for the same seed.
