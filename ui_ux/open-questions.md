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

v0.3 left no question open.

## For spec-writer (v0.4)

Fields the v0.4 design reads that the master spec draft does not give.
Each design shows the item only when the field is there, so no answer
reworks a screen.

- **Q47** An installed part's model figures (a disk's capacity, a UPS's
  runtime) are not in the asset inventory's part fields; the shop
  carries them only for `shown` and `more` models; nor is an
  internet line's monthly fee. See
  screens/site/handoff.md, Part Row.
- **Q48** A site on battery: no instant when the battery runs out (a
  real UPS reports its remaining runtime). See screens/site/handoff.md,
  Power.
- **Q49** An `open_ticket` listing entry names no supplier and no
  expected time before it is opened. See screens/site/handoff.md,
  Part Row.
- **Q50** A reinstall after a lost array, and a swap waiting for the
  player's arrival: where the player view shows each in progress, and
  its end. See screens/box-details/handoff.md, Hardware.
- **Q51** The costs block for a site box (owned, not billed) and for
  service fees (a monthly cost row or not); the result's totals for
  hardware purchases, travel, interventions (one total or two) and
  service fees. See screens/costs/handoff.md, screens/result/handoff.md.
- **Q59** The briefing before a game: the scenarios listing carries no
  sites and no starting place, and the player view gives where the
  player is, not where they started. See screens/briefing/handoff.md,
  The Sites Part.
- **Q60** Whether a rule may watch a hardware observable's "no data"
  (`=nodata`), as box metrics allow. See
  screens/alert-rules/handoff.md, Composing the Condition.
- **Q52** `rebuild_array` from afar on a box the player cannot reach:
  refused by the listing, or accepted and failed with `action_failed`
  `unreachable`? §8.3 asks reachability, §10's availability does not.
  See flows/repair-hardware/handoff.md, Rebuilding.
- **Q53** No action takes the player off a site back to "elsewhere":
  the design says the player stays on a site until going to another.
  See flows/repair-hardware/handoff.md, Going on Site.
- **Q54** A boot the player did not start (after a power supply swap,
  a reinstall, power returning): whether the view shows it as progress
  on the box, like a restart. See flows/repair-hardware/handoff.md.
- **Q55** Sizes marked `more` with their reason: §11 gives sizes the
  marks, but §12's shop lists only models. See
  screens/box-details/handoff.md, Resize: More sizes.
- **Q56** The player view's shop: per game or per site? On shared
  premises the player cannot buy network gear; the design hides those
  groups there (proposed) unless the view's shop is already per site.
  See screens/site/handoff.md, Shop: Shared premises.
- **Q57** A part's status, an array's state or a site's power can
  change with no notice, and no stream message says the inventory
  changed: the UI would learn it only at its next state read. See
  screens/game/handoff.md, Stream to Screen: Hardware re-read.
- **Q58** The v0.4 notices' fields: `rebuild_failed` covers both an
  unreadable sector and a member failing during the rebuild (a cause
  field?); a part model's display label; the supplier values. See
  screens/game/handoff.md, Notice Wording.
- **Q61** The supplier interface (spec §12.2 answers most): still
  missing a ticket's cost on the listing entry (or "included"); the
  ticket id on `ticket_opened` / `ticket_resolved`; whether the
  listing declares `about` and its values; whether a former supplier
  and its tickets stay in the view; the instant a ticket became a
  known incident; when `ticket_resolved` arrives for a known incident
  (at the clock's end or when the outage ends); the ticket notices'
  fields (the supplier as an id).
  See screens/suppliers/handoff.md.
- **** A customer count objective's "of your M": whether the
  scenarios listing and the game's state give a segment's customers at
  the start, so the words can say "keep 8 of your 10" without the UI
  counting. See screens/briefing/handoff.md, Objective Wording.
