# UI/UX work: where it stands

Read this first. Then [open-questions.md](open-questions.md).

## Status (2026-12-08)

v0.2's design, prepared under the owner's delegation (no owner dialogue;
every call logged in [decisions.md](decisions.md) for the owner's end
review).

- **Style direction: chosen** (A, Control Room; D1).
- **Tier 1 [strategy.md](strategy.md): written**, scoped to v0.2.
- **Tier 2 [ui_common.css](ui_common.css), [motion.md](motion.md):
  written.** Contrast verified for the default palette and Projection
  mode.
- **Tier 3: written** (four delegated ux-writer runs from D4 to D27),
  then consolidated across units (D28 to D39: top bar fit, summary,
  map key, one source for formats and objective wording). Product gaps
  logged as Q8 to Q17 were answered by the spec (spec D104) and closed
  in D46 to D55; the design now reads them as settled. Drawing the
  specimens opened Q18 to Q22 (one for the spec, four design calls)
  and fixed what was clearly a defect in D65 and D66.
- **Validation by ux-critic: ALIGNED** (round 3, commit 1730e95; rounds
  1 and 2 returned DRIFT, fixed in D40 to D45). Its residual
  non-blocking notes were applied.
- **Re-validation of the Q8 to Q17 closure: ALIGNED** (round 7).
  Rounds 1 to 6 returned DRIFT, fixed in D56 to D63; round 7's
  non-blocking notes applied in D64, which round 8 found ALIGNED.
- **Component specimens: written** ([specimens/](specimens/index.html)),
  for the owner's review before integration: one page per group of
  components, every state each handoff specifies, with a review
  checklist matching review.md's X items. Review material only.
  Reviewed once by ux-critic against the handoffs; its findings were
  fixed in the specimens, and the design defects it surfaced in D67.
  D65 to D67 were validated by that pass (one stale state comment,
  fixed in D67), not by a separate ux-validate round.
- **Open: Q18 to Q22**, found while drawing the specimens. Q18 goes to
  spec-writer; Q19 to Q22 are design calls for the next session.
- **Not yet: the owner's review.** Every call made in the owner's stead
  is in decisions.md (D2 to D55) and goes to the owner through
  spec-writer's review register. The design is not approved and not
  frozen in `versions/` until the owner says so.

## Next Unit of Work

0. Settle Q19 to Q22 (map tag and box text at 1280, the top bar and
   alert row in Projection, what Tier 2 names, the smaller list); route
   Q18 to spec-writer. Update the specimens' notes as each closes.
1. The owner reviews the judgement calls, with the specimens; reversals
   land here as new decisions, then in the specimens.
2. On the owner's approval: freeze the set into `versions/v0.2/`.
3. Before v0.6 / v0.7: the strategy's Growth Ahead section.

## Tier 3 Progress

| Unit | State |
|---|---|
| screens/game, flows/control-speed, flows/leave-and-watch, flows/connection | written, validated |
| screens/box-details, screens/costs, screens/customers-and-cash, flows/act-on-a-box | written, validated |
| screens/alert-rules, screens/glossary, flows/alerts | written, validated |
| screens/home, screens/briefing, screens/result, flows/home-to-game, flows/game-end | written, validated |
