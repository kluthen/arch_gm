# v0.5: data durability — policies, backup and restore

Status: **settled v3** (2026-12-14). Every rule is the owner's ruling
(D433–D435, D438–D440, D445–D452) or a call logged for the owner's
review (D436, D437, D441–D444); no question is open. How it got here is in the decisions. §16
is ux-writer's input for this part. v0.5's second part, built on
the first ([topology-and-call-trees.md](topology-and-call-trees.md)
v6: data named apart from its box, writes growing it, disk I/O and
throughput, line rates, workloads, object storage, the data-loss
events D437). Feeds the v0.5 master spec.

Grounding: the [roadmap](../docs/roadmap.md) v0.5; research
[data-durability.md](../docs/research/data-durability.md) (its §7
numbers; labels [S] sourced, [D] derived, [A] assumption);
`sre-ha-fundamentals.md` §5, §3.2, §4.1; incidents INC-21 (GitLab
2017), INC-22 (OVHcloud 2021), INC-23 (Atlassian 2022), Salesforce
NA14 2016 (five hours of data not restorable, research §5.3);
`costs-and-hosting.md` §2.2, §2.3, §2.5. Every figure below says
whether it is sourced or a **tuning default** (an assumption a
scenario may change).

## 1. What this part teaches

- What people want is restores; a backup is worth what its restore
  gives back, and how fast.
- An untested backup is a hope (GitLab 2017).
- A copy next to the original dies with it (OVHcloud 2021); a copy an
  attacker can reach dies too (ransomware); a mirror copies the
  mistake (RAID).
- RPO and RTO are outcomes before they are targets.
- **Protection is a policy with a price:** what, when, where, how long,
  for how much money, disk and line (D439). Over-protecting a tier that
  does not need it is waste (P2).

## 2. What a backup holds, by box kind (D438, D441)

Backups apply to every box kind. What a copy holds, and what restoring
it buys:

| Kind | A copy holds | Restoring it |
|---|---|---|
| `database` | its data (`data.<id>`, D407): full, incremental or its change log | puts the data back as at the copy's point; writes since are lost |
| `object_storage` | its data (static files, `data.<id>`), and/or the copies it holds (a second copy of other backups) | puts the files back; or makes the held copies available again from elsewhere |
| `server` | its **image**: its installed state, `image_gb` on the box (default 20 GB, *tuning default*) | rebuilds a lost or encrypted server from the image instead of reinstalling it |

- **A server's image against v0.4's reinstall** (D441, a call): v0.4
  brings a site box back after a lost array by a reinstall taking the
  box's `reinstall_time` (default 4 h, v0.4 MS §8.3). With a usable
  image copy, the player may restore it instead: the restore's duration
  (§5) replaces `reinstall_time`, then the boot as today. A 20 GB image
  over a 1 Gbit/s line restores in about half an hour plus the fixed
  start: much faster than 4 h, which is the point. Without an image, or
  for a cloud box, nothing changes: v0.4's rules and every v0.4
  scenario stay as they are. A cloud box that ransomware encrypts
  (§8) is rebuilt by `reinstall_time` too (cloud boxes gain the field,
  same default) or from its image.
- **Data and its box are separate:** a database whose array is lost
  needs both its image (or a reinstall) and its data restored; restoring
  the data alone onto a box that is not up waits for the box.

## 3. The policy (D439, D442)

The policy is the centre of this part. It says **what, when, how
often, where, for how long**, and the game shows **what it costs**
before the player saves it.

```yaml
policies:
  - id: nightly-main
    what: data.main-data       # a data, a box's image (image.<box>), or copies.<policy>
    kind: incremental          # full | incremental | continuous
    full_every: 7d             # incremental: a full copy every 7 days
    every: 1d                  # full, incremental: 1h–7d
    at: "02:00"                # UTC
    where: [backups-1, nas-office]   # 1 to 3 targets; the first written, the others copied from it
    retention: 14d             # copies older are deleted, whole chains, locks permitting
    object_lock: 30d           # optional; object storage targets only
    throttle_mb_s: 50          # optional; how fast it reads at the source
    test_every: 7d             # optional; a restore test of the latest copy (§6)
    test_into: db-test-1       # the box the test restores into
    carry_to: home             # optional; removable media only (§4.3)
```

