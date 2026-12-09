# Decisions log

Append-only. Look an entry up by its ID; never read the log whole. New
numbers come from `doc-ids next spec D`. Archived IDs keep their meaning
and are never reused or renumbered.

**Archived:** D1–D167 (v0.1, settled and built) in
[archive/v0.1/decisions-D1-D167.md](archive/v0.1/decisions-D1-D167.md);
where each now lives: [archive/v0.1/README.md](archive/v0.1/README.md).
The entries below are v0.1's last rulings (D168 still to apply in
v0.2). "MS" is the
[v0.1 master spec](versions/v0.1/master-spec.md), which is
authoritative; "plan" is the [v0.1 build plan](versions/v0.1/build-plan.md).
Entries from branch `v0.2-prep` (D84–D95, D104–D107, D132–D133) join
this live log when it merges; its copies of D1–D83 are the archived ones.

- **D168 (2026-12-09): the launcher records the session's cost in
  v0.2, not v0.1; M5's cost stands as the estimate from Claude Code's
  session record, so stated in the release notes** (wave 9, M5): no
  playtest runs again in v0.1, and a launcher change now would ship
  untried on a real session. Call L118. Now in: MS §22; plan v25,
  release gate.
- **D169 (2026-12-09): a player command after the game's end still
  needs `--game` (D143 kept); the playtester's skills say so** (wave 9,
  M5's playtester tripped on it): "the game last played" is state no
  stateless client holds. A wave fix (skill text) before the gate.
  Call L119. Now in: MS §16.3; plan v25.
- **D170 (2026-12-09): v0.1 moves to Go 1.27.5 before the release gate:
  `toolchain go1.27.5` and both `FROM` lines on the vetted 1.27.5 digest,
  in one change; the golden replays must not move** (wave 9, G8's
  post-change check): 1.27.5 fixes two denial-of-service flaws the
  server reaches (CVE-2026-97048, CVE-2026-97050); fixing beats asking
  the owner to accept a risk. Call L120. Now in: MS §5.3, §5.5–§5.7;
  plan v25 (G8's pins, wave 9's end fix).
- **D171 (2026-12-09): G6 cleared: the owner accepts every delegated
  call (review.md §7, §8: L1–L120) and the rulings D128–D170 as built,**
  D166 (a no-data rule waits for the first minute) and D168 (the
  playtest's cost an estimate in v0.1, recorded by the launcher in v0.2)
  included; kinks go to v0.2. The owner's end review, in their words:
  "globally agreed … v0.1 lay the groundwork, kinks will be worked out
  later". Now in: review.md §8; plan v26, G6.
- **D172 (2026-12-09): the playtester's isolation is by construction and
  trust, not a security boundary; the owner trusts the playtester not to
  try to escape.** `rule_playtester_plays_blind` takes the proposed
  wording (nothing reaches the session beyond what the launcher hands it)
  and says so; `rule_player_only_mode` takes its proposed wording
  (without `ARCHGM_SERVER` a player command is refused, never sent to
  the default address; `forbidden_for_player` is the command line's own
  code). G6. Now in: MS §16.3 ("Playing blind"), §14.5.
- **D173 (2026-12-09): agent, skill, script and Dockerfile files carry no
  ATD links;** `@spec-link` / `@test-link` go in Go code, and the
  business intent those files serve stays in the atoms. The owner, G6.
  A process rule with no spec section: this entry is its home.
- **D174 (2026-12-09): the owner authorises promoting v0.1's atoms to
  STABLE, and `contract_arch_gm` with them** (the documentalist's
  release work). The owner, G6: "you may promote".
- **D175 (2026-12-09): v0.1 is closed; its working record is
  archived:** the review register, the two independent reviews, D1–D167
  and O1–O2, verbatim; the master spec, access model, first scenario,
  release notes, build plan and wave log stay in `versions/v0.1/`. Now
  in: [archive/v0.1/README.md](archive/v0.1/README.md).
