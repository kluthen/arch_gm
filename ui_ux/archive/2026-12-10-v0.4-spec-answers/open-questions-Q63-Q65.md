# Open questions Q63 to Q65, as they stood when closed

> **Archived 2026-12-10.** Answered by spec-writer in spec D313 (master spec v0.4 §12.3, items 3, 16 and 17); ux D183 records it. Relative mentions were written from `ui_ux/`.

## For spec-writer (v0.4)

- **Q63** The briefing page before a game shows only each site's label
  and kind, and where the player starts: the scenarios listing (master
  spec §12.3 item 17) gives no travel time and cost, remote hands or
  contractor, so a student cannot see what repairs will cost before
  starting; the in-game drawer shows them. Should the listing carry
  them? See screens/briefing/handoff.md, The Sites Part.

- **Q64** Two ticket notice details master spec §12.3 leaves open: does
  `ticket_opened` carry the expected-by instant (the design reads it
  from the view's `tickets` entry, and drops the clause until that
  state read arrives), and which status does a known-incident ticket
  carry when `ticket_resolved` closes it (the design keeps
  `known_incident` and words it "closed: known incident, the outage is
  over")? See
  screens/game/handoff.md, Notice Wording.

- **Q65** No notice ends a `boot` action (§12's notice list): the
  design drops the "Booting" row on the next state read without the
  action, which `hardware_rev` triggers. Is that read guaranteed when
  the box comes up, or should a notice mark it? See
  flows/act-on-a-box/handoff.md, Progress and Completion.