### 3.1 The settings

- **What.** A data (`data.<id>`), a server's image (`image.<box>`), or
  the copies another policy made (`copies.<policy>`: a second copy
  elsewhere, the 3-2-1 rule's other medium or off-site copy).
- **Kind.** `full` reads and stores everything; `incremental` stores
  what was written since the previous copy, and a restore needs its
  full and every link after it (research §4.1); `continuous` is
  point-in-time recovery (§4.2). An image is always `full`.
- **Method, for a database's data** (D442, a call): `dump` (logical:
  read at 100 GB/h, *tuning default* [A]; restored at 15 GB/h single
  stream, research §7.2 [S/D]) or `image` (physical: at the disk's and
  line's rates, both ways). Default `image`. The lesson: a dump is
  cheap to take and slow to restore (research §2.2).
- **When.** `every` and `at`. A run that would start while the
  previous one of the policy still runs is skipped and reported.
- **Where.** One to three targets, written in order (the first from
  the source, the others copied from the first): object storage (cloud
  or a NAS), another database box, **the source's own box** (a local
  copy: fast, lost with it), or a removable disk (§4.3).
- **Retention.** How long copies are kept; a chain goes when its last
  link expires; a lock outlives retention.
- **Object lock.** Copies on an object storage target cannot be
  deleted, by retention, an operator or ransomware, before the lock
  expires (D436, D437).
- **Throttle.** Its read rate at the source, default the source disk's
  `mb_s`: fast holds the disk at peak, slow lasts longer.
- **Testing** (`test_every`, `test_into`): §6.

### 3.2 What the player sees when setting it: the estimate (D439)

Saving a policy shows its **estimate** (a figure the game projects,
the lexicon's *estimate*), from what the player can see (the data's
size behind `<box>.disk`, the copies' past sizes, the sizes and line
rates of the boxes involved):

