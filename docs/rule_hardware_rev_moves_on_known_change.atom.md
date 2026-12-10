---
id: rule_hardware_rev_moves_on_known_change
status: DRAFT
version: 0.4
human_name: The frame's hardware_rev moves only on what the player can know
tags: [v0.4, hardware, visibility, stream]
type: RULE
layer: BUSINESS
priority: 2
parents:
  - [[req_hardware_player_view]]
  - [[rule_hardware_status_known_only_where_someone_looks]]
dependents:
  - [[specification_known_hardware_projection]]
  - [[specification_ui_v04_store_slices]]
  - [[specification_v04_view_documents]]
---

# The frame's hardware_rev moves only on what the player can know

## INTENT
A client following the stream knows when to read the state again, and the signal itself never leaks a change the player could not know.

## THE RULE / LOGIC
Each frame carries hardware_rev, a counter kept with the game's state. It moves when anything of the hardware the player view shows changes: the player's place and trip; whether a site is known; where known, a part's status, an array's state, a site's power and the end of its battery; a part swapped or installed; the spares, an order placed or delivered, a line subscribed; a ticket's status or instants; and whenever a box action the view shows starts or ends (a rebuild, a reinstall, a boot), so the end of every boot the player can see is followed by a state read. A change the player cannot know, and a boot the view does not show, move nothing.

## TECHNICAL INTERFACE
The stream's frame: hardware_rev, an integer, with a hardware block.

## EXPECTATION
- A failure on an unattended, unsensed site leaves hardware_rev unchanged.
- The same failure with the hardware_health sensor and the site reachable moves it.
- The end of a boot after a swap the player made moves it.
