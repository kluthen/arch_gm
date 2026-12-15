# api-gateway

## The brief, as given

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


## Design notes

### The lesson

A backup is a requirement to meet, set before the loss. The business
writes down what it can lose of its ledger and how long it can wait for
it (a tier, RPO 24 h and RTO 4 h on `data.main`, in the briefing in the
business's words); nothing copies the ledger at the start; an operator's
mistake deletes 30% of it in the second week. A player who reads the
tier, sets a nightly policy whose estimate shows a worst-case RPO of a
day and a restore well under four hours, and restores when the
`data_lost` notice comes, keeps the tier. One who sets nothing loses the
share for good.

### The business

Ledgerly, invoicing and payment records for small businesses, in the
cloud. The map is the owner's six boxes (MS v0.5 §6), from the fixture
`gateway-six-boxes`: `api-gateway-1` in front of `service-a-1` (sign-in),
`service-b-1` (invoicing) and `service-c-1` (payments); the services
share `db-main-1`, the gateway and the sign-in service call `db-auth-1`.
A seventh box, `backups-1`, cloud object storage at $0.023 per GB-month,
is the backups' target (the brief's call).

- **Segments:** bakeries (UTC+01:00, 10 at $49, weekday office hours),
  cafes (UTC−05:00, 8 at $39, every day), hotels (UTC+00:00, 4 at $99,
  round the clock). All enter at the gateway. The bakeries' journeys are
  a `journey_mix`: `login` through `db-auth-1`, and `browse` (working on
  invoices) which `requires` it; `browse` also has the sign-in service
  read the customer's plan from `db-main-1` (step `plan-lookup`), so the
  fixture's line from `service-a-1` to `db-main-1` carries traffic.
- **Workloads:** the nightly invoice run, a `scheduled` batch on
  `db-main-1` at 02:00 UTC for 2 h; the payment provider's webhooks, a
  third party with a line to the gateway, `per_active_customer` of the
  bakeries and cafes, writing 1 KB to `db-main-1` each.
- **Data:** `main` ("The ledger") on `db-main-1`, 150 GB at the start,
  tier `{rpo: 24h, rto: 4h}`; `accounts` on `db-auth-1`, 2 GB, no tier
  (the lesson does not need one; its policy is there to be read).
- **Growth.** Each customer is a business with a staff of about twenty
  users, so "100 MB per active user a year" is about 2 GB per customer
  a year. The `writes_kb` are set from tuning-data.md's arithmetic per
  segment: bakeries `browse` 0.28 KB on its two main-database calls
  (0.8 calls/s × 8.8 M active seconds a year), cafes 0.2 KB on three
  (0.9 calls/s × 11.4 M), hotels 0.5 KB on one (0.2 calls/s × 21 M),
  webhooks 1 KB. Measured on the author path: `main` grew from 150.0 to
  151.1 GB in nine days, about 120 MB a day, 45 GB a year for 22
  customers (≈ 2 GB per customer, ≈ 100 MB per user). The 150 GB start
  is about four years of the business at a somewhat smaller size, and
  it is the size the brief asks for: the dump's restore must clearly
  miss the RTO (below). `accounts` grows by the logins' 1 KB session
  record, about 2 MB a day.
