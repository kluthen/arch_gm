# Data durability: backups, restores and data loss, research for arch_gm

Snapshot date: 2026-12-14. Prices exclude VAT/tax unless stated. AWS storage prices come from the
public AWS Price List file for S3, us-east-1, publication date 2026-12-10, read 2026-12-14 [DUR-01].
Other prices come from vendor pages read the same day, or are marked as seen through a search
summary when the page itself refused automated access. Inputs for a teaching model: orders of
magnitude and the *shapes* (what is slow, what is paid for, what fails together) matter more than
the cents.

This note does not repeat the conceptual material of [sre-ha-fundamentals](sre-ha-fundamentals.md)
§5 (backup vs replication, 3-2-1, RPO/RTO, PITR, restore testing) nor the postmortems of
GitLab 2017, OVHcloud 2021 and Atlassian 2022 ([incidents-catalog](incidents-catalog.md)
INC-21/22/23); it cites them. Hardware failure rates are in
[on-prem-hardware](on-prem-hardware.md) [HW-01]; egress and EBS/RDS list prices are in
[costs-and-hosting](costs-and-hosting.md) [COST-01][COST-02][COST-03].

Evidence labels used below: **[S]** sourced figure, **[D]** derived by arithmetic from sourced
figures (the arithmetic is shown), **[A]** assumption, no authoritative source found.

## Summary

- **Data size and growth are the weakest-sourced part.** No survey of "GB per customer" or
  "yearly growth" for small SaaS was found. The only vendor anchor is Mattermost's storage
  planning tiers: 1-5, 5-25 and 25-100 MB per user per month, including uploaded files
  [DUR-27]. Everything else here is an assumption (§1).
- **Logical restores are slow and single-table-bound; physical restores are disk-bound.**
  Measured logical restores run from about 7 to about 100 GB/h depending on tuning (§2.1);
  a 1 TB single-table `pg_dump | pg_restore` took 17 h 5 min (about 59 GB/h) [DUR-24].
  Physical restore speed is whatever the disk and network give: 125 MiB/s (gp3 baseline) is
  about 440 GiB/h, 2,000 MiB/s (gp3 maximum in 2026) about 7 TiB/h [DUR-04].
- **gp3 limits have moved.** The AWS docs read on 2026-12-14 give gp3 a 3,000 IOPS and
  125 MiB/s baseline, up to 80,000 IOPS and 2,000 MiB/s, volumes up to 64 TiB [DUR-04]. The
  older "1,000 MB/s maximum" figure is out of date.
- **A volume restored from a snapshot is usable at once but slow until initialised.** Blocks
  load lazily from S3; the provisioned rate is 100-300 MiB/s, or pay for Fast Snapshot Restore
  [DUR-06][DUR-03]. RDS reports background loading at up to 4 TiB/h after a point-in-time
  restore [DUR-07].
- **Off-site object storage costs $0.004 to $0.023 per GB-month on AWS, about $0.007 to
  $0.008 at B2 and Wasabi**, with very different egress, minimum-duration and retention rules
  (§3). The cheap hot tiers (B2, Wasabi) both rose in price in 2026 [DUR-12].
- **Restores that do not work are common in surveys, but the definitions vary.** Veeam's 2026
  report: only 28% of ransomware victims fully recovered, 72% of affected data recovered on
  average [DUR-30]. Backblaze/Harris 2024: 42% of organisations that lost data recovered all of
  it [DUR-33]. Treat the range 25-60% "could not fully restore" as survey-grade, not measured.
- **Regional outages of a big cloud region recur about every 3 years for the worst region
  (us-east-1) and last hours, rarely days; permanent site loss is rare but real** (§6).

---

## 1. Database size and growth (small to mid SaaS)

### 1.1 What sources exist

| Anchor | Figure | Scope | Source |
|---|---|---|---|
| Mattermost storage planning, low usage | 1-5 MB/user/month | all storage, mostly text | [DUR-27] |
| Mattermost, medium usage | 5-25 MB/user/month | text plus shared documents and images | [DUR-27] |
| Mattermost, high usage | 25-100 MB/user/month | frequent large uploads | [DUR-27] |
| Mattermost base server | 600-800 MB including OS and database | fixed floor | [DUR-27] |
| Mattermost safety factor | 1-2x on the yearly projection | planning | [DUR-27] |

The Mattermost page does not separate database from file storage, so the tiers are an **upper
bound for the database** of a chat product, not a database figure. In per-year terms [D]:
12-60, 60-300 and 300-1,200 MB per user per year.

### 1.2 Growth rates

- No authoritative yearly data-volume growth survey was found (searches for IDC, Redgate,
  Percona, Gartner returned market-spend numbers only). Gartner's DBMS *market spend* grew 13.4%
  in 2024 and 17.9% in 2025 [DUR-43]; that is money, not bytes, and is a weak proxy at best.
- **Mechanism the model can use instead [A]:** database size = customers x per-customer data
  accumulated since sign-up. For a SaaS that keeps history (no purge), size grows with the
  *integral* of activity, so a business growing customers 50% per year with constant
  per-customer accumulation sees data grow faster than customers (older customers keep adding).

### 1.3 What sits on top of the table data

| Component | What is sourced | What is assumed |
|---|---|---|
| Indexes | Sources treat the index/table ratio as workload-dependent; an index larger than its table is normal for compound indexes, growth over time signals bloat (PostgreSQL list answers, via search summary) | **[A]** indexes add 30-100% to table size for a typical OLTP SaaS schema, up to 200% for heavily indexed tables |
| WAL | Segment size normally 16 MB; `max_wal_size` default 1 GB (soft limit) [DUR-20][DUR-21]. First touch of a page after a checkpoint writes a full 8 kB image. EDB measured 5,000 inserts/s for 1 h producing about 2 GB of WAL with BIGSERIAL keys and more than 40 GB with random UUID keys; random UPDATEs about 140 GB with 8 kB pages vs about 90 GB with 4 kB pages [DUR-26] | **[A]** WAL volume per day is 0.5-3x the logical change volume for a normal OLTP workload; random keys and frequent checkpoints push it to 10x+ |
| Archived WAL (PITR window) | You must keep all WAL back to the oldest base backup you may restore [DUR-20] | **[A]** archive size = daily WAL volume x retention days, compressible |
| Bloat | Table and index bloat grow together (list answers, via search summary) | **[A]** 10-30% steady-state without tuning |
| Application and database logs | none found | **[A]** keep outside the database; size them by retention, not by customers |

**Uncertainty:** every row of the "assumed" column is a modelling default, not a finding. The
EDB WAL numbers are workload extremes (insert-only with different key types), not typical rates.

---

## 2. Backup and restore throughput

### 2.1 Logical backups (`pg_dump`, `mysqldump`)

