> **Archived 2026-12-11.** v0.4's design was frozen at its release gate (branch `v0.4-rg`) in `versions/v0.4/`; this is `todo.md`'s v0.4 status record and unit table as they stood then, verbatim. Live summary: [../../todo.md](../../todo.md). Relative links were written from `ui_ux/`.

# UI/UX work: v0.4's record

## Status (2026-12-10), v0.4's entry

- **v0.4, "Sites and hardware": designed** (branch `v0.4-prep`, from
  the master spec, approved by the owner on 2026-12-10, section 16),
  with the owner's supplier interface (spec §12.2) and the player
  character (specs/player-character.md). v0.3's marks cleared at the
  root; v0.4's marked against `versions/v0.3/`. Delegated calls D144
  onward. Spec questions Q47 to Q62 answered by master spec §12.3
  (spec D310 to spec D312) and folded in (D179 to D182); Q63 to Q65 by
  spec D313 (D183); Q66 by spec D349 (D186: the rent covers the
  landlord's line). Gate G12, the "Reach at least" words (spec D316),
  cleared by D187.
  **Specimens approved by the owner** (2026-12-10, D185), no change
  asked; they move to `versions/v0.4/specimens/` at v0.4's freeze.

## v0.4 Units

| Unit | Documents | State |
|---|---|---|
| Strategy | strategy.md | written |
| Design system | ui_common.css, motion.md | written |
| Game screen: map, tabs, notices, Suppliers button | screens/game | written |
| Site tab (new) | screens/site | written |
| Suppliers drawer (new) | screens/suppliers | written |
| Box tab: hardware | screens/box-details | written |
| Repair hardware flow (new); act on a box | flows/repair-hardware, flows/act-on-a-box | written |
| Business screens; objective words | costs, customers-and-cash, result, briefing, alert-rules, glossary, offers | written |
| Spec §12.3 fold-in | all of the above | written; specimens in line |
| Specimens | specimens/*-v04.html, index | drawn (six pages), touched up after the corrections |
| ux-critic validation | all of the above | three passes before §12.3; after the fold-in, DRIFT twice (fixed), then ALIGNED |
| Owner's review | specimens, delegated calls | specimens approved (D185), no change asked; delegated calls D144 to D183 waiting |
| Build gaps, wave 5 (chunk 17a) | screens/game, customers-and-cash | settled D188 to D192, the built words kept |
| Build calls, wave 5 (chunks 17b to 22a) | screens/site, box-details, game, suppliers, briefing | settled D194 to D203: confirmed, but for "Rebuild array" (D198) and the Box tab's "Open site" focus (D201), corrected for the wave gate or chunk 22b |
| Build gaps, wave 5 (chunk 22b) | screens/briefing, alert-rules | settled D205 (a push's objective words), D206 (a part's Watch option); Q67 (a push has no label) answered by spec D393 |
| Gate G15 (chunk 25) | screens/briefing, briefing intent, suppliers, flows/repair-hardware | settled D207 (a push named by its segment; D205 revised, Q67 closed), D208 (an account by `account_label`), D209 (the ticket form's read as it opens); waiting on the owner's end review with the other delegated calls |
