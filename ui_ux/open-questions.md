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
[archive/2026-12-10-v0.4-spec-answers/](archive/2026-12-10-v0.4-spec-answers/README.md).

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

- **Q66** On shared premises, is the landlord's internet line billed to
  the player (a `monthly` and a Costs row), or does the rent cover it
  (§12.3 item 13 says so only of repair tickets)? The Site tab shows
  whatever `monthly` the server sends. See screens/site/handoff.md,
  Network: Line fee.