| Measurement | Result | Rate (derived) | Source |
|---|---|---|---|
| MySQL restore of a 16 GB InnoDB database from a single SQL dump, laptop, default settings | 129 min 51 s | 7.4 GB/h [D: 16 / (129.85/60)] | [DUR-22] |
| Same, after tuning buffer pool, logs, flushing | 59 min 34 s | 16 GB/h [D] | [DUR-22] |
| Same, SSD, doublewrite off | 33 min 36 s | 29 GB/h [D] | [DUR-22] |
| Same data as CSV (`--tab` + `mysqlimport`), 4 threads | 15 min 38 s | 61 GB/h [D] | [DUR-22] |
| Best run: CSV, large logs, 12 GB buffer pool | 9 min 41 s | 99 GB/h [D] | [DUR-22] |
| Xeon server with NVMe, single SQL file | 117 min 29 s | 8.2 GB/h [D] | [DUR-22] |
| Xeon server with NVMe, best tuned run | 10 min 46 s | 89 GB/h [D] | [DUR-22] |
| PostgreSQL 1 TB single table, `pg_dump -Fc` piped into `pg_restore` (no `-j`), source RDS 12,000 IOPS gp3, target NVMe | 17 h 5 min | 59 GB/h [D: 1,000 / 17.08] | [DUR-24] |
| Percona's stated ceiling for any MySQL restore | "hard to expect backup restore faster than 50 MBps (for the final size of InnoDB database)" | 180 GB/h [D: 50 x 3,600 / 1,000] | [DUR-22] |

Reading:

- **Single-stream logical restore is about 7-60 GB/h; tuned and parallel is 90-180 GB/h.** The
  16 GB MySQL runs date from 2017-2018 hardware (Percona Server 5.7); the PostgreSQL run is
  recent (Postgres 18). Treat the 7-8 GB/h figures as a pessimistic, untuned floor.
- **`pg_restore --jobs` parallelises data loading, index creation and constraints** across
  tables, only for custom/directory formats, "dramatically" on multiprocessor servers [DUR-19].
  It does **not** split one large table: the 1 TB single-table test had nothing to parallelise
  [DUR-24]. Restore time is governed by the largest table and the index builds, not by the
  job count (a PostgreSQL list report found almost no change across `-j` values on slow
  random-write storage, via search summary).
- **Percona's comparison** (96 GB sample, m5dn.8xlarge, io1 5,000 IOPS): XtraBackup (physical)
  had the fastest combined backup plus restore; mydumper/myloader and MySQL Shell utilities
  good; mysqlpump fast to dump but very slow to restore (single-threaded); mysqldump least
  efficient (single-threaded). Exact times are in charts only [DUR-23]. AWS's DMS guide claims
  XtraBackup backups ran 4x faster than mysqldump and 2x faster than mydumper (seen via search
  summary, conditions not confirmed) [DUR-25]. Percona's advice: "Do not use SQL dumps for
  databases > 5-10GB" [DUR-22].
- **No numeric dump-vs-restore ratio was published.** The qualitative finding is that restore
  is the slow side of a logical backup. **[A]** model logical restore time as 2-5x dump time.

### 2.2 Why a restore is slower than a backup

Sourced mechanisms:

1. **A logical dump stores rows, not indexes.** The restore must re-insert every row and
   rebuild every index and constraint; that is the step `--jobs` parallelises [DUR-19].
2. **Single-threaded loaders.** mysqldump and mysqlpump restores are single-threaded [DUR-23].
3. **A physical backup restored to a point in time replays WAL.** "The system will have to
   replay all those WAL segments, and that could take awhile if it has been a long time since
   the last base backup" [DUR-20]. Frequent base backups shorten recovery at the cost of more
   base-backup storage [DUR-20].
4. **`pg_dump` cannot be a PITR base.** Dumps are logical and "do not contain enough
   information to be used by WAL replay" [DUR-20].
5. **Cloud volumes restored from a snapshot are slow until initialised** (§2.4) [DUR-06].

No published WAL replay rate (MB/s) was found. **[A]** use 50-200 MB/s of WAL replayed as a
placeholder and label it as a tunable.

### 2.3 Physical backups (`pg_basebackup`, XtraBackup)

- `pg_basebackup` takes a whole-cluster base backup over the replication protocol without
  blocking other clients; usable for PITR or as a standby seed. It cannot back up single
  databases [DUR-18].
- `--max-rate` throttles reading: 32 KB/s to 1,024 MB/s, in KB/s by default or with an `M`
  suffix [DUR-18]. There is no stated default rate, so by default the backup runs as fast as
  disk and network allow.
- A checkpoint runs at the start; with the default `--checkpoint=spread` it may look idle for a
  while [DUR-18]. Compression (`gzip`, `lz4`, `zstd`) can run on the server, trading bandwidth
  for CPU [DUR-18].
- PostgreSQL 17 and later can take incremental base backups (`--incremental`) that must be
  combined with `pg_combinebackup` before use [DUR-18].
- **Rate model [D]:** a physical backup or restore moves roughly the data directory size at
  min(source read rate, network rate, target write rate). At 125 MiB/s that is 440 GiB/h; at
  500 MiB/s about 1.7 TiB/h. No independent benchmark of GB/h for `pg_basebackup` was found, so
  this rests on disk limits (§2.4).

### 2.4 Cloud disk limits and snapshots

| Item | Figure | Source |
|---|---|---|
| gp3 baseline | 3,000 IOPS and 125 MiB/s included; no burst | [DUR-04] |
| gp3 maximum | 80,000 IOPS (at 500 IOPS/GiB, from 160 GiB), 2,000 MiB/s (needs 8,000 IOPS, 0.25 MiB/s per IOPS), 1 GiB to 64 TiB | [DUR-04] |
| gp3 durability | 99.8-99.9% volume durability, annual failure rate at most 0.2% (at most 2 failures per 1,000 volumes per year) | [DUR-04] |
| gp2 | 3 IOPS/GiB, 100-16,000 IOPS; 128-250 MiB/s | [DUR-04] |
| gp3 price | $0.08/GB-month; $0.005 per extra IOPS-month; $0.06 per extra MB/s-month (page example, region not named) | [DUR-03]; also [COST-02] |
| Time to move 1 TiB [D] | 2.3 h at 125 MiB/s; 17.5 min at 1,000 MiB/s; 8.7 min at 2,000 MiB/s | [D from DUR-04] |

**EBS snapshots** [DUR-05]:

- Incremental: only blocks changed since the most recent snapshot are saved. The first one is
  a full copy of the used blocks.
- Stored in S3 (not accessible as buckets), replicated across the AZs of the region, so
  restorable in any AZ of that region (not outside it).
- Deleting a snapshot may not reduce cost: data referenced by other snapshots is kept.
- AWS does not back up EBS automatically; the customer must schedule snapshots (Data Lifecycle
  Manager or AWS Backup).
