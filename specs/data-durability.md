# v0.5: data durability — data, backups, restores

Status: draft v1 (2026-12-14). v0.5's second part, built on its first
([topology-and-call-trees.md](topology-and-call-trees.md) v6, D415–D437:
data named apart from its box, writes growing it, disk I/O and
throughput, line rates, workloads, object storage, the data-loss
events). Settled items are stated as fact with their decision; the
rest is tagged *(proposed)* and waits for the owner under O67–O76
([open-questions.md](open-questions.md)). Feeds the v0.5 master spec.

Grounding: the [roadmap](../docs/roadmap.md) v0.5;
research `sre-ha-fundamentals.md` §5 (backups and replication, 3-2-1,
RPO and RTO, PITR, restore testing), §3.2, §4.1; incidents INC-21
(GitLab 2017), INC-22 (OVHcloud 2021), INC-23 (Atlassian 2022);
`costs-and-hosting.md` §2.2, §2.3, §2.5, §3.4. A web researcher's
`docs/research/data-durability.md` (growth rates, backup and restore
throughput, prices, real RPO/RTO figures) was not yet written when
this draft was; its figures replace the defaults below, all marked as
tuning assumptions.

## 1. What this part teaches

- **"No one really wants backups; what people want are restores."**
  A backup is worth what its restore gives back, and how fast.
- **An untested backup is a hope** (GitLab 2017: every backup method
  broken, found out on the day).
- **A copy next to the original dies with it** (OVHcloud 2021); **a copy
  an attacker can reach dies with it too** (ransomware); **a mirror
  copies the mistake** (RAID, replicas).
- **RPO and RTO are outcomes before they are targets:** the data lost
  is the time since the last good copy; the time down is the restore.
- **Protection costs storage, bandwidth, disk time and money;**
  over-protecting a tier that does not need it is waste (P2).

## 2. Data (settled in the first part)

A database declares its data `data: {id, gb}` and is named by that id,
never by the box (D407, D432, D436); writes grow it (`writes_kb` per
admitted call, at the minute layer, D429); full, its writes fail; a
lost array loses the data on it *(proposed, O69: v0.4's "a lost array
is an outage only", D261, holds where no data is declared, so every
v0.4 scenario is unchanged)*. Object storage holds copies and static
files; its own data (static files) is declared the same way.

Data growth comes only from writes: customers growing make the data
grow, which is the lesson (a daily backup takes longer every month).
The game master sets the start size and `writes_kb`; no separate
growth rate *(proposed, O67)*.

## 3. Copies and backup policies *(proposed, O67)*

### 3.1 A copy

A **copy** is a point-in-time image of one data: `data`, its point in
time, its kind (`full`, `incremental`, or log segments for PITR, §5),
its size, its target box, its lock (until when it cannot be deleted),
whether it is **usable** (hidden, §7) and whether a restore test has
proved it. Copies are named by their data: `<data id>@<time>`.

### 3.2 A backup policy

