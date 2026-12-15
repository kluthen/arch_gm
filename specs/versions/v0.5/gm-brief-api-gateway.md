# The game master's brief: the v0.5 reference scenario (G6)

Status: v1 (2026-12-15), gate G6 of the v0.5 [build plan](build-plan.md),
for chunk 17. Written by spec-writer in the owner's stead; the calls it
makes are marked **(call)** and listed in spec D538 for the owner's end
review.

**For:** the `game-master` agent, started by chunk 17's owner with this
file as its brief ("write the scenario `api-gateway` from
`specs/versions/v0.5/gm-brief-api-gateway.md`"). Quote the section
"The brief" below verbatim as `brief.md`'s "The brief, as given".

---

## The brief

> ## Brief: behind the gateway, and the data it serves (scenario id `api-gateway`)
>
> Source: the v0.5 master spec (`specs/versions/v0.5/master-spec.md`,
> read a section with `doc-get spec <n>`): §24 (this scenario), §6 (the
> owner's map), §7–§10 (call trees, `requires`, workloads, third
> parties), §12–§20 (backups, the policy and its estimate, restores,
> data-loss events, tiers, what customers feel, money). Its nearest
> fixture is `testdata/scenarios/valid/gateway-six-boxes/scenario.yaml`:
> start from its map and call trees, not from scratch. The `scenario-writing`
> skill's v0.5 example and `tuning-data.md` hold the data-growth and
> backup tuning.
>
> **What this scenario is for.** Two jobs at once. It is v0.5's
> reference scenario, so `make bench` measures v0.5's tick cost on it
> (≤ 10 µs a tick on average, MS §26): it must carry every v0.5
> ingredient below, at a small company's size. And it is a game with
> one lesson, played blind by the playtester.
>
> **The setting (must all be there).**
>
> - **The owner's map, six boxes, in the cloud** (no sites, no
>   hardware block): `api-gateway-1` in front of three services
>   (`service-a-1` the auth service, `service-b-1`, `service-c-1`),
>   the services sharing `db-main-1`, the gateway and the auth service
>   calling `db-auth-1` (MS §6's drawing). Labels and what B and C do
>   are yours.
> - **A seventh box, `backups-1`, cloud object storage** at the default
>   $0.023 per GB-month: the backups' target. **(call)** The map is the
>   owner's six; a policy needs somewhere to write, and the player
>   cannot add a box in v0.5.
> - **Three segments**, each entering at the gateway, in different time
>   zones and price points (gateway-six-boxes's bakeries, cafes and
>   hotels are a fair start).
> - **A gated login:** one segment's journeys under `journey_mix`, a
>   `login` journey through `db-auth-1` that the others `requires`.
> - **A nightly internal workload** on `db-main-1` (a `scheduled`
>   batch, e.g. the nightly invoice run).
> - **A payment provider's inbound events:** a third party with a line
>   to the gateway and a `per_active_customer` workload writing to
>   `db-main-1`.
> - **Data on both databases:** `main` on `db-main-1` (the business's
>   records, the larger) and `accounts` on `db-auth-1` (small), each
>   sized and growing by `tuning-data.md` (start size and `writes_kb`
>   so the yearly growth lands near 100 MB per active user).
> - **Sized healthy:** with no event, the map carries its load
>   comfortably; nothing in the setting is a trap. The gateway is a
>   single point of failure and the briefing may let the player see
>   it, but **no event touches the topology** (no crash, no overload
>   to resize out of). **(call)** One lesson per scenario; the map is
>   the bench's reference and the scenery, the lesson is durability.
>
> **The lesson: a backup is a requirement to meet, set before the
> loss.** The business states what it can lose and how long it can
> wait on `main` (a tier, `targets: {rpo, rto}`, shown to the player);
> nothing protects `main` at the start; an operator's mistake deletes
> part of it later. A player who reads the tier, sets a policy that
> meets it (the estimate shows its worst-case RPO and restore time
> before saving), and restores when the loss is announced, keeps the
> tier. One who sets nothing loses the data for good.
>
> - **The policy to set.** At the start, `accounts` already has a
>   nightly policy to `backups-1` with a few starting copies (the
>   player sees what a policy looks like, and `backups-1` has a role);
>   `main` has none. **(call)** `data_no_policy` on `main` is then the
>   validator's expected warning, by design: explain it in `brief.md`.
> - **The tier on `main`:** `rpo: 24h`, `rto: 4h` as the starting
>   point. It must be met by a nightly copy with the `image` method
>   restored promptly after the notice, and missed by a nightly `dump`
>   (its restore at 15 GB/h is the slow one: size `main` so the dump's
>   restore clearly exceeds the RTO, untested start included, with the
>   data's growth up to the loss). If no tier and size give that, stop
>   and report the restore times you measured. `accounts` carries no
>   tier unless you find the lesson needs it.
> - **The data-loss event:** one `data_deleted` on `data.main`, a
>   share (about 0.3), told (`noticed` true), on a weekday in working
>   hours for the segments that write most, in the game's second week:
>   after the player has had a working week to read the tier, before
>   the game's last third. Window or fixed time: yours. **(call)** No
>   `backup_broken`, `ransomware` or `region_outage`: those are other
>   lessons (restore tests, locks, off-site), for other scenarios.
> - **The nightly batch and the backup share `db-main-1`'s I/O.** A
>   backup run at the batch's hour slows it; the throttle and `at` are
>   the player's levers. Check on the author path that a policy at the
>   batch's hour does not by itself lose the game; say in `brief.md`
>   what it costs (the batch's success, any journey's Apdex).
> - **Objectives,** by rule OW (`specs/player-character.md` §6):
>   `survive`, `rpo_met` and `rto_met` on `main`, and, if the lesson
>   needs a customer side, a floor or `customers_lost_at_most` on the
>   segments the loss reaches. Yours to settle within the tuning notes.
> - **Actions:** `restart`, `resize`, `set_policy`, `backup`,
>   `restore`; sizes as gateway-six-boxes's. Length, economy, seed,
>   `settle_after`: yours, within the tuning notes (the economy must not
>   be the lesson: storage and egress costs are felt, not fatal).
>
> **Lines of play to check on the author path** (write each line's
> outcome, the loss's achieved RPO and RTO and its shock `b` into
> `brief.md`'s "Lines of play"):
>
> | Line | Must end |
> |---|---|
> | Idle run (no policy on `main`) | lost (the loss settles without a restore) |
> | Nightly `image` policy on `main` to `backups-1` set in week 1; `partial` restore on the notice | won |
> | The same; `full` restore on the notice | won on the tier; note what customers felt beside the partial line |
> | The same policy; restore started a day after the notice | lost (`rto_met`) |
> | Nightly `dump` policy on `main`; restore on the notice | lost (`rto_met`) |
> | A policy set only after the deletion | lost (no copy from before the loss) |
>
> If the lines cannot all end as the table says, stop and report what
> you measured: which line ends where is the lesson, not a tuning
> detail.
>
> **The briefing** says who the company is, its customers, what the
> business needs of its records (the tier, in the business's words),
> and the objectives; never the deletion, its time, which data is
> unprotected, or what to do.
>
> **Validation:** the healthy run wins, the idle run loses (its
> `durability` block shows the loss settled without a restore and both
> tier objectives failed); every warning fixed or explained in
> `brief.md`. Keep it at a small company's size: chunk 17 measures
> v0.5's budget on it with `make bench`.

---

## For chunk 17's owner

- Start the `game-master` agent with this file; it writes
  `scenarios/api-gateway/scenario.yaml` and `brief.md` and stops at a
  passing validation. A request for a missing mechanic comes back to
  the wave driver, not worked around.
- Then `bin/playtest api-gateway`. The acceptance is a completed
  playtest whose report says whether a player can win it; a playtest
  that cannot see the tier, the estimate or the notice is a finding for
  the wave report, not a reason to re-tune the lesson.
- `make bench` runs the scenario as the v0.5 reference (chunk 17's
  Changes): the six-box map's shape (segments, journeys, steps,
  workloads) is what the budget assumes, so a change to it after the
  bench is a change to the reference, logged.
