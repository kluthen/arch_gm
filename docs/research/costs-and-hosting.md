# Costs and hosting options: research for arch_gm

Snapshot date: 2026-12-07. All prices exclude VAT/tax. AWS prices come from the public AWS
Price List API files (`pricing.us-east-1.amazonaws.com`), publication dates 2026-11 to 2026-12,
region us-east-1, Linux, on-demand, unless stated otherwise. A month is taken as 730 hours.
Prices are inputs for a teaching model: the orders of magnitude and the billing *shapes* are the
point, not the cents.

## Summary

- **Billing shapes differ by layer.** Compute bills per second or hour of *provisioned* capacity, whether
  used or idle. Storage bills per GB-month provisioned (block) or used (object). Network bills per GB
  *leaving* (internet egress, cross-AZ, cross-region, NAT processing). Edge/CDN bills per GB plus
  per request, or a flat plan. Tools bill per host or per user, plus per GB ingested. People bill per
  salary, and a 24/7 rotation needs a whole team [COST-35][COST-61].
- **High availability roughly doubles the database line.** AWS RDS Multi-AZ is exactly 2x the
  Single-AZ instance price and 2x the storage price [COST-03]. Heroku's HA Postgres tier is 4x the
  non-HA tier for the same size [COST-27].
- **Egress is where providers differ most.** 1 TB to the internet costs about $83 on AWS (after the
  100 GB monthly free allowance) [COST-01][COST-11], €0 inside a Hetzner Cloud server's 20 TB
  allowance [COST-19], and $0 from Cloudflare R2 [COST-28].
- **Small VMs cost $15-$75/month, and the provider moves the price more than the spec does.** A
  2 vCPU/4 GB AWS t3.medium is about $30/month on demand. A 2 vCPU/8 GB general-purpose VM is
  about $49-$74/month across AWS, GCP and Azure. Hetzner and DigitalOcean sell 2 vCPU/4 GB for
  about €20/$24 with terabytes of traffic included [COST-02][COST-19][COST-24][COST-25][COST-26].
- **Commitments trade flexibility for 35-72% off, and spot instances are up to 90% off but can be
  interrupted** [COST-02][COST-13][COST-14].
- **Cloud vs bare metal:** 37signals cut a $3.2M/year AWS bill by about $2M/year with about $700k of
  servers, and projects over $10M saved over 5 years with the same team [COST-36][COST-37].
  Dropbox reported $74.6M saved over two years [COST-41]. a16z estimates repatriation can halve
  cloud spend at scale [COST-40]. The counterarguments: elasticity, staff, time to market, and in
  2026 hardware lead times of 25-45+ weeks with DRAM prices up by more than 60% [COST-43][COST-44].
  The same crunch drove Hetzner to raise prices twice in 2026 [COST-21].
- **Revenue side:** latency has measurable but small per-step effects. Credible controlled
  experiments show -0.2% to -0.6% searches for 100-400 ms at Google, and -4.3% revenue per user
  for a 2 s delay at Bing [COST-50][COST-51]. Downtime-cost surveys report large but
  self-estimated numbers [COST-54][COST-55]. Cloud SLA credits are small, at 10/30/100% of the
  affected service's monthly bill [COST-17].

---

## 1. Hosting models and the shared-responsibility split

| Model | Example | You pay for | Provider runs | You still run |
|---|---|---|---|---|
| Own hardware in your own room | on-prem | servers (capex), power, cooling, space, network, staff | nothing | everything, down to the building |
| Owned hardware in colocation | 37signals at Deft [COST-36] | servers (capex) + rack/power per kW-month + remote hands | building, power, cooling, physical security | hardware swaps (or pay remote hands), OS, network config, everything above |
| Rented dedicated server | Hetzner AX42 [COST-22] | flat monthly + one-off setup fee | hardware, DC, hardware replacement | OS, patching, DB, backups, HA design |
| VPS / "cloud server" (bundled) | Hetzner CPX, DigitalOcean Droplet [COST-19][COST-26] | flat monthly (hourly with monthly cap), traffic bundle | hypervisor, hardware | OS and up |
| IaaS VM (metered) | AWS EC2, GCP Compute Engine, Azure VMs | per-second/hour compute + every disk, IP, GB moved | hypervisor, hardware, DC | guest OS, patching, firewall rules, apps, data [COST-16] |
| Managed service (DBaaS etc.) | AWS RDS, Heroku Postgres | per instance-hour + storage, HA is extra | OS, DB engine patching, backups, failover | schema, queries, access control, data |
| PaaS | Heroku dynos [COST-27] | per container size per month | OS, runtime, routing, scaling mechanics | app code, config, data |
| Containers / Kubernetes | AWS EKS | control plane $0.10/h (≈$73/month) + worker VMs [COST-08] | control plane | worker nodes (unless serverless nodes), manifests, upgrades |
| Serverless functions | AWS Lambda | per request + per GB-second of run time [COST-07] | everything below the function | code, config, data, IAM |

