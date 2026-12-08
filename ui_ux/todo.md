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
  logged as Q8 to Q17, all for spec-writer.
- **Validation by ux-critic: ALIGNED** (round 3, commit 1730e95; rounds
  1 and 2 returned DRIFT, fixed in D40 to D45). Its residual
  non-blocking notes were applied.
- **Not yet: the owner's review.** Every call made in the owner's stead
  is in decisions.md (D2 to D45) and goes to the owner through
  spec-writer's review register. The design is not approved and not
  frozen in `versions/` until the owner says so.

## Next Unit of Work

1. spec-writer settles Q8 to Q17 (data and behaviour gaps); each answer
   changes only the "(proposed)" items it names. Re-run ux-critic on
   what changes.
2. The owner reviews the judgement calls; reversals land here as new
   decisions.
3. On the owner's approval: freeze the set into `versions/v0.2/`.
4. Before v0.6 / v0.7: the strategy's Growth Ahead section.

## Tier 3 Progress

| Unit | State |
|---|---|
| screens/game, flows/control-speed, flows/leave-and-watch, flows/connection | written, validated |
| screens/box-details, screens/costs, screens/customers-and-cash, flows/act-on-a-box | written, validated |
| screens/alert-rules, screens/glossary, flows/alerts | written, validated |
| screens/home, screens/briefing, screens/result, flows/home-to-game, flows/game-end | written, validated |
