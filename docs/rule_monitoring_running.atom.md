---
id: rule_monitoring_running
status: DRAFT
tags: [v0.6, monitoring]
human_name: An installation running
parents:
  - [[req_monitoring]]
priority: 2
dependents: []
type: RULE
layer: BUSINESS
version: 0.6
---

# An installation running

## INTENT
Monitoring runs somewhere, and fails with where it runs.

## THE RULE / LOGIC
- During its setup an installation reads nothing; its load on the host begins when the setup ends.
- While the host is down, restarting, out of memory, encrypted or being restored, everything the installation watched stops; it resumes by itself when the host serves again, and it is not lost with the host's data.
- After the player stops an installation, its figures are not monitored unless another installation reads them. Their past readings stay readable, up to 14 days. Alert rules and pinned graphs on them are kept.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- The host's death stops all it watched and nothing else; the free figures of boxes still up go on.