- **Sizes:** the servers `vm-1` (resizable to `vm-2`), as the fixture;
  `db-main-1` on `db-2` (400 GB disk, room for the ledger, its growth
  and a restore), `db-auth-1` on `db-1` (50 GB); each database a single
  size. Healthy, nothing is loaded: every server stays far below 50%
  CPU, the main database's I/O peaks at 20% busy under the batch, lowest active
  Apdex 0.9997. The map is the bench's reference and the scenery: no
  event touches the topology (the brief's call); the gateway is a
  single point of failure the briefing names but never tests.

### The events

| Event | When | Felt | Purpose |
|---|---|---|---|
| `bad-delete`, `data_deleted` on `data.main`, share 0.3, `noticed: true` | window Wed 13 January 14:00–16:00 UTC; this seed draws 14:50:19 UTC (bakeries 15:50, cafes 09:50, hotels 14:50) | felt (idle: largest satisfaction difference 0.54, 5 customers lost) | the loss the tier is about; only a copy from before it gives it back |

Day 9.6 of 29: after the first working week, well before the last third
(from day 19.3); in working hours for the bakeries and cafes, the two
segments that write most. Its frequency (an operator's deletion is about
once in three years) is a teaching choice. No `backup_broken`,
`ransomware` or `region_outage` (the brief's call).

### The restore times that make the lesson

Measured on the author path, copies untested (start 45 min, rates ÷ 1.5):

| Policy, restore | Restore time | Tier |
|---|---|---|
| nightly `image`, `partial` (45 GB) | 54 min | RTO met |
| nightly `image`, `full` (151 GB) | 1 h 16 min, the main database restoring (serving nothing) | RTO met |
| nightly `dump`, `partial` (45 GB at 10 GB/h) | 5 h 17 min | RTO missed |
| nightly `dump`, `full` (estimate shown in the editor) | 15 h 46 min | RTO missed |

The image moves at the cloud line's 125 MB/s (÷ 1.5 untested); a dump
restores at 15 GB/h (÷ 1.5). The editor's estimate shows each before
saving: image "a restore from the latest copy takes 1h15m46s", dump
"15h46m". A nightly copy at 01:00 UTC gives an achieved RPO of 13.8 h at
the loss, inside 24 h.

### The objectives

`survive`, `rpo_met` and `rto_met` on `main`. No customer objective: the
lesson is the tier, and a customer floor would judge the full restore's
cost, which the brief asks only to note. The economy is not the lesson.

### Reference P&L (one month at the start)

| Line | Amount |
|---|---|
| Revenue: 10 × 49 + 8 × 39 + 4 × 99 | 1,198.00 |
| Hosting: 4 × 15.00 + 90.00 + 50.00 | 200.00 |
| Recurring: domain, e-mail, accounting | 40.00 |
| Storage, accounts' nightly copies (7 × 2 GB) | 0.32 |
| Margin, no policy on `main` | 957.68 |
| Storage of a nightly image of `main` kept 7 days (≈ 1.05 TB, the editor's estimate) | 24.18 |
| Storage kept 14 days | ≈ 48 |
| Starting cash | 3,000.00 |
| Runway at zero customers | 12.5 months |

Storage is felt on the bill (a backup costs more than a fifth of the
main database's hosting a month), never fatal. Egress is nil: every box
is in the cloud.

### The batch and the backup on `db-main-1`

A nightly image at 02:00 UTC, the batch's hour, was checked on the
author path (line "batch hour" below): the backup's read is capped by
the cloud line (125 MB/s, about 20 minutes), the main database's I/O
goes from 30% to 42% busy and its response from 45 to 52 ms while both
run; the batch's success stays 1.00, no customer journey's Apdex moves
(only the hotels are active then, at 20%), and the game is won as the
01:00 line. It costs little here: the lever (`at`, `throttle_mb_s`) is
there to read, not a trap.

### Lines of play (author path)

Each policy line sets the policy on Tuesday 5 January at 10:00 UTC, every
1d at 01:00 UTC, to `backups-1`, kept 7 days, and acts at the notice
(14:50:20 UTC on 13 January) unless said otherwise. The shock `b` is MS
§19's `min(1, hours_lost / 24 × share)`, from the achieved RPO.

| Line | Must end | Ended | Achieved RPO | Achieved RTO | Shock `b` | Customers lost |
|---|---|---|---|---|---|---|
| Idle (no policy on `main`; validator) | lost | lost on 1 February, `rpo_met` and `rto_met` failed; the loss settled with no restore 72 h after | none | none | 0.30 | 5 |
| Nightly `image`; `partial` restore at the notice | won | won | 13.8 h, 45.4 GB | 54 min | 0.17 | 0 |
| The same; `full` restore at the notice | won on the tier | won, every objective met | 13.8 h, 151.2 GB (everyone's day of work since 01:00 goes back) | 1 h 16 min | 0.58 | 5 (2 bakeries, 2 cafes, 1 hotel) |
| The same policy; `partial` restore a day after the notice | lost (`rto_met`) | lost, `rto_met` failed | 13.8 h, 45.4 GB | 24 h 54 min | 0.17 | 1 |
| Nightly `dump`; `partial` restore at the notice | lost (`rto_met`) | lost, `rto_met` failed | 13.8 h, 45.4 GB | 5 h 17 min | 0.17 | 1 |
| Policy set at the notice, run at once (`backup`, copy at 15:51 UTC), restored from that copy | lost (no copy from before the loss) | lost, `rpo_met` and `rto_met` failed: a `partial` restore from the new copy is refused (the copy does not predate the loss); a `full` restore from it is accepted, settles nothing, and the loss settles with no restore | none for the loss (the full restore reports 1 h, 151 GB) | none | 0.30 | 10 |
| Batch hour: nightly `image` at 02:00; `partial` at the notice | not in the brief's table | won, as the 01:00 line | 12.8 h, 45.4 GB | 54 min | 0.16 | 0 |

The full restore beside the partial: the same tier kept, but the whole
ledger goes back to 01:00 (b 0.58 against 0.17) and the main database
serves nothing for 76 minutes in the bakeries' and cafes' working hours:
five customers leave, none with the partial restore. The late-policy line
loses more customers than idle: its full restore takes the box down for
76 minutes on top of the share still missing.

The healthy run (no event) is won with all 22 customers, lowest active
Apdex 0.9997, settle level 0.9955.

### Warnings accepted

- `data_no_policy` on `main`: by design (the brief's call). Nothing
  protects the ledger at the start; setting its policy is the player's
  move.
- `heavy_hitter`: `bakeries.login` is 2.4% of `db-auth-1`'s calls and
  all of its disk I/O. It is the fixture's gate as written: the login
  reads the auth disk, the other calls hit memory. It loads the disk at
  well under 1%; it is scenery, not a trap.
- `resize_pointless`: `resize` is in the actions as the brief asks
  (sizes as gateway-six-boxes's), and no event loads the servers: the
  topology is not the lesson (the brief's call).
- `runway_longer_than_game`: bankruptcy cannot happen; the economy is
  not the lesson (the brief: storage and egress felt, not fatal).
