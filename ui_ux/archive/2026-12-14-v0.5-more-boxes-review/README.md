# v0.5 more boxes: the owner's review of Q68 to Q72

Closed on 2026-12-14 by the owner's rulings (via the coordinator):
Q68 by D475, Q69 by D476, Q70 by D477, Q71 and Q72 by D474, all in
[decisions.md](../../decisions.md). Kept verbatim as they were asked.

| Question | Where it now lives |
|---|---|
| Q68 | [screens/box-details](../../screens/box-details/handoff.md#components-and-content) (Data) |
| Q69 | [screens/box-details](../../screens/box-details/handoff.md#components-and-content) (Resize) |
| Q70 | [screens/costs](../../screens/costs/handoff.md#components-and-content) (Object storage row) |
| Q71 | [screens/lanes](../../screens/lanes/intent.md) |
| Q72 | [screens/lanes](../../screens/lanes/handoff.md#omniscient-readings) |

- **Q68 (2026-12-14), for spec-writer — a box's data in the player
  view.** Does the player view list each data a box holds by name, and
  is a data's size the player's or the omniscient view's only? Default:
  names listed, sizes omniscient (the DISK gauge gives the share). See
  screens/box-details/handoff.md, Components and Content: Data.
- **Q69 (2026-12-14), for spec-writer — the refusal of a resize below
  the data.** Its code and path (proposed `disk_too_small`, path
  `size`); or should the shop instead mark such sizes "not available
  now" with the server's reason, as v0.4's `more` sizes? See
  flows/connection/handoff.md, Refusals in Words: Data larger than the
  disk.
- **Q70 (2026-12-14), for spec-writer — cloud object storage in the
  costs block.** Does the block give a per-month estimate of its charge
  before the 1st, or only its price per GB-month? Default: the row
  shows the estimate when given, else "Billed per GB stored". See
  screens/costs/handoff.md, Components and Content: Object storage row.
- **Q71 (2026-12-14), for the owner — three lane colours.** Only three
  hues pass on the map beside the state colours; the first three
  segments (or journeys) get them, the rest are "Other customers".
  Should the player choose which three, or is showing a route enough?
  Default: showing a route. See screens/lanes/intent.md, Colour Is
  Identity, Rationed.
- **Q72 (2026-12-14), for the owner and spec-writer — the omniscient
  view in the UI.** Spec O12 leaves it unscheduled. Is it in v0.5? The
  readings are designed (proposed) but not for this part's build.
  See screens/lanes/handoff.md, Omniscient Readings.
