# Open Questions

Only questions that are truly open appear here. IDs are stable; new
numbers come from `doc-ids next ux Q`. Cross-tree references use `spec`
or `ux` prefixes. Closed questions are archived: Q1 to Q5 in
[archive/2026-12-08-style-choice/](archive/2026-12-08-style-choice/README.md),
Q8 to Q17 in
[archive/2026-12-08-spec-answers/](archive/2026-12-08-spec-answers/README.md),
Q19 to Q22 in
[archive/2026-12-08-specimen-review/](archive/2026-12-08-specimen-review/README.md),
Q18 in [archive/v0.2/](archive/v0.2/open-questions-Q18.md), Q26 to
Q45 in [archive/v0.3/](archive/v0.3/open-questions-Q26-Q45.md)
(Q23 to Q25 and Q43 were never issued). The decisions that closed
Q26 to Q45 stay live in [decisions.md](decisions.md).

v0.3 left no question open. v0.4's questions for spec-writer, Q47 to
Q62, are closed (Q49 by D176, the rest by spec D310 to spec D312, ux D179)
and archived in
[archive/2026-12-10-v0.4-spec-answers/](archive/2026-12-10-v0.4-spec-answers/README.md),
as are Q63 to Q65 (spec D313, ux D183), Q66 (spec D349, ux D186) and
Q67 (spec D393, ux D207).

v0.5's questions, for the owner's review (logged under the delegation,
the design proceeding on the default stated):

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
