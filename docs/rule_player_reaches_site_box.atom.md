---
id: rule_player_reaches_site_box
status: DRAFT
version: 0.4
priority: 2
parents:
  - [[req_sites]]
  - [[req_visibility_and_availability]]
dependents:
  - [[specification_site_reachability]]
human_name: What the player can reach of a site box
tags: [v0.4, sites, network, visibility]
type: RULE
layer: BUSINESS
---

# What the player can reach of a site box

## INTENT
From afar, an unreachable server looks exactly like a dead one.

## THE RULE / LOGIC
The player reaches a site box (its metrics, a remote action) when: on its site S, internal(S) holds; elsewhere, online(S) holds; on another site T, online(S) and online(T) hold. A box the player cannot reach shows no data, as a crashed box does.

## TECHNICAL INTERFACE
Sensor readings as no data; remote actions refused with a notice.

## EXPECTATION
An up server on a site whose line has failed shows no data to a player elsewhere, exactly as a crashed one does, and shows its metrics once the player is on site.
