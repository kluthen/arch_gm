---
id: rule_monitoring_readable_where_reachable
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.6
priority: 2
tags: [v0.6, monitoring]
human_name: Installed software is read only while its box is reached
parents:
  - [[req_monitoring]]
dependents: []
---

# Installed software is read only while its box is reached

## INTENT
What is installed on a site goes silent with the site, while a service can be read from anywhere.

## THE RULE / LOGIC
- Software installed on a box shows its readings only while the player can reach that box, as for the free figures; so when a site is cut off, what is installed there goes silent, unless the player is on that site.
- A monitoring service can be read from anywhere, but cannot read the boxes of a site that is cut off, wherever the player is.
- Minutes missed stay a gap: they are not filled in later.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- After a site's connection returns, the minutes it missed are still a gap.
