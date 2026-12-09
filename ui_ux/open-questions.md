# Open Questions

Only questions that are truly open appear here. IDs are stable; new
numbers come from `doc-ids next ux Q`. Cross-tree references use `spec`
or `ux` prefixes. Closed questions are archived: Q1 to Q5 in
[archive/2026-12-08-style-choice/](archive/2026-12-08-style-choice/README.md),
Q8 to Q17 in
[archive/2026-12-08-spec-answers/](archive/2026-12-08-spec-answers/README.md),
Q19 to Q22 in
[archive/2026-12-08-specimen-review/](archive/2026-12-08-specimen-review/README.md),
Q18 in [archive/v0.2/](archive/v0.2/open-questions-Q18.md).

Two questions are open, both owned by spec-writer (cross-tree); the
design states what it reads and waits on them.

- **Q41 (open, spec-writer)** The scenarios listing (`GET
  /v1/scenarios`) carries no segments, so the briefing page's Customers
  part, and objective words that name a segment or an account, have no
  source before a game exists. Needed per scenario: each active
  segment's id, label, kind and UTC offset, and the labels of the
  accounts its objectives name. See screens/briefing/handoff.md, The
  Customers Part: Source on the page; Objective Wording: Names. The
  in-game drawer reads the game's state and is not affected.
- **Q42 (open, spec-writer)** The lexicon (`docs/lexicon.md`) lacks
  *self-serve* (segment), *outlook* (an account's renewal outlook) and
  *estimate* (a figure in the next 30 days), and its *customer* ("a
  paying account") and *result* entries lag v0.3. The glossary's
  customer and result definitions run ahead of it; "SELF-SERVE",
  "ON TRACK"/"AT RISK" and "estimate" stay unmarked until the lexicon
  defines them. See screens/glossary/handoff.md, Glossary Entries;
  screens/customers-and-cash/handoff.md, Components and Content:
  Accounts, Next 30 days.

## Closed by Delegation (v0.3)

Asked of the owner, who was unavailable: each took the recommended
option under the owner's delegation, for the owner's end review. The
decision holds the call and the options rejected.

- **Q26** Where do offers live on the game screen? Closed by ux D110.
- **Q27** What does an offer's arrival do beyond the drop to x1? Closed by ux D111.
- **Q28** Do accepting and declining ask for confirmation? Closed by ux D112.
- **Q29** How does the deadline count down? Closed by ux D113.
- **Q30** What shows an offer still open on returning to a game? Closed by ux D114.
- **Q31** How do several segments sit on the map? Closed by ux D115.
- **Q32** How does an activated segment appear? Closed by ux D116.
- **Q33** How are a contract segment's accounts shown? Closed by ux D117.
- **Q34** Where do the signals show? Closed by ux D118.
- **Q35** Where do receivables and the next 30 days show? Closed by ux D119.
- **Q36** How are objectives' instants, periods and progress shown? Closed by ux D120.
- **Q37** How does the result hold the per-segment additions? Closed by ux D121.
- **Q38** How does the briefing name several segments? Closed by ux D122.
- **Q39** How do unlocked actions and sizes appear? Closed by ux D123.
- **Q40** Does the build wait for the owner's specimen review? Closed by ux D124.
