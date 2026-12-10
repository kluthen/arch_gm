---
id: rule_hardware_work_shown_on_box
status: DRAFT
version: 0.4
priority: 2
human_name: Hardware work in progress shows on its box
tags: [v0.4, visibility, hardware]
parents:
  - [[req_hardware_player_view]]
  - [[rule_hardware_status_known_only_where_someone_looks]]
type: RULE
layer: BUSINESS
dependents:
  - [[specification_v04_view_documents]]
---

# Hardware work in progress shows on its box

## INTENT
The player sees the work they set going on their own hardware, and when it will be done, without learning anything about a site nobody is looking at.

## THE RULE / LOGIC
A box's action in progress, which shows the player's own restart or resize, also takes the kinds rebuild, reinstall and boot, each with the instant its work ends (up_at):
- the player's own rebuild and reinstall always show;
- the boot after a swap the player made always shows, whoever did the swap (the player, the site's remote hands or a contractor);
- a boot the player did not start (power returning to a site that was off) shows only where the site's state is known.
A box's being up or down shows through no other action.

## TECHNICAL INTERFACE
The player view's box action: kind restart | resize | rebuild | reinstall | boot (an open string), with up_at.

## EXPECTATION
- After a contractor swaps a failed power supply, the box shows action boot with its up_at, with the player away and no sensor on the site.
- Power returning to an office nobody attends and no sensor covers shows no action on its boxes; with the player on site, each booting box shows boot.
- A rebuild the player started shows rebuild with the instant it ends, wherever the player is.