| Line | How it is estimated |
|---|---|
| Space at each target | copies kept under retention × their size (a full: the data's size now; an incremental: the mean of its past runs, or 5% of the data a day until it has some, *tuning default*) |
| Storage money | that space × the target's price per GB-month (cloud object storage); none on owned disks |
| Egress | what leaves the cloud for a site, per run, at the egress price |
| Disk load at the source | the throttle against the source disk's `mb_s`, and the run's duration |
| Line load | the transfer's rate against the slowest line on the way, and its duration |
| Restore time | the restore's duration from the latest copy (§5), as the rates give it today |
| Worst-case RPO | the interval between copies (`every`), or the segment for `continuous` |

The estimate is a projection; the reports (§7) say what actually
happened. It reveals nothing hidden: no write rate, no copy's
usability.

## 4. Runs

### 4.1 A backup run

A run is a **scheduled workload** (D427) at the source: reads of 1 MB
at the throttle, plus 2,000 ms of CPU per GB on a database or server
(compression, checksums; *tuning default*), in the source's queues; a
**bulk transfer** over the lines to the first target, the slowest
line governing (D432); writes at the target's I/O. Its duration is the
longest of the three. Each further target is then copied from the
first, the same way.

A run **fails and says so** when its source or a target does not
serve or cannot be reached, a target is full, or a line on the way is
down: no copy is made at that target. A run **fails silently** under
the event `backup_broken` (§8): it reports success with a plausible
size, and its copy is unusable.

### 4.2 Continuous: point-in-time recovery (D445)

`kind: continuous` ships the data's writes to the target as they
happen, as a steady workload of the data's write stream, closing a
segment every minute (default; with `archive_timeout = 60 s`, an RPO of
about 1–2 minutes, research §4.4 [S/D]). It needs a full copy before
it (a `full` or `incremental` policy on the same data). Storage: every
write within the retention (research: WAL per day about 5% of the
database's size, [A]). A broken segment ends the restorable window at
it.

### 4.3 Removable media (D451)

A target may be a **removable disk** (a disk model with `mb_s`, a part
bought for a site box). With `carry_to: <site>`, each run's disk is
carried there by a courier (a contractor at the site's travel time and
cost, D263) and is then **offline**: it survives ransomware and the
first site's loss. One copy per disk; the policy rotates as many disks
as the player bought. Restoring from one costs the travel back plus
the read at the disk's `mb_s` (D435).

### 4.4 The backup button (D440)

**Backup** runs a policy now, outside its schedule, with all its
settings: before a risky change, or to try a new policy.

## 5. The restore button (D440, D443)

**Restore** takes a copy (or, for `continuous`, a point in time) and a
destination: the box it came from, or **another box** of the same kind
with room for it.

| Mode | What it does | While it runs |
|---|---|---|
| `full` | replaces the whole data (or image) with the copy; what was written since is lost | the destination is `restoring`: it serves nothing |
| `partial` | restores only the share an event lost (`data_deleted` with a `share`) | the destination serves; the lost share stays lost until the end |
| `point_in_time` | a full restore to a chosen time: a full copy plus the log after it | `restoring` |

(D446.)

- **Duration** = a fixed start (30 min, research §7.2 [A] 15–60 min)
  + the longest of: reading the copy at the target's I/O, the transfer
  over the slowest line, writing at the destination's I/O (`image`
  method), or the logical restore rate (`dump`: 15 GB/h [S/D]); for a
  point-in-time restore, plus the log's replay at 100 MB/s ([A]); for
  a partial restore, the share of all that; from an incremental, its
  whole chain. **An untested copy takes 50% longer** (research §7.2
  [A]: surprises, missing credentials, version mismatch); a copy proved
  by a test (§6) restores at the nominal time.
- **From removable media:** the travel back plus the read (§4.3).
- **An unusable copy fails the restore at its end,** its whole duration
  spent, the data still lost; the player picks another copy.
- **Outcomes:** the **achieved RPO** (the time and GB between the
  copy's point and the loss) and **RTO** (from the loss to the end of
  the restore), in a notice, the result and the validator's report.
- **A restore into another box** while the source is fine is a
  **restore test** (§6).
- Box state `restoring` (box states are open strings, D268), billed as
  `up`.

## 6. Testing (D444, a call)

A restore test is the restore button aimed at another box, or the
policy's `test_every` and `test_into`. It costs what a restore costs
(reads, transfer, writes, the destination's space while it runs), does
not touch the source, and tells the player:

- whether the copy is **usable** (until then hidden, §7), and marks it
  proved;
- its **measured duration**: the RTO the player can expect.

A test that finds an unusable copy reveals a `backup_broken` event in
progress (§8), which ends when the player **re-saves the policy**
(D444: the fix is the policy's, as GitLab's was its tool's
configuration); the next run is good (D447). Whether a backup is
broken is the game master's event, never a random draw.

## 7. What the player sees, and what is hidden

**Seen** (the backup tool's own reports, granted by the game, as the
player's actions' progress is):

- each policy, its estimate (§3.2) and its next run;
- each run's report: start, end, size, "succeeded" or "failed" with
  its reason;
- each copy: what, point in time, size, where, locked until, proved by
  a test or not;
- each restore's or test's progress and outcome;
- a data's tier targets (§9); `<box>.disk` on data-holding boxes
  (D429); the storage and egress lines on the bill.

**Hidden without monitoring:** whether an untested copy is usable; the
backup's load on the disk (`<box>.io`, v0.6's, D429); the data's write
rate; transfers' rates on lines. The estimate uses none of these.

**The player's actions:** the policy editor (`set_policy`: create,
change, delete; re-saving is the fix of §6) and the two buttons,
**backup** and **restore** (D440). Nothing else is new in this part;
v0.4's hardware actions buy disks, removable disks and a NAS.

## 8. Events

| Event | Effect |
|---|---|
| `data_deleted` | an operator's error: one data lost, whole or a `share`; copies elsewhere untouched; every disk of an array alike (D437) |
| `ransomware` | every data and copy lost, except copies under an object lock and carried media; every server encrypted, down until restored from an image or reinstalled (D437, D441) |
| `region_outage` | every cloud box down for a duration; with `data_lost`, their data and copies gone (D437) |
| `backup_broken` (D447) | a policy's runs report success and make unusable copies, until a test or a restore reveals it and the policy is re-saved |
| disk failure | v0.4's part failures; a lost array loses the data on it where data is declared (D446; v0.4's D261 unchanged otherwise) |