AWS describes the split as security "of" the cloud (the provider's job) versus security "in" the
cloud (the customer's job). For EC2 the customer "is responsible for management of the guest
operating system". For abstracted services such as S3 or DynamoDB, "AWS operates the
infrastructure layer" and the customer keeps data, encryption choices and IAM permissions
[COST-16]. The customer's responsibility shrinks as you go down the table, and the unit price per
unit of compute generally rises. For example, a 4 GB Heroku General Purpose dyno is $80/month
[COST-27], while a 4 GB DigitalOcean droplet is $24/month [COST-26].

**Game relevance:** each hosting choice could carry three numbers: a price multiplier, an ops-toil
load (hours/week of staff time, or incident probability) and a provisioning lead time. Moving down
the table raises the price multiplier and lowers the toil. Moving up lowers the price and adds
toil, plus lead time for bare metal.

---

## 2. Billing shapes

### 2.1 Compute

- **AWS EC2** bills Linux per second, with a 60-second minimum [COST-11]. Representative on-demand
  prices are in §3. Instances bill whenever they are running, whether busy or idle.
- **Commitments.** Reserved Instances, 1-year no-upfront: t3.medium falls from $0.0416 to $0.0261/h
  (-37%), and m7i.xlarge from $0.2016 to $0.1334/h (-34%). On 3-year terms: $0.0180/h (-57%) and
  $0.0915/h (-55%) [COST-02]. AWS markets Savings Plans as "up to 66%" (Compute) and "up to 72%"
  (EC2 Instance) off on-demand, for a $/hour commitment over 1 or 3 years [COST-13]. GCP
  e2-standard-2 goes from $48.92/month on demand to $30.82 (1-year commitment) and $22.01 (3-year)
  [COST-24].
- **Spot / preemptible** capacity is "up to 90%" off on AWS [COST-14]. Observed in December 2026:
  t3.medium spot about $0.015/h versus $0.042 on demand [COST-15], and GCP e2-standard-2 spot
  $0.0402/h versus $0.067 [COST-24]. Spot prices move, and the provider can reclaim the instance.
- **Bundled VPS providers** (Hetzner Cloud, DigitalOcean) bill hourly or per second but cap the bill
  at the monthly price, and include a traffic allowance [COST-19][COST-26].

**Game relevance:** an on-demand / 1-year / 3-year / spot toggle per server, with discounts of about
0% / 35% / 55% / 65-90%. A commitment keeps billing after the server is deleted (a trap for
over-committing). Spot servers have a random interruption chance.

### 2.2 Block storage, IOPS, snapshots and backups

- AWS EBS gp3: $0.08 per GB-month provisioned. 3,000 IOPS and 125 MB/s are included, and extra IOPS
  cost $0.005 per IOPS-month [COST-02][COST-12].
- EBS snapshots: $0.05 per GB-month stored (archive tier: $0.0125) [COST-02][COST-12].
- RDS storage, gp2/gp3: $0.115 per GB-month Single-AZ and $0.23 per GB-month Multi-AZ, exactly
  double [COST-03].
- Billing is for *provisioned* size, so a mostly empty 500 GB volume costs the same as a full one.

**Game relevance:** disks have a size slider (cost per GB-month) and an optional IOPS slider. Backups
add a snapshot line that grows with retention. "Forgot to delete snapshots" makes a good FinOps
finding.

### 2.3 Data transfer (the "network tax")

| Path (AWS us-east-1) | Price | Source |
|---|---|---|
| Internet egress, first 10 TB/month | $0.09/GB (100 GB/month free, account-wide) | [COST-01][COST-11] |
| next 40 TB / next 100 TB / >150 TB | $0.085 / $0.07 / $0.05 per GB | [COST-01] |
| Ingress from the internet | free (no ingress SKU priced) | [COST-01] |
| Between AZs in a region (also via public/elastic IP or ELB) | $0.01/GB, billed "in/out/between EC2 AZs" | [COST-01] |
| Inter-region, us-east-1 to us-east-2 | $0.01/GB | [COST-01] |
| Inter-region, us-east-1 to EU (Frankfurt/Ireland) | $0.02/GB | [COST-01] |
| S3 to CloudFront | $0 | [COST-04] |
| NAT gateway | $0.045/h (≈$32.85/month) **plus $0.045/GB processed** | [COST-02] |
| Public IPv4 address (in use or idle) | $0.005/h (≈$3.65/month) | [COST-06] |

By contrast, Hetzner Cloud plans include 20 TB/month in EU locations (0.5-5 TB in Singapore,
1-5 TB in the US), and extra traffic costs €1.00/TB (€7.40/TB in Singapore) [COST-19]. The
Hetzner AX42 dedicated server advertises "unlimited" traffic on a 1 Gbit/s port [COST-22].
DigitalOcean's 2 vCPU/4 GB droplet includes 4,000 GiB [COST-26].

**Game relevance:** egress should be its own visible line, separate from compute. Putting the
database in another AZ for HA adds a cross-AZ $/GB on every query. Routing private servers through
a NAT gateway adds both an hourly and a per-GB charge. Both are classic "why is my bill high"
lessons.

### 2.4 Load balancers

- AWS Application Load Balancer: $0.0225/h (≈$16.43/month) **plus** $0.008 per LCU-hour. A Load
  Balancer Capacity Unit (LCU) is a usage unit combining new connections, active connections,
  bandwidth and rule evaluations, and AWS bills the dimension with the highest usage. Network Load
  Balancer: $0.0225/h + $0.006 per LCU-hour [COST-05].

**Game relevance:** an LB has a fixed floor of about $16-20/month plus a traffic-proportional
component.

### 2.5 Managed database and the standby replica

- RDS PostgreSQL bills per instance-hour plus GB-month of storage. Multi-AZ, a synchronous standby
  in a second AZ, is exactly 2x the instance-hour and 2x the storage (table in §3) [COST-03].
- RDS SLA: Multi-AZ commits 99.95% monthly. A single instance gets a separate, lower 99.5%
  commitment [COST-18].
- Heroku Postgres: Standard-0 (dedicated, "max downtime 1 hour/month") costs $50/month. Premium-0
  (adds HA, "max downtime 15 minutes/month") costs $200/month for the same 4 GB RAM / 64 GB disk
  [COST-27].

**Game relevance:** this is the cleanest reliability-for-money trade in the game. "Add standby
replica" should double the DB line and shrink expected DB downtime per incident from hours
(restore from backup) to about a minute (failover). That failover time is a design assumption,
not a sourced figure.

### 2.6 CDN

- **AWS CloudFront pay-as-you-go**, US/Canada/Europe edge: $0.085/GB for the first 10 TB, falling to
  $0.020/GB above 5 PB. Requests cost $0.0075 per 10k HTTP and $0.0100 per 10k HTTPS
  [COST-10].
- **AWS CloudFront flat-rate plans** (published in the price list): Free $0 (1M requests, 100 GB);
  Pro $15/month (10M requests, 50 TB); Business $200/month (125M requests, 50 TB); Premium
  $1,000/month (500M requests, 50 TB), with larger Premium tiers up to $10,000/month. The listed
  overage policy is "NO_OVERAGE_THROTTLE": traffic is throttled, not billed, above the quota
  [COST-10].
- **Cloudflare** application plans: Free $0, Pro $20/month (annual) or $25 (monthly), Business $200
  or $250, Enterprise by contract [COST-29]. Cloudflare says it offers "unmetered bandwidth on the
  Free plan", and that large files and video must move to paid products such as Stream [COST-30].

**Game relevance:** a CDN turns a per-GB origin-egress cost into a flat or cheaper per-GB edge cost,
and cuts latency for distant users. The game can show this as "origin egress ↓, latency ↓, new
flat line +$20".

### 2.7 DNS

- AWS Route 53: $0.50 per hosted zone per month (first 25 zones), plus $0.40 per million queries for
  the first billion. Queries to alias records pointing at AWS resources are free [COST-09].

**Game relevance:** DNS is a negligible cost (cents to a few dollars), but a single point of failure
worth teaching. Keep it nearly free in the cost panel.

### 2.8 Serverless and Kubernetes control planes

- AWS Lambda: $0.20 per million requests + $0.0000166667 per GB-second (x86). The free tier gives 1M
  requests and 400,000 GB-s per month [COST-07]. Worked example, derived: 100M requests/month at
  128 MB and 100 ms is 1.25M GB-s ≈ $20.8 compute + $20 requests ≈ $41/month before the free
  tier.
- AWS EKS: $0.10 per cluster-hour (≈$73/month) before any worker node [COST-08].

**Game relevance:** serverless costs ≈ $0 at 10 customers and scales linearly, with no idle cost.
Kubernetes has a fixed control-plane floor and pays off only with many services.

### 2.9 Observability and third-party tools (per host, per GB, per seat)

- Datadog Infrastructure: Pro $15/host/month (annual) or $18 (on-demand); Enterprise $23 or $27. APM
  adds $31-$40/host/month (annual). Logs cost $0.10 per GB ingested, plus $1.70 per million events
  indexed with 15-day retention ($2.55 on-demand) [COST-32]. Hosts are metered hourly, and the bill
  uses the high-water mark of the lower 99% of hours [COST-33]. A short burst of autoscaled hosts is
  therefore partly forgiven, but a sustained scale-out is billed at its peak.
- PagerDuty Professional: $21/user/month (annual) or $25 (monthly). Free for up to 5 users [COST-34].

**Game relevance:** monitoring cost scales with host count (per-host) and traffic (logs per GB).
Over-logging is a good teachable cost spike. On-call tooling is a per-seat cost that grows with
team size.

### 2.10 People: on-call and operations

- US median pay for network and computer systems administrators: $99,130/year (May 2025, BLS).
  Software developers: $134,040 [COST-35]. These are wages, not fully loaded costs; benefits,
  payroll taxes and overhead come on top, and no multiplier was verified here.
- Google's SRE book: "the minimum number of engineers needed for on-call duty from a single-site
  team is eight" (six per site for dual-site teams), with at most 25% of time on call and at most
  2 incidents per 12-hour shift [COST-61].

**Game relevance:** at small scale, people dwarf infrastructure. One ops hire costs ≈ $8k+/month,
more than the entire early infrastructure. A credible 24/7 rotation is a team-sized cost, which is
the main argument *for* managed services early, and the reason bare-metal savings need scale.

---

## 3. Representative price points (December 2026 snapshot)

### 3.1 Virtual machines

| Size | Offer | Hourly | ≈ Monthly | Notes | Src |
|---|---|---|---|---|---|
| 2 vCPU / 2 GB | AWS t3.small | $0.0208 | $15 | burstable | [COST-02] |
| 2 vCPU / 4 GB | AWS t3.medium | $0.0416 | $30 | burstable; 1y RI $19, 3y RI $13 | [COST-02] |
| 2 vCPU / 4 GB | Hetzner CPX22 (Nuremberg) | €0.0272 | €19.99 | 80 GB NVMe + 20 TB traffic included | [COST-19] |
| 2 vCPU / 4 GB | Hetzner CX23 (cost-optimized) | €0.0096 | €5.99 | listed "currently unavailable" | [COST-20] |
| 2 vCPU / 4 GB | DigitalOcean Basic droplet | $0.0357 | $24 | 4,000 GiB transfer included | [COST-26] |
| 2 vCPU / 8 GB | AWS m7i.large | $0.1008 | $74 | general purpose | [COST-02] |
| 2 vCPU / 8 GB | GCP e2-standard-2 (us-central1) | $0.067 | $49 | 1y CUD $31, 3y $22 | [COST-24] |
| 2 vCPU / 8 GB | Azure D2s v5 (East US) | $0.096 | $70 | | [COST-25] |
| 4 vCPU / 16 GB | AWS m7i.xlarge | $0.2016 | $147 | 1y RI $97, 3y RI $67 | [COST-02] |
| 4 vCPU / 8 GB | Hetzner CPX32 (Nuremberg) | €0.0489 | €35.99 | | [COST-19] |
| 8 cores / 64 GB dedicated | Hetzner AX42 | €0.1586 | €99 + €49 setup | 2×512 GB NVMe, unlimited traffic at 1 Gbit/s | [COST-22] |

Hetzner prices are after two 2026 increases. heise reports the 15 June 2026 round averaged about
+99% in Germany and +158% in the US for new orders. For example, a US CPX41 went from €38.99 to
€120.49/month. Existing servers kept their old price [COST-21]. Even after the increases, the table above shows
Hetzner about 1.5-4x cheaper than AWS for comparable small VMs. Pre-2026 ratios were not
re-verified here.

### 3.2 Managed PostgreSQL: single vs Multi-AZ (AWS RDS)

| Instance | vCPU / RAM | Single-AZ $/h → month | Multi-AZ $/h → month |
|---|---|---|---|
| db.t4g.micro | 2 / 1 GiB | $0.016 → $11.68 | $0.032 → $23.36 |
| db.t4g.small | 2 / 2 GiB | $0.032 → $23.36 | $0.065 → $47.45 |
| db.t4g.medium | 2 / 4 GiB | $0.065 → $47.45 | $0.129 → $94.17 |
| db.m7g.large | 2 / 8 GiB | $0.168 → $122.64 | $0.337 → $246.01 |
| Storage gp2/gp3 | per GB-month | $0.115 | $0.23 |

Source: [COST-03]. Example: a small production DB (db.t4g.medium + 50 GB) costs ≈ $53/month
single and ≈ $106/month Multi-AZ. The Heroku equivalent is Standard-0 $50 vs Premium-0 (HA)
$200 [COST-27].

### 3.3 One terabyte of internet egress per month

| Where | Cost of 1 TB out | Why | Src |
|---|---|---|---|
| AWS EC2/S3 direct | ≈ $83 (924 GB × $0.09 after the 100 GB free tier); ≈ $92 with no free tier left | metered per GB | [COST-01][COST-11] |
| AWS CloudFront pay-as-you-go (US/EU) | ≈ $87 + requests | per GB + per 10k requests | [COST-10] |
| AWS CloudFront flat Pro plan | $15/month for up to 50 TB / 10M requests | flat, throttled above quota | [COST-10] |
| Hetzner Cloud (EU) | €0 within the 20 TB allowance; then €1/TB | bundled | [COST-19] |
| Hetzner Object Storage | first 1 TB included in the €6.49 base; then €1/TB | bundled | [COST-23] |
| Backblaze B2 | free up to 3× average stored volume; then $0.01/GB (≈$10/TB) | ratio-based | [COST-31] |
| Cloudflare R2 | $0 | zero egress (operations billed) | [COST-28] |
| Cloudflare CDN (Free/Pro/Business) | $0 metered bandwidth; plan fee only | flat plan | [COST-29][COST-30] |

### 3.4 Object storage, per TB-month (≈1,024 GB)

| Offer | Price | Request pricing | Src |
|---|---|---|---|
| AWS S3 Standard (first 50 TB) | $0.023/GB → ≈ $23.55/TB | PUT/LIST $0.005 per 1k; GET $0.004 per 10k | [COST-04] |
| AWS S3 Standard-IA | $0.0125/GB → ≈ $12.80/TB | plus retrieval fees (not captured here) | [COST-04] |
| Cloudflare R2 Standard | $0.015/GB → ≈ $15.36/TB | Class A $4.50/M, Class B $0.36/M | [COST-28] |
| Backblaze B2 | $6.95/TB | most calls free; Class D $0.004 per 10k | [COST-31] |
| Hetzner Object Storage | €6.49/month base incl. 1 TB; extra €0.0087/TB-hour ≈ €6.47/TB-month | S3 API calls free | [COST-23] |

### 3.5 Fixed "plumbing" lines on AWS (monthly floor before any traffic)

| Item | Floor | Src |
|---|---|---|
| ALB | ≈ $16.43 + LCU | [COST-05] |
| NAT gateway (per AZ) | ≈ $32.85 + $0.045/GB | [COST-02] |
| Public IPv4 | ≈ $3.65 per address | [COST-06] |
| EKS cluster | ≈ $73 | [COST-08] |
| Route 53 zone | $0.50 | [COST-09] |
| Datadog Pro per host | $15-18 | [COST-32] |

**Game relevance (whole section):** these numbers support a cost model with about four rate cards
(Hyperscaler, Budget cloud/VPS, Dedicated, Own hardware). Ratios between providers matter more than
the exact numbers. Suggested rounded defaults, derived from the tables above and **not sourced
prices**:

| Game item | Hyperscaler | Budget cloud | Dedicated rented | Own hardware (colo) |
|---|---|---|---|---|
| Small server / month | $30 | $20 | $100 (much bigger box) | capex ≈ server price, then power+space |
| Egress / TB | $90 | ≈$1 over allowance | ≈$0 | per-port/transit contract |
| Managed DB small / HA | $50 / $100 | n/a or partner | self-run | self-run |
| Object storage / TB-month | $23 | $7 | n/a | disks + people |
| Load balancer | $20 + traffic | flat monthly (price not collected) | self-run (HAProxy) | self-run |

---

## 4. Cloud vs bare metal

### 4.1 37signals (Basecamp, HEY)

- 2022 AWS spend: **$3,201,564** (≈$266.8k/month). The biggest lines were S3 at $907,838 (≈8 PB),
  EC2/EKS at $759,983, OpenSearch at $519,959, RDS at $473,196, ElastiCache at $123,852 and
  CloudFront at $66,742. This was already "highly-optimized" with RIs and a private pricing
  agreement [COST-36].
- The compute exit ran in 2023. Hardware: initially reported as ≈$600k of Dell servers; DHH later
  gives ≈$700k, "fully recouped during 2023". The yearly cloud bill fell from a $3.2M run rate to
  $1.3M in 2024, almost $2M/year saved, with "the same team". Projected savings: "well over ten
  million dollars over five years" [COST-37][COST-39].
- The S3 exit ran in 2025. S3 cost "just shy of $1.5 million per year". It was replaced by about
  $1.5M of Pure Storage hardware (18 PB across two data centers) and a bit under $1M of
  support/warranty over five years. AWS waived egress during a 60-day exit window [COST-38].
- Caveat: these are the company's own figures and projections. Labor is claimed flat, but DHH also
  says the work "requires a substantial and dedicated crew" [COST-37].

### 4.2 Dropbox "Magic Pocket"

- Per its 2018 S-1, Dropbox's "Infrastructure Optimization" moved most user data from third-party
  cloud storage to its own infrastructure in leased colocation, and cut costs by **$74.6M over two
  years**. Infrastructure costs fell $35.1M in 2017. About 10% of data stayed on AWS, mainly in
  Europe [COST-41][COST-42]. a16z cites gross margin rising from 33% to 67% between 2015 and 2017,
  partly due to this [COST-40].

### 4.3 a16z, "The Cost of Cloud, a Trillion Dollar Paradox" (Wang & Casado, May 2021)

- Committed cloud spend averaged about 50% of cost of revenue across benchmarked public software
  companies (75-80% was common for some private ones). The authors estimate that repatriation
  could cost "one-third to one-half" of cloud spend, about $100B of market value across 50 public
  software companies, and possibly more than $500B more broadly. The authors call this
  "back-of-the-envelope" math. The article quotes one engineering director that list prices can be
  10-12x the cost of running their own data centers, an anecdote rather than a measurement
  [COST-40].
- The article itself acknowledges the counterarguments: repatriation needs strong infra teams,
  distracts from growth, and cloud brings on-demand capacity and services. Even aggressive
  repatriators kept 10-30%+ of workloads in the cloud [COST-40].

### 4.4 Counterarguments and hidden costs of bare metal

- **Elasticity:** cloud capacity arrives in minutes and bills per second [COST-11]. Owned hardware
  must be bought for the peak. 37signals paid off a large up-front purchase over years
  [COST-37][COST-38].
- **Lead time to add capacity**, newly acute in 2026: SHI (Feb 2026) reports DRAM lead times rising
  from about 25 to over 45 weeks by December 2025, and advises budgeting a 30-60% memory price
  uplift [COST-44]. The Register (Jan 2026) reports module prices up 63% between September and
  December 2025, SSD/HDD per-GB prices up 30-40%, and full server prices expected to follow
  [COST-43]. Hetzner cites "extremely high procurement costs for new hardware" for its 2026
  increases [COST-21].
- **Staff:** a 24/7 on-call needs a team (§2.10). This is fixed cost, and it does not shrink when
  traffic does [COST-35][COST-61].
- **Space, power and hands:** colocation is priced per kW. CBRE reports an average asking rate of
  ≈$196/kW/month for 250-500 kW wholesale in primary North American markets, at a record-low 1.4%
  vacancy (H2 2025, published Feb 2026) [COST-45]. Small retail deployments cost more per kW.
  Remote hands (on-site technicians) are usually billed in 15-30 minute increments. No vendor rate
  card was verified for this document.
- **Hardware refresh:** 37signals plans a 5-7 year life [COST-37]. A refresh is a lumpy capex event,
  and the 2026 component prices above make it riskier.
- **Time to market:** managed services remove whole categories of work (§1). This is the main
  reason small teams start in the cloud. No quantitative study was verified here.

**Game relevance:** a late-game "cloud exit" event: large one-time capex, an N-week delivery delay
(randomized, longer in a "hardware shortage" year), a monthly bill that drops ≈50-60%, a new
"hardware failure" incident class, and a staffing requirement. It should only pay off above a
threshold scale, roughly when the cloud bill is a multiple of one engineer's salary.

---

## 5. FinOps basics

- **Unit economics:** the FinOps Foundation defines it as bringing "together what an organization
  spends on technology and the value that technology spending creates". Example metrics: cost per
  customer, per transaction, cost to serve, per GB stored, per vCPU [COST-48].
- **Allocation and tagging:** "Define strategies to assign and share cost and usage using accounts,
  tags, labels, and other metadata". Shared costs such as networking, support and platforms are
  split by fixed amounts, proportionally or by proxy metrics. Allocation is the basis for showback
  and chargeback [COST-60].
- **Waste:** in Flexera's 2026 State of the Cloud survey (753 respondents), estimated wasted IaaS/PaaS
  spend was **29%**, up from 27%. This is self-reported, not measured [COST-47]. Typical sources
  of waste follow from the billing shapes in §2: idle-but-running VMs (billed per hour regardless,
  [COST-11]), over-provisioned disks (billed on provisioned GB, [COST-12]), orphaned snapshots and
  idle public IPv4 addresses (both billed, [COST-02][COST-06]), and unused commitments.

**Game relevance:** each component in the side panel carries an owner/feature tag and shows its own
monthly cost, cost per customer and utilization. A "cost per customer" headline metric (total
infra ÷ customers) should *fall* with scale if the player architects well. Idle servers (<10%
utilization) can be highlighted in amber. A periodic "FinOps review" event could surface the top 3
waste items, with savings matching the ~29% industry estimate.

---

## 6. The revenue side

### 6.1 Pricing models

- **Per seat:** e.g. PagerDuty at $21-25/user/month [COST-34]. Revenue scales with each customer's
  team size.
- **Tiered / flat:** Basecamp sells flat tiers with user caps: Free (3 users), $29 (5), $79 (10), $99
  (15), and Pro Unlimited at $199/month billed annually "no per-user fees" [COST-59].
- **Usage-based:** the infra vendors in §2 are themselves examples (per GB, per request).

**Game relevance:** a simple per-customer monthly fee (with optional tiers) is enough. Per-seat
pricing could be a later unlock that makes revenue grow faster than customer count.

### 6.2 Churn and retention

- Recurly (network data, July 2026) reports SaaS total churn of ≈3.0-3.2% and B2B services ≈3.2-3.4%,
  split into voluntary (≈2.2%) and involuntary (failed payment, ≈1.1%). The page labels the figures
  "annual" but computes churn per billing period. 3% annual looks implausibly low next to retention
  benchmarks, so **the period is ambiguous; treat it as ≈3%/month as an upper bound** [COST-58].
- SaaS Capital (2025, private B2B SaaS over $1M ARR): median net revenue retention is 102% for
  $25-50k ACV, and retention rises with ACV. Other segment figures are only in charts, so they were
  not verified [COST-57].

**Game relevance:** use a baseline monthly churn of about 1-3% that rises with bad experiences
(below). Keep it deterministic: churn = base + f(downtime minutes, p95 latency) over the trailing
period.

### 6.3 How latency and outages affect revenue (with a reliability rating)

| Claim | Source & method | Reliability |
|---|---|---|
| Google: +100-400 ms server delay → -0.2% to -0.6% searches/user, and the effect persisted after removal (-0.21% for 5 weeks) | Google Research, controlled experiment, 2009 [COST-50] | **High** (randomized experiment, first party), but old and search-specific |
| Bing: +2 s → -1.8% queries/user, -4.3% revenue/user | Velocity 2009 talk, via James Hamilton [COST-51] | **Medium-high** (controlled experiment; secondary write-up) |
| Deloitte/55 for Google: 0.1 s faster mobile → +8.4% retail conversions, +9.2% AOV | 37 brands, 30M sessions, late 2019 [COST-52] | **Medium** (commissioned by Google, observational) |
| Akamai/SOASTA: 100 ms slower → up to -7% conversion (mobile -7.1%, desktop -2.4%); 53% of mobile visitors leave if load >3 s | vendor report, ≈10B visits, April 2017 [COST-49] | **Low-medium** (CDN vendor with an interest; correlational) |
| Amazon: +100 ms → -1% sales | Greg Linden slides, ≈2006 [COST-53] | **Low** (widely repeated; original deck not verified; "sales" vs "revenue" wording differs) |
| ITIC: 97% of large enterprises say 1 hour of downtime costs >$100k; 41% of enterprises say $1M-$5M+ | web survey, 2024 [COST-54] | **Low-medium** (self-estimates by respondents; enterprise-skewed) |
| Uptime Institute: 54% say their last significant outage cost >$100k; ≈1 in 5 >$1M | operator survey (2024 data, published May 2025) [COST-55] | **Medium** (established survey, self-reported) |
| Gartner 2014: "$5,600 per minute" average | widely cited blog [COST-56] | **Low** (provenance disputed; an earlier 2011 Ponemon study reports the same figure) |

**Game relevance:** small latency effects compound, while outages hit in lumps. A defensible model:
conversion and retention fall by a few percent per extra 100s of ms of p95 latency, and churn
spikes in proportion to downtime minutes. Do not use the $5,600/min figure for a 10-customer
startup. Model the cost of downtime as lost revenue for the period, plus a churn bump, plus SLA
credits owed.

### 6.4 SLA credits (what the provider owes you, and what you might owe)

- AWS EC2 region-level SLA is 99.99% (deployments across ≥2 AZs). Below 99.99% the credit is 10%;
  below 99.0%, 30%; below 95.0%, 100%. The instance-level SLA is 99.5%, with the same 10/30/100%
  tiers. Credits apply to future bills for the affected service, must be claimed by the end of the
  second billing cycle, and require evidence [COST-17].
- AWS RDS: Multi-AZ 99.95%, credits 10/25/100%. Single instance 99.5% [COST-18].
- The credit is a percentage of the *affected service's* monthly bill, not of your lost revenue.
  A $30/month VM down for 8 hours in a month (≈98.9% uptime) yields a $9 credit (30%).

**Game relevance:** show players that provider SLA credits are tiny compared with lost revenue, and
that a single-AZ deployment gets the weaker instance-level SLA. The player can also sell an SLA to
their own customers: a higher price in exchange for owing credits on misses.

---

## Open points / not verified

- AWS throughput pricing for gp3: the price list (≈$0.04 per MiB/s-month) and the EBS page
  ($0.06 per MB/s-month) disagree, so it is not used here.
- Colocation remote-hands rate cards, rack prices for small (1/4-1 rack) deployments, and
  fully-loaded staff cost multipliers were not verified against primary sources.
- GCP and Azure managed Postgres and load balancer prices were not collected. AWS is used as the
  hyperscaler reference.
- Hetzner has no managed Postgres offer captured here, and its load balancer price was not fetched.
- Dropbox S-1 figures come from press coverage of the S-1. The S-1 itself was not opened.

## Sources

| id | title | author/org | URL | accessed | what it supports |
|---|---|---|---|---|---|
| COST-01 | AWS Price List: AWSDataTransfer, us-east-1 (pub. 2026-11-19) | AWS | https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AWSDataTransfer/current/region_index.json | 2026-12-07 | internet egress tiers, inter-AZ, inter-region $/GB |
| COST-02 | AWS Price List: AmazonEC2, us-east-1 (pub. 2026-12-03) | AWS | https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonEC2/current/region_index.json | 2026-12-07 | EC2 on-demand and RI prices, NAT gateway, EBS gp3, IOPS, snapshots |
| COST-03 | AWS Price List: AmazonRDS, us-east-1 (pub. 2026-12-02) | AWS | https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonRDS/current/region_index.json | 2026-12-07 | RDS PostgreSQL Single- vs Multi-AZ instance and storage prices |
| COST-04 | AWS Price List: AmazonS3, us-east-1 (pub. 2026-11-29); S3 pricing page | AWS | https://aws.amazon.com/s3/pricing/ | 2026-12-07 | S3 Standard/IA $/GB-month, request prices, S3→CloudFront free |
| COST-05 | AWS Price List: AWSELB, us-east-1 | AWS | https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AWSELB/current/region_index.json | 2026-12-07 | ALB/NLB hourly and LCU prices |
| COST-06 | AWS Price List: AmazonVPC, us-east-1 | AWS | https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonVPC/current/region_index.json | 2026-12-07 | public IPv4 $0.005/h |
| COST-07 | AWS Price List: AWSLambda, us-east-1 | AWS | https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AWSLambda/current/region_index.json | 2026-12-07 | Lambda per-request and GB-second prices, free tier |
| COST-08 | AWS Price List: AmazonEKS, us-east-1 | AWS | https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonEKS/current/region_index.json | 2026-12-07 | EKS $0.10 per cluster-hour |
| COST-09 | AWS Price List: AmazonRoute53 (global) | AWS | https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonRoute53/current/region_index.json | 2026-12-07 | hosted zone $0.50/month, $0.40 per M queries |
| COST-10 | AWS Price List: AmazonCloudFront and CloudFrontPlans | AWS | https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/CloudFrontPlans/current/region_index.json | 2026-12-07 | CloudFront per-GB/request tiers; flat-rate plan prices and quotas |
| COST-11 | Amazon EC2 On-Demand Pricing | AWS | https://aws.amazon.com/ec2/pricing/on-demand/ | 2026-12-07 | per-second billing, 60 s minimum, 100 GB/month free egress |
| COST-12 | Amazon EBS pricing | AWS | https://aws.amazon.com/ebs/pricing/ | 2026-12-07 | gp3 baseline 3,000 IOPS / 125 MB/s included; snapshot tiers |
| COST-13 | Compute Savings Plans pricing | AWS | https://aws.amazon.com/savingsplans/compute-pricing/ | 2026-12-07 | Savings Plans up to 66% / 72% |
| COST-14 | Amazon EC2 Spot Instances | AWS | https://aws.amazon.com/ec2/spot/ | 2026-12-07 | Spot "up to 90%" off |
| COST-15 | t3.medium pricing | Vantage (instances.vantage.sh) | https://instances.vantage.sh/aws/ec2/t3.medium | 2026-12-07 | observed spot price ≈$0.015/h |
| COST-16 | Shared Responsibility Model | AWS | https://aws.amazon.com/compliance/shared-responsibility-model/ | 2026-12-07 | of/in the cloud split; EC2 vs abstracted services |
| COST-17 | Amazon Compute Service Level Agreement | AWS | https://aws.amazon.com/compute/sla/ | 2026-12-07 | 99.99%/99.5% SLAs, 10/30/100% credits |
| COST-18 | Amazon RDS Service Level Agreement | AWS | https://aws.amazon.com/rds/sla/ | 2026-12-07 | Multi-AZ 99.95%, single 99.5%, 10/25/100% credits |
| COST-19 | Hetzner Cloud: Regular Performance | Hetzner | https://www.hetzner.com/cloud/regular-performance/ | 2026-12-07 | CPX prices, included traffic, €1/TB overage |
| COST-20 | Hetzner Cloud: Cost-Optimized | Hetzner | https://www.hetzner.com/cloud/cost-optimized/ | 2026-12-07 | CX/CAX prices, "currently unavailable" |
| COST-21 | "Up to 200 percent: Cloud hoster Hetzner adjusts prices again" | heise online | https://heise.de/-11333037 | 2026-12-07 | June 2026 increases (+99% DE, +158% US), CPX41 example, reason |
| COST-22 | Dedicated Root Server AX42 | Hetzner | https://www.hetzner.com/dedicated-rootserver/ax42 | 2026-12-07 | €99/month + €49 setup, specs, unlimited traffic |
| COST-23 | Hetzner Object Storage | Hetzner | https://www.hetzner.com/storage/object-storage/ | 2026-12-07 | €6.49 base incl. 1 TB storage + 1 TB egress; extra rates |
| COST-24 | e2-standard-2 pricing | gcloud-compute.com (data dated 2026-12-06) | https://gcloud-compute.com/e2-standard-2.html | 2026-12-07 | GCP on-demand, spot, 1y/3y CUD prices |
| COST-25 | Standard_D2s_v5 pricing | cloudprice.net (data 2026-12-04) | https://cloudprice.net/vm/Standard_D2s_v5 | 2026-12-07 | Azure pay-as-you-go price |
| COST-26 | Droplet pricing | DigitalOcean | https://www.digitalocean.com/pricing/droplets | 2026-12-07 | VPS prices, included transfer, per-second billing |
| COST-27 | Heroku pricing | Heroku (Salesforce) | https://www.heroku.com/pricing | 2026-12-07 | PaaS dyno prices; Postgres Standard vs Premium (HA) |
| COST-28 | R2 pricing | Cloudflare | https://developers.cloudflare.com/r2/pricing/ | 2026-12-07 | $0.015/GB-month, ops pricing, free egress |
| COST-29 | Network & CDN plans | Cloudflare | https://www.cloudflare.com/plans/network-cdn/ | 2026-12-07 | Free/Pro/Business plan prices |
| COST-30 | "Reaffirming our commitment to free" (2024-09-27) | Cloudflare blog | https://blog.cloudflare.com/cloudflares-commitment-to-free | 2026-12-07 | unmetered bandwidth on Free plan; large files excluded |
| COST-31 | B2 Cloud Storage pricing | Backblaze | https://www.backblaze.com/cloud-storage/pricing | 2026-12-07 | $6.95/TB-month; free egress to 3× storage, then $0.01/GB |
| COST-32 | Datadog pricing | Datadog | https://www.datadoghq.com/pricing/ | 2026-12-07 | per-host infra/APM, per-GB log ingest, per-event indexing |
| COST-33 | Billing (account management docs) | Datadog | https://docs.datadoghq.com/account_management/billing/ | 2026-12-07 | hourly metering, 99th-percentile high-water mark |
| COST-34 | Incident Management pricing | PagerDuty | https://www.pagerduty.com/pricing/incident-management/ | 2026-12-07 | per-user on-call tooling price |
| COST-35 | Occupational Outlook: Network and Computer Systems Administrators | US Bureau of Labor Statistics | https://www.bls.gov/ooh/computer-and-information-technology/network-and-computer-systems-administrators.htm | 2026-12-07 | median pay $99,130 (May 2025); developers $134,040 |
| COST-36 | "Our cloud spend in 2022" | 37signals (dev blog) | https://dev.37signals.com/our-cloud-spend-in-2022/ | 2026-12-07 | $3.2M 2022 AWS bill and breakdown |
| COST-37 | "Our cloud exit savings will now top ten million over five years" (2024-10-17) | David Heinemeier Hansson | https://world.hey.com/dhh/our-cloud-exit-savings-will-now-top-ten-million-over-five-years-c7d9b5bd | 2026-12-07 | $700k hardware, $3.2M→$1.3M, same team, >$10M/5y |
| COST-38 | "It's five grand a day to miss our S3 exit" (2025-03-26) | David Heinemeier Hansson | https://world.hey.com/dhh/it-s-five-grand-a-day-to-miss-our-s3-exit-b8293563 | 2026-12-07 | S3 ≈$1.5M/yr, Pure Storage $1.5M/18 PB, egress waiver |
| COST-39 | Cloud exit | 37signals / Basecamp | https://basecamp.com/cloud-exit | 2026-12-07 | summary of exit, "without adding any new staff" |
| COST-40 | "The Cost of Cloud, a Trillion Dollar Paradox" (2021-05-27) | Sarah Wang, Martin Casado / a16z | https://a16z.com/the-cost-of-cloud-a-trillion-dollar-paradox/ | 2026-12-07 | cloud % of COR, repatriation savings, market-cap estimate, caveats |
| COST-41 | "Here's How Much Money Dropbox Saved by Moving Out of the Cloud" (2018-03-01) | Yevgeniy Sverdlik / Data Center Knowledge | https://www.datacenterknowledge.com/cloud/here-s-how-much-money-dropbox-saved-by-moving-out-of-the-cloud | 2026-12-07 | $74.6M over 2 years, $35.1M 2017 drop, 10% left on AWS |
| COST-42 | Dropbox, Inc. Form S-1 (2018) | Dropbox / SEC | https://www.sec.gov/Archives/edgar/data/0001467623/000119312518055809/d451946ds1.htm | not opened (cited via COST-41) | primary filing for "Infrastructure Optimization" |
| COST-43 | "Buy servers now or cry later: DRAM price spike threatens infrastructure budgets" (2026-01-14) | Paul Kunert / The Register | https://www.theregister.com/2026/01/14/dram_infrastructure_costs/ | 2026-12-07 | DRAM +63%, SSD/HDD +30-40%, server prices to follow |
| COST-44 | "The impact of the 2026 memory shortage on data center buyers" (2026-02-18) | Steve Troxel / SHI | https://blog.shi.com/strategic-insights/2026-memory-shortage/ | 2026-12-07 | DRAM lead times 25→45+ weeks; 30-60% budget uplift |
| COST-45 | North America Data Center Trends H2 2025 (pub. 2026-02-25) | CBRE | https://www.cbre.com/insights/books/north-america-data-center-trends-h2-2025 | 2026-12-07 | ≈$196/kW/month wholesale colo; 1.4% vacancy |
| COST-46 | (reserved: no remote-hands rate card verified) | n/a | n/a | n/a | n/a |
| COST-47 | "Flexera Finds Cloud Value is Rising While AI Waste Grows" (2026-03-18) | Flexera | https://www.flexera.com/about-us/press-center/flexera-finds-cloud-value-is-rising-while-ai-waste-grows | 2026-12-07 | 29% estimated wasted IaaS/PaaS spend (self-reported) |
| COST-48 | FinOps Framework: Unit Economics | FinOps Foundation | https://www.finops.org/framework/capabilities/unit-economics/ | 2026-12-07 | definition and example unit metrics |
| COST-49 | "Akamai Online Retail Performance Report: Milliseconds Are Critical" (2017-04) | Akamai (SOASTA data) | https://www.akamai.com/newsroom/press-release/akamai-releases-spring-2017-state-of-online-retail-performance-report | 2026-12-07 (page body not retrievable; figures via search snippets of the release) | 100 ms → up to -7% conversion; 53% mobile 3 s |
| COST-50 | "Speed Matters" (2009-06-23) | Jake Brutlag / Google Research | https://research.google/blog/speed-matters/ | 2026-12-07 | controlled 100-400 ms delay experiment, persistence |
| COST-51 | "The Cost of Latency" (2009) | James Hamilton | https://perspectives.mvdirona.com/?p=638 | 2026-12-07 | Bing 2 s → -4.3% revenue/user |
| COST-52 | "Milliseconds make millions" case study | web.dev (Google) / Deloitte | https://web.dev/case-studies/milliseconds-make-millions | 2026-12-07 (via search summary) | 0.1 s → +8.4% retail conversion; method caveats |
| COST-53 | "Make Data Useful" (slides, ≈2006) | Greg Linden | https://docs.google.com/presentation/d/1r5sZSaS39mrAn5KTe271EGBlOZrMr_bR/htmlpresent | not verified (unofficial copy) | Amazon +100 ms → -1% sales (anecdotal) |
| COST-54 | "ITIC 2024 Hourly Cost of Downtime Part 2" (2024-09-10) | ITIC | https://itic-corp.com/itic-2024-hourly-cost-of-downtime-part-2/ | 2026-12-07 | 97% large firms >$100k/h; 41% $1M-$5M+ |
| COST-55 | "Uptime Announces Annual Outage Analysis Report 2025" (2025-05-06) | Uptime Institute (Business Wire) | https://www.businesswire.com/news/home/20250506733553/en/Uptime-Announces-Annual-Outage-Analysis-Report-2025 | 2026-12-07 (via search summary) | 54% >$100k, ≈1 in 5 >$1M |
| COST-56 | "The Cost of Downtime" (2014-07-16) | Andrew Lerner / Gartner blog | https://blogs.gartner.com/andrew-lerner/2014/07/16/the-cost-of-downtime/ | not reachable; cited via secondary sources | $5,600/min (provenance disputed) |
| COST-57 | "SaaS Retention Benchmarks for Private B2B Companies" (2025-09-18) | SaaS Capital | https://www.saas-capital.com/research/saas-retention-benchmarks-for-private-b2b-companies/ | 2026-12-07 | NRR 102% median at $25-50k ACV; rises with ACV |
| COST-58 | Churn rate benchmarks (July 2026 data) | Recurly | https://www.recurly.com/research/churn-rate-benchmarks | 2026-12-07 | ≈3.0-3.4% churn, voluntary vs involuntary (period ambiguous) |
| COST-59 | Basecamp pricing | 37signals | https://basecamp.com/pricing | 2026-12-07 | tiered flat pricing vs per-seat |
| COST-60 | FinOps Framework: Allocation | FinOps Foundation | https://www.finops.org/framework/capabilities/allocation/ | 2026-12-07 | tagging, shared-cost splitting, showback/chargeback |
| COST-61 | Site Reliability Engineering, ch. 11 "Being On-Call" | Google (Beyer et al.) | https://sre.google/sre-book/being-on-call/ | 2026-12-07 | min 8 engineers single-site on-call; 25% cap; 2 incidents/shift |