The player sets policies; the scenario may start with some (the game
master's starting state, perhaps a broken one). A policy belongs to a
data, not to a box (D407):

```yaml
backups:
  - id: nightly
    data: main-data
    kind: incremental          # full | incremental
    full_every: 7d             # incremental only: a full copy every 7 days
    every: 1d                  # 1h–7d
    at: "02:00"                # UTC
    retention: 14d             # copies older are deleted (whole chains)
    target: backups-1          # a box: object storage, a NAS, another database, or the data's own box
    object_lock: 30d           # optional; object storage only
    throttle_mb_s: 50          # optional; how fast it reads
```

- **Full or incremental.** A full copy reads and stores the whole
  data; an incremental reads and stores what was written since the
  previous copy (the data's writes over the interval). An incremental
  is usable only with its full copy and every incremental between: one
  bad link breaks every later point of its chain.
- **Target.** Any box with disk space: object storage (cloud or a
  NAS), another database box, or **the data's own box** (a "local"
  copy: fast, cheap, and lost with the box, its array or an attacker).
  The target's capacity is consumed (a NAS, a database); cloud object
  storage bills per GB-month instead (D436).
- **Object lock** (object storage only): the copy cannot be deleted
  before it expires, not by retention, not by an operator, not by
  ransomware (D437). Retention shorter than the lock waits for it.
- **Throttle.** Real backup tools limit their read rate: a fast backup
  holds the disk at peak, a slow one lasts longer. Default: the
  source disk's `mb_s` *(tuning)*.

### 3.3 A backup run

At its time, a run starts as a **scheduled workload** (D427) at the
source database: it offers `throttle_mb_s` of 1 MB reads (D436's I/O
model) plus `cpu_ms_per_gb` of CPU (default 2,000 ms per GB:
compression and checksums, *tuning*), competing with the queries in
the database's queues (the lesson of the first part, §9.3). What it
reads is sent to the target as a **bulk transfer** over the lines
between them, the slowest line governing (D432), and written at the
target's I/O. It ends when the last byte is written: its duration is
the longest of the three (read, transfer, write). A run started while
the previous one of the same policy still runs is skipped and reported
*(proposed)*.

A run **fails, and says so,** when its source or target does not serve
or cannot be reached, when the target is full, or when a line between
them is down; the copy is not made. A run **fails silently** under the
event `backup_broken` (§8): it reports success, with a plausible size,
and its copy is unusable (GitLab 2017: `pg_dump` against the wrong
version, the failure emails rejected).

## 4. Restores *(proposed, O69)*

`restore` is an action on a data, from a chosen copy (or point in
time, §5), in one of three modes:

| Mode | What it does | While it runs |
|---|---|---|
| `full` | replaces the whole data with the copy; everything written since the copy is lost | the database is `restoring`: it serves nothing |
| `partial` | restores only the share of the data an event lost (§8: `data_deleted` with a `share`), from the copy | the database serves; the lost share stays lost until the end |
| `point_in_time` | a full restore to a chosen time, from a full copy plus the logs after it (§5) | `restoring` |

- **Duration:** the longest of reading the copy at the target's I/O,
  transferring it over the slowest line, and writing it at the
  database's I/O — the rates the first part settled — plus a fixed
  start of 10 minutes *(tuning)*; for a point-in-time restore, plus the
  logs' replay at `replay_mb_s` (default 50, *tuning*); for a partial
  restore, the share times the size. A restore from an incremental
  reads its whole chain.
- **From carried media** (§6): the site's travel time plus the read at
  the media disk's `mb_s` (D435).
- **What is lost:** the writes between the copy's point and the loss
  (in GB and in hours): the **achieved RPO**. The time from the loss to
  the end of the restore is the **achieved RTO**. Both are reported in
  a notice and kept for the result and objectives (§9).
- **An unusable copy** fails the restore at its end, after its whole
  duration: the time is spent and the data still lost (GitLab's day).
  The player then picks another copy.
- **A box state `restoring`** (box states are open strings, D268):
  serves nothing, billed as `up`.

## 5. Point-in-time recovery *(proposed, O68)*

A policy of kind `continuous` (log archiving) ships the data's writes
to its target as they happen, as a steady workload of the data's write
rate (its `writes_kb` stream), in segments every `segment: 5m`
(default). With a full copy before it, any time since that copy can
be restored, to within one segment: an achieved RPO of minutes. Its
cost: the stored log volume (all writes within the retention) and the
continuous transfer. A broken segment (an unusable copy) stops the
point-in-time window at it.

## 6. Carried media *(proposed, O74)*

A policy's target may be a **removable disk** at a site box (a disk
model with `mb_s`, bought as a part, D260's catalogue). A copy on it is
**offline** once the disk is carried off: the action `carry_media`
takes it to another site, costing that site's travel time (D263); it
then survives ransomware and the loss of the first site. A restore
from it costs the travel back plus the read at the disk's `mb_s`
(D435). One disk holds one copy at a time; rotating two disks is the
classic practice, left to the player.

## 7. The restore test *(proposed, O70)*

- `test_restore` (an action, or `test_every` on a policy) restores a
  copy into a **destination the player names**: a database box with
  room for it, other than the data's own. It costs what a restore
  costs (reads, transfer, writes, and the destination's disk while it
  runs) and does not touch the live data.
- **It reveals** whether the copy is usable, and its measured
  duration: the RTO the player can expect. An unusable copy found by a
  test is reported; a `backup_broken` event is then **noticed** and
  ends when the player runs `repair_backup` on the policy (instant;
  the next run is good).
- Until a copy is tested, its usability is hidden: the report says
  "succeeded", which is what the tool believes.

## 8. Events

The first part settled three data-loss events (D437); this part adds
the backup-side ones. Every event takes the existing timings (fixed,
windowed, background, conditional).

| Event | Effect |
|---|---|
| `data_deleted` | an operator's error: one data lost, whole or a `share` of it (a table, 10% of the tenants); copies elsewhere untouched; on an array, every mirror loses it alike |
| `ransomware` | every data and every copy on every box lost, except copies under an object lock and carried media off site (D437) |
| `region_outage` | every cloud box down for a duration; with `data_lost`, their data and copies gone (D437) |
| `backup_broken` *(proposed)* | a policy's runs report success and make unusable copies, from the event until a test or a restore reveals it and the player repairs it |
| `target_full` and unreachable targets | not events: they follow from capacity, sites and lines (v0.4's outages, D432) |
| disk failure | v0.4's part failures; a lost array loses its data (§2) |

**How the player learns of a loss** *(proposed, O75)*: `data_deleted`
and `ransomware` raise a notice (the team knows what it ran; a ransom
note); `region_outage` a notice from the provider; a `data_deleted`
marked `noticed: false` (a slow corruption) shows only through the
customers' tickets, until the player looks (a test, a restore) — the
silent kind of loss, for a game master who wants it.

## 9. RPO, RTO and service tiers *(proposed, O73)*

- **Measured outcomes,** each loss: achieved RPO (time and GB lost)
  and achieved RTO (time to restored), in the notice, the result and
  the validator's report.
- **Service tiers (P2):** the scenario may give a data its tier,
  `targets: {rpo: 1h, rto: 4h}`, the business's requirement, shown to
  the player. Two objective kinds judge it: `rpo_met` and `rto_met`
  (every loss of the data within its targets, `during` a period). A
  data with no targets has no objective; protecting it more than its
  tier asks only costs money.
- **The worst-case RPO now** (the time since the last copy reported
  good) is what the player can read from the reports; the true one
  (since the last usable copy) is hidden until tested.

## 10. Replication and backup *(proposed, O72)*

A replica copies every change, the deletion included. v0.5 has no
database replicas: read replicas and the standby are v0.9's
(extension points v0.9 row; costs-and-hosting §2.5's "double the line
for a minute's failover"). v0.5 teaches the point through what it has:
**a RAID mirror is a replica** — `data_deleted` and ransomware take
every disk of an array alike (v0.4's "RAID is not a backup", now with
data). A delayed replica (GitLab's missing protection) is v0.9's.

## 11. What customers feel *(proposed, O71)*

- **While restoring:** the database serves nothing; its journeys fail,
  as for any box down (the customer model as it is).
- **A partial loss** (`share`): calls to the lost share fail: each
  class at the database has its admitted share multiplied by `1 −
  share` until a restore (the first part's per-class `a_n`).
- **The data lost:** a shock to each segment whose journeys write to
  the data, beyond the downtime (extension points v0.5 row: "data loss
  as a customer-model shock"). `peak_end`'s worst episode takes
  `b = min(1, hours_lost / 24 × share)` and one grievance;
  `asymmetric_stock` takes `S = S · (1 − b/2)`; the signals add
  tickets in proportion. A loss of minutes is barely felt; a day of
  invoices gone is an incident on its own *(tuning)*.

## 12. What the player sees and does *(proposed, O75)*

**Sees** (granted by the game: the backup tool's own reports, as the
player's actions' progress is):

- each policy and its next run;
- each run's report: start, end, kind, size, "succeeded" or "failed"
  with its reason (target full, unreachable, source down);
- each copy: data, point in time, size, target, locked until, tested
  or not (and the test's result);
- a restore's or a test's progress and its outcome (achieved RPO and
  RTO, or "copy unusable");
- the data's tiers (`targets`);
- `<box>.disk` on data-holding boxes (D429), and the storage line on
  the bill.

**Hidden without monitoring:** a copy's usability until tested; the
backup's load on the database's disk (`<box>.io` is v0.6's, D429);
the data's write rate; transfers' rates on lines.

**Does:** `set_backup_policy`, `remove_backup_policy`,
`run_backup_now`, `test_restore`, `restore` (full, partial,
point-in-time), `carry_media`, `repair_backup`; plus v0.4's hardware
actions (more disks, a NAS on a site). A policy on a box the player
cannot reach is accepted and its runs fail, as reported.

## 13. Money *(proposed, O76)*

- **Cloud object storage:** per GB-month stored, 0.023 by default,
  billed on the 1st (D436); every copy and log segment counts until
  deleted (retention, or after its lock).
- **On a site:** disks and NAS boxes as owned hardware (v0.4); removable
  disks as parts.
- **Transfer:** data leaving the cloud to a site (a restore to the
  office, a copy to a NAS) is charged as **egress**, 0.09 per GB by
  default (costs-and-hosting §2.3); into the cloud and within it, free.
- **A restore test** costs its transfer and the destination box the
  player already pays for; nothing else.
- Policies themselves are free (software the team runs).

## 14. Blast radius on the engine and the format

- **Format 1 additions,** all optional: `backups` (policies and, for a
  starting state, existing copies), `targets` on a data, event kinds
  `backup_broken` (and D437's three), objective kinds `rpo_met` and
  `rto_met`, actions (§12), box state `restoring`, ledger kinds
  (`storage`, `egress`), notices (backup failed, loss, restore done,
  test result), a removable disk part kind.
- **State:** policies, copies (with their hidden usability), runs and
  transfers in progress, carried media's locations, each data's write
  history at copy points (the GB written per interval, for
  incrementals and lost writes). Optional sections, present only when
  used.
- **Bit for bit:** a scenario with no data and no backups computes,
  saves and hashes as before; every v0.1–v0.4 golden replay stays.
- **Performance:** a backup run or a restore is one workload class at
  one or two boxes and one transfer; the copies' bookkeeping runs at
  the minute layer. Within the first part's budget (§12 there).
- **Validator:** a scenario with a data and no policy is warned of
  (the lesson may be that), and one whose tier no policy could meet
  (a daily backup for a one-hour RPO).

## 15. Left to later

Database replicas, the standby and the delayed replica (v0.9); a
backup's failure alerting and its metrics (v0.6); site loss by fire
or theft (v0.11, D260); cross-region copies (v0.12); backup and
restore drills as maintenance (v0.10); a provider's own backup product
and its fine print (v0.14).
