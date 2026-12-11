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
as are Q63 to Q65 (spec D313, ux D183) and Q66 (spec D349, ux D186).

## Q67 — a marketing push has no name the player can read

For spec-writer. The player view names a marketing push only by its
id (the objective's `push` parameter); no label, and nothing links it
to its segment, so a launch's objective shows the raw id in `.data`
("Lose at most 10 of `launch`'s prospects to poor service"), as the
action labels leaked ids (ux D198). A push `label` in the scenario, or
the push's segment on the objective, would let the words read as the
notices do ("the marketing push for Bakeries"). Not blocking: the id
works. See screens/briefing/handoff.md, Objective Wording: Push
prospects lost; ux D205.