- Prices: Standard snapshot $0.05/GB-month; Archive tier $0.0125/GB-month with a 90-day
  minimum and a one-time $0.03/GB restore fee; Fast Snapshot Restore $0.75 per DSU-hour per
  snapshot per AZ, one-hour minimum [DUR-03] (the page's examples, region not named for most).

**Restore behaviour (lazy loading, first-read penalty)** [DUR-06]:

- A volume created from a snapshot: blocks are downloaded from S3 and written to the volume;
  "this process is called volume initialization". During it the volume "might experience
  increased I/O latency and decreased performance"; full performance only once all blocks are
  loaded. Empty volumes need none.
- Default initialization rate "fluctuates", so completion time is unpredictable.
- Options: Provisioned Rate for Volume Initialization of 100-300 MiB/s (charged per GiB of
  snapshot data; time = snapshot data size / rate; example 10 GiB at 300 MiB/s about 34 s);
  fast snapshot restore (fully initialised at creation); or read every block with `dd`/`fio`
  ("several minutes up to several hours").
- Time at the provisioned rates for 1 TiB of snapshot data [D]: 58 min at 300 MiB/s, 2.9 h at
  100 MiB/s.
- **RDS point-in-time restore:** the new instance is available, then "volumes continue to load
  data blocks from Amazon S3 in the background at a rate of up to 4 TiB per hour" for gp3 and
  io2 Block Express; performance "might not be at its fullest" meanwhile [DUR-07].
- Provisioned IOPS volumes may drop below 50% of expected performance while initialising [DUR-06].

---

## 3. Object storage and off-site prices

Read 2026-12-14 unless stated. Per GB-month (30-day or 730-hour month); TB = 1,000 GB for
B2/Wasabi pricing, as sold.

### 3.1 Price table

| Service / class | Storage price | Minimum storage duration | Retrieval / egress | Source |
|---|---|---|---|---|
| **S3 Standard** (us-east-1) | $0.023 (first 50 TB), $0.022 (next 450 TB), $0.021 (above) | none | internet egress about $0.09/GB after 100 GB/month free [COST-01][COST-11]; PUT $0.005 per 1,000, GET $0.0004 per 1,000 | [DUR-01][DUR-02] |
| S3 Standard-IA | $0.0125 | 30 days; 128 KB billable minimum object | retrieval $0.01/GB | [DUR-01][DUR-02] |
| S3 One Zone-IA | $0.010 | 30 days; 128 KB | retrieval $0.01/GB | [DUR-01][DUR-02] |
| S3 Glacier Instant Retrieval | $0.004 | 90 days; 128 KB | retrieval $0.03/GB | [DUR-01][DUR-02] |
| S3 Glacier Flexible Retrieval | $0.0036 | 90 days; 40 KB metadata per object billed | Standard retrieval $0.01/GB, Expedited $0.03/GB, Bulk free | [DUR-01][DUR-02] |
| S3 Glacier Deep Archive | $0.00099 (see uncertainty) | 180 days; 40 KB metadata per object | Standard retrieval $0.02/GB, Bulk $0.0025/GB | [DUR-01][DUR-02] |
| **Backblaze B2** | $6.95/TB-month, about $0.00695/GB [D] (raised from $6.00 on 2026-05-01 [DUR-12]) | none ("no minimum file size or storage duration fees") | egress free up to 3x average monthly storage, then $0.01/GB; Class A, B, C calls free, Class D $0.004 per 10,000 | [DUR-10][DUR-12] |
| **Wasabi** Pay-as-you-go | $7.99/TB-month, about $0.008/GB [D] (from $6.99, effective 2026-07-01) | 90 days; minimum monthly charge tied to 1 TB active storage per account | no egress or API fees stated on the pricing page; third-party reading: free egress is tied to stored volume under a usage policy | [DUR-13][DUR-14][DUR-12] |
| **Scaleway** Object Storage, Multi-AZ | about EUR 0.0146 (EUR 0.00002/GB-hour) | none found | 75 GB egress free per month, then EUR 0.01/GB; ingress and requests included | [DUR-15] (via search summary; page returned 403) |
| Scaleway One Zone-IA | about EUR 0.012 (EUR 0.0000165/GB-hour) | not found | as above | [DUR-15] |
| Scaleway Glacier | about EUR 0.002-0.0025 (EUR 0.00000348/GB-hour; language versions disagree on the monthly rounding) | not found | not found | [DUR-15] |
| **OVHcloud** Standard (S3 API) | about 0.0095 per GB-month, currency unconfirmed (Canadian page shows "$"); High Performance 0.027 | 1 hour billing granularity | "no hidden fees": no charge for API calls, incoming or outgoing traffic; no restore fee for Standard | [DUR-16] |
| OVHcloud Cold Archive (v2, per-object) | from EUR 0.0017/GB-month ex VAT | 180 days; early deletion billed at (180 minus days used) x class price; v1 bucket archive only for existing customers | restore on demand within 48 h; restored data billed at Archive price while available; bucket under 1 TB billed as 1 TB (v1) | [DUR-16][DUR-17] |

Cost of 1 TB for a month [D, x 1,000 GB]: S3 Standard $23; Standard-IA $12.50; Glacier Instant
$4; Glacier Flexible $3.60; Deep Archive about $0.99; B2 $6.95; Wasabi $7.99 (also the minimum
bill); Scaleway Multi-AZ about EUR 14.6; OVH Standard about 9.5.

Cost to read back 1 TB once [D]: S3 Standard about $83 internet egress [COST-01]; B2 free when
within 3x stored; Wasabi and OVH no stated fee; Scaleway about EUR 9.25 after the 75 GB free
allowance; Glacier Flexible $10 (Standard) or $0 (Bulk) plus egress; Deep Archive $20 (Standard)
or $2.50 (Bulk) plus egress.

### 3.2 Object Lock / immutability

| Provider | Support | Source |
|---|---|---|
| S3 | Object Lock (WORM) works only on versioned buckets. Compliance mode: no user, "including the root user", can delete or overwrite until retention ends; the only way to delete early is to delete the AWS account. Governance mode: users with `s3:BypassGovernanceRetention` can override. Legal hold: no expiry. Fixed or variable retention. Assessed by Cohasset for SEC 17a-4, CFTC, FINRA | [DUR-09] |
| Backblaze B2 | Governance, compliance, legal hold; retention 1 to 3,000 days; can be extended, not shortened; cannot be disabled once enabled; "no extra cost to use Object Lock" | [DUR-11] |
| OVHcloud | "Data immutability with Object Lock" listed as a feature of Object Storage (WORM) | [DUR-16] |
| Scaleway | Object Lock support not confirmed (page unreachable) | not verified |
| Wasabi | not on the pricing page read; not verified here | not verified |
| EBS | Snapshot Lock exists (listed in the EBS snapshot docs) | [DUR-05] |

Game-relevant fact [DUR-09]: a lock protects the *version*; a simple DELETE adds a delete
marker and does not remove locked versions, so Object Lock defends against exactly the
"attacker or operator deletes the backups" case of Code Spaces (§5.3).

### 3.3 NAS and disks for an on-site target

| Item | Figure | Source |
|---|---|---|
| Synology DS224+ (2-bay, Celeron J4125, 2 GB RAM, 2x 1GbE), diskless | about $300 (US list, price tracker) | [DUR-28] secondary |
| Synology DS923+ (4-bay, Ryzen R1600, 2x M.2), diskless | about $600 list; refurbished $480; sale $479 seen | [DUR-28] secondary |
| NAS-class HDD, December 2026 | about $40-50 per TB: Seagate IronWolf Pro 16 TB about $41/TB; WD Red Pro 18 TB about $50/TB; WD Red Plus 12 TB about $44/TB; October 2026 snapshots: WD Red Plus 8 TB $355 ($44/TB), IronWolf 12 TB $429 ($36/TB) | [DUR-29] secondary |
| Price trend | HDD prices rose strongly: a WD Red Plus 12 TB went from $199.99 (Black Friday 2025) to about $534 | [DUR-29] secondary |
| Drive failure rate | 1.36% AFR in 2025 (Backblaze fleet) | [HW-01] |

Derived [D]: a 2-bay NAS with 2 x 8 TB (RAID 1, 8 TB usable) is about $300 + 2 x $300-355 =
about $900-1,000; a 4-bay with 4 x 12 TB (RAID 5, 36 TB usable) about $600 + 4 x $430 = about
$2,300. Power, a UPS and the "second site" cost are on top (see [on-prem-hardware](on-prem-hardware.md)).

**Uncertainty:** hard-drive prices in 2026 are volatile and the sources are retail trackers
that disagree by 30% on the same model; use $30-55 per TB as a range.

---

## 4. Backup policies in practice

### 4.1 Full, incremental, differential

- **Full:** a complete copy; self-sufficient; largest and slowest to take; restore needs only it.
- **Incremental:** changes since the *previous backup of any kind*. EBS and RDS snapshots work
  this way: first snapshot full, later ones only changed blocks [DUR-05][DUR-08]. PostgreSQL 17
  adds incremental base backups, restored by combining the chain [DUR-18].
- **Differential:** changes since the last *full*. Restore needs the full plus the latest
  differential. (Definition from general backup practice; no vendor page was read for it.)
- **Chain risk:** restoring an incremental needs every link; deleting a snapshot keeps the blocks
  other snapshots reference [DUR-05]; PostgreSQL needs all WAL back to the oldest base backup
  you may want [DUR-20].

### 4.2 3-2-1 and 3-2-1-1-0

3-2-1 is in [sre-ha-fundamentals](sre-ha-fundamentals.md) §5.2 [CISA-01]. Veeam's extension
3-2-1-1-0 adds **one immutable (or offline, air-gapped) copy** and **zero errors after
recovery verification** [DUR-37]. Veeam's own survey: only 28% of IT respondents used immutable
backups (n=115, 2024-25) [DUR-31]; weak sample.

### 4.3 Retention (GFS)

- GFS (grandfather-father-son) keeps short-term dailies plus long-term weekly, monthly and yearly
  fulls. Veeam marks full backups with W, M, Y flags; one full may carry several flags; flagged
  backups escape short-term cleanup; monthly retention needs at least one full per month
  [DUR-37].
- No vendor default numbers were found. **[A, industry usage]** a common small-SaaS schedule:
  7 daily, 4 weekly, 12 monthly, 1-7 yearly depending on regulation. Storage cost then scales
  as (dailies + weeklies + monthlies + yearlies) copies for full-only schemes, but only slightly
  above 1 full plus accumulated change for incremental or deduplicated stores.
- RDS: backup storage free up to 100% of provisioned database storage per region, applied as a
  percentage discount across snapshots [DUR-08].

### 4.4 PITR via WAL archiving and typical RPO

- PostgreSQL archives only **completed** WAL segments, normally 16 MB, so a quiet server can
  have a long gap before a transaction is safely archived. `archive_timeout` forces a segment
  switch; the docs call "a minute or so" usually reasonable, and warn that forced-switch files
  are still full length, bloating the archive [DUR-20][DUR-21].
- **RPO with WAL archiving [S/D]:** about `archive_timeout` (default effectively off, so
  limited by traffic filling 16 MB) plus the shipping delay; with `archive_timeout = 60 s`,
  RPO is about 1-2 minutes. Streaming replication to an off-site standby reduces it to seconds
  (async lag) [PG-01].
- **RDS:** transaction logs uploaded to S3 every 5 minutes; restore to any time inside the
  retention window; creates a *new* instance, never rewinds in place [DUR-07]. So RPO about
  5 minutes in the managed case. (Retention range 1-35 days is from memory, not in the page text
  read; verify before use.)
- Only date/time and named restore points are "very usable" recovery targets in PostgreSQL;
  transaction IDs are hard to use [DUR-20].
- Recovery time grows with WAL since the last base backup [DUR-20].

### 4.5 RPO and RTO by tier

AWS's DR whitepaper orders four strategies: backup and restore, pilot light, warm standby,
multi-site active/active, "ranging from the low cost and low complexity of making backups to
more complex strategies using multiple active Regions" [AWS-04][DUR-44]. The page text read does
not print numeric RPO/RTO per strategy (they sit in a figure). The usual AWS labelling is hours,
tens of minutes, minutes, near-real-time respectively; **this labelling is from memory and not
verified in this session.** Other sourced anchors:

| Capability | Figure | Source |
|---|---|---|
| Aurora Global Database cross-region replication lag | typically under 1 s; secondary promoted in under 1 min | [DUR-44] |
| RDS non-Aurora read-replica promotion | "a few minutes", includes a reboot | [DUR-44] |
| RDS PITR log shipping | every 5 minutes | [DUR-07] |
| Plain nightly backup | RPO up to 24 h by definition [AWS-03] | [AWS-03] |

Tier defaults for a game **[A]**: tier 3 hobby/internal RPO 24 h, RTO 24-72 h; tier 2 paying SaaS
RPO 5-15 min, RTO 1-4 h; tier 1 revenue-critical RPO under 1 min, RTO under 15 min. No survey of
real targets by tier was found.

---

## 5. How data is actually lost

### 5.1 Causes: what the sources support

There is **no clean, independent breakdown** of data loss by cause. What exists:

| Source | Finding | Caveat |
|---|---|---|
| Google SRE book ch. 26: 19 data recovery efforts | "the most common user-visible data loss scenarios" were software bugs deleting data or breaking references between records; the hardest were low-grade corruption or deletion found weeks to months later [SRE-07] | n=19, Google only, no percentages |
| Backblaze/Harris, 2024, 300 US IT decision makers: top reasons to restore (multi-select) | archived or deleted data 62%, backup software failure 54%, hard-drive failure 52%, cyberattack 49% | restore *triggers*, not loss causes; vendor commissioned [DUR-33] |
| Veeam Data Protection Trends 2024 (1,200 IT leaders, late 2023) | cyberattacks the number one cause of outages, no percentage published in the release | vendor survey [DUR-45] |
| Veeam 2023 report, via search summary | outage causes summed to almost 500%, i.e. about five causes per respondent | secondary, unverified |
| Uptime Institute 2025 | power is the top cause of impactful outages; configuration/change-management failure behind 50% of major network outages and 62% of major IT/software outages; procedural failures behind human-error outages up 10 points on 2024 | outage causes, not data loss; figures via search summary [DUR-36] |
| SRE-07 taxonomy | user action, operator error, application bugs, infrastructure defects, faulty hardware, site disasters; scope (wide/narrow) and rate (sudden/creeping) | taxonomy, see fundamentals §5.1 |

**Defensible model statement [A, supported qualitatively by SRE-07, DUR-33]:** human and software
causes (operator error, bugs, deletion by script) dominate *user-visible* data loss; hardware
loss is common but usually masked by redundancy; ransomware and site loss are rarer and larger.
A game that wants proportions must set them as scenario parameters, not cite a statistic.

### 5.2 Do backups restore? (survey figures, definitions vary)

| Survey | Figure | Source |
|---|---|---|
| Veeam Data Trust and Resilience Report 2026 (published 2026-04-14, 900+ senior IT/security/risk leaders) | 90% confident they can recover within RTO; but 28% of ransomware victims fully recovered all affected data; 44% recovered less than 75%; average 72% of affected data recovered | [DUR-30] |
| Veeam Ransomware Trends 2024 (via press coverage) | backup repositories targeted in 96% of attacks and affected in 76%; 57% of compromised data recovered | secondary [DUR-32] |
| Backblaze/Harris 2024 | 42% of organisations that lost data recovered all of it; 39% restore at least monthly | [DUR-33] |
| Veeam Jan 2025 consumer/IT blog (n=115 IT, 1,087 consumers) | 30% of IT respondents permanently lost data they could not restore; 15% had a poor experience with a prior backup failure; 61% back up large volumes within 24 h | small sample [DUR-31] |
| Veeam Data Protection Report 2021 (3,000+ IT leaders, Vanson Bourne) | "58% of backups/recoveries fail"; press text is inconsistent on whether jobs or recoveries are counted | [DUR-34] |
| Sophos State of Ransomware 2025 (3,400 organisations) | 97% of those with encrypted data recovered it; only 54% used backups (lowest in six years); 49% paid and got data back; 53% fully recovered within a week; mean recovery cost excluding ransom $1.53 M | [DUR-35] |
| Apricorn (reported 2026, via webull) | 60% of US organisations unable to restore everything, up from 21% in 2025 | weak secondary [DUR-46] |

**Range for the model [A, from the above]:** the probability that a *never-tested* backup
restores fully is plausibly 40-75% (surveys give 28-58% full recovery after real loss events,
which are skewed to the failures). GitLab 2017 is the vivid case (all five backup methods
failed) [INC-21]. No controlled measurement of "backup restore test pass rate" was found.

### 5.3 Incidents beyond GitLab, OVHcloud and Atlassian

| Date | Who | What | Data outcome | Source |
|---|---|---|---|---|
| 2011-02 | Gmail | Software bug lost mail; restored from offline tape (GTape); over 99% restored before the estimate | recovered | [SRE-07] |
| 2012-03 | Google Music | 5,337 tapes recalled, 5,475 restore jobs, 1.5 PB reinstated in just under 7 days (5 days of actual recovery); of about 600,000 lost tracks, 436,223 were on tape; 17 bad tapes slowed it | mostly recovered | [SRE-07] |
| 2014-06 | Code Spaces (code hosting) | Intruder got into the AWS control panel, deleted EBS volumes, snapshots and offsite backups reachable from the same panel; company shut down within about 12 hours of the deletions | total loss; company ended | [DUR-40] secondary |
| 2016-05-10/11 | Salesforce NA14 | Power failure at primary site, failover then database integrity problems, restored from an earlier backup; data written 09:53-14:53 UTC (5 h) not restorable | 5 h lost | [DUR-41] secondary |
| 2019-05-17 | Salesforce Pardot | A database script granted users broader data access than intended; services taken offline about 15-20 h, full restoration took 12 days. **Not a data-loss incident: a permissions exposure; no source reports deleted records.** | none lost (exposure) | [DUR-42] secondary |
| 2023-04-25/26 | Google Cloud europe-west9 (Paris) | Water leak from a cooling pipe into a UPS battery room, fire; one of three buildings shut; regional Spanner lost quorum; about 58% of europe-west9-a GCE instances and 55% of its persistent disks offline; "no data loss" | none lost; about 1 day primary impact, zone-a longer | [DUR-38] |
| 2024-05 (post of 2024-05-24) | UniSuper on Google Cloud VMware Engine | Blank parameter in an internal tool gave a Private Cloud a fixed one-year term; auto-deleted at term end; no customer notice; restored over several days from backups in Cloud Storage plus third-party backup software kept outside the deleted cloud | recovered; several days | [DUR-39] |

Notes: the Pardot row corrects a common mis-citation; use Salesforce NA14 2016 for a "lost N
hours of data" event. Code Spaces rests on press accounts only; the company's own page was not
read. The "backups in the same control plane as production" lesson (Code Spaces, OVH [INC-22c],
UniSuper's survival because of backups outside the deleted cloud) is the model-relevant one.

---

## 6. Cloud region outages: calibration for a "region lost" event

From the catalogue ([incidents-catalog](incidents-catalog.md)), AWS us-east-1 alone had major
regional events in 2011-04 (INC-01, about 3 days), 2017-02 (INC-02, 4 h 17 min), 2020-11
(INC-03, about 17 h), 2021-12 (INC-04, about 7 h core, about 11 h tail) and 2025-10 (INC-05,
about 14.5 h). Counting those five over about 15.7 years (2011-04 to 2026-12) [D]:

- **about 1 event per 3.1 years for the most-cited region; median duration about 7-14 h, range
  4 h to 3 days.** This is a selected sample (famous events only), so it overstates a typical
  region and understates all-cause incidents.
- Two further catalogued events hit a whole provider rather than a region: Google Cloud global
  Service Control 2025-06 (INC-07) and Azure Front Door 2025-10 (INC-09).
- **Physical loss of a site is far rarer than a control-plane or software outage.** Cases:
  OVHcloud SBG2 2021 destroyed [INC-22]; Google europe-west9 2023, one zone damaged, no data
  loss [DUR-38]; Salesforce NA14 2016 failover to the secondary site [DUR-41].
- Uptime Institute reports that overall outage frequency and severity have declined for the
  fourth consecutive year (2025 edition) [DUR-36]; I did not read the 2026 edition's text.
- A single EBS volume has a stated annual failure rate of at most 0.2% [DUR-04]; a hard drive
  fleet 1.36% [HW-01]. Region-wide and site-wide events are therefore three orders of magnitude
  rarer than volume loss but cost far more when they hit.

Calibration **[A, derived from the list above]**: P(multi-hour outage of one named large cloud
region) 0.2-0.4 per year; P(permanent loss of the data in a region) well under 0.1% per year
(the two catalogued outages checked for this, INC-02 and INC-05, were availability events;
whether INC-01, INC-03 or INC-04 lost customer data was not re-checked here, and the 2011 EBS
event's volume loss percentage was not verified); P(permanent loss of a
small own or colocation site: fire, flood, theft) 0.1-1% per year (OVH 2021 as the one
documented large example; no rate source). The AWS compute SLA credits for region unavailability
are 10/30/100% of the monthly bill [COST-17], far below the cost of the loss.

---

## 7. Numbers for the model (suggested defaults and ranges)

Tags: **[S]** sourced, **[D]** derived, **[A]** assumption. A designer should treat every
[A] as a tuning parameter exposed to scenarios.

### 7.1 Data

| Parameter | Default | Range | Basis |
|---|---|---|---|
| Database growth per active user (incl. indexes), per year | 100 MB | 12-1,200 MB | [A] anchored on Mattermost 12-1,200 MB/user/year including files [DUR-27] |
| Index overhead on table data | +60% | +30% to +200% | [A] |
| Table/index bloat | +15% | 0-30% | [A] |
| WAL generated per day as share of database size | 5% | 1-30% (random-key heavy writes: 100%+) | [A] shaped by [DUR-26] |
| Archived-WAL retention = PITR window | 7 days | 1-35 days | [A] (RDS managed windows reach about 35 days, unverified) |
| Customer growth per year (scenario input) | 50% | 0-300% | [A] |
| App logs | kept outside the database, sized by retention | - | [A] |

### 7.2 Throughput

| Parameter | Default | Range | Basis |
|---|---|---|---|
| Logical dump (`pg_dump`, `mysqldump`) read rate | 100 GB/h | 40-300 GB/h | [A] (no dump-only figure found) |
| Logical restore, single stream | 15 GB/h | 7-60 GB/h | [S/D] [DUR-22][DUR-24] |
| Logical restore, tuned or parallel (many tables) | 90 GB/h | 60-180 GB/h | [S/D] [DUR-22] ceiling 180 GB/h |
| Logical restore with one dominating table | 60 GB/h, no gain from `-j` | 50-100 GB/h | [D] [DUR-24] |
| Physical backup or restore (copy phase) | min(disk, network) | 125 MiB/s = 440 GiB/h up to 2,000 MiB/s = 7 TiB/h | [D] [DUR-04] |
| WAL replay on PITR (placeholder) | 100 MB/s = 350 GB/h | 50-200 MB/s | [A] |
| Snapshot volume initialisation | 300 MiB/s default if provisioned; free default unpredictable | 100-300 MiB/s; FSR instant | [S] [DUR-06] |
| Managed-DB PITR background load | 4 TiB/h | - | [S] [DUR-07] |
| Time a restored volume is usable but slow | until initialisation completes: size / rate | - | [D] [DUR-06] |
| Restore = fixed overhead before data moves (provision, DNS, app config) | 15-60 min | 5 min - 4 h | [A] |
| Untested restore penalty on elapsed time | +50% | 0 to +200% (surprises, missing credentials, version mismatch) | [A] [INC-21] |

### 7.3 Prices per GB-month (on-line, USD unless stated)

| Class | Default | Range across vendors | Basis |
|---|---|---|---|
| Hot object storage, big cloud | $0.023 | 0.021-0.023 | [S] [DUR-01] |
| Hot object storage, specialist (B2/Wasabi/OVH/Scaleway) | $0.008 | 0.007-0.016 | [S] [DUR-10][DUR-13][DUR-15][DUR-16] |
| Infrequent-access | $0.0125 | 0.010-0.0125 | [S] [DUR-01] |
| Archive instant | $0.004 | 0.0036-0.004 | [S] [DUR-01] |
| Cold archive | $0.002 | 0.001-0.0025 (OVH EUR 0.0017) | [S] [DUR-01][DUR-16] |
| Block volume (gp3) | $0.08 | - | [S] [DUR-03] |
| EBS snapshot | $0.05 | 0.0125 (archive) | [S] [DUR-03] |
| Minimum retention penalty | 30 / 90 / 180 days by tier | none (B2) to 180 d | [S] [DUR-02][DUR-13][DUR-17] |
| Egress per GB, big cloud | $0.09 after 100 GB free | free (B2 to 3x stored, OVH, Wasabi) to $0.09 | [S] [COST-01][DUR-10] |
| Retrieval per GB | $0 hot, $0.01 IA/Glacier standard, $0.02-0.03 deep or expedited | $0-0.03 | [S] [DUR-01] |
| NAS on-site | $300 (2-bay) to $600 (4-bay) diskless | - | [S, secondary] [DUR-28] |
| HDD | $45 per TB | 30-55 | [S, secondary, volatile] [DUR-29] |

### 7.4 Policy and recovery

| Parameter | Default | Range | Basis |
|---|---|---|---|
| Nightly full or snapshot RPO | 24 h | 1-24 h | [S] [AWS-03] |
| WAL-archive PITR RPO | 2 min (archive_timeout 60 s) | 1-15 min | [S/D] [DUR-20] |
| Managed PITR RPO | 5 min | - | [S] [DUR-07] |
| Async cross-region replica RPO | seconds (Aurora typically under 1 s) | 1 s - minutes | [S] [DUR-44] |
| Replica or standby promotion | few minutes | 1-5 min | [S] [DUR-44] |
| GFS schedule | 7 daily, 4 weekly, 12 monthly, 1 yearly | - | [A, industry usage] |
| Immutable copy adoption among small teams | 28% | 20-50% | [S, small sample] [DUR-31] |
| P(backup restores fully, never tested) | 60% | 40-75% | [A] shaped by [DUR-30][DUR-33][DUR-34] |
| P(backup restores fully, tested at least quarterly) | 95% | 85-99% | [A] (no source; Google GTape experience [SRE-07]) |
| P(attacker or ransomware also destroys backups reachable from prod) | 76% | 40-96% | [S] [DUR-32] (affected in 76% of attacks, secondary); drops to near 0 with Object Lock plus separate account |
| Ransomware: share of affected data recovered on average | 72% | 57-100% | [S] [DUR-30][DUR-32] |

### 7.5 Event rates

| Event | Default rate | Range | Basis |
|---|---|---|---|
| Volume or disk loss, single device | 1.4%/year per drive; EBS 0.2%/year per volume | 0.2-8% | [S] [HW-01][DUR-04] |
| Operator or script deletes data | 1 per 3 years | 1 per 10 y to 1 per year | [A] (INC-21, INC-23, UniSuper) |
| Application bug corrupts or deletes data, found late | 1 per 5 years | 1 per 20 y to 1 per 2 y | [A] qualitatively [SRE-07] |
| Ransomware or account takeover reaching backups | 2%/year small SaaS | 0.5-10% | [A] shaped by Veeam 2024 (about 70% of orgs attacked, 2025 Veeam release via search summary) |
| Multi-hour outage of one cloud region | 0.3/year | 0.2-0.4 | [D] §6 |
| Permanent loss of a cloud region's customer data | under 0.1%/year | - | [A] |
| Permanent loss of a small own or colocation site | 0.5%/year | 0.1-1% | [A] OVH 2021 as the example |

---

## Uncertainties and gaps

- **No source for GB per customer, yearly growth, index overhead or log volume.** Section 1 and
  7.1 are assumptions around one vendor's chat-product tiers.
- **No published dump-only throughput and no WAL replay rate.** Restore figures come from two
  anecdotal benchmarks (Percona on 2017-18 hardware, one ClickHouse test) and arithmetic on
  disk limits.
- **S3 Deep Archive's own storage line was not found in the price file**; $0.00099 is the price
  of the same-tier Intelligent-Tiering Deep Archive Access line in the same file. Glacier
  retrieval *times* (hours) and the 1-35 day RDS retention range are from memory and were not
  re-verified.
- **Scaleway and OVHcloud prices** come from search summaries of the vendor pages (Scaleway
  returned 403; OVHcloud's price table is on a separate JS page). The OVH Standard price has an
  unconfirmed currency. Treat both as +/-20%.
- **EBS prices** come from the AWS pricing page's worked examples, where the region is not named
  for most; the region-specific values are in [COST-02].
- **Veeam, Backblaze, Sophos and Apricorn figures are vendor-commissioned surveys** with
  different bases (organisations vs jobs vs data volume); none measures a controlled restore test.
- **Uptime Institute and Veeam 2024 figures** were read through press and search summaries; the
  full reports are paywalled or compressed.
- **Code Spaces, Salesforce NA14 and Pardot** rest on press accounts, not the companies' own
  statements.
- **AWS DR strategy RPO/RTO labels** (hours / tens of minutes / minutes / near-real-time) were
  not visible in the page text read.

## Sources

| ID | Title | Author/org | URL | Accessed | Supports |
|---|---|---|---|---|---|
| DUR-01 | AWS Price List: AmazonS3, us-east-1 (pub. 2026-12-10) | AWS | https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonS3/current/us-east-1/index.json | 2026-12-14 | S3 storage class prices, retrieval fees, request prices |
| DUR-02 | Amazon S3 pricing | AWS | https://aws.amazon.com/s3/pricing/ | 2026-12-14 | minimum storage durations, minimum object sizes, 100 GB free egress, GET price (price table itself not in the text read) |
| DUR-03 | Amazon EBS pricing | AWS | https://aws.amazon.com/ebs/pricing/ | 2026-12-14 | gp3, snapshot, archive, restore and FSR prices (from worked examples) |
| DUR-04 | Amazon EBS General Purpose SSD volumes | AWS | https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html | 2026-12-14 | gp3 125 MiB/s baseline, 2,000 MiB/s and 80,000 IOPS maximum, 64 TiB, AFR 0.2% |
| DUR-05 | Amazon EBS snapshots | AWS | https://docs.aws.amazon.com/ebs/latest/userguide/ebs-snapshots.html | 2026-12-14 | incremental snapshots, S3 storage, regional replication, deletion semantics |
| DUR-06 | Initialize Amazon EBS volumes | AWS | https://docs.aws.amazon.com/ebs/latest/userguide/ebs-initialize.html | 2026-12-14 | lazy loading, first-access penalty, 100-300 MiB/s provisioned rate, FSR |
| DUR-07 | Restoring a DB instance to a specified time (RDS) | AWS | https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_PIT.html | 2026-12-14 | log upload every 5 min, background load up to 4 TiB/h |
| DUR-08 | Introduction to backups (RDS) | AWS | https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.html | 2026-12-14 | incremental snapshots, free backup allowance of 100% of provisioned storage |
| DUR-09 | Locking objects with Object Lock | AWS | https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html | 2026-12-14 | governance and compliance modes, legal hold, versioning requirement |
| DUR-10 | Backblaze B2 Cloud Storage pricing | Backblaze | https://www.backblaze.com/cloud-storage/pricing | 2026-12-14 | $6.95/TB-month, 3x free egress, no minimum duration |
| DUR-11 | Object Lock (B2 docs) | Backblaze | https://www.backblaze.com/docs/cloud-storage-object-lock | 2026-12-14 | modes, 1-3,000 day retention, no extra cost |
| DUR-12 | Wasabi vs Backblaze vs Akave: July 2026 pricing hikes | Akave (competitor blog, secondary) | https://akave.com/blog/wasabi-vs-backblaze-vs-akave-backup-pricing-2026 | 2026-12-14 | B2 $6.00 to $6.95 on 2026-05-01; Wasabi $6.99 to $7.99 on 2026-07-01 |
| DUR-13 | Wasabi pricing | Wasabi | https://wasabi.com/pricing | 2026-12-14 | $7.99/TB-month, 90-day minimum, 1 TB minimum charge, no egress fee stated |
| DUR-14 | May 2026 Wasabi pricing (docs) | Wasabi | https://docs.wasabi.com/docs/may-2026-wasabi-pricing | 2026-12-14 (seen through search summary, not fetched) | $7.99 effective 2026-07-01, all regions |
| DUR-15 | Scaleway storage pricing | Scaleway | https://scaleway.com/en/pricing/storage | 2026-12-14 (search summary; page returned 403) | Multi-AZ, One Zone, Glacier per GB-hour, 75 GB free egress then EUR 0.01/GB |
| DUR-16 | OVHcloud Object Storage (overview, classes, Canadian price page) | OVHcloud | https://www.ovhcloud.com/en/public-cloud/object-storage/ ; https://ca.ovh.com/public-cloud/storage/object-storage/ | 2026-12-14 (price per GB via search summary) | Standard about 0.0095/GB, no egress or API fees, Object Lock, Cold Archive from EUR 0.0017 |
| DUR-17 | Cold Archive overview | OVHcloud | https://docs.ovhcloud.com/en/guides/storage-and-backup/object-storage/cold-archive-overview | 2026-12-14 | 180-day minimum, early-deletion fee, restore within 48 h, v1 vs v2 |
| DUR-18 | pg_basebackup (PostgreSQL docs, current) | PostgreSQL Global Development Group | https://www.postgresql.org/docs/current/app-pgbasebackup.html | 2026-12-14 | whole-cluster backup, `--max-rate`, compression, PG17 incremental |
| DUR-19 | pg_restore (PostgreSQL docs, current) | PostgreSQL Global Development Group | https://www.postgresql.org/docs/current/app-pgrestore.html | 2026-12-14 | `--jobs` parallel data load, indexes, constraints |
| DUR-20 | Continuous Archiving and PITR (PostgreSQL docs, current) | PostgreSQL Global Development Group | https://www.postgresql.org/docs/current/continuous-archiving.html | 2026-12-14 | 16 MB WAL segments, archive_timeout, replay time, pg_dump not usable for PITR |
| DUR-21 | WAL configuration (PostgreSQL docs, current) | PostgreSQL Global Development Group | https://www.postgresql.org/docs/current/runtime-config-wal.html | 2026-12-14 | archive_timeout text, max_wal_size 1 GB |
| DUR-22 | How to Restore MySQL Logical Backup at Maximum Speed | Percona | https://www.percona.com/blog/restore-mysql-logical-backup-maximum-speed/ | 2026-12-14 | 16 GB restore 129 min down to 10 min; 50 MB/s ceiling; no SQL dumps over 5-10 GB |
| DUR-23 | Backup restore performance conclusion: mysqldump vs MySQL Shell vs mydumper vs mysqlpump vs xtrabackup | Percona | https://www.percona.com/blog/backup-restore-performance-conclusion-mysqldump-vs-mysql-shell-utilities-vs-mydumper-vs-mysqlpump-vs-xtrabackup/ | 2026-12-14 | 96 GB test; XtraBackup fastest; mysqldump/mysqlpump single-threaded |
| DUR-24 | Making large Postgres migrations practical: 1TB in 2 hours with PeerDB | ClickHouse | https://clickhouse.com/blog/practical-postgres-migrations-at-scale-peerdb | 2026-12-14 | 1 TB table `pg_dump | pg_restore` 17 h 5 min, no single-table parallelism |
| DUR-25 | Full load MySQL database migration options performance comparison | AWS DMS step-by-step guide | https://docs.amazonaws.cn/dms/latest/sbs/chap-manageddatabases.mysql2rds.performance.html | 2026-12-14 (search summary only) | XtraBackup 4x mysqldump, 2x mydumper |
| DUR-26 | On the impact of full-page writes | EnterpriseDB (T. Vondra) | https://www.enterprisedb.com/blog/impact-full-page-writes | 2026-12-14 | UUID vs BIGSERIAL WAL volume, 8 kB vs 4 kB pages |
| DUR-27 | Scale Mattermost up to 2,000 users (storage planning) | Mattermost | https://docs.mattermost.com/deployment-guide/scale/scale-to-2000-users | 2026-12-14 | 1-5, 5-25, 25-100 MB/user/month tiers, 1-2x safety factor |
| DUR-28 | Synology DS224+ / DS923+ price listings | storagediskprices.com, frontdeskreview.com (trackers) | https://storagediskprices.com/best-synology-nas/ | 2026-12-14 (search summary) | about $300 and $600 diskless |
| DUR-29 | Best hard drive deals December 2026; Hard drive prices | HDDHunt; ComputingForGeeks (trackers) | https://hddhunt.com/blog/best-hard-drive-deals-december-2026/ ; https://computingforgeeks.com/hard-drive-prices/ | 2026-12-14 (search summary) | $41-50 per TB, 2026 price rise |
| DUR-30 | Veeam Data Trust and Resilience Report 2026 (press release, 2026-04-14) | Veeam | https://www.veeam.com/company/press-release/veeam-report-reveals-a-market-wide-shift-from-recovery-confidence-to-proven-data-resilience-amid-ransomware-threats-and-ai-adoption.html | 2026-12-14 | 28% full recovery, 72% average data recovered, 900+ leaders |
| DUR-31 | The State of Data Backup: Trends in Resilience and Trust (2025-01-29) | Veeam (R. Vanover) | https://www.veeam.com/blog/state-of-data-backup.html | 2026-12-14 | 30% permanently lost data, 28% immutable backups, n=115 IT |
| DUR-32 | Report: Only Half of Ransomware-Compromised Data Will Be Recovered (2024-06-11) | Campus Technology (on Veeam 2024 Ransomware Trends) | https://campustechnology.com/articles/2024/06/11/report-only-half-of-ransomware-compromised-data-will-be-recovered.aspx | 2026-12-14 (search summary) | 96% repositories targeted, 76% affected, 57% recovered |
| DUR-33 | 2024 State of the Backup: Security Incidents and Data Loss on the Rise | Backblaze (Harris Poll) | https://backblaze.com/blog/2024-state-of-the-backup-security-incidents-and-data-loss-on-the-rise/ | 2026-12-14 | 300 IT decision makers; 42% full recovery; restore triggers |
| DUR-34 | 58% of Backups Failing (2021-04-06) | StorageNewsletter (Veeam Data Protection Report 2021) | https://www.storagenewsletter.com/2021/04/06/58-of-backups-failing/ | 2026-12-14 | 58% figure, 3,000+ IT leaders, ambiguous base |
| DUR-35 | The State of Ransomware 2025 | Sophos | https://www.sophos.com/en-us/blog/the-state-of-ransomware-2025 | 2026-12-14 (search summary) | 3,400 organisations, 54% recovered via backups, 97% data recovered |
| DUR-36 | Annual Outage Analysis 2025 (and 2026 edition listing) | Uptime Institute | https://intelligence.uptimeinstitute.com/resource/annual-outage-analysis-2025 | 2026-12-14 (search summary) | outage causes, change management, declining frequency |
| DUR-37 | What is the 3-2-1 Backup Rule?; Long-Term Retention Policy (GFS) | Veeam | https://veeam.com/blog/321-backup-rule.html ; https://helpcenter.veeam.com/docs/vbr/userguide/gfs_retention_policy.html | 2026-12-14 (search summary) | 3-2-1-1-0 definition, GFS W/M/Y flags |
| DUR-38 | Google Cloud incident, europe-west9 (Paris), April 2023 | Google Cloud | https://status.cloud.google.com/incidents/dS9ps52MUnxQfyDGPfkY | 2026-12-14 | water leak, fire, 58% / 55% zone-a impact, no data loss |
| DUR-39 | Details of Google Cloud GCVE incident | Google Cloud | https://cloud.google.com/blog/products/infrastructure/details-of-google-cloud-gcve-incident | 2026-12-14 | UniSuper Private Cloud auto-deletion, backups outside, several days |
| DUR-40 | Code Spaces destroyed (2014-06-18) | The Register | https://www.theregister.com/2014/06/18/code_spaces_destroyed/ | 2026-12-14 (search summary; page redirected) | control-panel intrusion, backups deleted, company closed |
| DUR-41 | Salesforce Outage Results in 5 Hours of Data Loss (May 2016) | eWeek | https://www.eweek.com/enterprise-apps/salesforce-outage-results-in-5-hours-of-data-loss/ | 2026-12-14 (search summary) | NA14, 09:53-14:53 UTC data not restorable |
| DUR-42 | Salesforce database outage (2019-05-17) | The Register | https://www.theregister.com/2019/05/17/salesforce_database_outage/ | 2026-12-14 (search summary) | Pardot permissions script, exposure not deletion |
| DUR-43 | Gartner DBMS market forecasts (via Virtualization Review, 2026-11-16) | Gartner / Virtualization Review | https://virtualizationreview.com/articles/2026/11/16/gartner-cloud-gains-share-but-on-prem-database-spending-keeps-growing.aspx | 2026-12-14 (search summary) | market spend +13.4% (2024), +17.9% (2025); not data volume |
| DUR-44 | Disaster recovery options in the cloud (same page as AWS-04) | AWS | https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html | 2026-12-14 | four DR strategies, Aurora global under 1 s lag and under 1 min promotion, RDS replica promotion minutes |
| DUR-45 | Veeam Data Protection Trends Report 2024 (press release, 2024-01-17) | Veeam | https://www.veeam.com/company/press-release/veeam-data-protection-trends-report-2024.html | 2026-12-14 | cyberattacks the number one outage cause, 1,200 IT leaders |
| DUR-46 | Apricorn research on full recovery from backup | Apricorn (via Webull) | https://www.webull.com/news/16024290028643328 | 2026-12-14 (search summary; weak) | 60% unable to restore everything (vs 21% in 2025) |
