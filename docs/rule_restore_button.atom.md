---
id: rule_restore_button
status: STABLE
type: RULE
layer: BUSINESS
human_name: The restore button restores into its own box
version: 0.5
priority: 2
tags: [v0.5,durability,restore]
parents:
  - [[req_access_model]]
  - [[req_data_durability]]
dependents:
  - [[specification_sim_restore]]
  - [[specification_sim_restore_state]]
---

# The restore button restores into its own box

## INTENT
Restoring is what people want; the game has no placement yet, so data goes back where it came from.

## THE RULE / LOGIC
restore takes a copy (or, for a continuous policy, a point in time within the restorable window) and restores it into the box it came from. A restore into another box of the same kind with room for it is a restore test, never a recovery. A restore on an image, or a reinstall, brings a box back. The box must be up to restore data into it. A restore the box cannot take (down, no room, another restore or test running there) is refused with its reason. It is a player action under the access model's rules.

## TECHNICAL INTERFACE
Action restore {copy or point in time, mode, into}.

## EXPECTATION
- A restore into the box the copy came from restores data; into another box it is a test.