Unreachable or full targets are not events: they follow from sites,
lines and capacity. **Rates for the game master's tuning notes**
(research §7.5): an operator deletion about once in 3 years [A];
ransomware reaching the backups about 2% a year for a small SaaS
[A]; a multi-hour outage of a cloud region about 0.3 a year [D].

**How the player learns of a loss:** a notice for `data_deleted` (the
team knows what it ran), `ransomware` (a ransom note) and
`region_outage` (the provider); a `data_deleted` marked `noticed:
false` (a slow corruption) shows only through customers' tickets
(D446).

## 9. RPO, RTO and service tiers (D450)

A data may carry its tier, `targets: {rpo: 1h, rto: 4h}`, the
business's requirement, shown to the player; objective kinds
`rpo_met` and `rto_met` judge each loss of it. The research's anchors
(§7.4): a nightly copy gives an RPO of 24 h [S]; log archiving 1–2 min
[S/D]; a managed database's point-in-time 5 min [S].

## 10. Replication (D449)

No database replicas in v0.5 (v0.9's, with the standby and the
delayed replica). A RAID mirror is the replica v0.5 has, and it copies
the deletion (§8).

## 11. What customers feel (D448)

While restoring, the destination serves nothing (downtime, as any box
down); a lost share fails that share of the calls at the database
(its classes' admitted share × `1 − share`); the data lost is a shock
on top: `b = min(1, hours_lost / 24 × share)` to `peak_end`'s worst
episode and one grievance (`asymmetric_stock`: `S · (1 − b/2)`),
tickets in proportion (*tuning default*). Salesforce NA14 (five hours
lost) is the shape.

## 12. Money (D452)

- **Cloud object storage:** per GB-month, $0.023 by default (big cloud
  hot tier, [S] research §7.3); a game master may offer a specialist
  at $0.008 ([S], prices rising in 2026) or an infrequent-access tier
  at $0.0125 [S].
- **Egress:** data leaving the cloud for a site, $0.09 per GB after
  100 GB free each month ([S] COST-01); into and within the cloud,
  free.
- **On a site:** a NAS $300 (2-bay) to $600 (4-bay) without disks, HDD
  about $45 per TB (research §7.3, secondary sources, volatile), as
  v0.4's hardware catalogue models; removable disks as parts; a
  courier for carried media at the site's contractor cost.
- **Tests** cost their load and transfer; policies are free.
- Minimum-retention penalties and retrieval fees: not in v0.5.

## 13. Data growth: guidance for the game master

Data grows only by writes (D429): the game master sets the start size
and `writes_kb` so the yearly growth lands near the research's 100 MB
per active user per year (range 12–1,200 MB, [A] research §7.1), index
overhead included.

## 14. Blast radius on the engine and the format

- **Format 1 additions,** all optional: `policies` (and a starting
  state's existing copies), `image_gb` on boxes, `reinstall_time` on
  cloud boxes, `targets` on a data, event kind `backup_broken` (and
  D437's three), objective kinds `rpo_met` and `rto_met`, actions
  `set_policy`, `backup`, `restore`, box state `restoring`, ledger
  kinds (`storage`, `egress`, `courier`), notices, a removable disk
  part kind.
- **State:** policies, copies (their hidden usability, their proof),
  runs, transfers and restores in progress, carried media's sites, the
  data's writes at copy points. Optional sections, present only when
  used.
- **Bit for bit:** a scenario with no policies, no data and no images
  computes, saves and hashes as before; every v0.1–v0.4 golden replay
  stays.
- **Performance:** a run, a test or a restore is one or two workload
  classes and one transfer; copies are kept at the minute layer;
  within the first part's budget.
- **Validator:** warns of a data with no policy, of a tier no policy
  could meet, of a policy whose estimate exceeds its target's free
  space.

## 15. Left to later

Database replicas, the standby and the delayed replica (v0.9);
alerting on backups (v0.6); site loss by fire or theft (v0.11, D260);
cross-region copies (v0.12); restore drills as maintenance (v0.10); a
provider's own backup product and its fine print, retrieval fees and
minimum retention (v0.14).

## 16. For ux-writer: what the player sees and does that is new

A self-contained input for the v0.5 design of this part, alongside
the first part's §17
([topology-and-call-trees.md](topology-and-call-trees.md)). It states
behaviour, not screens. Every item is settled (the decisions named);
the owner reviews through component specimens before integration.

### 16.1 The policy editor and its live estimate (D439, D442)

- **Policies are the centre of this part.** The player creates,
  changes and deletes them (`set_policy`); re-saving a policy is also
  how a broken backup is fixed (§6).
- **A policy's settings:** what (a data, a server's image, another
  policy's copies); kind (`full`, `incremental` with `full_every`,
  `continuous`); method for a database (`image` or `dump`); when
  (`every`, `at`; none for `continuous`); where (one to three targets,
  in order); retention; object lock (object storage targets only);
  throttle; testing (`test_every`, `test_into`); carrying
  (`carry_to`, removable media only).
- **The live estimate,** recomputed as settings change, before saving:
  space at each target (against its free space), storage money per
  month, egress per run, the load on the source disk and the run's
  duration, the line's load and the transfer's duration, the restore
  time from the latest copy, the worst-case RPO. It uses only what the
  player can see (§7) and is labelled an estimate.
- **Targets beside the policy:** the data's tier (`targets: {rpo,
  rto}`) shown next to the estimate's worst-case RPO and restore time,
  so the player sees at once whether the policy meets the tier, and
  what over-protection costs (D450).
- The settings that cannot apply are not offered (a lock on a target
  that is not object storage, `carry_to` without removable media, a
  method on an image).

### 16.2 The two buttons (D440)

- **Backup:** runs a policy now, with all its settings.
- **Restore:** on a copy (or, for `continuous`, a point in time),
  into the box it came from or another box of its kind with room; in
  one of three modes (D446):
  - `full`: everything back as at the copy; what was written since is
    lost; the destination is `restoring` and serves nothing;
  - `partial`: only the share an event lost; the destination keeps
    serving;
  - `point_in_time`: a full restore to a chosen time; `restoring`.
- **Restoring** is a box state: the box serves nothing, its journeys
  fail; it shows its progress and expected end, like v0.4's rebuilds
  and reinstalls.
- **A restore into another box while the source is fine is a test**
  (D444, D447).

### 16.3 What comes back to the player

- **Run reports:** start, end, size, "succeeded" or "failed" with its
  reason (target full, unreachable, source down). A silently broken
  backup reports "succeeded".
- **Copies:** what, point in time, size, where, locked until, and
  **proved** (tested good), **failed test**, or **untested**. An
  untested copy restores 50% slower than a proved one.
- **Test results:** usable or not, and the measured restore time.
- **Restore outcomes:** the **achieved RPO** (time and GB lost) and
  the **achieved RTO** (from the loss to service back), or "copy
  unusable" after the whole restore time spent.
- **Carried media** (D451): which disk holds which copy and which site
  it is at; a carried disk is offline; restoring from one costs the
  courier's trip back plus the read.

### 16.4 Notices

A run failed (with its reason); a test found a copy unusable (and so a
broken backup); a restore started, finished (with achieved RPO and
RTO) or failed; data lost by an operator's error (`data_deleted`),
ransomware (a ransom note: data and unlocked copies gone, servers
encrypted) or a cloud region's outage. A slow corruption
(`noticed: false`) raises none: customers' tickets are its only sign.

### 16.5 The bill

New ledger lines: storage (cloud object storage, per GB-month, on the
1st), egress (data leaving the cloud for a site), courier (carried
media's trips). NAS boxes, disks and removable disks are bought as
v0.4's hardware.

### 16.6 Hidden without monitoring

Whether an untested copy is usable; the backup's load on a disk (the
disk's busy share, `<box>.io`, v0.6's); the data's write rate; a
transfer's rate on a line; how far a slow corruption has spread. The
player sees `<box>.disk` (space used) as a basic host metric, and the
reports, copies, estimates and notices above, which are the tool's
own. Which sensor reveals the rest is v0.6's (O64).
