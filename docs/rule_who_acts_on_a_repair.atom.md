---
id: rule_who_acts_on_a_repair
status: DRAFT
layer: BUSINESS
version: 0.4
parents:
  - [[req_hardware_repairs]]
dependents:
  - [[api_hardware_action_entries]]
  - [[api_hardware_listing_options]]
  - [[rule_swap_part_action]]
  - [[specification_player_location_state]]
  - [[specification_ui_v04_screen_slots]]
type: RULE
priority: 2
human_name: Who acts on a repair
tags: [v0.4, repairs, sites]
---

# Who acts on a repair

## INTENT
Hands on site cost money or time; the player chooses, seeing both.

## THE RULE / LOGIC
A repair needing hands (a swap or an install) is done, in this order: by the player on site, at once; else by the site's remote hands, at once, at their cost; else by the player, who travels (the site's travel time and cost), acts on arrival, and stays on site; or, at the player's choice, by the site's contractor, at once, at its cost. go_on_site, order_part, rebuild_array and open_ticket need no doer, nor does installing an internet line, which the internet service provider installs. The action's by parameter (self, remote_hands, contractor) names the doer; the listing offers the doers available for that site, each with its delay and cost computed by the server, and the default follows the order above. Remote hands are there all the time: the site they serve is attended continuously, for free; their cost is per intervention, a swap or an install they do. At once means the action applies at the tick it lands on; what follows (a boot, a rebuild) takes its own time.

## TECHNICAL INTERFACE
Action parameter by: self | remote_hands | contractor; each listing option carries, per by value, the server's delay (seconds) and cost, and per model its price and lead time.

## EXPECTATION
- On a site with remote hands and the player elsewhere, the default doer is remote_hands, at once, at their cost.
- With neither the player on site nor remote hands, by self costs the travel and applies on arrival.
